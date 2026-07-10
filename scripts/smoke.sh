#!/usr/bin/env bash
set -euo pipefail

# Smoke test script for Gopher Gateway.
# Requires the gateway to be running on $BASE_URL (default: http://localhost:8080)
# and GATEWAY_KEY to be set.

BASE_URL="${BASE_URL:-http://localhost:8080}"
KEY="${GATEWAY_KEY:-}"
PASS=0
FAIL=0

if [ -z "$KEY" ]; then
  echo "ERROR: GATEWAY_KEY env var is required"
  exit 1
fi

check() {
  local name="$1"
  local expected_status="$2"
  local actual_status="$3"

  if [ "$actual_status" -eq "$expected_status" ]; then
    echo "PASS  $name (status=$actual_status)"
    PASS=$((PASS + 1))
  else
    echo "FAIL  $name (expected=$expected_status, got=$actual_status)"
    FAIL=$((FAIL + 1))
  fi
}

echo "=== Gopher Gateway Smoke Tests ==="
echo "Target: $BASE_URL"
echo ""

# 1. Liveness
status=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/healthz")
check "GET /healthz" 200 "$status"

# 2. Readiness
status=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/readyz")
check "GET /readyz" 200 "$status"

# 3. Metrics
status=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/metrics")
check "GET /metrics" 200 "$status"

# 4. Auth failure
status=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer wrong-key" \
  -d '{"model":"gpt-4","messages":[{"role":"user","content":"hi"}]}')
check "POST /v1/chat/completions (bad key)" 401 "$status"

# 5. Validation error
status=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $KEY" \
  -d '{"model":"","messages":[]}')
check "POST /v1/chat/completions (invalid body)" 400 "$status"

# 6. Successful chat completion
status=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $KEY" \
  -d '{"model":"openai/gpt-4o-mini","messages":[{"role":"user","content":"Say hello in one word"}]}')
check "POST /v1/chat/completions (success)" 200 "$status"

# 7. 404 catch-all
status=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/nonexistent")
check "GET /nonexistent (404)" 404 "$status"

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="

if [ "$FAIL" -gt 0 ]; then
  exit 1
fi
