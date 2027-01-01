# Changelog

Todos los cambios notables de este proyecto se documentarán en este archivo.

El formato está basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/),
y este proyecto sigue [Versionado Semántico](https://semver.org/lang/es/).

## [Unreleased]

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
