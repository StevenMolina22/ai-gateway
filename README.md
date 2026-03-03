# AI Gateway

A lightweight AI gateway written in Go that proxies chat completion requests through a single OpenAI-compatible endpoint. Swap upstream providers (OpenAI, Anthropic, OpenRouter, Ollama, etc.) without changing your client code.

## Features

- **OpenAI-compatible API** — `POST /v1/chat/completions`
- **Multi-provider support** — OpenAI, Anthropic Claude, and any OpenAI-compatible backend (OpenRouter, Ollama)
- **Config-based provider selection** — set `PROVIDER_TYPE` to switch providers; no code changes needed
- **Normalized error envelope** — consistent error responses regardless of upstream
- **Bearer key auth** — multiple gateway keys supported
- **Retry with backoff** — automatic retries on 429/5xx upstream errors
- **In-process metrics** — request counts, latency percentiles, token usage at `/metrics`
- **Health checks** — `/healthz` (liveness) and `/readyz` (readiness with upstream probe)
- **Security** — no prompt content or API keys in logs

## Quick Start

```bash
# 1. Copy env and configure
cp .env.example .env
# Edit .env with your keys

# 2. Build and run
make build
./bin/gateway

# 3. Test it
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-gateway-key-1" \
  -d '{
    "model": "gpt-4",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Server listen port |
| `GATEWAY_KEYS` | *required* | Comma-separated list of allowed client API keys |
| `PROVIDER_TYPE` | `openai` | Provider adapter: `openai` or `anthropic` |
| `PROVIDER_API_KEY` | *required* | Upstream provider API key |
| `PROVIDER_BASE_URL` | *(auto)* | Upstream base URL (auto-detected from `PROVIDER_TYPE`) |
| `REQUEST_TIMEOUT_MS` | `30000` | Request timeout in milliseconds |
| `MAX_BODY_BYTES` | `1048576` | Max request body size (1 MB) |

`PROVIDER_BASE_URL` defaults to `https://api.openai.com` for `openai` and `https://api.anthropic.com` for `anthropic`. Override it to use OpenRouter (`https://openrouter.ai/api`), a local proxy, or any other compatible endpoint.

## Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/healthz` | No | Liveness probe |
| `GET` | `/readyz` | No | Readiness probe (checks upstream) |
| `GET` | `/metrics` | No | JSON metrics snapshot |
| `POST` | `/v1/chat/completions` | Yes | Chat completions (OpenAI-compatible) |

## Development

```bash
make test          # Run tests
make test-race     # Run tests with race detector
make test-v        # Run tests verbose
make build         # Build binary
make run           # Build and run
make clean         # Remove build artifacts
```

## Docker

```bash
make docker-build
make docker-run    # Uses .env file
```

## Smoke Tests

Against a running gateway:

```bash
GATEWAY_KEY=your-key ./scripts/smoke.sh
```

Or the Go integration tests (no running server needed):

```bash
go test ./test/ -v
```

## Project Structure

```
cmd/gateway/main.go           Entry point, provider selection
internal/
  config/                     Env config loader (PROVIDER_TYPE routing)
  types/                      Request, response, error types
  validation/                 Request validation
  http/handlers/              HTTP handlers
  http/middleware/             Auth, logger, recovery, metrics
  service/                    Service layer
  provider/                   Provider interface
  provider/openai/            OpenAI adapter (client, mapper, errors)
  provider/anthropic/         Anthropic adapter (client, mapper, errors)
  observability/              In-process metrics registry
test/                         End-to-end smoke tests
scripts/                      Shell scripts
```
