"""The translation service: the dialer sends a finished caption line and gets it back in the agent's language.

POST /v1/translate {"text": "...", "from": "es", "to": "en"} with `Authorization: Bearer <TRANSLATE_TOKEN>` answers {"text": "..."}.
GET /healthz answers ok and the pairs it has. It is reached only on the private network: nothing about it is public. It keeps nothing.
"""

import hmac
import json
import logging
import os
from dataclasses import dataclass
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from .translator import load_pairs

log = logging.getLogger("translate")
MAX_BODY = 16 * 1024
MAX_TEXT = 2000


@dataclass
class Settings:
    token: str
    models: str = "/models"
    port: int = 8131
    threads: int = 2

    @classmethod
    def from_env(cls, env=os.environ) -> "Settings":
        token = env.get("TRANSLATE_TOKEN", "").strip()
        if len(token) < 32:
            raise SystemExit("set TRANSLATE_TOKEN: at least 32 characters, the same as the dialer's")
        return cls(token, env.get("TRANSLATE_MODELS", "/models").strip() or "/models", int(env.get("PORT", "8131")), int(env.get("TRANSLATE_THREADS", "2")))


def handler(settings: Settings, pairs: dict):
    class Handler(BaseHTTPRequestHandler):
        server_version = "translate"
        sys_version = ""

        def log_message(self, *args):
            pass

        def answer(self, status: int, body: dict):
            data = json.dumps(body, ensure_ascii=False).encode()
            self.send_response(status)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def do_GET(self):
            if self.path == "/healthz":
                return self.answer(HTTPStatus.OK, {"ok": True, "pairs": sorted(pairs)})
            self.answer(HTTPStatus.NOT_FOUND, {"error": "Not found."})

        def do_POST(self):
            if self.path != "/v1/translate":
                return self.answer(HTTPStatus.NOT_FOUND, {"error": "Not found."})
            given = self.headers.get("Authorization", "")
            if not hmac.compare_digest(given.encode(), ("Bearer " + settings.token).encode()):
                return self.answer(HTTPStatus.UNAUTHORIZED, {"error": "A translation needs the dialer's token."})
            try:
                size = int(self.headers.get("Content-Length") or 0)
            except ValueError:
                size = -1
            if size < 0 or size > MAX_BODY:
                return self.answer(HTTPStatus.REQUEST_ENTITY_TOO_LARGE, {"error": "A caption line is at most 2000 characters."})
            try:
                body = json.loads(self.rfile.read(size) or b"{}")
                text, src, dst = body.get("text"), body.get("from"), body.get("to")
            except (ValueError, AttributeError):
                return self.answer(HTTPStatus.BAD_REQUEST, {"error": "Send JSON: text, from and to."})
            if not isinstance(text, str) or not isinstance(src, str) or not isinstance(dst, str):
                return self.answer(HTTPStatus.BAD_REQUEST, {"error": "Send JSON: text, from and to."})
            text = " ".join(text.split())
            if len(text) > MAX_TEXT:
                return self.answer(HTTPStatus.REQUEST_ENTITY_TOO_LARGE, {"error": "A caption line is at most 2000 characters."})
            pair = pairs.get(f"{src}-{dst}")
            if pair is None:
                return self.answer(HTTPStatus.NOT_FOUND, {"error": f"No translation from {src} to {dst} here."})
            if not text:
                return self.answer(HTTPStatus.OK, {"text": ""})
            try:
                out = pair.translate(text)
            except Exception:
                log.exception("translating %s", f"{src}-{dst}")
                return self.answer(HTTPStatus.SERVICE_UNAVAILABLE, {"error": "The line could not be translated just now."})
            self.answer(HTTPStatus.OK, {"text": out})

    return Handler


def make_server(settings: Settings, pairs: dict, host: str = "0.0.0.0") -> ThreadingHTTPServer:
    server = ThreadingHTTPServer((host, settings.port), handler(settings, pairs))
    server.daemon_threads = True
    return server


def main():
    logging.basicConfig(level=logging.INFO, format="%(levelname)s %(message)s")
    settings = Settings.from_env()
    pairs = load_pairs(settings.models, settings.threads)
    if not pairs:
        raise SystemExit(f"no translation models under {settings.models}")
    log.info("translate on :%d, pairs %s", settings.port, ", ".join(sorted(pairs)))
    make_server(settings, pairs).serve_forever()
