#!/bin/bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
CURRENT_TIMESTAMP=$(date -u +'%Y-%m-%dT%H:%M:%SZ')
PREVIOUS_TIMESTAMP=$(date -u -v-1S +'%Y-%m-%dT%H:%M:%SZ' 2>/dev/null || date -u -d "1 second ago" +'%Y-%m-%dT%H:%M:%SZ')
CURRENT_MONTH=$(date -u +%Y-%m)
PREVIOUS_MONTH=$(date -u -v-1m +%Y-%m 2>/dev/null || date -u -d "1 month ago" +%Y-%m)

post_event() {
  local payload="$1"
  local expected_status="$2"
  local response
  local status
  local body

  response=$(curl -sS -w $'\n%{http_code}' -X POST "${API_URL}/events" \
    -H "Content-Type: application/json" \
    -d "$payload")
  status="${response##*$'\n'}"
  body="${response%$'\n'*}"

  if [[ "$expected_status" == "201" && "$status" == "409" ]]; then
    echo "Evento já cadastrado; ignorando duplicata."
    return
  fi

  if [[ "$status" != "$expected_status" ]]; then
    printf 'Erro: esperado HTTP %s, recebido HTTP %s: %s\n' \
      "$expected_status" "$status" "$body" >&2
    return 1
  fi

  printf '%s\nHTTP %s\n\n' "$body" "$status"
}

event() {
  local number="$1"
  local developer_id="$2"
  local tool="$3"
  local quantity="$4"
  local cost="$5"
  local timestamp="$6"
  local event_id

  event_id=$(printf '00000000-0000-4000-8000-%012d' "$number")
  post_event "{\"event_id\":\"${event_id}\",\"developer_id\":\"${developer_id}\",\"tool\":\"${tool}\",\"quantity\":${quantity},\"cost_usd\":${cost},\"timestamp\":\"${timestamp}\"}" 201
}

echo "=== populando eventos válidos para ${CURRENT_MONTH} e ${PREVIOUS_MONTH} ==="
event 1 dev-ADRIANO devin 10 100.0 "$PREVIOUS_TIMESTAMP"
event 2 dev-ADRIANO copilot 5 50.0 "$CURRENT_TIMESTAMP"
event 3 dev-ADRIANO bedrock 8 80.0 "${PREVIOUS_MONTH}-03T12:00:00Z"
event 4 dev-ADRIANO devin 12 120.0 "${PREVIOUS_MONTH}-04T13:00:00Z"
event 5 dev-ADRIANO copilot 15 150.0 "${PREVIOUS_MONTH}-05T14:00:00Z"

event 6 dev-MARIA bedrock 20 200.0 "$CURRENT_TIMESTAMP"
event 7 dev-MARIA copilot 25 250.0 "$CURRENT_TIMESTAMP"
event 8 dev-MARIA devin 30 300.0 "${PREVIOUS_MONTH}-08T17:00:00Z"
event 9 dev-MARIA copilot 35 350.0 "${PREVIOUS_MONTH}-09T18:00:00Z"
event 10 dev-MARIA bedrock 40 400.0 "${PREVIOUS_MONTH}-10T19:00:00Z"

event 11 dev-CARLOS copilot 45 450.0 "$CURRENT_TIMESTAMP"
event 12 dev-CARLOS devin 50 500.0 "$CURRENT_TIMESTAMP"
event 13 dev-CARLOS bedrock 55 550.0 "$CURRENT_TIMESTAMP"
event 14 dev-CARLOS copilot 60 600.0 "${PREVIOUS_MONTH}-14T23:00:00Z"
event 15 dev-CARLOS bedrock 65 650.0 "${PREVIOUS_MONTH}-15T00:00:00Z"

echo "=== enviando eventos inválidos (esperando HTTP 400) ==="
post_event "{\"event_id\":\"00000000-0000-4000-8000-000000000016\",\"developer_id\":\"dev-invalid\",\"tool\":\"tool-X\",\"quantity\":-5,\"cost_usd\":100.0,\"timestamp\":\"${CURRENT_TIMESTAMP}\"}" 400
post_event "{\"event_id\":\"invalid-id\",\"developer_id\":\"\",\"tool\":\"devin\",\"quantity\":10,\"cost_usd\":-50.0,\"timestamp\":\"${CURRENT_TIMESTAMP}\"}" 400
post_event "{\"event_id\":\"00000000-0000-4000-8000-000000000018\",\"developer_id\":\"dev-invalid\",\"tool\":\"bedrock\",\"quantity\":15,\"cost_usd\":75.0,\"timestamp\":\"2099-01-01T12:00:00Z\"}" 400
