# Copilot Instructions for aws-sam-gin

Purpose: quick reference for Copilot sessions to understand how this repo is built, run, and organized.

1) Build, test, and related commands

- Run locally (Unix):
  - cp .env.example .env
  - (load env) and then: make run
- Run locally (Windows, PowerShell):
  - copy .env.example .env
  - $Env:DATABASE_DSN = "..."; make run

Makefile targets (preferred):
- make run         # go run ./cmd/server
- make test        # go test ./... (full suite)
- make build       # go build -o bin/server ./cmd/server
- make swagger     # generate swagger docs via swag (swag init)
- make build-GinFunction  # build bootstrap for AWS SAM (GOOS=linux)

Single-test examples:
- Run a single package: go test ./internal/router -v
- Run a single named test: go test ./internal/router -run ^TestMyCase$ -v

Tools / versions:
- Go: defined in go.mod (go 1.25.0)
- Swagger generator: github.com/swaggo/swag (used by make swagger)

2) High-level architecture

- Entry point: cmd/server/main.go — loads config and calls internal/app.Run.
- App lifecycle: internal/app — opens DB (internal/database), runs migrations, creates HTTP server and graceful shutdown.
- HTTP layer: internal/router builds a Gin engine, registers middleware and routes. Handlers live in internal/handler.
- Layers & wiring pattern (explicit DI): handler -> service -> repository -> model
  - Example wiring: handler.NewUser(service.NewUser(repository.NewUser(db)))
- Persistence: GORM (internal/database) with MySQL driver. If DATABASE_DSN is empty, Open returns nil and the app runs in DB-less mode (repository returns ErrDatabaseUnavailable).
- API surface & docs: Swagger source in docs/swagger.yaml and generated docs in docs. make swagger runs swag init to refresh docs.
- Serverless: template.yaml contains an AWS SAM resource (GinFunction). make build-GinFunction and the Makefile support building a bootstrap for Lambda.

3) Key repository conventions and patterns

- Layered architecture and constructor functions
  - Use the repository/service/handler constructors to assemble dependencies (no global singletons).
- DTOs (internal/dto) isolate HTTP request/response shapes from internal models (internal/model).
- Except for `/` and `/api/v1/health`, API responses use the unified `{code,msg,data}` envelope.
- API responses use camelCase JSON field names.
- Error handling mapping in handlers:
  - gorm.ErrRecordNotFound -> 404
  - duplicated-key errors -> 409 (handler code checks errors.Is against the duplicated key error)
  - repository.ErrDatabaseUnavailable -> 503
  - default -> 500
- Database optionality: database.Open returns nil when DATABASE_DSN is empty. Repositories detect nil DB and return repository.ErrDatabaseUnavailable. Handlers/services must handle that case.
- Soft deletes: model.User includes gorm.DeletedAt; Delete uses GORM delete semantics and List uses normal queries (so soft-deleted rows are excluded by GORM by default).
- Swagger annotations: handlers contain swag comments; use make swagger to regenerate docs (swag requires --parseInternal to include internal packages as done in Makefile).
- Build for Lambda: Makefile target build-GinFunction uses environment variable ARTIFACTS_DIR and cross-compiles (GOOS=linux). template.yaml expects the bootstrap artifact.

4) Useful file entry points for common tasks

- cmd/server/main.go — run/debug entrypoint
- internal/app/app.go — app lifecycle and graceful shutdown
- internal/router/router.go — route registration and middleware
- internal/database/mysql.go — DB open, ping, migration, and close
- docs/swagger.yaml — canonical API definitions

5) Other notes for assistant sessions

- Use the Makefile targets when possible (they encapsulate environment and flags).
- Respect the optional DB behavior: some tests and handlers assume DB may be nil.
- Go version is pinned in go.mod; prefer using that when suggesting toolchains.

---

If you'd like, I can add CI snippets (GitHub Actions) or an MCP server configuration for testing/deploy automation (e.g., SAM/Playwright). Would you like an MCP server configured for this project?