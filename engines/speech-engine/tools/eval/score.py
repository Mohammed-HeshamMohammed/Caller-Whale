# Scores ways of hearing the test set: word error rate (WER) on all words and on the names alone, and speed (seconds of work per second of audio).
import json, os, re, sys, time, numpy as np, sherpa_onnx
D = os.path.dirname(os.path.abspath(__file__)); M = sys.argv[1]; which = sys.argv[2:]
SET = json.load(open(os.path.join(D, "set.json"))); AUD = [np.load(os.path.join(D, "audio", f"{x['i']}.npy")) for x in SET]
NUM = {"4127": "forty one twenty seven"}
def norm(t):
    for k, v in NUM.items(): t = t.replace(k, v)
    return re.sub(r"[^a-z' ]", " ", t.lower().replace("-", " ")).split()
def edits(a, b):
    d = list(range(len(b) + 1))
    for i, x in enumerate(a, 1):
        p, d[0] = d[0], i
        for j, y in enumerate(b, 1): p, d[j] = d[j], min(d[j] + 1, d[j - 1] + 1, p + (x != y))
    return d[-1]
def tf(m, p, int8=True):
    import glob
    f = sorted(glob.glob(os.path.join(M, m, p + "*.onnx"))); s = [x for x in f if ".int8." in x]
    return (s if int8 and s else [x for x in f if ".int8." not in x] or s)[0]
def streaming(m, method="greedy_search", **kw):
    return sherpa_onnx.OnlineRecognizer.from_transducer(tokens=os.path.join(M, m, "tokens.txt"), encoder=tf(m, "encoder"),
        decoder=tf(m, "decoder", False), joiner=tf(m, "joiner"), num_threads=1, sample_rate=16000, feature_dim=80,
        decoding_method=method, enable_endpoint_detection=True, rule1_min_trailing_silence=2.0, rule2_min_trailing_silence=0.8,
        rule3_min_utterance_length=20.0, **kw)
def run_stream(rec, x, hot=None):
    s = rec.create_stream(hotwords=hot) if hot else rec.create_stream(); lines = []
    for k in range(0, len(x), 800):
        s.accept_waveform(8000, x[k:k + 800])
        while rec.is_ready(s): rec.decode_stream(s)
        if rec.is_endpoint(s):
            if rec.get_result(s).strip(): lines.append(rec.get_result(s))
            rec.reset(s)
    s.accept_waveform(8000, np.zeros(4000, np.float32)); s.input_finished()
    while rec.is_ready(s): rec.decode_stream(s)
    if rec.get_result(s).strip(): lines.append(rec.get_result(s))
    return " ".join(lines)
def offline(kind):
    m = {"whisper": "sherpa-onnx-whisper-tiny.en", "moonshine": "sherpa-onnx-moonshine-tiny-en-int8",
         "parakeet": "sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8"}[kind]; p = os.path.join(M, m)
    if kind == "whisper":
        r = sherpa_onnx.OfflineRecognizer.from_whisper(encoder=p + "/tiny.en-encoder.int8.onnx", decoder=p + "/tiny.en-decoder.int8.onnx",
            tokens=p + "/tiny.en-tokens.txt", num_threads=1)
    elif kind == "moonshine":
        r = sherpa_onnx.OfflineRecognizer.from_moonshine(preprocessor=p + "/preprocess.onnx", encoder=p + "/encode.int8.onnx",
            uncached_decoder=p + "/uncached_decode.int8.onnx", cached_decoder=p + "/cached_decode.int8.onnx", tokens=p + "/tokens.txt", num_threads=1)
    else:
        r = sherpa_onnx.OfflineRecognizer.from_transducer(encoder=p + "/encoder.int8.onnx", decoder=p + "/decoder.int8.onnx",
            joiner=p + "/joiner.int8.onnx", tokens=p + "/tokens.txt", model_type="nemo_transducer", num_threads=1)
    def hear(x, hot=None):
        s = r.create_stream(); s.accept_waveform(8000, x); r.decode_stream(s); return s.result.text
    return hear
Z = "sherpa-onnx-streaming-zipformer-en-2023-06-26"; N = "sherpa-onnx-nemo-streaming-fast-conformer-transducer-en-80ms"
WAYS = {
  "now": lambda: (lambda r: lambda x, h=None: run_stream(r, x))(streaming(Z)),
  "beam": lambda: (lambda r: lambda x, h=None: run_stream(r, x))(streaming(Z, "modified_beam_search", max_active_paths=4)),
  "nemo-stream": lambda: (lambda r: lambda x, h=None: run_stream(r, x))(sherpa_onnx.OnlineRecognizer.from_transducer(
      tokens=os.path.join(M, N, "tokens.txt"), encoder=os.path.join(M, N, "encoder.onnx"), decoder=os.path.join(M, N, "decoder.onnx"),
      joiner=os.path.join(M, N, "joiner.onnx"), num_threads=1, model_type="nemo_transducer", enable_endpoint_detection=True,
      rule1_min_trailing_silence=2.0, rule2_min_trailing_silence=0.8, rule3_min_utterance_length=20.0)),
  "2nd:whisper": lambda: offline("whisper"), "2nd:moonshine": lambda: offline("moonshine"), "2nd:parakeet": lambda: offline("parakeet"),
}
for name in which:
    hear = WAYS[name](); words = errs = nw = ne = 0; t0 = time.time(); secs = sum(len(x) for x in AUD) / 8000; misses = []
    for x, item in zip(AUD, SET):
        hot = "/".join(item["hot"].split("|")) if item["hot"] else None
        got, ref = norm(hear(x, hot)), norm(item["text"]); e = edits(ref, got); words += len(ref); errs += e
        names = [w for w in norm(item["hot"].replace("|", " "))]
        nw += len(names); ne += sum(1 for w in names if w not in got)
        if e: misses.append(" ".join(got))
    print(f"{name:14s} WER {100*errs/words:5.1f}%  names missed {ne}/{nw}  speed {(time.time()-t0)/secs:.3f}s per audio second")
    if os.environ.get("SHOW"): print("   ", "\n    ".join(misses[:25]))
