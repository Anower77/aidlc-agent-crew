# API

Copy `.env.example` to `.env` and set `OPENROUTER_API_KEY`.

- Install: `go mod download`
- Generate queries: `sqlc generate`
- Run: `go run ./cmd/api`
- Test: `go test -race ./...`
- Lint: `golangci-lint run` and `gofmt -l .`
- Build: `go build ./...`

The current `main` loads config and exits. The server arrives with task T-01.
