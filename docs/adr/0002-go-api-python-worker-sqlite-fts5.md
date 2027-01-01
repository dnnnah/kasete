# ADR-0002: API en Go + Worker en Python + SQLite FTS5

- **Estado:** Reemplazado por [ADR-0004](0004-go-native-worker-whisper-cpp.md)
- **Fecha:** 2027-01-01

## Contexto

Go destaca para concurrencia HTTP, streaming SSE y binarios ligeros, pero el ecosistema nativo de transcripción local (`faster-whisper` / CTranslate2) vive en Python. Además, se requiere búsqueda instantánea de texto completo sin levantar un servidor de base de datos externo.

## Decisión

1. **Go (`api/`)** permanece como punto de entrada único: HTTP REST, SSE, cola de jobs, validación y servicio de estáticos.
2. **Python (`worker/`)** se encarga exclusivamente del pipeline pesado (`FFmpeg`, `faster-whisper` y opcionalmente `Ollama`).
3. **SQLite + FTS5** provee almacenamiento embebido y búsqueda de texto completo en un solo archivo local.

## Consecuencias

- Separación clara de responsabilidades entre orquestación (Go) y cómputo multimedia/ML (Python).
- Despliegue sencillo en un único `docker-compose.yml` o en desarrollo local.
