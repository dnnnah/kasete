# Changelog

Todos los cambios notables de este proyecto se documentarán en este archivo.

El formato está basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/),
y este proyecto sigue [Versionado Semántico](https://semver.org/lang/es/).

## [Unreleased]

## [0.5.0] - 2027-01-01

### Added
- Frontend Astro embebido directamente en el binario Go mediante `//go:embed` (`api/internal/webassets`), eliminando la dependencia de Bun/Node y `STATIC_DIR` en runtime.
- Subcomando `kasete doctor` (`api/internal/doctor`) y detalle de versiones + comandos de instalación en `/api/health` y `/system` para `yt-dlp`, `ffmpeg`, runtime JS (`deno`/`node`/`bun`) y `whisper-cli`.
- Separación explícita de capacidades en `/library` (*"Listo para descargar"* vs *"Transcripción local no configurada (opcional · ADR-0001)"*).
- Almacenamiento persistente en `MEDIA_DIR` separado de `TEMP_DIR` para descargas y subidas.
- Semáforo de concurrencia (`MAX_CONCURRENT_TRANSCRIPTIONS=1`), propagación de `context.Context` al shutdown y recuperación automática de registros `"transcribing"` al reiniciar (`FailStaleTranscriptions`).
- Workflow de Release multi-plataforma (`darwin/arm64`, `darwin/amd64`, `linux/amd64`) con checksums SHA256 e imágenes Docker `:lite` (Alpine) y `:full` (`debian:bookworm-slim` con `whisper-cli`) en GHCR con volumen `/data`.
- [ADR-0004](docs/adr/0004-go-native-worker-whisper-cpp.md) documentando el worker nativo en Go + `whisper.cpp`.

### Changed
- Worker multimedia migrado íntegramente a Go (`api/internal/worker`): `ffmpeg` (`16kHz` mono), `whisper-cli` (`-oj` salida JSON con timestamps y aceleración Metal en Apple Silicon) y análisis opcional contra Ollama vía `net/http`.
- Reordenado `README.md` priorizando la instalación rápida (Docker `:lite`/`:full` y binarios) sobre el setup de desarrollo local.

### Fixed
- `handleDeleteMedia` ahora elimina el archivo físico tanto para `source_type == "upload"` como para `"url"`.
- Sanitización de consultas FTS5 (`sanitizeFTS5Query`) para evitar errores de sintaxis con guiones, comillas, dos puntos y operadores, cubierta con tests unitarios.

### Security
- Endurecimiento de `enqueue_media` en el servidor MCP (`mcp/src/tools.ts`): restricción de rutas locales vía `KASETE_MCP_ALLOWED_DIRS` (`realpathSync`) y streaming de archivos con `Bun.file` / `openAsBlob`.
- Sanitización de nombres de archivo en `Content-Disposition` (`handleExportMedia` y `handleFile`) y alineación de `ALLOWED_ORIGINS` en `docker-compose.yml` con los defaults estrictos de `config.go`.

### Removed
- Eliminado el directorio `worker/` en Python y su job de CI al completarse la migración nativa a Go + `whisper.cpp`.

## [0.4.0]

### Added
- Conexión automática de descargas por URL completadas hacia SQLite (`Manager.SetOnReady`) + botón **Transcribir ahora** en la UI.
- Soporte opcional en `Dockerfile` para copiar `worker/` e instalar `faster-whisper` con `--build-arg INSTALL_WHISPER=true`.
- Actualización completa de `README.md` con arquitectura, MCP, variables de entorno, endpoints y benchmarks.

## [0.3.0]

### Added
- Worker Python (`worker/`) con `FFmpeg` (`16kHz mono`), `faster-whisper` y análisis opcional con Ollama.
- Exportación en Markdown, `.srt`, `.vtt` y JSON (`GET /api/media/{id}/export`).
- Servidor MCP ejecutable en `mcp/` con las 6 tools documentadas.
- Reproductor sincronizado (`MediaAnalyzer.astro`), búsqueda FTS5 en UI y streaming `Range` (`GET /api/media/{id}/stream`).

## [0.2.0]

### Added
- Persistencia local en SQLite (`modernc.org/sqlite`, compatible con `CGO_ENABLED=0`) y búsqueda de texto completo con `FTS5`.
- Endpoints `POST /api/upload`, `GET /api/media`, `GET /api/media/{id}` y `GET /api/search`.
- Logs estructurados con `log/slog` en JSON y middleware de logging HTTP preservando `http.Flusher` para SSE.
- Alias `GET /health` junto a `GET /api/health` con `uptime_seconds` y estado de `sqlite`.
- Especificación OpenAPI 3.1 (`GET /api/openapi.yaml`) y Swagger UI (`GET /api/docs`).
- Tests de contrato para la API Go (`api/internal/httpapi/contract_test.go`) y esquemas MCP (`web/tests/contracts.test.ts`), además de accesibilidad con `axe-core` (`web/tests/a11y.test.ts`) y demo interactiva (`?demo=1`).
- Esquema de herramientas MCP (`docs/mcp-tools.json`) y bloque JSON listo para agentes (`docs/mcp-agent-config.json`).
- ADRs en `docs/adr/`, diagramas Mermaid en `docs/architecture.md` y documentación de gobernanza (`CONTRIBUTING.md`, `SECURITY.md`, `LICENSE`, templates de GitHub).
- `Makefile` para DX, script de diagnóstico `scripts/doctor.sh` y escaneo de seguridad (`govulncheck` / `bun audit`) en CI.

## [0.1.0]

- Versión inicial: descargador multimedia multiplataforma (YouTube, TikTok, Instagram, X) con Go, Astro, `yt-dlp`, `ffmpeg` y progreso SSE.
