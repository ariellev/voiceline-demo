# Project

voiceline-demo — Go backend using the Gin framework.

## Commands

- `GOROOT="" go run ./cmd/voiceline-demo` — start server when GOROOT env var is stale.
- `GOROOT="" go run github.com/air-verse/air` — start with hot reload.
- `go test ./...` — run all tests.
- `go build ./cmd/voiceline-demo` — build the binary.
- `go test ./...` — run all tests.
- `swag init` — regenerate Swagger docs from annotations.
- `~/go/bin/swag init` — if swag isn't on PATH, use the full path.

## Project conventions

- Go 1.25.
- Use `gin.Default()` for the router.
- Routes in `main.go` unless they grow beyond a few; extract to `routes/` then.
- API docs via swaggo/gin-swagger. Annotate handlers with `@Summary`, `@Router`, etc.
- After changing annotations, run `swag init` to regenerate `docs/`.
