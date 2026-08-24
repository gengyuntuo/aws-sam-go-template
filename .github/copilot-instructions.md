# Copilot Instructions for aws-sam-gin

Quick reference for working in this repository.

## Build, test, and lint

- Local run:
  - `cp .env.example .env`
  - `set -a && . ./.env && set +a`
  - `make run`
- Full test suite: `make test` or `go test ./...`
- Single package test: `go test ./internal/router -v`
- Single test: `go test ./internal/router -run '^TestSwaggerDocument$' -v`
- Build binary: `make build`
- Generate Swagger: `make swagger`
- Build Lambda bootstrap: `make build-GinFunction`
- Repo hooks:
  - `make install-hooks`
  - `make hooks`
  - pre-commit runs `gofmt -s -w .` and `go vet ./...`
  - pre-push runs `go test ./...`
- Go version is pinned in `go.mod` (`go 1.25.0`).

## High-level architecture

- `cmd/server/main.go` loads config, sets Gin mode, builds the zap logger, and starts the HTTP app.
- `internal/config` loads env vars and auto-reads `.env` via `godotenv`.
- `internal/app` opens the DB, runs migrations, wires the router, and handles graceful shutdown.
- `internal/router` creates the Gin engine, installs request logging and recovery middleware, exposes `/`, optional `/swagger/*any`, and `/api/v1`.
- `internal/handler` contains HTTP handlers; `service -> repository -> model` is the core business/data flow.
- `internal/database` uses GORM/PostgreSQL and supports DB-less mode when `DATABASE_DSN` is empty.
- `internal/logging` centralizes zap setup: Console in non-release modes, JSON in release.
- `cmd/sms-downlink-handler`, `cmd/sms-uplink-handler`, and `cmd/dlq-handler` are separate AWS Lambda entrypoints for the SMS downlink queue, SMS uplink queue, and the shared dead-letter queues respectively; they reuse the generic processor in `internal/lambda/sqs`.
- SMS send APIs persist requests in DynamoDB, enqueue sanitized messages to the downlink SQS queue, and the downlink Lambda invokes the provider before updating DynamoDB.
- `docs/` contains generated Swagger output; `mkdocs.yml` drives the GitHub Pages docs site.

## Key conventions

- Keep constructor-based wiring; avoid globals for services, repositories, handlers, or middleware dependencies.
- API responses use the unified `Response[T]` envelope from `internal/dto/response.go`.
- Root and health endpoints are the only exceptions to the unified envelope rule.
- JSON field names in API payloads are camelCase.
- For Swagger, use the doc-only aliases in `internal/dto/response.go` when needed to keep `data` strongly typed in docs.
- Handler error mapping is consistent:
  - `gorm.ErrRecordNotFound` -> 404
  - duplicated key -> 409
  - `repository.ErrDatabaseUnavailable` -> 503
  - default -> 500
- `DATABASE_DSN` empty means DB-less mode; repository methods should return `ErrDatabaseUnavailable` instead of assuming a connection exists.
- Swagger annotations live in handlers; regenerate with `make swagger` after changing them.
- Local compose services use `.env` and `*_DOCKER` env vars for in-container addresses.
- Use the existing zap helper/middleware instead of adding new logging paths.
