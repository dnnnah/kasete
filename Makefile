.PHONY: help dev build test test-api test-web test-worker test-mcp test-contract bench doctor lint security

help: ## Muestra los comandos disponibles
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

dev: ## Levanta Go API y Astro Web en paralelo
	bun run dev

build: ## Compila frontend Astro y binario Go
	bun run build

test: test-api test-web test-worker test-mcp ## Ejecuta todas las pruebas (Go + Bun + Python + MCP)

test-api: ## Ejecuta go vet y go test -race
	cd api && go vet ./... && go test -race ./...

test-web: ## Compila Astro y ejecuta tests de UI, contratos y accesibilidad
	cd web && ASTRO_TELEMETRY_DISABLED=1 bun run build && bun test

test-worker: ## Ejecuta tests unitarios del worker Python
	cd worker && python3 -m unittest discover -s tests -v

test-mcp: ## Ejecuta tests del servidor MCP
	cd mcp && bun test

test-contract: ## Ejecuta solo tests de contrato (API + MCP)
	cd api && go test -v ./internal/httpapi -run Contract
	cd web && bun test tests/contracts.test.ts

bench: ## Ejecuta métricas cortas de benchmark en Go
	cd api && go test -bench=. -benchmem -benchtime=1s ./...

doctor: ## Diagnostica dependencias, entorno y salud del servicio
	@bash scripts/doctor.sh

lint: ## Verifica formato Go y vet
	@gofmt -l api/
	cd api && go vet ./...

security: ## Escaneo de vulnerabilidades en dependencias Go y Web
	cd api && go run golang.org/x/vuln/cmd/govulncheck@latest ./...
	cd web && bun audit
