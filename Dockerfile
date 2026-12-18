# ── Stage 1: Build pure-Go Krewire Agent binary ──────────────────────────────
FROM golang:1.27-alpine AS builder

WORKDIR /workspace

COPY go/ ./go/
COPY krewire/ ./krewire/
COPY agent/ ./agent/

RUN cd /workspace/agent && GOWORK=/workspace/agent/go.work CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /bin/krewire-agent ./cmd/agent

# ── Stage 2: Runtime ─────────────────────────────────────────────────────────
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget

WORKDIR /app
RUN mkdir -p /data
COPY --from=builder /bin/krewire-agent /app/krewire-agent
COPY agent/web/ /app/web/

EXPOSE 9010

ENV PORT=9010 \
    WEB_DIR=/app/web \
    AGENT_DB_PATH=/data/agent.db

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://127.0.0.1:9010/healthz || exit 1

CMD ["/app/krewire-agent"]
