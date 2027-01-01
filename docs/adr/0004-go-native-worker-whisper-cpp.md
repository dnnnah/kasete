# ADR-0004: Worker nativo en Go + whisper.cpp (eliminación de Python)

- **Estado:** Aceptado
- **Fecha:** 2027-01-01
- **Reemplaza:** [ADR-0002](0002-go-api-python-worker-sqlite-fts5.md)

## Contexto

Mantener un runtime paralelo en Python (`worker/` con `faster-whisper`) añadía fricción de instalación (entornos virtuales, wheels de CTranslate2) y complicaba el empaquetado de un binario único y las imágenes Docker.

## Decisión

1. **Extracción de audio (`ffmpeg` 16kHz mono)** y **análisis opcional con Ollama (`net/http`)** se ejecutan directamente desde Go (`api/internal/worker/`) usando `context.Context` para cancelación y timeouts reales.
2. **Transcripción local** pasa a ejecutarse con `whisper-cli` (`whisper.cpp`) mediante salida JSON (`-oj`), aprovechando aceleración Metal en Apple Silicon y binarios estáticos en Linux.
3. Se retira el directorio `worker/` en Python, conservando **SQLite + FTS5** y el principio **ADR-0001** (Ollama completamente opcional).

## Consecuencias

- Un solo lenguaje de backend (Go) y un único binario con frontend embebido.
- Menor consumo de memoria y despliegue simplificado tanto en macOS como en Docker (`:lite` y `:full`).
