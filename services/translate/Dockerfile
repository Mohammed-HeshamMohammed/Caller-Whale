# Translate: translated captions on our own servers (README.md). Build with the repository root as the context:
#   docker build -f services/translate/Dockerfile -t callerwhale-translate .
# The models are Mozilla's Firefox Translations models (MPL-2.0), fetched from Mozilla's public bucket and converted for CTranslate2
# when the image is built (build_models.py checks each file's SHA-256).
FROM golang:1 AS runtime-log-build
COPY packages/go/runtimelog /src
RUN cd /src && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /runtime-log ./cmd/callerwhale-log

FROM python:3.13-slim AS models
COPY services/translate/requirements.txt /build/
RUN pip install --no-cache-dir --disable-pip-version-check -r /build/requirements.txt
COPY services/translate/build_models.py /build/
RUN python /build/build_models.py /models

FROM python:3.13-slim
COPY --from=runtime-log-build /runtime-log /usr/local/bin/callerwhale-log
COPY --from=models /models /models
ENV CALLERWHALE_LOG_SERVICE="Translate"
WORKDIR /app
COPY services/translate/requirements.txt ./
RUN pip install --no-cache-dir --disable-pip-version-check -r requirements.txt
COPY services/translate/callerwhale_translate ./callerwhale_translate
ENV PORT=8131 TRANSLATE_MODELS=/models
EXPOSE 8131
USER nobody
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s CMD ["python", "-c", "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8131/healthz', timeout=3)"]
CMD ["python", "-m", "callerwhale_translate"]

ENTRYPOINT ["/usr/local/bin/callerwhale-log"]
ENV PYTHONUNBUFFERED=1
