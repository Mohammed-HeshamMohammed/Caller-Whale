FROM golang:1 AS runtime-log-build
COPY packages/go/runtimelog /src
RUN cd /src && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /runtime-log ./cmd/callerwhale-log

FROM python:3.15-slim
COPY --from=runtime-log-build /runtime-log /usr/local/bin/callerwhale-log
ENV CALLERWHALE_LOG_SERVICE="Skip tracing"
WORKDIR /app
COPY services/skip-tracing/requirements.txt services/skip-tracing/requirements.lock ./
RUN pip install --no-cache-dir -r requirements.lock
# The desktop app's engine, unchanged. Its text model (model2vec) is left out: the CRM already says what each call came to.
COPY engines/skip-engine/callerwhale_matching engine/callerwhale_matching
COPY engines/skip-engine/callerwhale_service engine/callerwhale_service
COPY engines/skip-engine/database_setup engine/database_setup
COPY services/skip-tracing/server.py services/skip-tracing/checks.py services/skip-tracing/parts.py ./
ENV PYTHONUNBUFFERED=1
# Starts the engine once, so a package or file it misses fails the build and not someone's check.
RUN python -c "import server, checks; e = checks.Engine(); e.call('project.open_workspace', {'name': 'build'}); e.close()"
ENV PORT=8128
EXPOSE 8128
# Results wait here until they are saved; a new volume mounted here takes over the owner.
RUN mkdir /results && chown 65532:65532 /results
ENV RESULTS_DIR=/results
USER 65532:65532
# The image has no curl or wget, so it checks itself; in Coolify turn its own Health Check off and this one is used.
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s CMD ["python", "-c", "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8128/healthz', timeout=3)"]
CMD ["python", "server.py"]

ENTRYPOINT ["/usr/local/bin/callerwhale-log"]
