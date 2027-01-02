# kasete — Smart Media Downloader & Analyzer

> Plataforma **local-first** para descargar, transcribir, buscar y analizar audio y video de forma privada, con streaming de progreso en tiempo real (**SSE**), búsqueda **SQLite FTS5**, **análisis de IA opcional (Ollama)** y un **servidor MCP** para agentes.

![Demo de flujo completo en kasete](docs/demo.gif)

> **Principio clave ([ADR-0001](docs/adr/0001-local-first-no-llm-required.md)):** Todo el flujo base (**descarga + subida local + transcripción + búsqueda FTS5 + reproductor sincronizado + exportación**) funciona al **100% sin Ollama ni LLM**. La capa de IA es completamente opcional.

---

## Instalación rápida

### Opción 1: Docker (GHCR `:lite` y `:full`)

- **`:lite`** (Alpine, liviana): descargas, biblioteca persistente, búsqueda FTS5 y exportación sin motor Whisper.
- **`:full`** (`debian:bookworm-slim` + `whisper-cli`): incluye transcripción local con `whisper.cpp` y el modelo `ggml-tiny.bin` pre-descargado (`WHISPER_MODEL=tiny` por defecto, pensado para caber en 512 MB de RAM como Render Free).

```bash
# Modo :lite (por defecto)
docker run -d --name kasete \
  -p 8080:8080 \
  -v kasete_data:/data \
  ghcr.io/dnnnah/kasete:lite

# O con Docker Compose (persiste /data/media y /data/kasete.db)
cp .env.example .env
docker compose up -d
# Para usar la variante :full con whisper-cli:
# KASETE_DOCKER_TARGET=full docker compose up --build -d
```

### Opción 2: Binario único (GitHub Releases)

Descarga el binario para `darwin/arm64`, `darwin/amd64` o `linux/amd64` desde [Releases](https://github.com/dnnnah/kasete/releases) (el frontend Astro viene **embebido** dentro del binario):

```bash
./kasete doctor   # Verifica yt-dlp, ffmpeg, runtime JS y whisper-cli
./kasete          # Inicia servidor en http://localhost:8080
```

La aplicación quedará disponible en `http://localhost:8080` (y Swagger UI en `http://localhost:8080/api/docs`).

---

## Características

- **Descarga multi-plataforma:** YouTube (`youtube.com`, `youtu.be`, `music.youtube.com`), TikTok (`tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`), Instagram (`instagram.com`) y X (`x.com`, `twitter.com`) con presets de **Video** (`Máxima`, `1080p`, `720p`, `480p`), **Audio** (`MP3 320/192 kbps`, `M4A`) y **Extra** (`Portada`).
- **Ingesta unificada (URL + Subida local):** Las descargas completadas se mueven a `MEDIA_DIR` (separado de `TEMP_DIR`) y junto a las subidas (`.mp4`, `.mkv`, `.mp3`, `.wav`, `.m4a`) se registran automáticamente en **SQLite** (`DB_PATH`).
- **Transcripción local nativa (`whisper.cpp`):** Extracción a `16kHz mono` con `FFmpeg` y transcripción directa desde Go mediante `whisper-cli` (salida JSON con timestamps y aceleración Metal en Apple Silicon).
- **Análisis IA opcional (`Ollama`):** Resumen ejecutivo, capítulos, conceptos clave y *action items* vía `net/http` cuando se activa `ENABLE_AI_ANALYSIS=true` (se omite limpiamente si Ollama no está disponible).
- **Reproductor sincronizado + FTS5:** Streaming con soporte `Range` (`206 Partial Content`), resaltado de línea activa en `timeupdate`, clic en cualquier frase para hacer *seek* y búsqueda instantánea sanitizada en toda la biblioteca.
- **Exportación directa:** Markdown (`.md`), subtítulos `.srt` y `.vtt`, y JSON estructurado.
- **Servidor MCP (`mcp/`):** Servidor `stdio` JSON-RPC 2.0 con 6 tools (`list_media`, `get_transcript`, `search_media`, `get_summary`, `enqueue_media`, `export_clip_notes`) listo para Claude, Cursor o VS Code.
- **Observabilidad y DX:** Logs estructurados en JSON (`log/slog`), `GET /health` y `GET /api/health` con diagnóstico de herramientas, `kasete doctor`, OpenAPI 3.1 (`/api/openapi.yaml`) con Swagger UI (`/api/docs`), modo demo offline (`?demo=1`) y tests de accesibilidad (`axe-core`).

---

## Arquitectura

```text
kasete/
├── Makefile                      # Atajos DX (doctor, dev, build, test, bench, security)
├── api/                          # Backend Go (CGO_ENABLED=0 + modernc.org/sqlite FTS5)
│   ├── cmd/server/main.go        # Entrypoint HTTP + subcomando `doctor` + shutdown elegante
│   └── internal/
│       ├── config/               # Variables de entorno
│       ├── doctor/               # Diagnóstico de yt-dlp, ffmpeg, JS runtime y whisper-cli
│       ├── export/               # Exportadores Markdown, .srt, .vtt y JSON
│       ├── httpapi/              # REST, SSE, Range streaming, OpenAPI/Swagger y contratos
│       ├── jobs/                 # Cola concurrente yt-dlp, SSE y limpieza TTL en TEMP_DIR
│       ├── media/                # Validación de URLs, JS runtime y yt-dlp
│       ├── store/                # Persistencia SQLite + búsqueda FTS5 sanitizada
│       ├── webassets/            # Frontend Astro embebido (//go:embed)
│       └── worker/               # Pipeline nativo Go: FFmpeg + whisper-cli + Ollama opcional
├── web/                          # Frontend Astro + TypeScript
│   ├── src/pages/                # index, library, search y system
│   └── tests/                    # Build UI, contratos MCP y accesibilidad (axe-core)
├── mcp/                          # Servidor MCP stdio (Bun + TypeScript)
├── docs/                         # ADRs, diagramas Mermaid, esquemas MCP
└── scripts/doctor.sh             # Script auxiliar de diagnóstico local
```

Más detalle y diagramas Mermaid en [docs/architecture.md](docs/architecture.md).

---

## Servidor MCP para Agentes

Copia el bloque de [docs/mcp-agent-config.json](docs/mcp-agent-config.json) en tu cliente MCP (Claude Desktop, Cursor, VS Code):

```json
{
  "mcpServers": {
    "kasete": {
      "command": "bun",
      "args": ["run", "mcp/src/index.ts"],
      "env": {
        "KASETE_API_URL": "http://localhost:8080",
        "KASETE_MCP_ALLOWED_DIRS": "/ruta/a/tus/audios"
      }
    }
  }
}
```

Definición completa de las 6 herramientas en [docs/mcp-tools.json](docs/mcp-tools.json).

---

## Variables de entorno

| Variable | Por defecto | Descripción |
| :--- | :--- | :--- |
| `PORT` | `8080` | Puerto HTTP del servidor Go |
| `TEMP_DIR` | `/tmp/kasete` | Directorio temporal para descargas en curso (limpieza por TTL) |
| `MEDIA_DIR` | `/tmp/kasete/media` | Biblioteca persistente de audio/video (en Docker: `/data/media`) |
| `DB_PATH` | `/tmp/kasete/kasete.db` | Ruta de la base de datos SQLite + FTS5 (en Docker: `/data/kasete.db`) |
| `STATIC_DIR` | *(vacío)* | Override opcional de `web/dist` (por defecto se usa el frontend embebido) |
| `MAX_CONCURRENT_JOBS` | `3` | Máximo de descargas simultáneas |
| `MAX_CONCURRENT_TRANSCRIPTIONS` | `1` | Máximo de transcripciones simultáneas (semáforo del worker) |
| `JOB_TTL_MINUTES` | `20` | Tiempo antes de limpiar archivos temporales |
| `ALLOWED_ORIGINS` | `http://localhost:4321,http://localhost:8080` | Orígenes permitidos para CORS |
| `YTDLP_COOKIES_PATH` | *(vacío)* | Ruta opcional a `cookies.txt` |
| `WHISPER_MODEL` | `base` *(en Docker `:full`: `tiny`)* | Modelo GGML de `whisper.cpp` (`tiny`, `base`, `small`, `medium`) |
| `WHISPER_MODEL_PATH` | *(vacío)* | Ruta explícita a un archivo `ggml-*.bin` |
| `WHISPER_MODELS_DIR` | *(auto)* | Carpeta donde buscar modelos `ggml-<modelo>.bin` |
| `WHISPER_CLI_BIN` | *(auto)* | Ruta opcional al binario `whisper-cli` |
| `ENABLE_AI_ANALYSIS` | `false` | Activa resumen/capítulos opcionales con Ollama |
| `OLLAMA_HOST` | `http://localhost:11434` | URL de Ollama local |
| `OLLAMA_MODEL` | `qwen2.5:7b` | Modelo local en Ollama |
| `KASETE_MCP_ALLOWED_DIRS` | *(cwd)* | Directorios locales permitidos para `enqueue_media` en MCP |

---

## Endpoints de la API

- `GET /health` y `GET /api/health` — Estado del servicio, `uptime_seconds`, `deps`, `capabilities` y detalle de `tools`.
- `GET /api/openapi.yaml` y `GET /api/docs` — Especificación OpenAPI 3.1 y Swagger UI.
- `POST /api/info` — Metadatos y presets disponibles para una URL soportada.
- `POST /api/download` — Crea un job de descarga; al finalizar mueve el archivo a `MEDIA_DIR` y lo registra en SQLite.
- `GET /api/progress/{id}` — Stream SSE con progreso en tiempo real.
- `GET /api/file/{id}` — Descarga el archivo generado por un job.
- `POST /api/upload` — Sube un archivo local (`.mp4`, `.mkv`, `.mp3`, `.wav`, `.m4a`).
- `GET /api/media`, `GET /api/media/{id}` y `DELETE /api/media/{id}` — Lista, consulta o elimina recursos (incluyendo archivo físico).
- `POST /api/media/{id}/process` — Ejecuta el pipeline nativo en Go (`FFmpeg` + `whisper-cli` + Ollama opcional).
- `GET /api/media/{id}/stream` — Streaming de audio/video con soporte `Range` (`206 Partial Content`).
- `GET /api/media/{id}/export?format=md|srt|vtt|json` — Exporta transcripción y resumen.
- `GET /api/search?q=...` — Búsqueda instantánea SQLite FTS5.

---

## Desarrollo local

### Requisitos
- **Go** `1.26+` y **Bun** `1.1+`
- **`yt-dlp`**, **`ffmpeg`** y **`deno`** (o `node`) en tu `PATH`
- **`whisper-cli`** (`brew install whisper-cpp`) y un modelo GGML (opcional: solo para transcripción local)

### Comandos principales (`Makefile`)

```bash
make doctor          # Diagnostica dependencias, .env y salud del servicio
make dev             # Levanta Go API (:8080) y Astro Web (:4321) en paralelo
make test            # Ejecuta go vet, go test -race, Astro + axe-core y MCP
make test-contract   # Valida contratos OpenAPI y esquemas MCP
make bench           # Ejecuta benchmarks cortos en Go
make build           # Compila frontend Astro, lo embebe y compila el binario Go
```

> **Demo sin backend ni red:** abre `http://localhost:4321/?demo=1` para probar la animación del cassette, el reproductor sincronizado y los segmentos clicables con datos de muestra.

---

## Métricas de Benchmark (baseline `darwin/arm64`, Apple M5)

```text
BenchmarkParseProgressLine-10    217.3 ns/op    128 B/op    2 allocs/op
BenchmarkBuildYTDLPArgs-10      5830 ns/op     1640 B/op   14 allocs/op
BenchmarkValidateMediaURL-10     155.0 ns/op    202 B/op    2 allocs/op
```

---

## Flujo de PRs y Releases

1. Trabaja cada cambio en una rama (`chore/...`, `feat/...`, `docs/...`) y abre Pull Requests hacia `main` (ver [CONTRIBUTING.md](CONTRIBUTING.md)).
2. CI ([.github/workflows/ci.yml](.github/workflows/ci.yml)) valida `go vet`, `go test -race`, `govulncheck`, Astro + `axe-core`, servidor MCP y build de Docker.
3. Seguimos **SemVer**: para publicar una versión, etiqueta `main` (por ejemplo `git tag v0.5.0 && git push origin v0.5.0`): [.github/workflows/release.yml](.github/workflows/release.yml) compila los binarios (`darwin/arm64`, `darwin/amd64`, `linux/amd64`), publica Docker `:lite` y `:full` en GHCR y crea el GitHub Release.
