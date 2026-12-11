"""Hearing speech: a streaming recogniser per language (sherpa-onnx, run on our own servers) and a listener per side of a call.

A listener takes audio as it arrives and answers what it has heard: the words of the line still being said, and each line once the
speaker pauses (the recogniser's endpoint rules). It never sends anything itself; the session does.
"""

import glob
import math
import os
from dataclasses import dataclass


@dataclass
class Heard:
    text: str
    final: bool
    confidence: float | None = None


def _model_file(model_dir: str, part: str, prefer_int8: bool) -> str:
    found = sorted(glob.glob(os.path.join(model_dir, f"{part}*.onnx")))
    if not found:
        raise FileNotFoundError(f"no {part}*.onnx in {model_dir}")
    small = [f for f in found if f.endswith(".int8.onnx")]
    full = [f for f in found if not f.endswith(".int8.onnx")]
    if prefer_int8 and small:
        return small[0]
    return (full or small)[0]


def load_recognizer(model_dir: str, threads: int = 1):
    """A streaming transducer from a sherpa-onnx model folder (tokens.txt, encoder, decoder, joiner). The smaller int8 encoder and
    joiner are used when the folder has them, as sherpa-onnx's examples do."""
    import sherpa_onnx  # loaded only where a model is

    return sherpa_onnx.OnlineRecognizer.from_transducer(
        tokens=os.path.join(model_dir, "tokens.txt"),
        encoder=_model_file(model_dir, "encoder", True),
        decoder=_model_file(model_dir, "decoder", False),
        joiner=_model_file(model_dir, "joiner", True),
        num_threads=threads,
        sample_rate=16000,
        feature_dim=80,
        enable_endpoint_detection=True,
        # A line ends after 0.8 s of quiet once something was said, 2 s of quiet before anything, or 20 s of speech.
        rule1_min_trailing_silence=2.0,
        rule2_min_trailing_silence=0.8,
        rule3_min_utterance_length=20.0,
    )


def load_finisher(model_dir: str, threads: int = 1):
    """The second, more accurate pass over each finished line (sherpa-onnx's two-pass recipe): an offline NeMo transducer such as
    NVIDIA's Parakeet TDT 0.6B (CC-BY-4.0). It hears the whole line at once, so it is not used for the words as they are said."""
    import sherpa_onnx

    return sherpa_onnx.OfflineRecognizer.from_transducer(
        tokens=os.path.join(model_dir, "tokens.txt"),
        encoder=_model_file(model_dir, "encoder", True),
        decoder=_model_file(model_dir, "decoder", True),
        joiner=_model_file(model_dir, "joiner", True),
        model_type="nemo_transducer",
        num_threads=threads,
    )


def tidy(text: str) -> str:
    """Models that write in capitals read as shouting: those lines are written in sentence case."""
    text = " ".join(text.split())
    if text and text == text.upper() and any(c.isalpha() for c in text):
        text = text.lower()
        text = text[0].upper() + text[1:]
        text = " ".join("I" if w == "i" else ("I'" + w[2:] if w.startswith("i'") else w) for w in text.split(" "))
    return text


class Listener:
    """One side of one call."""

    def __init__(self, recognizer, sample_rate: int, finisher=None):
        self.recognizer = recognizer
        self.sample_rate = sample_rate
        self.finisher = finisher
        self.stream = recognizer.create_stream()
        self.said = ""
        self.line = []  # the audio of the line being said, for the second pass

    def _finished(self, text: str) -> str:
        """A finished line: heard again as a whole by the second pass when there is one (its words replace the first pass's)."""
        audio, self.line = self.line, []
        if self.finisher is None or not audio:
            return text
        import numpy as np

        try:
            s = self.finisher.create_stream()
            s.accept_waveform(self.sample_rate, np.concatenate(audio))
            self.finisher.decode_stream(s)
            better = tidy(s.result.text)
        except Exception:  # the first pass's words are still a line
            return text
        return better or text

    def _confidence(self) -> float | None:
        try:
            probs = list(self.recognizer.ys_probs(self.stream))
        except Exception:  # an older or other model without token probabilities
            return None
        if not probs:
            return None
        return round(min(1.0, max(0.0, math.exp(sum(probs) / len(probs)))), 3)

    def hear(self, samples) -> list[Heard]:
        """Takes more audio; answers the line still being said when its words changed, then a finished line when the speaker paused."""
        self.stream.accept_waveform(self.sample_rate, samples)
        if self.finisher is not None:
            self.line.append(samples)
        while self.recognizer.is_ready(self.stream):
            self.recognizer.decode_stream(self.stream)
        out = []
        text = tidy(self.recognizer.get_result(self.stream))
        if self.recognizer.is_endpoint(self.stream):
            if text:
                confidence = self._confidence()
                out.append(Heard(self._finished(text), True, confidence))
            else:
                self.line = []
            self.recognizer.reset(self.stream)
            self.said = ""
        elif text != self.said:
            self.said = text
            if text:
                out.append(Heard(text, False))
        return out

    def finish(self) -> list[Heard]:
        """The call ended: whatever was still being said is a finished line."""
        import numpy as np

        self.stream.accept_waveform(self.sample_rate, np.zeros(int(self.sample_rate * 0.5), dtype=np.float32))
        self.stream.input_finished()
        while self.recognizer.is_ready(self.stream):
            self.recognizer.decode_stream(self.stream)
        text = tidy(self.recognizer.get_result(self.stream))
        if not text:
            self.line = []
            return []
        confidence = self._confidence()
        return [Heard(self._finished(text), True, confidence)]
