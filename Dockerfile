# Stage 1: Build Astro frontend
FROM oven/bun:1-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json web/bun.lock* ./
RUN bun install --frozen-lockfile
COPY web/ ./
RUN ASTRO_TELEMETRY_DISABLED=1 bun run build

# Stage 2: Build Go backend with embedded web/dist
FROM golang:1.27-alpine AS api-builder
WORKDIR /app/api
COPY api/go.mod api/go.sum* ./
RUN go mod download
COPY api/ ./
COPY --from=web-builder /app/web/dist ./internal/webassets/dist
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /kasete-server ./cmd/server

# Stage 3a: Lite runtime (downloads + library + FTS5 + embedded UI, without Whisper)
FROM alpine:3.25 AS lite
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

RUN mkdir -p /tmp/kasete /data/media && chown -R kasete:kasete /tmp/kasete /data /app
USER kasete

ENV PORT=8080 \
    TEMP_DIR=/tmp/kasete \
    MEDIA_DIR=/data/media \
    DB_PATH=/data/kasete.db \
    MAX_CONCURRENT_JOBS=3 \
    MAX_CONCURRENT_TRANSCRIPTIONS=1 \
    JOB_TTL_MINUTES=20

VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD curl -fsS http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/app/kasete-server"]

# Stage 3b: Build whisper.cpp CLI for :full image
FROM debian:bookworm-slim AS whisper-builder
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    cmake \
    g++ \
    git \
    make && \
    git clone --depth 1 https://github.com/ggml-org/whisper.cpp.git /src/whisper.cpp && \
    cmake -S /src/whisper.cpp -B /src/whisper.cpp/build -DBUILD_SHARED_LIBS=OFF -DGGML_NATIVE=OFF -DGGML_AVX2=OFF -DGGML_FMA=OFF -DGGML_F16C=OFF && \
    cmake --build /src/whisper.cpp/build --config Release -j"$(nproc)" --target whisper-cli && \
    cp /src/whisper.cpp/build/bin/whisper-cli /usr/local/bin/whisper-cli && \
    rm -rf /src/whisper.cpp /var/lib/apt/lists/*

# Stage 3c: Full runtime (Debian bookworm-slim + whisper-cli)
FROM debian:bookworm-slim AS full
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    ffmpeg \
    nodejs \
    python3 \
    tzdata && \
    curl -fsSL https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp && \
    chmod a+rx /usr/local/bin/yt-dlp && \
    rm -rf /var/lib/apt/lists/* && \
    useradd -m -u 10001 kasete

WORKDIR /app
COPY --from=api-builder /kasete-server /app/kasete-server
COPY --from=whisper-builder /usr/local/bin/whisper-cli /usr/local/bin/whisper-cli

RUN mkdir -p /tmp/kasete /data/media /data/models /usr/local/share/whisper-cpp && \
    curl -fsSL https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-tiny.bin -o /usr/local/share/whisper-cpp/ggml-tiny.bin && \
    chown -R kasete:kasete /tmp/kasete /data /app

USER kasete

ENV PORT=8080 \
    TEMP_DIR=/tmp/kasete \
    MEDIA_DIR=/data/media \
    DB_PATH=/data/kasete.db \
    WHISPER_MODEL=tiny \
    WHISPER_MODELS_DIR=/data/models \
    MAX_CONCURRENT_JOBS=3 \
    MAX_CONCURRENT_TRANSCRIPTIONS=1 \
    JOB_TTL_MINUTES=20

VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD curl -fsS http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/app/kasete-server"]
