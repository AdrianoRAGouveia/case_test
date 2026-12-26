#!/bin/bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
DEVELOPER_ID="${1:-dev-ADRIANO}"
MONTH="${2:-$(date -u +%Y-%m)}"

request() {
  local title="$1"
  local path="$2"

  printf '\n=== %s ===\n' "$title"
  curl --silent --show-error --include "${API_URL}${path}"
  printf '\n'
}

echo "API: ${API_URL}"
echo "Developer: ${DEVELOPER_ID}"
echo "Mês UTC: ${MONTH}"

request "Health (esperado: HTTP 200)" "/health"
request "Eventos, até 10 por página (esperado: HTTP 200; 404 se não houver eventos)" \
  "/developers/${DEVELOPER_ID}/events?limit=10"
request "Resumo mensal (esperado: HTTP 200; 404 se não houver eventos)" \
  "/developers/${DEVELOPER_ID}/summary?month=${MONTH}"

echo
echo "=== Casos inválidos (esperado: HTTP 400) ==="
request "Limite acima do máximo" "/developers/${DEVELOPER_ID}/events?limit=101"
request "Mês fora do formato/intervalo" "/developers/${DEVELOPER_ID}/summary?month=2026-13"

echo "Para buscar outra página, copie next_token da resposta de eventos e use:"
echo "curl --include \"${API_URL}/developers/${DEVELOPER_ID}/events?limit=10&next_token=SEU_TOKEN\""
