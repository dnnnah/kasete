# Contribuir a Kasete

¡Gracias por tu interés en contribuir a **kasete**!

## Flujo de trabajo

1. Crea una rama descriptiva desde `main`:
   - `feat/...` para nuevas funcionalidades
   - `fix/...` para correcciones
   - `docs/...` o `chore/...` para documentación y mantenimiento
2. Verifica tu entorno local ejecutando:
   ```bash
   make doctor
   ```
3. Ejecuta las pruebas y validaciones antes de abrir un PR:
   ```bash
   make test
   make test-contract
   ```
4. Mantén los cambios acotados y sin sobreingeniería. Si cambias contratos HTTP o tools MCP, actualiza:
   - [api/internal/httpapi/openapi.yaml](api/internal/httpapi/openapi.yaml)
   - [docs/mcp-tools.json](docs/mcp-tools.json)
   - Los tests de contrato correspondientes.

## Estilo y Calidad

- **Go:** `go vet ./...` y `go test -race ./...` deben pasar sin advertencias. Usa `log/slog` para logs estructurados.
- **Frontend:** Mantén la accesibilidad (verificada con `axe-core`) y el build de Astro limpio (`ASTRO_TELEMETRY_DISABLED=1 bun run build`).
- **Commits:** Usa Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`, `test:`).
