# API

Copy `.env.example` to `.env` and set `OPENROUTER_API_KEY`.

- Install: `go mod download`
- Generate queries: `sqlc generate`
- Run: `go run ./cmd/api`
- Test: `go test -race ./...`
- Lint: `golangci-lint run` and `gofmt -l .`
- Build: `go build ./...`

`go run ./cmd/api` applies migrations, seeds the example shop once, and serves `GET /health`. Delete the SQLite file to seed again.
