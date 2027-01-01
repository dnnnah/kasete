#!/usr/bin/env bash
set -euo pipefail

echo "=== Kasete Doctor ==="

check_cmd() {
  local cmd="$1"
  local required="$2"
  local hint="$3"
  if command -v "$cmd" >/dev/null 2>&1; then
    printf "[OK]   %-10s (%s)\n" "$cmd" "$(command -v "$cmd")"
    return 0
  else
    if [ "$required" = "required" ]; then
      printf "[FAIL] %-10s no encontrado -> %s\n" "$cmd" "$hint"
      return 1
    else
      printf "[WARN] %-10s no encontrado (opcional) -> %s\n" "$cmd" "$hint"
      return 0
    fi
  fi
}

failures=0
check_cmd go required "https://go.dev/dl/" || failures=$((failures + 1))
check_cmd bun required "https://bun.sh/" || failures=$((failures + 1))
check_cmd yt-dlp required "brew install yt-dlp / pip install yt-dlp" || failures=$((failures + 1))
check_cmd ffmpeg required "brew install ffmpeg" || failures=$((failures + 1))

if command -v deno >/dev/null 2>&1; then
  printf "[OK]   %-10s (%s)\n" "deno" "$(command -v deno)"
elif command -v node >/dev/null 2>&1; then
  printf "[OK]   %-10s (%s)\n" "node" "$(command -v node)"
else
  printf "[WARN] %-10s ni deno ni node encontrados (recomendado para YouTube 403)\n" "js-runtime"
fi

check_cmd python3 optional "Necesario solo para futuro worker/"

if [ -f ".env" ]; then
  printf "[OK]   .env presente\n"
else
  printf "[WARN] .env no existe (puedes copiar: cp .env.example .env)\n"
fi

PORT_TO_CHECK="${PORT:-8080}"
if command -v curl >/dev/null 2>&1; then
  if curl -fsS "http://127.0.0.1:${PORT_TO_CHECK}/health" >/dev/null 2>&1; then
    printf "[OK]   API respondiendo en http://127.0.0.1:%s/health\n" "$PORT_TO_CHECK"
  else
    printf "[INFO] API no está corriendo actualmente en :%s\n" "$PORT_TO_CHECK"
  fi
fi

if [ "$failures" -gt 0 ]; then
  echo "Resultado: $failures dependencia(s) requerida(s) faltante(s)."
  exit 1
fi

echo "Resultado: entorno listo."
