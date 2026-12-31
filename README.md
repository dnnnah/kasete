# kasete

> Descargador web creativo de video y audio para **YouTube**, **TikTok** e **Instagram**, impulsado por **Go**, **Astro**, **`yt-dlp`** y **`ffmpeg`**.

## Características

- **Multi-plataforma:** Soporte para enlaces de YouTube (`youtube.com`, `youtu.be`, `music.youtube.com`), TikTok (`tiktok.com`, `vm.tiktok.com`) e Instagram (`instagram.com`).
- **Calidad máxima por defecto:** Preselecciona automáticamente la mejor calidad disponible (`MP4`), con opciones para `1080p`, `720p`, `480p`, `MP3 (320/192 kbps)`, `M4A` y descarga de portada.
- **Progreso en tiempo real:** Streaming de estado, porcentaje, velocidad y ETA mediante **Server-Sent Events (SSE)**.
- **Estética de deck analógico:** Interfaz en Astro con carretes animados, medidor VU, vista previa de metadatos e historial local (`localStorage`).
- **Contenedorizado y automatizado:** `Dockerfile` multi-stage, `docker-compose.yml`, CI en GitHub Actions, Dependabot y Releases automáticos por tags (`v*.*.*`).

---

## Arquitectura

```text
kasete/
├── api/                          # Backend en Go
│   ├── cmd/server/main.go        # Entrypoint HTTP + shutdown elegante
│   └── internal/
│       ├── config/               # Configuración por variables de entorno
│       ├── httpapi/              # Rutas REST, SSE y estáticos
│       ├── jobs/                 # Cola concurrente, progreso SSE y limpieza
│       └── media/                # Validación de URLs y wrapper de yt-dlp
├── web/                          # Frontend en Astro
│   └── src/
│       ├── components/CassetteDeck.astro
│       ├── layouts/Layout.astro
│       └── pages/index.astro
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
- **`yt-dlp`** y **`ffmpeg`** disponibles en tu `PATH`

### Un solo comando desde la raíz

```bash
bun run dev
```

Levanta el backend en Go (`http://localhost:8080`) y el frontend en Astro (`http://localhost:4321`) al mismo tiempo.

### O en terminales separadas

```bash
# Terminal 1 (Backend Go)
cd api && go run ./cmd/server

# Terminal 2 (Frontend Astro)
cd web && bun install && bun run dev
```

Abre `http://localhost:4321` en tu navegador (Astro hace proxy automático de `/api/*` hacia `:8080`).

---

## Variables de entorno

| Variable | Por defecto | Descripción |
| :--- | :--- | :--- |
| `PORT` | `8080` | Puerto HTTP del servidor Go |
| `TEMP_DIR` | `/tmp/kasete` | Directorio temporal para descargas |
| `STATIC_DIR` | *(vacío)* | Ruta a `web/dist` para servir el frontend desde Go |
| `MAX_CONCURRENT_JOBS` | `3` | Máximo de descargas simultáneas |
| `JOB_TTL_MINUTES` | `20` | Tiempo antes de limpiar archivos temporales |
| `ALLOWED_ORIGINS` | `http://localhost:4321,http://localhost:8080` | Orígenes permitidos para CORS |
| `YTDLP_COOKIES_PATH` | *(vacío)* | Ruta opcional a `cookies.txt` para `yt-dlp` |

---

## Endpoints de la API

- `GET /api/health` — Estado del servicio y disponibilidad de `yt-dlp` / `ffmpeg`.
- `POST /api/info` — Recibe `{"url": "..."}` y devuelve metadatos y formatos disponibles.
- `POST /api/download` — Recibe `{"url": "...", "preset": "best"}` y crea un job.
- `GET /api/progress/{id}` — Stream SSE con progreso en tiempo real.
- `GET /api/file/{id}` — Descarga el archivo final generado.

---

## Flujo de PRs y Releases

1. Trabaja cada cambio en una rama (`feat/...`, `chore/...`, `docs/...`) y abre un Pull Request hacia `main`.
2. El bot de CI (`.github/workflows/ci.yml`) valida `go vet`, `go test -race`, `astro build` y el build de Docker.
3. Para publicar una nueva versión, etiqueta `main` con Versionado Semántico (`git tag v0.1.0 && git push origin v0.1.0`): `.github/workflows/release.yml` generará el GitHub Release automáticamente.
