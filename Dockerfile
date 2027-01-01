# Stage 1: Build Astro frontend
FROM oven/bun:1-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json web/bun.lock* ./
RUN bun install --frozen-lockfile
COPY web/ ./
RUN ASTRO_TELEMETRY_DISABLED=1 bun run build

# Stage 2: Build Go backend
FROM golang:1.27-alpine AS api-builder
WORKDIR /app/api
COPY api/go.mod api/go.sum* ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /kasete-server ./cmd/server

# Stage 3: Minimal runtime with ffmpeg + yt-dlp
FROM alpine:3.25
RUN apk add --no-cache \
    ca-certificates \
    curl \
    ffmpeg \
    nodejs \
    python3 \
    tzdata && \
    curl -fsSL https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp && \
    chmod a+rx /usr/local/bin/yt-dlp && \
    adduser -D -u 10001 kasete

WORKDIR /app
COPY --from=api-builder /kasete-server /app/kasete-server
COPY --from=web-builder /app/web/dist /app/web/dist
COPY worker /app/worker

ARG INSTALL_WHISPER=false
RUN if [ "$INSTALL_WHISPER" = "true" ]; then \
      apk add --no-cache py3-pip && \
      pip3 install --no-cache-dir --break-system-packages -r /app/worker/requirements.txt; \
    fi

RUN mkdir -p /tmp/kasete && chown -R kasete:kasete /tmp/kasete /app
USER kasete

ENV PORT=8080 \
    STATIC_DIR=/app/web/dist \
    TEMP_DIR=/tmp/kasete \
    WORKER_DIR=/app/worker \
    MAX_CONCURRENT_JOBS=3 \
    JOB_TTL_MINUTES=20

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD curl -fsS http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/app/kasete-server"]
