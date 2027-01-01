# Política de Seguridad

## Versiones soportadas

Actualmente se da soporte de seguridad sobre la rama `main` y la última versión etiquetada (`v*.*.*`).

## Reportar una vulnerabilidad

Por favor, **no abras un issue público** para vulnerabilidades de seguridad.

Envía un reporte privado a través de **GitHub Security Advisories** en este repositorio indicando:

1. Descripción del problema y superficie afectada (`api/`, `web/`, `Dockerfile`, etc.).
2. Pasos para reproducir o prueba de concepto mínima.
3. Impacto estimado.

## Buenas prácticas en Kasete

- Validación estricta de hosts permitidos y esquemas HTTP/HTTPS antes de invocar `yt-dlp`.
- Ejecución de procesos externos sin shell intermedia (`exec.CommandContext`).
- Principio *local-first*: los archivos procesados permanecen en el entorno del usuario.
