# Repository Guide For Agents

## Scope

- This file is for coding agents working in `gopher-gateway`.
- The repository is a small Go service that exposes an OpenAI-compatible `POST /v1/chat/completions` endpoint.
- Main entrypoint: `cmd/gateway/main.go`.
- Core packages live under `internal/`.
- There was no existing `AGENTS.md` in this repository when this file was created.

## Rule Files

- No `.cursorrules` file was found.
- No files were found under `.cursor/rules/`.
- No `.github/copilot-instructions.md` file was found.
- If any of those files are added later, treat them as higher-priority repo instructions and update this file.

## Toolchain And Environment

- Go version is declared in `go.mod` as `go 1.25.6`.
- The app reads configuration from environment variables and optionally from `.env` via `godotenv`.
- Default local port is `8080`.
- Important env vars: `GATEWAY_KEYS`, `PROVIDER_TYPE`, `PROVIDER_API_KEY`, `PROVIDER_BASE_URL`, `REQUEST_TIMEOUT_MS`, `MAX_BODY_BYTES`.

## High-Value Commands

- Build binary: `make build`
- Run locally after build: `make run`
- Clean build artifacts: `make clean`
- Build Docker image: `make docker-build`
- Run Docker image with local env file: `make docker-run`
- Run smoke shell script against a running server: `make smoke`

## Test Commands

- Run full test suite: `make test`
- Run verbose tests: `make test-v`
- Run race-enabled tests: `make test-race`
- Direct equivalent of default test target: `go test ./... -count=1 -timeout=120s`
- Run a single package: `go test ./internal/provider/openai -count=1 -v`
- Run a single test by name: `go test ./internal/provider/openai -run '^TestClient_Success$' -count=1 -v`
- Run a subset by regex: `go test ./test -run 'TestSmoke_(Liveness|Readiness)' -count=1 -v`
- Run handler tests only: `go test ./internal/http/handlers -count=1 -v`
- Run middleware tests only: `go test ./internal/http/middleware -count=1 -v`

## Single-Test Guidance

- Prefer `go test <package> -run '^ExactTestName$' -count=1 -v` for one test.
- Keep the package path narrow; do not run `./...` when debugging one failing test.
- Use `-count=1` to avoid cached results.
- Add `-race` only when chasing concurrency or shared-state issues because it is slower.
- End-to-end smoke tests live in `./test`; provider unit tests live under `internal/provider/...`.

## Lint And Formatting

- There is no dedicated `make lint` target in this repository.
- Use `gofmt -w` on changed Go files.
- Use `go vet ./...` as the baseline static check.
- If you add imports or reshuffle code, keep files compatible with `gofmt` and normal Go import ordering.
- Do not introduce a new formatter or linter config unless the user asks.

## Manual Verification

- Local chat smoke request: `./scripts/chat.sh 'Hello'`
- Shell smoke test against running gateway: `GATEWAY_KEY=your-key ./scripts/smoke.sh`
- Readiness depends on an upstream probe, so local verification may need valid provider config.
- The Go smoke tests in `./test` do not require a separately running gateway process.

## Repository Layout

- `cmd/gateway/`: app bootstrap, Fiber setup, provider selection, middleware wiring.
- `internal/config/`: environment loading and validation.
- `internal/http/handlers/`: HTTP handlers for chat, health, and metrics.
- `internal/http/middleware/`: auth, logger, recovery, metrics middleware.
- `internal/service/`: service-layer interfaces and orchestration.
- `internal/provider/`: provider abstraction and provider-specific adapters.
- `internal/types/`: normalized request, response, and error types.
- `internal/validation/`: request validation before provider calls.
- `test/`: end-to-end smoke tests using in-memory app wiring.

## Coding Style

- Follow standard Go style first; this codebase is conventional and intentionally simple.
- Let `gofmt` drive whitespace, indentation, and alignment.
- Use tabs as emitted by `gofmt`; do not hand-align code.
- Keep functions small and linear, especially in handlers and middleware.
- Favor explicit control flow over clever abstractions.
- Preserve the current package structure; add new files to existing packages unless a new package is clearly justified.

## Imports

- Group imports as: standard library, blank line, then non-stdlib imports.
- In the non-stdlib group, current files mix third-party and local module imports together; follow that existing convention.
- Keep imports sorted the way `gofmt` expects.
- Remove unused imports immediately.
- Avoid alias imports unless there is a real name collision or readability gain.

## Types And Interfaces

- Use concrete structs by default and define interfaces at the point of use.
- Keep interfaces small; the repo uses single-method interfaces like `provider.Provider` and `service.ChatService`.
- Use pointer receivers when a type has state or to match existing constructors.
- Return typed gateway errors as `*types.GatewayError` where the rest of the code does so.
- Optional JSON request fields are represented as pointers, for example `*float64` and `*int`; keep that pattern.
- JSON field names should stay OpenAI-compatible unless a user explicitly requests an API change.

## Naming

- Exported constructors use `NewX` naming, for example `NewClient`, `NewChatHandler`, `NewChatService`.
- Package-level constants are lowerCamel or mixedCaps in the usual Go style, for example `maxRetries` and `chatEndpointPath`.
- Keep package names short, lowercase, and singular when possible.
- Use descriptive method names like `CreateChatCompletion`, `Readiness`, and `Snapshot`.
- Test names follow `TestType_Behavior`; continue that pattern.

## Error Handling

- Normalize client-facing failures through `types.GatewayError` constructors in `internal/types/errors.go`.
- In HTTP handlers and middleware, return JSON error envelopes with `request_id` whenever available.
- For provider HTTP errors, map upstream status codes through provider-specific `MapHTTPError` helpers.
- Prefer safe, user-facing error messages; do not leak raw provider internals unless already sanitized.
- Log operational failures with `slog`, but never log API keys, Authorization headers, or prompt bodies.
- Recovery middleware already converts panics into a 500 envelope; do not rely on panic for control flow.

## Logging And Security

- Structured logging uses `log/slog` with JSON output.
- Keep log fields machine-friendly: short keys, primitive values, no giant blobs.
- Preserve the existing rule that secrets and prompt content are not logged.
- If configuration is logged, redact secrets the way `config.LogRedacted` does.
- Avoid adding debug logs that expose upstream payloads unless explicitly requested and scrubbed.

## HTTP And Handler Conventions

- Handler flow is typically parse body, validate, call service, then return response.
- Read `requestid` from Fiber locals when returning error envelopes.
- Use Fiber status helpers through the normalized gateway error HTTP status.
- Keep endpoint behavior OpenAI-compatible at the gateway boundary.
- Maintain unauthenticated `healthz`, `readyz`, and `metrics` endpoints.

## Provider Conventions

- Provider adapters implement `provider.Provider` and handle request/response mapping internally.
- Keep provider-specific request and response structs inside the provider package.
- Retry logic belongs in provider clients, not handlers.
- Retry only for explicitly retryable upstream failures; return immediately for non-retryable cases.
- Record metrics from provider clients when metrics are available.
- Keep provider-specific header handling isolated, for example Bearer auth for OpenAI-compatible APIs and `x-api-key` for Anthropic.

## Validation Conventions

- Request validation lives in `internal/validation`, not in handlers beyond body parsing.
- Return the first validation error found; that is the current behavior.
- Include precise `param` values like `model` or `messages[0].content`.
- Keep validation messages explicit and user-facing.

## Testing Conventions

- Use the standard `testing` package.
- Unit tests use `httptest.NewServer` for upstream mocks and `fiber.App.Test` for handler and middleware tests.
- Prefer deterministic tests with inline fake responses over live network calls.
- When asserting failures, check both HTTP status and normalized gateway error codes where relevant.
- Preserve current test naming and avoid overly abstract helper layers.
- If you add behavior to a handler, middleware, mapper, or provider, add or update tests in the same area.

## Change Strategy For Agents

- Keep changes minimal and local.
- Do not refactor unrelated packages while making a targeted fix.
- If you touch request or response contracts, inspect handlers, validation, provider mappers, and tests together.
- If you touch config loading, update `.env.example` and any affected docs when appropriate.
- After code changes, prefer running the narrowest relevant tests first, then broader suite checks.

## Good Defaults

- For a small code edit: run `gofmt -w` on touched files and the narrowest relevant `go test` command.
- For handler or middleware changes: run tests in `./internal/http/...` and usually `./test`.
- For provider changes: run that provider package tests and then `go test ./... -count=1 -timeout=120s`.
- For repo-wide confidence: run `go vet ./...` and `make test`.
