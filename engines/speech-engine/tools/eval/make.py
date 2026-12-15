# Builds phone-quality test audio (run with piper-tts installed) from the sentences: a different voice for each, 8 kHz mu-law like a phone line, half with noise.
#   python make.py <models folder> [en|es|re]   (re: lines_re.txt, real-estate words, into audio-re/ and set-re.json; es: lines_es.txt, four Spanish voices from Spain, Mexico and Argentina, into audio-es/ and set-es.json)
import json, os, sys, warnings, numpy as np
warnings.simplefilter('ignore')
from piper import PiperVoice, SynthesisConfig
D = os.path.dirname(os.path.abspath(__file__)); M = sys.argv[1]
HOT = {"Okafor": "MARGARET OKAFOR|JUNIPER HOLLOW", "Dwayne": "DWAYNE", "Kessler": "KESSLER", "Shreveport": "SHREVEPORT",
       "Marigold": "MARIGOLD LANE", "Tobias": "TOBIAS", "Opendoor": "OPENDOOR", "Caller Whale": "CALLER WHALE",
       "Thibodaux": "THIBODAUX", "Albuquerque": "ALBUQUERQUE", "Priyanka": "PRIYANKA", "Gwendolyn": "GWENDOLYN",
       "Natchitoches": "NATCHITOCHES"}
LANG = sys.argv[2] if len(sys.argv) > 2 else "en"
if LANG == "es":
    HOT = {"Guadalupe": "GUADALUPE RAMÍREZ", "Magnolia": "MAGNOLIA", "Esteban": "ESTEBAN", "San Antonio": "SAN ANTONIO",
           "Monterrey": "MONTERREY", "Rigoberto": "RIGOBERTO", "Marisol": "MARISOL", "Laredo": "LAREDO"}
    names = ["vits-piper-es_ES-sharvard-medium/es_ES-sharvard-medium", "vits-piper-es_MX-ald-medium/es_MX-ald-medium",
             "vits-piper-es_AR-daniela-high/es_AR-daniela-high", "vits-piper-es_MX-claude-high/es_MX-claude-high"]
    voices = [PiperVoice.load(os.path.join(M, n + ".onnx")) for n in names]
    LINES, AUDIO, SET = "lines_es.txt", "audio-es", "set-es.json"
else:
    voices = [PiperVoice.load(os.path.join(M, "vits-piper-en_US-libritts_r-medium", "en_US-libritts_r-medium.onnx"))]
    LINES, AUDIO, SET = "lines.txt", "audio", "set.json"
if LANG == "re":   # real-estate words (lines_re.txt), English voices, into audio-re/ and set-re.json
    HOT = {}
    LINES, AUDIO, SET = "lines_re.txt", "audio-re", "set-re.json"
rng = np.random.default_rng(7); out = []
os.makedirs(os.path.join(D, AUDIO), exist_ok=True)
for i, line in enumerate(open(os.path.join(D, LINES)).read().splitlines()):
    voice = voices[i % len(voices)]
    speakers = voice.config.num_speakers
    chunks = list(voice.synthesize(line, SynthesisConfig(speaker_id=int(rng.integers(0, 900)) % speakers if speakers > 1 else None)))
    x = np.concatenate([c.audio_float_array for c in chunks]).astype(np.float32); rate = chunks[0].sample_rate
    x = np.concatenate([np.zeros(rate // 4, np.float32), x, np.zeros(rate, np.float32)])
    n = int(len(x) * 8000 / rate)                      # to the phone's 8 kHz
    x = np.interp(np.linspace(0, len(x) - 1, n), np.arange(len(x)), x).astype(np.float32)
    if i % 2:                                                   # street or car noise at about 12 dB below the voice
        x = x + rng.normal(0, np.sqrt(np.mean(x**2)) / 4, len(x)).astype(np.float32)
    mu = 255.0; y = np.sign(x) * np.log1p(mu * np.clip(np.abs(x), 0, 1)) / np.log1p(mu)   # mu-law, 8 bits
    y = np.round(y * 127) / 127; x = np.sign(y) * (np.expm1(np.abs(y) * np.log1p(mu)) / mu)
    np.save(os.path.join(D, AUDIO, f"{i}.npy"), x.astype(np.float32))
    out.append({"i": i, "text": line, "hot": "|".join(v for k, v in HOT.items() if k in line), "noisy": bool(i % 2)})
json.dump(out, open(os.path.join(D, SET), "w"), indent=1); print(len(out), "lines")
