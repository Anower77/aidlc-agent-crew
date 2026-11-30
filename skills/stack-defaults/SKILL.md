---
name: stack-defaults
description: How to choose the backend stack (Django, FastAPI, or Go) from requirements, plus the tools, folder layouts, and commands for each. Architect recommends one and the user confirms. Engineers get the confirmed stack copied into docs/architecture.md. Change defaults here only.
---

# stack-defaults

Edit this file to change the stack of every future project.

No backend stack is the default for all projects. Choose from the requirements.

## Choose the backend

| | `django` | `fastapi` | `go` |
|---|---|---|---|
| Best for | Data-heavy business apps | AI and API-first services | High-traffic, concurrent, real-time apps |
| Examples | School or clinic management, CRM, inventory, CMS | AI assistant, document processing, integration API | Ride-sharing, dispatch, chat, live bidding, device telemetry |
| Strength | Built-in admin, auth, permissions, ORM, migrations | Python AI libraries, streaming, typed schemas, small codebase | Cheap concurrency, low latency, small deployable binary |
| Cost | Heavier for a small API; weaker fit for many live connections | Admin, auth, and permissions are assembled by hand | More code per feature; no built-in admin or auth |

### Signals
**`go`**
- 1,000 or more live connections at once (WebSocket, SSE)
- 500 or more requests per second, sustained
- Constant high-frequency writes, such as location updates
- Matching, dispatch, or fan-out with a latency limit under load

**`django`**
- Staff need a back office to manage records
- 10 or more related entities, mostly create, read, update, delete
- Several roles with different permissions per record type
- Accounts, content, approvals, or reports are most of the product

**`fastapi`**
- AI or data processing in Python is core to the product
- Mostly calls to external APIs, or streamed responses
- A small API with little or no back office

The numbers are starting thresholds, not benchmarks. Tune them from real projects.

### Rules, in order
1. The user named a stack: use it. If a requirement conflicts with it, say so once and ask.
2. Code already exists: keep its stack. Propose a switch only if it cannot meet a requirement.
3. Any `go` signal backed by a requirement or user answer: recommend `go`.
4. Otherwise, two or more `django` signals: recommend `django`. If Python AI work is also core, keep `django` and put the AI code in `api/ai/`.
5. Otherwise: recommend `fastapi`.

- Judge load by what the requirements say the product must reach, not by its category or by hope. A ride-sharing demo for one campus may not need `go`; say so.
- Changing backend language later is a rewrite. If a higher target is planned, weigh its load now.
- Team experience can outweigh a weak signal. Name that trade-off.
- One backend per project. A second service needs an R-ID the first stack cannot meet, and user confirmation.
- Speed comes from the database and design too. Never claim a language alone meets a load target.

## Confirm with the user
Always confirm before writing design files. Ask one question:
- Recommended stack first, marked as recommended
- 1 or 2 other realistic options
- Per option: why it fits or not (cite R-IDs or answers) and what is given up

Skip only when there is no backend, or the stack is already confirmed in `docs/architecture.md` and no requirement or target changed it.

## Common to all stacks
- JSON field names: `snake_case`
- Every backend has `GET /health` returning `{"status": "ok"}`.
- Passwords: argon2id
- One place reads env. One place creates the logger.
- Feature folders do not import each other. Shared code goes in the shared folder. Exception: a `django` model may point to another app's model by its string label.
- Pin versions. Use the latest stable release that all chosen packages support. Commit the lock file.

## Backend: `django` (`api/`)
- Python 3.12 or later, Django, Django REST Framework
- Package manager: `uv`. Commit `uv.lock`.
- Database: Django ORM and Django migrations
- Config: `django-environ`
- Auth: `django.contrib.auth` with the Argon2 hasher. Web: session cookie with CSRF, web and API on the same site. Mobile: `djangorestframework-simplejwt`.
- Back office: Django admin, staff only. Never the end-user UI.
- Server: `gunicorn`; `whitenoise` for admin static files. In-memory state needs one worker process.
- Live updates: polling. If WebSockets are required, revisit the stack choice.
- Tests: `pytest` and `pytest-django`. Lint and format: `ruff`

```
api/
  config/                # settings.py (only place that reads env), urls.py, wsgi.py
  apps/
    core/                # logging, permissions, contract error format
    <feature>/           # models.py, serializers.py, services.py, views.py, urls.py, admin.py, migrations/
  ai/                    # only if AI features exist
  tests/
  manage.py
  pyproject.toml
  Dockerfile
  .env.example
  README.md
```

## Backend: `fastapi` (`api/`)
- Python 3.12 or later, FastAPI, Pydantic v2
- Package manager: `uv`. Commit `uv.lock`.
- Database: SQLAlchemy 2 (sync) and Alembic migrations
- Config: `pydantic-settings`
- Auth: `pwdlib` (argon2), JWT (`PyJWT`)
- Tests: `pytest` and `httpx`. Lint and format: `ruff`
- Endpoints are plain `def`. Use `async def` only to call an async client (for example AI streaming).

```
api/
  app/
    main.py              # creates the app, includes routers
    core/
      config.py          # only place that reads env
      logging.py         # only place that creates a logger
      security.py        # hashing, tokens, auth dependency
      errors.py          # contract error format, exception handlers
    db/
      session.py         # engine and session
      base.py            # declarative base
    <feature>/           # router.py, service.py, schemas.py, models.py
    ai/                  # only if AI features exist
  alembic/
  tests/
  pyproject.toml
  Dockerfile
  .env.example
  README.md
```

## Backend: `go` (`api/`)
- Go (latest stable), Echo v5 (`github.com/labstack/echo/v5`). Handlers take `*echo.Context`; do not copy v4 examples.
- No built-in admin: staff screens are routes in `web/`.
- Modules: commit `go.mod` and `go.sum`
- Database: PostgreSQL, `pgx/v5` pool (`pgxpool`)
- Queries: `sqlc` with `sql_package: "pgx/v5"`. Never edit generated code.
- Migrations: `golang-migrate`. `sqlc` reads the same `migrations/` folder.
- Config: standard library, read in one package
- Logging: `log/slog`
- Validation: `go-playground/validator`
- Auth: `alexedwards/argon2id`, JWT (`golang-jwt/jwt/v5`)
- WebSocket (only if required): `coder/websocket`
- Tests: `testing` and `httptest`; database tests use real PostgreSQL in Docker. Lint: `golangci-lint`, `gofmt`
- Every database and network call takes a `context` with a timeout.
- No unbounded goroutines or channels. Shut down gracefully.

```
api/
  cmd/api/main.go        # wiring and shutdown
  internal/
    config/              # only place that reads env
    logging/             # only place that creates a logger
    auth/                # hashing, tokens, middleware
    httpx/               # contract error format, error handler
    db/
      queries/           # .sql files
      gen/               # sqlc output
    <feature>/           # handler.go, service.go, types.go
    ai/                  # only if AI features exist
  migrations/            # NNNNNN_name.up.sql and .down.sql
  sqlc.yaml
  go.mod
  Dockerfile
  .env.example
  README.md
```

## Web (`web/`), all stacks
- Next.js (App Router), React, TypeScript
- Package manager: `pnpm`. Commit `pnpm-lock.yaml`.
- Styling: Tailwind CSS
- Lint: ESLint. Types: `tsc --noEmit`
- Server components by default. Add `"use client"` only where a screen needs state or browser APIs.

```
web/
  src/
    app/                 # routes, one route per design screen
    components/
    lib/
      api/               # one client, one function per contract endpoint; types.ts mirrors the contract
      config.ts          # only place that reads env
      logger.ts          # only place that logs
      auth/
  public/
  next.config.ts         # output: "standalone"
  package.json
  Dockerfile
  .env.example
```

## Mobile (`mobile/`)
- React Native with Expo (Expo Router), TypeScript, `pnpm`
- Styling: NativeWind (Tailwind utility classes)
- Only when the PRD platform lists `android` or `ios`.
- Token stored in `expo-secure-store`.
- Not part of `compose.yaml`. It calls the API URL from env.
- Android build: Expo EAS, internal distribution (APK).
- If Metro cannot resolve packages under pnpm, add `node-linker=hoisted` to `mobile/.npmrc`.

```
mobile/
  app/                   # Expo Router screens
  src/
    components/
    lib/                 # same sub-folders as web/src/lib
  package.json
  .env.example
```

## Database
- `mvp` and `production`: PostgreSQL in Docker with a named volume.
- `prototype`: `django` and `fastapi` use SQLite; `go` uses PostgreSQL (`sqlc` queries are written for one engine). Browser storage when there is no backend.
- `django` and `fastapi` models use portable column types, so API tests can run on SQLite. If a requirement needs a PostgreSQL feature, test on PostgreSQL.
- PostGIS only when an R-ID needs location queries.
- `pgvector` only when an R-ID needs vector embeddings or RAG retrieval. In SQLite (`prototype`), use `sqlite-vec` or in-memory cosine similarity.

## Containers
- Docker and Docker Compose. `compose.yaml` at the repo root. Details: `skills/docker-deploy`.
- Services: `db`, `api`, `web`.
- Migrations run before `api` serves requests.
- Add `caddy` (HTTPS) only when the user hosts on their own server. A managed host gives HTTPS itself.

## AI features (only when a requirement needs them)
- Call the AI provider from the backend only. Never from web or mobile.
- All AI code lives in the stack's `ai` folder. Nothing else imports the provider SDK.
- The key comes from env. Set a timeout and a retry limit.
- Document ingestion and vector indexing: run via a CLI script or on startup. Never ingest bulk documents inside a live chat request handler.
- Provider errors use the contract error format.
- Never log prompts or responses that can hold PII.
- The architect asks the user which provider and model (`skills/architecture-spec`).

## Commands
### `django` (run in `api/`)
- Install: `uv sync`
- Run: `uv run python manage.py runserver`
- Test: `uv run pytest`
- Lint: `uv run ruff check .` and `uv run ruff format --check .`
- New migration: `uv run python manage.py makemigrations`
- Apply migrations: `uv run python manage.py migrate`

### `fastapi` (run in `api/`)
- Install: `uv sync`
- Run: `uv run uvicorn app.main:app --reload`
- Test: `uv run pytest`
- Lint: `uv run ruff check .` and `uv run ruff format --check .`
- New migration: `uv run alembic revision --autogenerate -m "<message>"`
- Apply migrations: `uv run alembic upgrade head`

### `go` (run in `api/`)
- Install: `go mod download`
- Generate queries: `sqlc generate`
- Run: `go run ./cmd/api`
- Test: `go test -race ./...`
- Lint: `golangci-lint run` and `gofmt -l .` (must print nothing)
- Build: `go build ./...`
- New migration: `migrate create -ext sql -dir migrations -seq <name>`
- Apply migrations: `migrate -path migrations -database "$DATABASE_URL" up`

### Web (run in `web/`)
- Install: `pnpm install`
- Run: `pnpm dev`
- Lint: `pnpm lint`
- Types: `pnpm exec tsc --noEmit`
- Build: `pnpm build`

### Mobile (run in `mobile/`)
- Install: `pnpm install`
- Run: `pnpm expo start`
- Lint: `pnpm lint`
- Types: `pnpm exec tsc --noEmit`

### Whole stack (run at the repo root)
- Start: `docker compose up --build -d`
- Stop: `docker compose down`
- End-to-end tests (run in `tests/e2e/`): `pnpm exec playwright test`

## Env variable names
- api: `DATABASE_URL`, `SECRET_KEY`, `CORS_ORIGINS`
- api, `django` only: `ALLOWED_HOSTS`, `CSRF_TRUSTED_ORIGINS`
- web: `NEXT_PUBLIC_API_URL`
- mobile: `EXPO_PUBLIC_API_URL`

## Other changes to the defaults
- No requirement needs an API: no `api/`, no database, no auth.
- PRD platform is `api-only`: no `web/`.
- PRD platform lists `android` or `ios`: add `mobile/`.
- Background jobs, first choice: `fastapi` uses `BackgroundTasks`; `go` uses a bounded worker pool; `django` runs short work in the request. Add Redis and a worker only if jobs must survive a restart or run outside a request. Name the R-ID.
- Redis for live shared state (for example driver positions) or several API instances: name the R-ID.
- `production` with a load target: add a load test that proves it.
- File uploads: a local Docker volume for `mvp`. Object storage only when more than one server runs.
- Anything not listed here: keep the default. Do not add a tool because it is popular.

## MUST
- Get the user's confirmation of the backend stack.
- Pick every layer from this file, or record why not.
- Copy only the confirmed stack's layout and commands into `docs/architecture.md`.

## NEVER
- Pick a stack because it is listed first, familiar, or popular.
- Add a cache, queue, or extra service without an R-ID that needs it.
- Mix two tools for one job (no `npm` next to `pnpm`).
