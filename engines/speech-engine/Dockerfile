# Speech engine: Caller Whale's own live captions, second pass and translation in one container (README.md). Build with the
# repository root as the context:
#   docker build -f engines/speech-engine/Dockerfile -t callerwhale-speech-engine .
# Go runs the engine; the models run in C++ (sherpa-onnx through its Go binding, CTranslate2 and SentencePiece through a small C
# bridge). Python only builds the translation models. Every model is open and baked into the image:
#   - en: sherpa-onnx's streaming zipformer (Apache-2.0), the live words
#   - en-final: NVIDIA's Parakeet TDT 0.6B v2 (CC-BY-4.0, its README kept beside it for the credit), the accurate pass and punctuation
#   - es-final: NVIDIA's Parakeet TDT 0.6B v3 (CC-BY-4.0), Spanish's accurate pass, heard without a streaming model, with
#   - vad/silero_vad.onnx: Silero VAD (MIT), which tells when someone starts and stops talking (ES_FINAL_MODEL= leaves Spanish out)
#   - en-quick: NVIDIA's Parakeet TDT-CTC 110M (CC-BY-4.0), and es-quick: NVIDIA's Spanish FastConformer Hybrid Large P&C (CC-BY-4.0),
#     the quick recognisers for live corrections, and for finished lines while the server is busy (package pace)
#   - translate/en-es, translate/es-en: Mozilla's Firefox Translations models (MPL-2.0), converted to CTranslate2 int8 here
FROM golang:1 AS runtime-log-build
COPY packages/go/runtimelog /src
RUN cd /src && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /runtime-log ./cmd/callerwhale-log

FROM python:3.15-slim AS models
ARG EN_MODEL=sherpa-onnx-streaming-zipformer-en-2023-06-26
ARG EN_FINAL_MODEL=sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8
ARG ES_FINAL_MODEL=sherpa-onnx-nemo-parakeet-tdt-0.6b-v3-int8
# The quick recognisers; empty leaves one out, and the accurate one does its work.
ARG EN_QUICK_MODEL=sherpa-onnx-nemo-parakeet_tdt_transducer_110m-en-36000-int8
ARG ES_QUICK_MODEL=sherpa-onnx-nemo-fast-conformer-transducer-es-1424-int8
# Full-size models are published on Hugging Face only (their int8 versions, ending -int8, come from GitHub's releases).
ARG HF=https://huggingface.co/csukuangfj
ARG PUNCT_MODEL=sherpa-onnx-online-punct-en-2024-08-06
ARG MODELS=https://github.com/k2-fsa/sherpa-onnx/releases/download
RUN apt-get update && apt-get install -y --no-install-recommends curl bzip2 ca-certificates && rm -rf /var/lib/apt/lists/*
# Only what is heard with is kept: the smaller int8 encoder and joiner where there are both, the decoder, the tokens.
RUN mkdir -p /models && cd /models \
 && curl -fsSL "$MODELS/asr-models/$EN_MODEL.tar.bz2" | tar xj && mv "$EN_MODEL" en \
 && if [ -n "$EN_FINAL_MODEL" ]; then curl -fsSL "$MODELS/asr-models/$EN_FINAL_MODEL.tar.bz2" | tar xj && mv "$EN_FINAL_MODEL" en-final \
      && rm -rf en-final/test_wavs; else curl -fsSL "$MODELS/punctuation-models/$PUNCT_MODEL.tar.bz2" | tar xj && mv "$PUNCT_MODEL" punct-en \
      && rm -f punct-en/model.onnx; fi \
 && if [ -n "$ES_FINAL_MODEL" ]; then \
      case "$ES_FINAL_MODEL" in \
        *-int8) curl -fsSL "$MODELS/asr-models/$ES_FINAL_MODEL.tar.bz2" | tar xj && mv "$ES_FINAL_MODEL" es-final ;; \
        *) mkdir es-final && for f in README.md tokens.txt decoder.onnx joiner.onnx encoder.onnx encoder.weights; do \
             curl -fsSL -o "es-final/$f" "$HF/$ES_FINAL_MODEL/resolve/main/$f" || exit 1; done ;; \
      esac \
      && rm -rf es-final/test_wavs && mkdir -p vad && curl -fsSL -o vad/silero_vad.onnx "$MODELS/asr-models/silero_vad.onnx"; fi \
 && for d in en es; do [ -d "$d" ] || continue; rm -rf "$d/test_wavs" "$d"/*.sh; \
      for part in encoder joiner; do ls "$d/$part"*.int8.onnx >/dev/null 2>&1 && find "$d" -name "$part*.onnx" ! -name "*.int8.onnx" -delete; done; \
      ls "$d"/decoder*.onnx | grep -v int8 >/dev/null 2>&1 && rm -f "$d"/decoder*.int8.onnx; done
RUN cd /models && quick() { [ -n "$2" ] || return 0; curl -fsSL "$MODELS/asr-models/$2.tar.bz2" | tar xj && mv "$2" "$1-quick" && rm -rf "$1-quick/test_wavs" \
      && printf '%s\n' "$3, by NVIDIA, licensed CC-BY-4.0 (https://creativecommons.org/licenses/by/4.0/). Converted to ONNX and int8 by sherpa-onnx ($2)." "https://huggingface.co/$4" > "$1-quick/README.md"; } \
 && if [ -d es-final ] && [ ! -f es-final/README.md ]; then echo "$ES_FINAL_MODEL: Parakeet TDT 0.6B, by NVIDIA, licensed CC-BY-4.0, converted to ONNX and int8 by sherpa-onnx. https://huggingface.co/nvidia/parakeet-tdt-0.6b-v3" > es-final/README.md; fi \
 && quick en "$EN_QUICK_MODEL" "Parakeet TDT-CTC 110M" nvidia/parakeet-tdt_ctc-110m \
 && quick es "$ES_QUICK_MODEL" "STT Es FastConformer Hybrid Large P&C" nvidia/stt_es_fastconformer_hybrid_large_pc
# The real-estate words the English accurate pass listens for (hear/hotwords-en.txt), and the vocabulary that spells them in the
# model's own pieces, made from its tokens.txt.
COPY engines/speech-engine/hear/hotwords-en.txt /build/hotwords-en.txt
RUN if [ -d /models/en-final ]; then cp /build/hotwords-en.txt /models/en-final/hotwords.txt \
      && awk '{print $1 "\t" (-$2)}' /models/en-final/tokens.txt > /models/en-final/bpe.vocab; fi
# The translation models, and CTranslate2's own C++ library from its release (the engine links to it).
COPY engines/speech-engine/tools/requirements.txt engines/speech-engine/tools/build_translate_models.py /build/
RUN pip install --no-cache-dir --disable-pip-version-check -r /build/requirements.txt \
 && python /build/build_translate_models.py /models/translate \
 && mkdir -p /ct2 && cp "$(python -c 'import ctranslate2, os; print(os.path.join(os.path.dirname(os.path.dirname(ctranslate2.__file__)), "ctranslate2.libs"))')"/* /ct2/ \
 && cd /ct2 && ln -s libctranslate2-*.so.* libctranslate2.so

FROM golang:1-bookworm AS build
ARG CT2_VERSION=v4.9.2
ARG SPM_VERSION=v0.2.1
RUN apt-get update && apt-get install -y --no-install-recommends cmake && rm -rf /var/lib/apt/lists/*
# CTranslate2's headers (its library comes from the models stage) and SentencePiece, built here as a static library.
RUN git clone --depth 1 --branch "$CT2_VERSION" https://github.com/OpenNMT/CTranslate2 /deps/ct2 \
 && git clone --depth 1 --branch "$SPM_VERSION" https://github.com/google/sentencepiece /deps/spm \
 && cmake -S /deps/spm -B /deps/spm/build -DSPM_ENABLE_SHARED=OFF -DCMAKE_BUILD_TYPE=Release -DCMAKE_POSITION_INDEPENDENT_CODE=ON \
 && cmake --build /deps/spm/build -j"$(nproc)" --target sentencepiece-static
COPY --from=models /ct2 /ct2
WORKDIR /src
COPY engines/speech-engine/go.mod engines/speech-engine/go.sum ./
RUN go mod download
COPY engines/speech-engine ./
ENV CGO_ENABLED=1 CGO_CXXFLAGS="-I/deps/ct2/include -I/deps/spm/src" CGO_LDFLAGS="-L/ct2 -L/deps/spm/build/src"
RUN go build -trimpath -ldflags="-s -w" -o /speech-engine ./cmd/speech-engine \
 && mkdir -p /lib-out && cp /ct2/* /lib-out/ \
 && cp "$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-linux)"/lib/x86_64-unknown-linux-gnu/*.so* /lib-out/

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/*
COPY --from=runtime-log-build /runtime-log /usr/local/bin/callerwhale-log
COPY --from=build /lib-out /opt/speech/lib
COPY --from=build /speech-engine /usr/local/bin/speech-engine
# Readable by everyone, whatever the archives say: the engine runs as nobody, and Parakeet's archives of 25 December 2026 hold a file
# only its owner may read (encoder.int8.weights), which stopped the engine at start.
COPY --from=models --chmod=a+rX /models /models
ENV CALLERWHALE_LOG_SERVICE="Speech engine"
ENV LD_LIBRARY_PATH=/opt/speech/lib PORT=8130 SPEECH_MODELS=/models
EXPOSE 8130
USER nobody
# The models are downloaded by name and their publisher replaces them: open each one here, as the user and with the libraries the engine has.
RUN ["/usr/local/bin/speech-engine", "-check"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s CMD ["curl", "-fsS", "http://127.0.0.1:8130/healthz"]
CMD ["/usr/local/bin/speech-engine"]

ENTRYPOINT ["/usr/local/bin/callerwhale-log"]
