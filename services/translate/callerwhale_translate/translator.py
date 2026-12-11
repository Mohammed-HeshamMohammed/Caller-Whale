"""Translating a caption line with an open model on CPU: Mozilla's Firefox Translations models (MPL-2.0), converted for CTranslate2.

Each language pair is a folder named for it, like /models/es-en, holding the CTranslate2 model and the SentencePiece vocabulary
(`vocab.spm`, one vocabulary for both languages, as Mozilla trains them).
"""

import os
import re

PAIR = re.compile(r"^[a-z]{2}-[a-z]{2}$")


class Translator:
    """One language pair."""

    def __init__(self, model_dir: str, threads: int = 1):
        import ctranslate2  # loaded only where a model is
        import sentencepiece

        self.vocab = sentencepiece.SentencePieceProcessor(model_file=os.path.join(model_dir, "vocab.spm"))
        self.model = ctranslate2.Translator(model_dir, device="cpu", compute_type="int8", inter_threads=1, intra_threads=threads)

    def translate(self, text: str) -> str:
        pieces = self.vocab.encode(text, out_type=str)
        if not pieces:
            return ""
        result = self.model.translate_batch([pieces], beam_size=2, max_decoding_length=min(512, 2 * len(pieces) + 20))
        return self.vocab.decode(result[0].hypotheses[0]).strip()


def load_pairs(models: str, threads: int = 1, make=Translator) -> dict:
    """Every pair folder under `models` (like en-es and es-en), loaded."""
    pairs = {}
    if not os.path.isdir(models):
        return pairs
    for name in sorted(os.listdir(models)):
        path = os.path.join(models, name)
        if PAIR.match(name) and os.path.isfile(os.path.join(path, "model.bin")):
            pairs[name] = make(path, threads)
    return pairs
