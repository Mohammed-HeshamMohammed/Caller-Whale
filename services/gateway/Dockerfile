FROM golang:1 AS runtime-log-build
COPY packages/go/runtimelog /src
RUN cd /src && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /runtime-log ./cmd/callerwhale-log

FROM golang:1 AS build
WORKDIR /repo/services/gateway
COPY packages/go /repo/packages/go
COPY services/gateway/go.mod ./
COPY services/gateway/*.go ./
RUN CGO_ENABLED=0 go build -o /out/service .

FROM gcr.io/distroless/static-debian12
COPY --from=runtime-log-build /runtime-log /usr/local/bin/callerwhale-log
ENV CALLERWHALE_LOG_SERVICE="Gateway"
COPY --from=build /out/service /service
ENV PORT=8100
EXPOSE 8100
USER nonroot
# Checked every second while it starts: the proxy sends nobody here until the first check passes, and Coolify removes the old
# container about 5 seconds after this one starts. A first check at 30 seconds took every address behind the gateway down.
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --start-interval=1s CMD ["/service", "health"]
ENTRYPOINT ["/usr/local/bin/callerwhale-log","/service"]
