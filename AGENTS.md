# Repository Guidelines

## Project Structure & Module Organization

This is a Go Gin boilerplate module named `go-gin-boilerplate`. The application entry point is `cmd/server/main.go`, which starts the Gin HTTP server on port `8080`. Route registration lives in `internal/api/router.go`, with versioned handlers under `internal/api/v1/`. Business logic belongs in `internal/service/`, persistence access in `internal/repository/`, and data structs in `internal/model/`. Shared packages that may be imported across the project live in `pkg/`, such as `pkg/database` and `pkg/response`. Runtime configuration is stored in `config/config.yaml`.

## Build, Test, and Development Commands

- `go run ./cmd/server`: run the API server locally.
- `go build -o server ./cmd/server`: build the server binary.
- `go test ./...`: run all package tests.
- `go fmt ./...`: format Go source files before committing.
- `go mod tidy`: clean module requirements after dependency changes.

The service expects MySQL connection settings like `config/config.yaml`; avoid committing real production credentials.

## Coding Style & Naming Conventions

Use standard Go formatting with tabs via `gofmt`/`go fmt`. Keep packages small and named for their role, for example `service`, `repository`, or `response`. Export only APIs needed by other packages, and prefer constructor functions such as `NewUserService` and `NewUserHandler` for wiring dependencies. HTTP handlers should stay thin: parse request data, call services, and return responses through `pkg/response`.

## Testing Guidelines

Place tests beside the package they cover using Go’s `*_test.go` naming convention. Name tests after behavior, for example `TestUserServiceGetUserByID`. Prefer table-driven tests for validation and branch-heavy logic. Add focused unit tests for service and repository behavior, and use handler tests with `httptest` when changing routes or response formats. Run `go test ./...` before opening a pull request.

## Commit & Pull Request Guidelines

Current history only contains an initial commit, so use clear, imperative commit messages such as `Add user repository tests` or `Handle invalid user IDs`. Pull requests should include a short summary, testing performed, related issue links if any, and API examples or screenshots when behavior changes. Keep PRs scoped to one logical change and call out configuration or database assumptions explicitly.

## Agent-Specific Instructions

Before editing, check whether generated files or local binaries already exist and avoid overwriting user work. Keep changes aligned with the existing Gin service/repository structure unless the task explicitly asks for a broader refactor.
