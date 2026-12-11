import json
import logging
import os
import shutil
import sys
import tempfile
import threading
import unittest
import urllib.error
import urllib.request
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
from callerwhale_translate.server import Settings, make_server  # noqa: E402
from callerwhale_translate.translator import load_pairs  # noqa: E402

TOKEN = "t" * 40


class Upper:
    """A stand-in model: "translates" by writing in capitals, or fails when told to."""

    def __init__(self, path, threads):
        self.path = path

    def translate(self, text):
        if "explode" in text:
            raise RuntimeError("out of memory")
        return text.upper()


class PairsTest(unittest.TestCase):
    def test_only_pair_folders_with_a_model_are_loaded(self):
        root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, root)
        for name, model in (("es-en", True), ("en-es", True), ("en-xx-y", True), ("fr-en", False), ("notes", True)):
            os.makedirs(os.path.join(root, name))
            if model:
                Path(root, name, "model.bin").write_bytes(b"")
        self.assertEqual(sorted(load_pairs(root, 1, Upper)), ["en-es", "es-en"])
        self.assertEqual(load_pairs(os.path.join(root, "missing"), 1, Upper), {})

    def test_settings_need_a_long_token(self):
        self.assertEqual(Settings.from_env({"TRANSLATE_TOKEN": TOKEN}).port, 8131)
        with self.assertRaises(SystemExit):
            Settings.from_env({"TRANSLATE_TOKEN": "short"})


class ServerTest(unittest.TestCase):
    def setUp(self):
        logging.disable(logging.CRITICAL)  # the failing line's log would cut into the test's "... ok" line
        self.addCleanup(logging.disable, logging.NOTSET)
        settings = Settings(TOKEN, port=0)
        self.server = make_server(settings, {"es-en": Upper("", 1)}, host="127.0.0.1")
        threading.Thread(target=self.server.serve_forever, daemon=True).start()
        self.base = f"http://127.0.0.1:{self.server.server_address[1]}"

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()

    def ask(self, body, token=TOKEN, path="/v1/translate"):
        data = body if isinstance(body, bytes) else json.dumps(body).encode()
        req = urllib.request.Request(self.base + path, data=data, method="POST", headers={"Authorization": f"Bearer {token}"} if token else {})
        try:
            with urllib.request.urlopen(req, timeout=5) as r:
                return r.status, json.loads(r.read())
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read())

    def test_a_line_is_translated_only_for_the_dialer(self):
        self.assertEqual(self.ask({"text": "  hola,\n  ¿quién   habla? ", "from": "es", "to": "en"}), (200, {"text": "HOLA, ¿QUIÉN HABLA?"}))
        self.assertEqual(self.ask({"text": "", "from": "es", "to": "en"}), (200, {"text": ""}))
        self.assertEqual(self.ask({"text": "hola", "from": "es", "to": "en"}, token="x" * 40)[0], 401)
        self.assertEqual(self.ask({"text": "hola", "from": "es", "to": "en"}, token=None)[0], 401)
        self.assertEqual(self.ask({"text": "hello", "from": "en", "to": "fr"})[0], 404)
        self.assertEqual(self.ask(b"not json")[0], 400)
        self.assertEqual(self.ask({"text": 5, "from": "es", "to": "en"})[0], 400)
        self.assertEqual(self.ask({"text": "a" * 2001, "from": "es", "to": "en"})[0], 413)
        self.assertEqual(self.ask({"text": "explode", "from": "es", "to": "en"})[0], 503)
        self.assertEqual(self.ask({"text": "hola", "from": "es", "to": "en"}, path="/v1/other")[0], 404)
        with urllib.request.urlopen(self.base + "/healthz", timeout=5) as r:
            self.assertEqual(json.loads(r.read()), {"ok": True, "pairs": ["es-en"]})


@unittest.skipUnless(os.environ.get("TRANSLATE_TEST_MODELS"), "set TRANSLATE_TEST_MODELS to a folder with es-en and en-es models")
class RealModelTest(unittest.TestCase):
    def test_call_lines_are_translated_both_ways(self):
        pairs = load_pairs(os.environ["TRANSLATE_TEST_MODELS"], 1)
        es_en = pairs["es-en"].translate("No me vuelvan a llamar, ya les dije que no quiero vender.").lower()
        self.assertIn("call me", es_en)
        self.assertIn("sell", es_en)
        en_es = pairs["en-es"].translate("Can you call me back tomorrow at five thirty?").lower()
        self.assertIn("mañana", en_es)
        self.assertIn("cinco", en_es)


if __name__ == "__main__":
    unittest.main()
