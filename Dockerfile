# Dockerfile

# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# The Go module now lives under backend/ (repo is split into backend/ + frontend/).
# Build context is the repo root (see docker-compose `context: .`).
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
# Three composition roots replace the legacy monolith main.go: the HTTP API, the
# SMTP queue worker, and the one-shot schema migrator. All three ship in the image;
# docker-compose selects the binary per service via `command:`.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /out/api      ./runtime/api && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /out/worker   ./runtime/worker && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /out/migrator ./runtime/migrator

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata curl

WORKDIR /app

# Non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

COPY --from=builder /out/api      ./api
COPY --from=builder /out/worker   ./worker
COPY --from=builder /out/migrator ./migrator
# The api serves the static UI via app.Static("/static", "./frontend") and the page
# routes via SendFile("./frontend/..."); the binary runs with CWD=/app, so the
# frontend assets must sit alongside it. Copied from the build context (repo root),
# which holds frontend/ as a sibling of backend/.
COPY frontend ./frontend

EXPOSE 9080

# Health probe targets the API runtime; the worker/migrator compose services
# disable it (they expose no HTTP port).
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD curl -f http://localhost:9080/api/v1/health || exit 1

# Default to the API runtime; the worker + migrator services override `command:`.
CMD ["./api"]
