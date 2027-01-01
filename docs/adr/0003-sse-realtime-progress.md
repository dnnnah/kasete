# ADR-0003: Server-Sent Events (SSE) para Progreso en Tiempo Real

- **Estado:** Aceptado
- **Fecha:** 2027-01-01

## Contexto

El cliente web necesita mostrar progreso continuo (`queued`, `downloading`, `processing`, porcentaje, velocidad, ETA) durante la ejecución de cada job.

## Decisión

Utilizar **Server-Sent Events (SSE)** sobre `GET /api/progress/{id}` con keep-alive cada 15 segundos, en lugar de WebSockets o polling agresivo.

## Consecuencias

- Protocolo HTTP estándar compatible con `EventSource` nativo en el navegador y proxies reversos.
- Comunicación unidireccional simple sin estado de handshake complejo.
- Los middlewares HTTP (como logging) deben preservar `http.Flusher` para no bloquear el streaming.
