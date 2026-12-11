# Captions: our own live captions (README.md). Build with the repository root as the context:
#   docker build -f services/captions/Dockerfile -t callerwhale-captions .
# The speech models are open sherpa-onnx streaming models from k2-fsa's GitHub releases, fetched once here and baked into the image.
# English is always in, with a second, more accurate pass over each finished line (EN_FINAL_MODEL: NVIDIA's Parakeet TDT 0.6B v2,
# CC-BY-4.0, its README kept beside it for the credit; set it empty to leave it out). Set --build-arg ES_MODEL=sherpa-onnx-streaming-zipformer-es-kroko-2025-08-06 for Spanish once its licence is
# checked (README.md).
FROM golang:1 AS runtime-log-build
COPY packages/go/runtimelog /src
RUN cd /src && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /runtime-log ./cmd/callerwhale-log

FROM python:3.13-slim AS models
ARG EN_MODEL=sherpa-onnx-streaming-zipformer-en-2023-06-26
ARG EN_FINAL_MODEL=sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8
ARG ES_MODEL=
ARG MODELS=https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models
RUN apt-get update && apt-get install -y --no-install-recommends curl bzip2 ca-certificates && rm -rf /var/lib/apt/lists/*
# Only what is heard with is kept: the smaller int8 encoder and joiner where there are both, the decoder, the tokens.
RUN mkdir -p /models && cd /models \
 && curl -fsSL "$MODELS/$EN_MODEL.tar.bz2" | tar xj && mv "$EN_MODEL" en \
 && if [ -n "$EN_FINAL_MODEL" ]; then curl -fsSL "$MODELS/$EN_FINAL_MODEL.tar.bz2" | tar xj && mv "$EN_FINAL_MODEL" en-final \
      && rm -rf en-final/test_wavs; fi \
 && if [ -n "$ES_MODEL" ]; then curl -fsSL "$MODELS/$ES_MODEL.tar.bz2" | tar xj && mv "$ES_MODEL" es; fi \
 && for d in en es; do [ -d "$d" ] || continue; rm -rf "$d/test_wavs" "$d"/*.sh; \
      for part in encoder joiner; do ls "$d/$part"*.int8.onnx >/dev/null 2>&1 && find "$d" -name "$part*.onnx" ! -name "*.int8.onnx" -delete; done; \
      ls "$d"/decoder*.onnx | grep -v int8 >/dev/null 2>&1 && rm -f "$d"/decoder*.int8.onnx; done

FROM python:3.13-slim
COPY --from=runtime-log-build /runtime-log /usr/local/bin/callerwhale-log
COPY --from=models /models /models
ENV CALLERWHALE_LOG_SERVICE="Captions"
WORKDIR /app
COPY services/captions/requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt
COPY services/captions/callerwhale_captions ./callerwhale_captions
ENV PORT=8130 CAPTIONS_MODEL_EN=/models/en
EXPOSE 8130
USER nobody
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s CMD ["python", "-c", "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8130/healthz', timeout=3)"]
CMD ["python", "-m", "callerwhale_captions"]

ENTRYPOINT ["/usr/local/bin/callerwhale-log"]
ENV PYTHONUNBUFFERED=1
