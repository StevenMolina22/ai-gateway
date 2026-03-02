#!/usr/bin/env bash
# Quick chat request against the local AI gateway using a free OpenRouter model.
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
GATEWAY_KEY="${GATEWAY_KEY:-your-gateway-key-1}"
MODEL="${MODEL:-stepfun/step-3.5-flash:free}"
PROMPT="${1:-Hello, what can you do?}"

curl -s -X POST "${BASE_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${GATEWAY_KEY}" \
  -d "{
    \"model\": \"${MODEL}\",
    \"messages\": [
      {\"role\": \"user\", \"content\": \"${PROMPT}\"}
    ],
    \"temperature\": 0.7,
    \"max_tokens\": 256
  }" | jq .
