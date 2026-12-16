# Builds the test calls for telling a voicemail from a person (detect/): greetings.txt said by several voices as a phone line carries
# them (8 kHz, mu-law, every other one with noise), with their pauses and beeps. With a third folder, real people's phone recordings from
# there (<n>.f32, 8 kHz) are added as people.
#   python make_greetings.py <piper voices folder> OUT_DIR [real people folder]   then   speech-eval -detect OUT_DIR -vad ... -finish ...
import glob, json, os, re, sys

import numpy as np
from piper import PiperVoice, SynthesisConfig

D = os.path.dirname(os.path.abspath(__file__)); M, out = sys.argv[1:3]; RATE = 8000
EN = [PiperVoice.load(f"{M}/vits-piper-en_US-libritts_r-medium/en_US-libritts_r-medium.onnx")]
ES = [PiperVoice.load(f"{M}/vits-piper-{n}/{n}.onnx") for n in ("es_ES-sharvard-medium", "es_MX-ald-medium", "es_AR-daniela-high", "es_MX-claude-high")]
rng = np.random.default_rng(11); items = []; os.makedirs(out, exist_ok=True)


def line(x, noisy):
    """x as a phone line carries it."""
    x = x / max(1e-6, np.abs(x).max()) * rng.uniform(0.15, 0.6)
    x = x + rng.normal(0, 0.01 if noisy else 0.001, len(x))
    y = np.sign(x) * np.log1p(255 * np.clip(np.abs(x), 0, 1)) / np.log1p(255)
    y = np.round(y * 127) / 127
    return (np.sign(y) * np.expm1(np.abs(y) * np.log1p(255)) / 255).astype("<f4")


def keep(x, **about):
    i = len(items); x.tofile(f"{out}/{i}.f32"); items.append({"i": i, **about})


for take in range(3):
    for n, l in enumerate(l for l in open(f"{D}/greetings.txt", encoding="utf-8").read().splitlines() if l and l[0] != "#"):
        who, lang, text = l.split("|"); voices = EN if lang == "en" else ES; voice = voices[(n + take) % len(voices)]
        speakers = voice.config.num_speakers; speaker = int(rng.integers(0, speakers)) if speakers > 1 else None
        # The audio starts up to half a second into what is said or before it: streaming begins when the dialer hears of the answer.
        parts = [np.zeros(int(RATE * rng.uniform(0.0, 0.9)))]; beep = None
        for p in re.split(r"(\([^)]*\))", text):
            p = p.strip()
            if p == "(beep)":
                t = np.arange(int(RATE * rng.uniform(0.25, 0.8))) / RATE; beep = sum(map(len, parts)) / RATE
                parts.append(0.6 * np.sin(2 * np.pi * rng.choice([440, 620, 850, 1000, 1400]) * t))
            elif p.startswith("("):
                parts.append(np.zeros(int(RATE * float(p[1:-1]))))
            elif p:
                c = list(voice.synthesize(p, SynthesisConfig(speaker_id=speaker))); x = np.concatenate([a.audio_float_array for a in c])
                n8 = int(len(x) * RATE / c[0].sample_rate); x = np.interp(np.linspace(0, len(x) - 1, n8), np.arange(len(x)), x)
                loud = np.flatnonzero(np.abs(x) > 0.02 * np.abs(x).max()); parts.append(x[loud[0]:loud[-1] + 1])
        parts.append(np.zeros(RATE * 5))
        keep(line(np.concatenate(parts), bool((n + take) % 2)), who=who, lang=lang, text=text, beep=beep)
for f in sorted(glob.glob(f"{sys.argv[3]}/*.f32")) if len(sys.argv) > 3 else []:
    x = np.fromfile(f, "<f4")
    keep(np.concatenate([x, np.zeros(RATE * 3, "<f4")]).astype("<f4"), who="person", lang="real", text=os.path.basename(f), beep=None)
json.dump(items, open(f"{out}/set.json", "w")); print(len(items), "calls in", out)
