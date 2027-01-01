# ADR-0001: Principio Local-First y Capa de IA Opcional

- **Estado:** Aceptado
- **Fecha:** 2027-01-01

## Contexto

Kasete evoluciona de descargador multimedia a plataforma de transcripción, búsqueda y análisis. Muchas herramientas similares obligan a enviar archivos a la nube o exigen ejecutar un LLM pesado para funcionar.

## Decisión

El flujo base (**descarga / ingesta + transcripción con timestamps + búsqueda FTS5 + reproductor sincronizado + exportación**) debe funcionar al **100% sin Ollama ni ningún LLM**.

La capa de IA (`ENABLE_AI_ANALYSIS=true` con Ollama local) es estrictamente opcional: si está desactivada o Ollama no responde, los jobs terminan en `ready` sin fallar.

## Consecuencias

- Cero costos por minuto de API externa y privacidad total por defecto.
- Equipos con 8 GB de RAM o sin GPU pueden usar Kasete sin degradación del flujo principal.
- El esquema de exportación (Markdown/JSON) debe soportar resúmenes y capítulos como campos opcionales.
