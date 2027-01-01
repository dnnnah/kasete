# kasete — Smart Media Downloader & Analyzer

> Plataforma **local-first** para descargar, transcribir, buscar y analizar audio y video de forma privada, con streaming de progreso en tiempo real (**SSE**), búsqueda **SQLite FTS5**, **análisis de IA opcional (Ollama)** y un **servidor MCP** para agentes.

![Vista previa de kasete](docs/preview.png)

> **Principio clave ([ADR-0001](docs/adr/0001-local-first-no-llm-required.md)):** Todo el flujo base (**descarga + subida local + transcripción + búsqueda FTS5 + reproductor sincronizado + exportación**) funciona al **100% sin Ollama ni LLM**. La capa de IA es completamente opcional.

---

## Características

- **Descarga multi-plataforma:** YouTube (`youtube.com`, `youtu.be`, `music.youtube.com`), TikTok (`tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`), Instagram (`instagram.com`) y X (`x.com`, `twitter.com`) con presets de **Video** (`Máxima`, `1080p`, `720p`, `480p`), **Audio** (`MP3 320/192 kbps`, `M4A`) y **Extra** (`Portada`).
- **Ingesta unificada (URL + Subida local):** Las descargas completadas por URL y los archivos subidos (`.mp4`, `.mkv`, `.mp3`, `.wav`, `.m4a`) se registran automáticamente en **SQLite** (`DB_PATH`).
- **Transcripción local (`worker/`):** Extracción a `16kHz mono` con `FFmpeg` y transcripción con `faster-whisper` guardando timestamps reales.
- **Análisis IA opcional (`Ollama`):** Resumen ejecutivo, capítulos, conceptos clave y *action items* por bloques cuando se activa `ENABLE_AI_ANALYSIS=true` (se omite limpiamente si Ollama no está disponible).
- **Reproductor sincronizado + FTS5:** Streaming con soporte `Range` (`206 Partial Content`), resaltado de línea activa en `timeupdate`, clic en cualquier frase para hacer *seek* y búsqueda instantánea en toda la biblioteca.
- **Exportación directa:** Markdown (`.md`), subtítulos `.srt` y `.vtt`, y JSON estructurado.
- **Servidor MCP (`mcp/`):** Servidor `stdio` JSON-RPC 2.0 con 6 tools (`list_media`, `get_transcript`, `search_media`, `get_summary`, `enqueue_media`, `export_clip_notes`) listo para Claude, Cursor o VS Code.
- **Observabilidad y DX:** Logs estructurados en JSON (`log/slog`), `GET /health` y `GET /api/health`, OpenAPI 3.1 (`/api/openapi.yaml`) con Swagger UI (`/api/docs`), modo demo offline (`?demo=1`), `Makefile`, `scripts/doctor.sh` y tests de accesibilidad (`axe-core`).

---

## Arquitectura

```text
kasete/
├── Makefile                      # Atajos DX (doctor, dev, build, test, bench, security)
├── api/                          # Backend Go (CGO_ENABLED=0 + modernc.org/sqlite FTS5)
│   ├── cmd/server/main.go        # Entrypoint HTTP + slog JSON + shutdown elegante
│   └── internal/
│       ├── config/               # Variables de entorno
│       ├── export/               # Exportadores Markdown, .srt, .vtt y JSON
│       ├── httpapi/              # REST, SSE, Range streaming, OpenAPI/Swagger y contratos
│       ├── jobs/                 # Cola concurrente yt-dlp, SSE y limpieza TTL
│       ├── media/                # Validación de URLs, JS runtime y yt-dlp
│       ├── store/                # Persistencia SQLite + búsqueda FTS5
│       └── worker/               # Runner del worker Python
├── web/                          # Frontend Astro + TypeScript
│   ├── src/components/           # CassetteDeck.astro + MediaAnalyzer.astro
│   └── tests/                    # Build UI, contratos MCP y accesibilidad (axe-core)
├── worker/                       # Worker Python (FFmpeg + faster-whisper + Ollama opcional)
├── mcp/                          # Servidor MCP stdio (Bun + TypeScript)
├── docs/                         # ADRs, diagramas Mermaid, esquemas MCP
└── scripts/doctor.sh             # Diagnóstico rápido del entorno local
```

Más detalle y diagramas Mermaid en [docs/architecture.md](docs/architecture.md).

---

## Ejecución rápida con Docker

```bash
cp .env.example .env
docker compose up --build
```

La aplicación quedará disponible en `http://localhost:8080` (y Swagger UI en `http://localhost:8080/api/docs`).

Para incluir `faster-whisper` dentro de la imagen Docker:

```bash
docker compose build --build-arg INSTALL_WHISPER=true
```

---

## Desarrollo local

### Requisitos
- **Go** `1.26+` y **Bun** `1.1+`
- **`yt-dlp`**, **`ffmpeg`** y **`deno`** (o `node`) en tu `PATH`
- **Python** `3.9+` (opcional: `pip install -r worker/requirements.txt` para transcripción real con `faster-whisper`)

### Comandos principales (`Makefile`)

```bash
make doctor          # Diagnostica dependencias, .env y salud del servicio
make dev             # Levanta Go API (:8080) y Astro Web (:4321) en paralelo
make test            # Ejecuta go vet, go test -race, Astro + axe-core, Python worker y MCP
make test-contract   # Valida contratos OpenAPI y esquemas MCP
make bench           # Ejecuta benchmarks cortos en Go
make build           # Compila frontend Astro y binario Go
```

> **Demo sin backend ni red:** abre `http://localhost:4321/?demo=1` para probar la animación del cassette, el reproductor sincronizado y los segmentos clicables con datos de muestra.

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
        "KASETE_API_URL": "http://localhost:8080"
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
| `TEMP_DIR` | `/tmp/kasete` | Directorio temporal para descargas y subidas |
| `DB_PATH` | `/tmp/kasete/kasete.db` | Ruta de la base de datos SQLite + FTS5 |
| `STATIC_DIR` | *(vacío)* | Ruta a `web/dist` para servir el frontend desde Go |
| `WORKER_DIR` | *(auto)* | Ruta al directorio `worker/` de Python |
| `MAX_CONCURRENT_JOBS` | `3` | Máximo de descargas simultáneas |
| `JOB_TTL_MINUTES` | `20` | Tiempo antes de limpiar archivos temporales |
| `ALLOWED_ORIGINS` | `http://localhost:4321,http://localhost:8080` | Orígenes permitidos para CORS |
| `YTDLP_COOKIES_PATH` | *(vacío)* | Ruta opcional a `cookies.txt` |
| `WHISPER_MODEL` | `base` | Modelo de `faster-whisper` (`base`, `small`, `medium`) |
| `ENABLE_AI_ANALYSIS` | `false` | Activa resumen/capítulos opcionales con Ollama |
| `OLLAMA_HOST` | `http://localhost:11434` | URL de Ollama local |
| `OLLAMA_MODEL` | `qwen2.5:7b` | Modelo local en Ollama |

---

## Endpoints de la API

- `GET /health` y `GET /api/health` — Estado del servicio, `uptime_seconds` y disponibilidad de `yt_dlp`, `ffmpeg`, `sqlite`.
- `GET /api/openapi.yaml` y `GET /api/docs` — Especificación OpenAPI 3.1 y Swagger UI.
- `POST /api/info` — Metadatos y presets disponibles para una URL soportada.
- `POST /api/download` — Crea un job de descarga; al finalizar se registra en SQLite.
- `GET /api/progress/{id}` — Stream SSE con progreso en tiempo real.
- `GET /api/file/{id}` — Descarga el archivo generado por un job.
- `POST /api/upload` — Sube un archivo local (`.mp4`, `.mkv`, `.mp3`, `.wav`, `.m4a`).
- `GET /api/media` y `GET /api/media/{id}` — Lista biblioteca o consulta detalle y segmentos.
- `POST /api/media/{id}/process` — Ejecuta el worker Python (`FFmpeg` + `faster-whisper` + Ollama opcional).
- `GET /api/media/{id}/stream` — Streaming de audio/video con soporte `Range` (`206 Partial Content`).
- `GET /api/media/{id}/export?format=md|srt|vtt|json` — Exporta transcripción y resumen.
- `GET /api/search?q=...` — Búsqueda instantánea SQLite FTS5.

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
2. CI ([.github/workflows/ci.yml](.github/workflows/ci.yml)) valida `go vet`, `go test -race`, `govulncheck`, Astro + `axe-core`, worker Python, servidor MCP y build de Docker.
3. Para publicar una versión, etiqueta `main` (`git tag v0.4.0 && git push origin v0.4.0`): [.github/workflows/release.yml](.github/workflows/release.yml) genera el GitHub Release automáticamente.
