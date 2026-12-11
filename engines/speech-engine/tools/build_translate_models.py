"""Fetches Mozilla's translation models and converts them for CTranslate2 (used when the image is built; README.md).

python build_models.py /models: for each pair below, downloads the model and its vocabulary from Mozilla's public bucket, checks
their SHA-256, converts the model to int8 and writes /models/<pair>/ (model.bin, config.json, shared_vocabulary.json, vocab.spm).
"""

import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
import urllib.request

BUCKET = "https://storage.googleapis.com/moz-fx-translations-data--303e-prod-translations-data/models"
# Mozilla's Firefox Translations teacher models (MPL-2.0): standard transformers, which CTranslate2 runs. One vocabulary for both
# languages. The runs are the ones behind Firefox's current en-es and es-en models (their retrain_hr.json).
PAIRS = {
    "en-es": {
        "model": ("en-es/retrain_hr_JP3P6jO_RKmac00lXtApLw/teacher0/final.model.npz.best-chrf.npz",
                  "abbdc881f9f71498cf8c09dba5064d247e6cefe5ead1131b517165adf256dcf5"),
        "vocab": ("en-es/retrain_hr_JP3P6jO_RKmac00lXtApLw/teacher0/vocab.en.spm",
                  "5ae254fa9b15aa182e70fd2a6186b1333c63a29a48043a9224c6aa4fcac058ad"),
    },
    "es-en": {
        "model": ("es-en/retrain_hr_fHCl3aPIS_mMOZptSQeMNA/teacher1/final.model.npz.best-chrf.npz",
                  "7dbdc18f72769de679a52b7d49224e5fce69478455537f0fea63c5bf00de4933"),
        "vocab": ("es-en/retrain_hr_HbNjJ60BTwmVTbhfFxuduA/student-finetuned/vocab.es.spm",
                  "5ae254fa9b15aa182e70fd2a6186b1333c63a29a48043a9224c6aa4fcac058ad"),
    },
}


def fetch(path: str, sha: str, to: str):
    digest = hashlib.sha256()
    with urllib.request.urlopen(f"{BUCKET}/{path}", timeout=600) as r, open(to, "wb") as f:
        while chunk := r.read(1 << 20):
            digest.update(chunk)
            f.write(chunk)
    if digest.hexdigest() != sha:
        raise SystemExit(f"{path}: SHA-256 {digest.hexdigest()}, expected {sha}")


def marian_vocab(spm_path: str, yml_path: str):
    """CTranslate2's Marian converter reads Marian's YAML vocabulary: each SentencePiece piece and its id."""
    import sentencepiece

    sp = sentencepiece.SentencePieceProcessor(model_file=spm_path)
    with open(yml_path, "w", encoding="utf-8") as f:
        for i in range(sp.get_piece_size()):
            f.write(json.dumps(sp.id_to_piece(i), ensure_ascii=False) + ": " + str(i) + "\n")


def build(out: str, pairs=PAIRS):
    for name, files in pairs.items():
        with tempfile.TemporaryDirectory() as work:
            model, vocab, yml = (os.path.join(work, n) for n in ("model.npz", "vocab.spm", "vocab.yml"))
            fetch(*files["model"], model)
            fetch(*files["vocab"], vocab)
            marian_vocab(vocab, yml)
            target = os.path.join(out, name)
            subprocess.run(["ct2-marian-converter", "--model_path", model, "--vocab_paths", yml, yml, "--output_dir", target,
                            "--quantization", "int8", "--force"], check=True)
            shutil.copy(vocab, os.path.join(target, "vocab.spm"))
        print(name, "ready", flush=True)


if __name__ == "__main__":
    build(sys.argv[1] if len(sys.argv) > 1 else "/models")
