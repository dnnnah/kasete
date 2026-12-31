# kasete

> Descargador web creativo de video y audio para **YouTube**, **TikTok** e **Instagram**, impulsado por **Go**, **Astro**, **`yt-dlp`** y **`ffmpeg`**.

## Características

- **Multi-plataforma:** YouTube, TikTok e Instagram (videos, Reels, Shorts y audio).
- **Calidad máxima por defecto:** Preselecciona la mejor calidad disponible, con opciones para elegir resolución de video (`MP4`) o formato de audio (`MP3`, `M4A`).
- **Progreso en tiempo real:** Streaming de estado y porcentaje mediante Server-Sent Events (SSE).
- **Diseño creativo:** Interfaz inspirada en un reproductor de casete con carretes animados, vista previa de metadatos e historial local.
- **Listo para producción:** Contenedorizado con Docker y automatizado con GitHub Actions + Dependabot.

## Arquitectura

```text
kasete/
├── api/          # Backend en Go (API REST, SSE, cola de jobs, yt-dlp + ffmpeg)
├── web/          # Frontend en Astro (UI animada estilo casete)
├── .github/      # Workflows de CI/CD y Dependabot
├── Dockerfile
└── docker-compose.yml
```

## Requisitos locales

- **Go** `1.22+`
- **Node.js** `20+` y `npm`
- **yt-dlp** y **ffmpeg**

*(O simplemente **Docker** + **Docker Compose**).*

## Inicio rápido

> En construcción — siguiendo el plan de implementación por Pull Requests.
