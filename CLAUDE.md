# Project

voiceline-demo — Go backend using the Gin framework.

## Commands

- `go run main.go` — start the server on port 9090.
- `GOROOT="" go run main.go` — start server when GOROOT env var is stale.
- `go build` — build the binary.
- `go test ./...` — run all tests.
- `swag init` — regenerate Swagger docs from annotations.
- `~/go/bin/swag init` — if swag isn't on PATH, use the full path.

## Project conventions

- Go 1.20.
- Use `gin.Default()` for the router.
- Routes in `main.go` unless they grow beyond a few; extract to `routes/` then.
- API docs via swaggo/gin-swagger. Annotate handlers with `@Summary`, `@Router`, etc.
- After changing annotations, run `swag init` to regenerate `docs/`.
