# Arquitectura de Kasete

## Vista General (Actual + Evolución Smart Media Analyzer)

```mermaid
flowchart LR
    UI["Astro + React UI (web/)"] -->|HTTP / SSE| API["Go API + Cola (api/)"]
    API -->|"Actual: yt-dlp / ffmpeg"| MediaTools["yt-dlp + FFmpeg"]
    API -. "Fase siguiente" .-> DB[("SQLite + FTS5")]
    API -. "Fase siguiente" .-> Worker["Python Worker (worker/)"]
    Worker --> Whisper["faster-whisper"]
    Worker -. "Opcional (ENABLE_AI_ANALYSIS)" .-> Ollama["Ollama Local"]
    MCP["MCP Server (mcp/)"] -. "Tools JSON" .-> API
```

## Ciclo de Estados de un Job

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> downloading: URL externa
    queued --> extracting_audio: Archivo local
    downloading --> extracting_audio: Descarga completa
    downloading --> processing: Flujo descarga actual
    extracting_audio --> transcribing
    transcribing --> analyzing: ENABLE_AI_ANALYSIS=true
    transcribing --> ready: Sin IA
    analyzing --> ready
    processing --> ready
    queued --> error
    downloading --> error
    transcribing --> error
```

## Contratos y Agentes

- **OpenAPI / Swagger:** [openapi.yaml](../api/internal/httpapi/openapi.yaml) — también servido en vivo en `GET /api/openapi.yaml` y `GET /api/docs`.
- **Esquema de tools MCP:** [mcp-tools.json](mcp-tools.json)
- **Bloque JSON para clientes MCP (Claude, Cursor, VS Code):** [mcp-agent-config.json](mcp-agent-config.json)
- **Decisiones de Arquitectura:** [docs/adr/](adr/)
