# Builds the two sample calls the app plays when someone tries captions without a call (apps/crm/public/captions-samples): the
# agent on the left channel and the lead on the right, as the carrier streams a call's two sides, at 16 kHz, as small MP3s.
#   python sample_calls.py <models folder> <out folder>   (needs piper-tts, numpy and ffmpeg)
# Voices (open licences, credited in the folder's README): English, LibriTTS-R (CC BY 4.0) speakers via piper's
# en_US-libritts_r-medium; Spanish, es_ES-sharvard-medium (CC BY 3.0) for the agent and es_MX-ald-medium (Unlicense) for the lead.
import os, subprocess, sys, warnings, numpy as np
warnings.filterwarnings("ignore")
from piper import PiperVoice, SynthesisConfig

M, OUT = sys.argv[1], sys.argv[2]
RATE, GAP = 16000, 0.6

CALLS = {
    "en": (["vits-piper-en_US-libritts_r-medium/en_US-libritts_r-medium", 52], ["vits-piper-en_US-libritts_r-medium/en_US-libritts_r-medium", 211], [
        ("agent", "Hi, is this Maria? This is Sam from Blue Door Homes, calling about the house on Oak Street."),
        ("lead", "Yes, this is Maria. I got your letter last week."),
        ("agent", "Great. Are you still thinking about selling the property?"),
        ("lead", "Maybe. The roof needs work and the tenants just moved out, so it's sitting empty."),
        ("agent", "Understood. We buy houses as is, for cash, and we can close in about three weeks."),
        ("lead", "What kind of offer are we talking about? I'm not sure what it's worth right now."),
        ("agent", "I'd like to see it first. Could I come by for a walkthrough on Thursday?"),
        ("lead", "Thursday is busy. Call me back tomorrow after five and we can set a time."),
    ]),
    "es": (["vits-piper-es_ES-sharvard-medium/es_ES-sharvard-medium", 0], ["vits-piper-es_MX-ald-medium/es_MX-ald-medium", 0], [
        ("agent", "Hola, ¿hablo con María? Soy Samuel, de Blue Door Homes. Le llamo por la casa de la calle Roble."),
        ("lead", "Sí, soy yo. Recibí su carta la semana pasada."),
        ("agent", "Perfecto. ¿Todavía está pensando en vender la propiedad?"),
        ("lead", "Tal vez. El techo necesita reparaciones y los inquilinos se fueron, así que está vacía."),
        ("agent", "Entiendo. Compramos casas tal como están, en efectivo, y podemos cerrar en unas tres semanas."),
        ("lead", "¿De cuánto sería la oferta? No sé cuánto vale ahora."),
        ("agent", "Me gustaría verla primero. ¿Podría pasar el jueves?"),
        ("lead", "El jueves estoy ocupada. Llámeme mañana después de las cinco y quedamos."),
    ]),
}

def say(voice, speaker, text):
    cfg = SynthesisConfig(speaker_id=speaker if voice.config.num_speakers > 1 else None)
    audio = np.concatenate([c.audio_float_array for c in voice.synthesize(text, cfg)])
    rate = voice.config.sample_rate
    return np.interp(np.arange(0, len(audio), rate / RATE), np.arange(len(audio)), audio).astype(np.float32)

os.makedirs(OUT, exist_ok=True)
for lang, (agent, lead, lines) in CALLS.items():
    voices = {"agent": (PiperVoice.load(os.path.join(M, agent[0] + ".onnx")), agent[1]),
              "lead": (PiperVoice.load(os.path.join(M, lead[0] + ".onnx")), lead[1])}
    left, right = [], []
    for who, text in lines:
        v, spk = voices[who]
        a = say(v, spk, text) * 0.8
        quiet = np.zeros(len(a), np.float32)
        left.append(a if who == "agent" else quiet)
        right.append(a if who == "lead" else quiet)
        gap = np.zeros(int(GAP * RATE), np.float32)
        left.append(gap); right.append(gap)
    stereo = np.stack([np.concatenate(left), np.concatenate(right)], axis=1)
    pcm = (np.clip(stereo, -1, 1) * 32767).astype("<i2").tobytes()
    out = os.path.join(OUT, f"{lang}.mp3")
    subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-f", "s16le", "-ar", str(RATE), "-ac", "2", "-i", "-", "-c:a", "libmp3lame",
                    "-b:a", "48k", out], input=pcm, check=True)
    print(out, f"{len(stereo) / RATE:.1f} s", os.path.getsize(out) // 1024, "KB")
