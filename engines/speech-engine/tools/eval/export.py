# Writes the test set (make.py's audio/*.npy and set.json) as raw 8 kHz float32 files for the engine's Go test tool:
#   python export.py OUT_DIR [en|es|re]   then   speech-eval -set OUT_DIR -live ... -finish ... -refresh 1.0
import json, os, sys

import numpy as np

D = os.path.dirname(os.path.abspath(__file__))
out = sys.argv[1]
LANG = sys.argv[2] if len(sys.argv) > 2 else "en"
AUDIO, SET = {"es": ("audio-es", "set-es.json"), "re": ("audio-re", "set-re.json")}.get(LANG, ("audio", "set.json"))
os.makedirs(out, exist_ok=True)
items = json.load(open(os.path.join(D, SET)))
for x in items:
    np.load(os.path.join(D, AUDIO, f"{x['i']}.npy")).astype("<f4").tofile(os.path.join(out, f"{x['i']}.f32"))
json.dump(items, open(os.path.join(out, "set.json"), "w"))
print(len(items), "lines in", out)
