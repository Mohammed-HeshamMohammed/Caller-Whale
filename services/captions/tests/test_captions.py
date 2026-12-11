import asyncio
import base64
import json
import os
import sys
import threading
import time
import unittest
import wave
from concurrent.futures import ThreadPoolExecutor
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import numpy as np

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
from callerwhale_captions import audio  # noqa: E402
from callerwhale_captions.hear import Heard, tidy  # noqa: E402
from callerwhale_captions.server import Dialer, Server, Session, Settings, open_stream, signature  # noqa: E402

TOKEN = "k" * 40
CALL = "11111111-2222-3333-4444-555555555555"


def ulaw_encode(x: np.ndarray) -> bytes:
    """Linear 16-bit samples to G.711 mu-law, as the phone line sends them."""
    s = np.clip(x.astype(np.int32), -32635, 32635)
    sign = np.where(s < 0, 0x80, 0)
    s = np.abs(s) + 0x84
    exponent = np.floor(np.log2(s)).astype(np.int32) - 7
    exponent = np.clip(exponent, 0, 7)
    mantissa = (s >> (exponent + 3)) & 0x0F
    return (~(sign | (exponent << 4) | mantissa) & 0xFF).astype(np.uint8).tobytes()


def frames(payload: bytes, track: str, size: int = 160):
    """The carrier's media messages: 20 ms of 8 kHz audio each."""
    for i in range(0, len(payload), size):
        yield json.dumps({"event": "media", "media": {"track": track, "payload": base64.b64encode(payload[i : i + size]).decode()}})


class FakeRecognizer:
    """Hears "hello" after 0.3 s of sound, "hello there" after 0.6 s, and ends the line at 1 s. Silence is not heard."""

    class Stream:
        def __init__(self):
            self.seconds = 0.0
            self.done = False

        def accept_waveform(self, rate, samples):
            self.seconds += int(np.count_nonzero(np.abs(samples) > 0.01)) / rate

        def input_finished(self):
            self.done = True

    def create_stream(self):
        return self.Stream()

    def is_ready(self, s):
        return False

    def decode_stream(self, s):
        pass

    def get_result(self, s):
        return "HELLO THERE" if s.seconds >= 0.6 else ("HELLO" if s.seconds >= 0.3 else "")

    def is_endpoint(self, s):
        return s.seconds >= 1.0

    def reset(self, s):
        s.seconds = 0.0

    def ys_probs(self, s):
        return [-0.1, -0.2]


class FakeFinisher:
    """The second pass: hears a whole line at once, and writes it better than the first pass."""

    def __init__(self, fail=False):
        self.heard = []
        self.fail = fail

    class Stream:
        def __init__(self, owner):
            self.owner = owner
            self.result = None

        def accept_waveform(self, rate, samples):
            self.owner.heard.append(len(samples) / rate)

    def create_stream(self):
        return self.Stream(self)

    def decode_stream(self, s):
        if self.fail:
            raise RuntimeError("out of memory")
        s.result = type("R", (), {"text": "Hello there, Margaret."})()


class AudioTest(unittest.TestCase):
    def test_phone_audio_is_decoded(self):
        self.assertEqual(audio.ULAW[0xFF], 0)
        self.assertEqual(audio.ULAW[0x7F], 0)
        self.assertEqual(audio.ULAW[0x00], -32124)
        self.assertEqual(audio.ULAW[0x80], 32124)
        self.assertEqual(audio.ALAW[0xD5], 8)
        self.assertEqual(audio.ALAW[0x55], -8)
        self.assertEqual(audio.ALAW[0xAA], 32256)
        self.assertEqual(audio.ALAW[0x2A], -32256)
        tone = (np.sin(np.arange(800) / 5) * 12000).astype(np.int16)
        back = audio.samples(ulaw_encode(tone), "PCMU") * 32768
        self.assertLess(np.max(np.abs(back - tone)), 400, "mu-law keeps the shape of the sound")
        self.assertEqual(len(audio.samples(b"\x00\x01\x02", "L16")), 1)

    def test_capitals_are_written_in_sentence_case(self):
        self.assertEqual(tidy("CAN YOU CALL ME BACK I'M DRIVING"), "Can you call me back I'm driving")
        self.assertEqual(tidy("No preguntes  qué"), "No preguntes qué")
        self.assertEqual(tidy(""), "")


class AddressTest(unittest.TestCase):
    def test_the_signature_matches_the_dialers(self):
        # The same vector as services/telnyx (TestOnlyOurCaptionsServerFeedsCaptions).
        self.assertEqual(signature(TOKEN, CALL, "en", 1800000000), "a097c55f5cad3723832f35ff65e4c402185d941bbc8bb757322769170ea5fd25")

    def test_only_the_dialers_unexpired_addresses_open(self):
        exp = 1800000000
        good = f"/media?call={CALL}&lang=en&exp={exp}&sig={signature(TOKEN, CALL, 'en', exp)}"
        self.assertEqual(open_stream(TOKEN, good, now=exp - 60), (CALL, "en"))
        self.assertIsNone(open_stream(TOKEN, good, now=exp + 1), "expired")
        self.assertIsNone(open_stream(TOKEN, good.replace("lang=en", "lang=es"), now=exp - 60), "changed after signing")
        self.assertIsNone(open_stream("x" * 40, good, now=exp - 60), "another token")
        self.assertIsNone(open_stream(TOKEN, good.replace("/media", "/other"), now=exp - 60))
        self.assertIsNone(open_stream(TOKEN, f"/media?call={CALL}&lang=fr&exp={exp}&sig={signature(TOKEN, CALL, 'fr', exp)}", now=exp - 60))
        self.assertIsNone(open_stream(TOKEN, "/media?call=x&lang=en&exp=soon&sig=y", now=0))

    def test_settings_need_the_token_the_dialer_and_a_model(self):
        env = {"CAPTIONS_TOKEN": TOKEN, "DIALER_URL": "http://dialer:8122/", "CAPTIONS_MODEL_EN": "/models/en"}
        s = Settings.from_env(env)
        self.assertEqual((s.dialer_url, s.models, s.port), ("http://dialer:8122", {"en": "/models/en"}, 8130))
        both = Settings.from_env({k: v for k, v in env.items() if k != "CAPTIONS_MODEL_EN"} | {"CAPTIONS_MODEL_ES": "/models/es"})
        self.assertEqual(both.models, {"en": "/models/en", "es": "/models/es"}, "English is in the image by default")
        self.assertEqual(s.finishers, {}, "no second pass unless the image has one or it is set")
        self.assertEqual(Settings.from_env(env | {"CAPTIONS_FINAL_MODEL_EN": "/m/parakeet"}).finishers, {"en": "/m/parakeet"})
        for missing in ("CAPTIONS_TOKEN", "DIALER_URL"):
            with self.assertRaises(SystemExit):
                Settings.from_env({k: v for k, v in env.items() if k != missing})


class SessionTest(unittest.IsolatedAsyncioTestCase):
    async def test_each_side_is_heard_as_it_is_said_then_as_a_finished_line(self):
        out = asyncio.Queue()
        session = Session(CALL, FakeRecognizer(), out, ThreadPoolExecutor(1))
        await session.message(json.dumps({"event": "start", "start": {"media_format": {"encoding": "PCMU", "sample_rate": 8000}}}))
        sound = ulaw_encode(np.full(8000 * 2, 8000))
        lead = list(frames(sound[:9600], "inbound"))  # 1.2 s from the lead
        agent = list(frames(sound[:4000], "outbound"))  # 0.5 s from the agent
        for message in lead + agent:
            await session.message(message)
            await asyncio.sleep(0)
        self.assertTrue(await session.message("not json"))
        self.assertTrue(await session.message(json.dumps({"event": "media", "media": {"track": "sideways", "payload": ""}})))
        self.assertFalse(await session.message(json.dumps({"event": "stop"})))
        lines = []
        while not out.empty():
            lines.append(out.get_nowait())
        said = [(l["track"], l["text"], l["final"]) for l in lines]
        self.assertIn(("inbound", "Hello", False), said)
        self.assertIn(("inbound", "Hello there", True), said)
        self.assertIn(("outbound", "Hello", True), said, "the agent's half line is finished when the call stops")
        self.assertLess(said.index(("inbound", "Hello", False)), said.index(("inbound", "Hello there", True)))
        final = next(l for l in lines if l["track"] == "inbound" and l["final"])
        self.assertEqual(final["call_id"], CALL)
        self.assertAlmostEqual(final["confidence"], 0.861, places=3)
        self.assertNotIn("confidence", next(l for l in lines if not l["final"]))


    async def lead_says(self, finisher, seconds=(1.2, 1.2)):
        out = asyncio.Queue()
        session = Session(CALL, FakeRecognizer(), out, ThreadPoolExecutor(1), finisher)
        await session.message(json.dumps({"event": "start", "start": {"media_format": {"encoding": "PCMU", "sample_rate": 8000}}}))
        for n, secs in enumerate(seconds):
            if n:
                for message in frames(ulaw_encode(np.zeros(4000)), "inbound"):  # half a second of quiet between the lines
                    await session.message(message)
            for message in frames(ulaw_encode(np.full(int(8000 * secs), 8000)), "inbound"):
                await session.message(message)
        await session.message(json.dumps({"event": "stop"}))
        lines = []
        while not out.empty():
            lines.append(out.get_nowait())
        return lines

    async def test_a_second_pass_writes_each_finished_line(self):
        finisher = FakeFinisher()
        lines = await self.lead_says(finisher)
        said = [(l["text"], l["final"]) for l in lines]
        self.assertIn(("Hello", False), said, "the words as they are said still come from the fast first pass")
        self.assertEqual([t for t, final in said if final], ["Hello there, Margaret."] * 2, "each finished line is the second pass's")
        self.assertEqual(len(finisher.heard), 2, "the second pass hears each line once")
        first, second = finisher.heard
        self.assertAlmostEqual(first, 1.1, delta=0.15, msg="the first line's audio")
        self.assertLess(second, 1.8, "the second line's audio (with the quiet before it), not the first line's again")
        self.assertAlmostEqual(next(l for l in lines if l["final"])["confidence"], 0.861, places=3)

    async def test_a_failing_second_pass_leaves_the_first_pass_line(self):
        lines = await self.lead_says(FakeFinisher(fail=True), (1.2,))
        self.assertEqual([l["text"] for l in lines if l["final"]], ["Hello there"])


class FakeDialer(BaseHTTPRequestHandler):
    got = []

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        FakeDialer.got.append((self.path, self.headers.get("Authorization"), body))
        self.send_response(204)
        self.end_headers()

    def log_message(self, *a):
        pass


class ServerTest(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        # unittest runs this loop in debug mode, which prints a warning in the middle of
        # the test's "... ok" line when a step is slow on a busy runner.
        asyncio.get_running_loop().slow_callback_duration = 30
        FakeDialer.got = []
        self.dialer = ThreadingHTTPServer(("127.0.0.1", 0), FakeDialer)
        threading.Thread(target=self.dialer.serve_forever, daemon=True).start()
        self.recognizer = FakeRecognizer()

    async def asyncTearDown(self):
        self.dialer.shutdown()
        self.dialer.server_close()

    async def run_server(self, recognizer):
        settings = Settings(TOKEN, f"http://127.0.0.1:{self.dialer.server_port}", {"en": "unused"})
        server = Server(settings, recognizers={"en": recognizer})
        ready = asyncio.Event()
        port = {}

        def up(srv):
            port["n"] = srv.sockets[0].getsockname()[1]
            ready.set()

        task = asyncio.create_task(server.serve("127.0.0.1", 0, up))
        await ready.wait()
        return task, port["n"]

    def address(self, lang="en", exp=None):
        exp = exp or int(time.time()) + 600
        return f"/media?call={CALL}&lang={lang}&exp={exp}&sig={signature(TOKEN, CALL, lang, exp)}"

    async def stream(self, port, address, messages):
        from websockets.asyncio.client import connect

        async with connect(f"ws://127.0.0.1:{port}{address}") as ws:
            for m in messages:
                await ws.send(m)
            await ws.send(json.dumps({"event": "stop"}))
            try:
                await asyncio.wait_for(ws.recv(), 5)
            except Exception:
                pass

    async def wait_for_lines(self, n):
        for _ in range(200):
            if len(FakeDialer.got) >= n:
                return
            await asyncio.sleep(0.02)

    async def test_lines_reach_the_dialer_with_the_token_and_strangers_are_refused(self):
        from websockets.exceptions import InvalidStatus

        task, port = await self.run_server(self.recognizer)
        try:
            sound = ulaw_encode(np.full(9600, 8000))
            await self.stream(port, self.address(), [json.dumps({"event": "connected"})] + list(frames(sound, "inbound")))
            await self.wait_for_lines(2)
            finals = [b for (path, auth, b) in FakeDialer.got if b["final"]]
            self.assertTrue(finals, FakeDialer.got)
            path, auth, _ = FakeDialer.got[0]
            self.assertEqual((path, auth), ("/internal/v1/captions", "Bearer " + TOKEN))
            self.assertEqual((finals[0]["text"], finals[0]["track"], finals[0]["call_id"]), ("Hello there", "inbound", CALL))

            for bad, status in ((self.address().replace("sig=", "sig=0"), 403), (self.address(exp=int(time.time()) - 5), 403), (self.address("es"), 404)):
                with self.assertRaises(InvalidStatus) as refused:
                    await self.stream(port, bad, [])
                self.assertEqual(refused.exception.response.status_code, status, bad)
        finally:
            task.cancel()
            try:
                await asyncio.wait_for(task, 5)
            except (asyncio.CancelledError, asyncio.TimeoutError):
                pass


MODEL = os.environ.get("CAPTIONS_TEST_MODEL_EN", "")


# Locally this needs a model folder; in CI the job fetches one, so the test runs there (and fails rather than skips without it).
@unittest.skipUnless(MODEL or os.environ.get("GITHUB_ACTIONS"), "set CAPTIONS_TEST_MODEL_EN to a sherpa-onnx streaming English model folder to hear real speech")
class RealSpeechTest(unittest.IsolatedAsyncioTestCase):
    async def test_phone_audio_is_heard_by_our_own_recogniser(self):
        from callerwhale_captions.hear import load_recognizer

        with wave.open(os.path.join(MODEL, "test_wavs", "8k.wav")) as w:
            self.assertEqual(w.getframerate(), 8000)
            pcm = np.frombuffer(w.readframes(w.getnframes()), dtype=np.int16)
        out = asyncio.Queue()
        session = Session(CALL, load_recognizer(MODEL), out, ThreadPoolExecutor(1))
        started = time.monotonic()
        for message in frames(ulaw_encode(pcm), "inbound"):
            await session.message(message)
        await session.message(json.dumps({"event": "stop"}))
        took = time.monotonic() - started
        lines = []
        while not out.empty():
            lines.append(out.get_nowait())
        finished = " ".join(l["text"] for l in lines if l["final"]).lower()
        self.assertIn("hester prynne", finished, lines)
        self.assertTrue(any(not l["final"] for l in lines), "words were sent as they were said")
        self.assertLess(took, len(pcm) / 8000, "heard faster than it was spoken")
