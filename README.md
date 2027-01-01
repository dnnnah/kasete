# kasete

> Descargador web de video y audio para **YouTube**, **TikTok**, **Instagram** y **X**, impulsado por **Go**, **Astro**, **Bun**, **`yt-dlp`** y **`ffmpeg`**.

![Vista previa de kasete](docs/preview.png)

## Características

- **Multi-plataforma:** Soporte para enlaces de YouTube (`youtube.com`, `youtu.be`, `music.youtube.com`), TikTok (`tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`), Instagram (`instagram.com`) y X (`x.com`, `twitter.com`).
- **Calidad máxima por defecto:** Preselecciona automáticamente la mejor calidad disponible (`MP4`), con pestañas separadas para **Video** (`Máxima`, `1080p`, `720p`, `480p`), **Audio** (`MP3 320/192 kbps`, `M4A`) y **Extra** (`Portada`).
- **Subida local, SQLite + FTS5 y búsqueda:** Persistencia de recursos multimedia en SQLite (`DB_PATH`), subida de archivos locales (`.mp4`, `.mkv`, `.mp3`, `.wav`, `.m4a`) y búsqueda de texto completo con `FTS5`.
- **Observabilidad y Contratos:** Logs estructurados en JSON (`log/slog`), OpenAPI 3.1 (`/api/openapi.yaml`) con Swagger UI (`/api/docs`), esquemas MCP ([mcp-tools.json](docs/mcp-tools.json)) y ADRs ([docs/adr/](docs/adr/)).
- **Demo interactiva y DX:** Modo `?demo=1` sin red, `Makefile`, diagnóstico `scripts/doctor.sh` y pruebas de accesibilidad con `axe-core`.
- **Descargas rápidas y estables:** Detección automática de runtime JS (`deno` o `node`) para evitar bloqueos `403` en YouTube, `--concurrent-fragments 4` y `--http-chunk-size 10M`.
- **Progreso en tiempo real:** Streaming de estado, porcentaje, velocidad y ETA mediante **Server-Sent Events (SSE)**.
- **Estética de deck en modo claro:** Interfaz en Astro con carretes animados, transferencia visual de cinta, historial local con miniaturas (`localStorage`) y transiciones compositor-only (`transform` / `opacity`).
- **Contenedorizado y automatizado:** `Dockerfile` multi-stage con Bun + Go + Alpine (`ffmpeg`, `yt-dlp`, `nodejs`), `docker-compose.yml`, CI en GitHub Actions, Dependabot y Releases automáticos por tags (`v*.*.*`).

---

## Arquitectura

```text
kasete/
├── package.json                  # Scripts raíz con Bun (dev, build, test)
├── api/                          # Backend en Go
│   ├── cmd/server/main.go        # Entrypoint HTTP + shutdown elegante
│   └── internal/
│       ├── config/               # Configuración por variables de entorno
│       ├── httpapi/              # Rutas REST, SSE, CORS y estáticos
│       ├── jobs/                 # Cola concurrente, progreso SSE y limpieza
│       └── media/                # Validación de URLs, JS runtime y yt-dlp
├── web/                          # Frontend en Astro + Bun
│   ├── src/
│   │   ├── components/CassetteDeck.astro
│   │   ├── layouts/Layout.astro
│   │   └── pages/index.astro
│   └── tests/                    # Verificación E2E ligera del build UI
├── .github/
│   ├── dependabot.yml            # Bots de actualización semanal
│   └── workflows/
│       ├── ci.yml                # Tests Go + build Astro + Docker build
│       └── release.yml           # GitHub Releases automáticos en tags v*
├── Dockerfile
└── docker-compose.yml
```

---

## Ejecución rápida con Docker

```bash
cp .env.example .env
docker compose up --build
```

La aplicación quedará disponible en `http://localhost:8080`.

---

## Desarrollo local

### Requisitos
- **Go** `1.23+`
- **Bun** `1.1+`
- **`yt-dlp`**, **`ffmpeg`** y **`deno`** (o `node`) disponibles en tu `PATH`

### Con Makefile (recomendado)

```bash
make doctor   # Verifica dependencias (go, bun, yt-dlp, ffmpeg, deno/node)
make dev      # Levanta Go API (:8080) y Astro Web (:4321)
make test     # Ejecuta go vet, go test -race, build Astro, a11y (axe-core) y contratos
make bench    # Métricas cortas de benchmark en Go
```

### Un solo comando desde la raíz

```bash
bun run dev
```

Levanta el backend en Go (`http://127.0.0.1:8080`) y el frontend en Astro (`http://localhost:4321`) al mismo tiempo.

### O en terminales separadas

```bash
# Terminal 1 (Backend Go)
cd api && go run ./cmd/server

# Terminal 2 (Frontend Astro)
cd web && bun install && bun run dev
```

---

## Pruebas y Benchmarks

```bash
# Tests unitarios + E2E en Go (con detector de race conditions)
bun run test

# Benchmarks de rendimiento en Go
cd api && go test -bench=. -benchmem ./...

# Build y smoke test de la UI en Astro
cd web && bun run build && bun test
```

---

## Variables de entorno

| Variable | Por defecto | Descripción |
| :--- | :--- | :--- |
| `PORT` | `8080` | Puerto HTTP del servidor Go |
| `TEMP_DIR` | `/tmp/kasete` | Directorio temporal para descargas |
| `DB_PATH` | `/tmp/kasete/kasete.db` | Ruta de la base de datos SQLite + FTS5 |
| `STATIC_DIR` | *(vacío)* | Ruta a `web/dist` para servir el frontend desde Go |
| `MAX_CONCURRENT_JOBS` | `3` | Máximo de descargas simultáneas |
| `JOB_TTL_MINUTES` | `20` | Tiempo antes de limpiar archivos temporales |
| `ALLOWED_ORIGINS` | `http://localhost:4321,http://localhost:8080` | Orígenes permitidos para CORS |
| `YTDLP_COOKIES_PATH` | *(vacío)* | Ruta opcional a `cookies.txt` para `yt-dlp` |

---

## Endpoints de la API

- `GET /health` y `GET /api/health` — Estado del servicio, `uptime_seconds` y disponibilidad de `yt-dlp` / `ffmpeg` / `sqlite`.
- `GET /api/openapi.yaml` y `GET /api/docs` — Especificación OpenAPI 3.1 y Swagger UI.
- `POST /api/info` — Recibe `{"url": "..."}` y devuelve metadatos y opciones disponibles.
- `POST /api/download` — Recibe `{"url": "...", "preset": "best"}` y crea un job.
- `GET /api/progress/{id}` — Stream SSE con progreso en tiempo real.
- `GET /api/file/{id}` — Descarga el archivo final generado.
- `POST /api/upload` — Sube un archivo local (`.mp4`, `.mkv`, `.mp3`, `.wav`, `.m4a`) vía `multipart/form-data`.
- `GET /api/media` y `GET /api/media/{id}` — Lista recursos en SQLite o consulta su detalle y segmentos.
- `GET /api/search?q=...` — Búsqueda de texto completo (SQLite FTS5) en transcripciones.

---

## Flujo de PRs y Releases

1. Trabaja cada cambio en una rama (`chore/...`, `feat/...`, `docs/...`) y abre Pull Requests en orden hacia `main`.
2. El bot de CI (`.github/workflows/ci.yml`) valida `go vet`, `go test -race`, `bun run build` y el build de Docker.
3. Para publicar una nueva versión (por ejemplo `v0.2.0`), etiqueta `main` con Versionado Semántico (`git tag v0.2.0 && git push origin v0.2.0`): `.github/workflows/release.yml` generará el GitHub Release automáticamente.
