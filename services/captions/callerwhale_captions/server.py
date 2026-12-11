"""The captions server: the carrier streams a call's audio here (Telnyx media streaming, over a websocket), we hear both sides and
send each line to the dialer as it is said and when it is finished.

  - The stream's address is made and signed by the dialer (services/telnyx/captions_stream.go): call, lang, exp and sig, an HMAC
    of "call|lang|exp" with CAPTIONS_TOKEN. Anything else is refused, as is an address past its expiry.
  - Lines go to the dialer's POST /internal/v1/captions with the same token, in the order they were heard.
  - Nothing is kept here: audio is heard and dropped, and the lines live in the dialer.
"""

import asyncio
import base64
import hashlib
import hmac
import json
import logging
import os
import time
import urllib.error
import urllib.parse
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass, field
from datetime import datetime, timezone
from http import HTTPStatus

from . import audio
from .hear import Heard, Listener, load_finisher, load_recognizer

log = logging.getLogger("captions")

LANGUAGES = ("en", "es")
# Words still being said are sent at most this often per side; finished lines always go at once.
PARTIAL_EVERY = 0.25
# Audio is heard in pieces of this long, so a 20 ms packet does not cost a recogniser pass of its own.
HEAR_EVERY = 0.1
MAX_MESSAGE = 64 * 1024
MAX_CALL_SECONDS = 4 * 60 * 60


@dataclass
class Settings:
    token: str
    dialer_url: str
    models: dict  # language -> model folder
    port: int = 8130
    max_calls: int = 40
    threads: int = 2
    finishers: dict = field(default_factory=dict)  # language -> the second pass's model folder

    @classmethod
    def from_env(cls, env=os.environ) -> "Settings":
        token = env.get("CAPTIONS_TOKEN", "").strip()
        dialer = env.get("DIALER_URL", "").strip().rstrip("/")
        if len(token) < 32 or not dialer:
            raise SystemExit("set CAPTIONS_TOKEN (at least 32 characters, the dialer's too) and DIALER_URL (the dialer's phone webhooks address)")
        defaults = {"en": "/models/en"}
        models = {lang: (env.get(f"CAPTIONS_MODEL_{lang.upper()}", "") or defaults.get(lang, "")).strip() for lang in LANGUAGES}
        models = {lang: path for lang, path in models.items() if path}
        # The second pass: set, it must be there; unset, the image's own is used when it has one.
        finishers = {}
        for lang in models:
            path = env.get(f"CAPTIONS_FINAL_MODEL_{lang.upper()}", "").strip()
            if path:
                finishers[lang] = path
            elif os.path.isdir(f"/models/{lang}-final"):
                finishers[lang] = f"/models/{lang}-final"
        return cls(token, dialer, models, int(env.get("PORT", "8130")), int(env.get("CAPTIONS_MAX_CALLS", "40")), int(env.get("CAPTIONS_THREADS", "2")), finishers)


def signature(token: str, call: str, lang: str, expires: int) -> str:
    """The dialer's signature of a stream address (captionsSignature in services/telnyx/captions_stream.go)."""
    return hmac.new(token.encode(), f"{call}|{lang}|{expires}".encode(), hashlib.sha256).hexdigest()


def open_stream(token: str, path: str, now: float | None = None):
    """The call and language a stream address names, or None when it is not the dialer's or has expired."""
    parsed = urllib.parse.urlsplit(path)
    if parsed.path.rstrip("/") != "/media":
        return None
    q = {k: v[0] for k, v in urllib.parse.parse_qs(parsed.query).items()}
    call, lang, sig = q.get("call", ""), q.get("lang", ""), q.get("sig", "")
    try:
        expires = int(q.get("exp", ""))
    except ValueError:
        return None
    if not call or lang not in LANGUAGES or not hmac.compare_digest(signature(token, call, lang, expires), sig):
        return None
    if (now if now is not None else time.time()) > expires:
        return None
    return call, lang


class Dialer:
    """Sends lines to the dialer, one at a time and in order."""

    def __init__(self, url: str, token: str):
        self.url = url + "/internal/v1/captions"
        self.token = token

    def send(self, line: dict) -> int:
        body = json.dumps(line).encode()
        for attempt in range(2):
            req = urllib.request.Request(self.url, data=body, method="POST", headers={"Content-Type": "application/json", "Authorization": "Bearer " + self.token})
            try:
                with urllib.request.urlopen(req, timeout=5) as res:
                    return res.status
            except urllib.error.HTTPError as e:
                if e.code < 500 or attempt:
                    log.warning("caption refused for call %s: %s", line.get("call_id"), e.code)
                    return e.code
            except (urllib.error.URLError, TimeoutError, OSError) as e:
                if attempt:
                    log.warning("caption not delivered for call %s: %s", line.get("call_id"), e)
                    return 0
        return 0


@dataclass
class Session:
    """One call's stream: the carrier's messages in, lines out (through `out`, which keeps their order)."""

    call: str
    recognizer: object
    out: "asyncio.Queue"
    pool: ThreadPoolExecutor
    finisher: object = None
    encoding: str = "PCMU"
    sample_rate: int = 8000
    listeners: dict = field(default_factory=dict)
    pending: dict = field(default_factory=dict)
    last_partial: dict = field(default_factory=dict)

    async def message(self, raw) -> bool:
        """Handles one message from the carrier. False: the stream is over."""
        try:
            msg = json.loads(raw)
        except (ValueError, TypeError):
            return True
        event = msg.get("event")
        if event == "start":
            fmt = (msg.get("start") or {}).get("media_format") or {}
            self.encoding = str(fmt.get("encoding") or "PCMU").upper()
            try:
                self.sample_rate = int(fmt.get("sample_rate") or 8000)
            except (TypeError, ValueError):
                self.sample_rate = 8000
        elif event == "media":
            media = msg.get("media") or {}
            track = media.get("track")
            if track not in ("inbound", "outbound"):
                return True
            try:
                payload = base64.b64decode(media.get("payload") or "", validate=True)
            except ValueError:
                return True
            self.pending.setdefault(track, []).append(payload)
            if sum(len(p) for p in self.pending[track]) >= self._bytes(HEAR_EVERY):
                await self._hear(track)
        elif event == "stop":
            await self.finish()
            return False
        return True

    def _bytes(self, seconds: float) -> int:
        width = 2 if self.encoding == "L16" else 1
        return int(self.sample_rate * seconds * width)

    async def _hear(self, track: str, final: bool = False):
        chunk = b"".join(self.pending.pop(track, []))
        listener = self.listeners.get(track)
        if listener is None:
            listener = self.listeners[track] = Listener(self.recognizer, self.sample_rate, self.finisher)

        def work():
            heard = listener.hear(audio.samples(chunk, self.encoding)) if chunk else []
            return heard + (listener.finish() if final else [])

        for h in await asyncio.get_running_loop().run_in_executor(self.pool, work):
            await self._say(track, h)

    async def _say(self, track: str, h: Heard):
        now = time.monotonic()
        if not h.final:
            if now - self.last_partial.get(track, 0) < PARTIAL_EVERY:
                return
            self.last_partial[track] = now
        line = {"call_id": self.call, "track": track, "text": h.text, "final": h.final, "at": datetime.now(timezone.utc).isoformat()}
        if h.final and h.confidence is not None:
            line["confidence"] = h.confidence
        await self.out.put(line)

    async def finish(self):
        for track in list(self.listeners) + [t for t in self.pending if t not in self.listeners]:
            await self._hear(track, final=True)
        self.listeners.clear()


class Server:
    def __init__(self, settings: Settings, recognizers: dict | None = None, dialer: Dialer | None = None, finishers: dict | None = None):
        self.settings = settings
        self.recognizers = recognizers if recognizers is not None else {lang: load_recognizer(path, 1) for lang, path in settings.models.items()}
        if finishers is None:
            finishers = {lang: load_finisher(path, 1) for lang, path in settings.finishers.items()} if recognizers is None else {}
        self.finishers = finishers
        self.dialer = dialer or Dialer(settings.dialer_url, settings.token)
        self.pool = ThreadPoolExecutor(max_workers=max(1, settings.threads))
        self.calls = 0

    def process_request(self, connection, request):
        """Health checks are answered here; a stream address that is not the dialer's never becomes a websocket."""
        if request.path == "/healthz":
            return connection.respond(HTTPStatus.OK, "ok\n")
        opened = open_stream(self.settings.token, request.path)
        if opened is None:
            return connection.respond(HTTPStatus.FORBIDDEN, "This stream address is not the dialer's, or it has expired.\n")
        if opened[1] not in self.recognizers:
            return connection.respond(HTTPStatus.NOT_FOUND, "Captions are not heard in that language here.\n")
        if self.calls >= self.settings.max_calls:
            return connection.respond(HTTPStatus.SERVICE_UNAVAILABLE, "Too many calls are being captioned.\n")
        return None

    async def handle(self, ws):
        call, lang = open_stream(self.settings.token, ws.request.path)
        self.calls += 1
        out: asyncio.Queue = asyncio.Queue()
        session = Session(call, self.recognizers[lang], out, self.pool, self.finishers.get(lang))

        async def send():
            while True:
                line = await out.get()
                if line is None:
                    return
                await asyncio.to_thread(self.dialer.send, line)

        sender = asyncio.create_task(send())
        started = time.monotonic()
        stopped = False
        try:
            async for raw in ws:
                if not await session.message(raw):
                    stopped = True  # the carrier's stop: the session finished its lines
                    break
                if time.monotonic() - started > MAX_CALL_SECONDS:
                    break
        except Exception as e:  # a dropped connection still ends the lines it had
            log.info("call %s stream ended: %s", call, e)
        try:
            if not stopped:
                await session.finish()
        finally:
            await out.put(None)
            await sender
            self.calls -= 1

    async def serve(self, host: str = "0.0.0.0", port: int | None = None, ready=None):
        from websockets.asyncio.server import serve

        async with serve(self.handle, host, self.settings.port if port is None else port, process_request=self.process_request, max_size=MAX_MESSAGE) as srv:
            if ready:
                ready(srv)
            await srv.serve_forever()


def main():
    logging.basicConfig(level=logging.INFO, format="%(levelname)s %(message)s")
    settings = Settings.from_env()
    server = Server(settings)
    log.info("captions on :%d, languages %s, second pass for %s", settings.port, ", ".join(sorted(server.recognizers)), ", ".join(sorted(server.finishers)) or "none")
    asyncio.run(server.serve())


if __name__ == "__main__":
    main()
