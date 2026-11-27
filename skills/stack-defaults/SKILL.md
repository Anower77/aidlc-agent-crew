---
name: stack-defaults
description: The default tech stack, folder layouts, and commands for a quick MVP with AI features. Architect picks from it. Engineers get it copied into docs/architecture.md. Change defaults here only.
---

# stack-defaults

Edit this file to change the stack of every future project.

## Defaults
### Backend (`api/`)
- Python 3.12, FastAPI, Pydantic v2
- Package manager: `uv`. Commit `uv.lock`.
- Database access: SQLAlchemy 2 (sync) and Alembic migrations
- Config: `pydantic-settings`
- Auth: argon2 password hashing (`pwdlib`), JWT (`PyJWT`)
- Tests: `pytest` and `httpx`. Lint and format: `ruff`
- Endpoints are plain `def`. Use `async def` only to call an async client (for example AI streaming).
- JSON field names: `snake_case`

### Web (`web/`)
- Next.js (App Router), React, TypeScript
- Package manager: `pnpm`. Commit `pnpm-lock.yaml`.
- Styling: Tailwind CSS
- Lint: ESLint. Types: `tsc --noEmit`
- Server components by default. Add `"use client"` only where a screen needs state or browser APIs.

### Mobile (`mobile/`)
- React Native with Expo (Expo Router), TypeScript, `pnpm`
- Only when the PRD platform lists `android` or `ios`.
- Token stored in `expo-secure-store`.
- Not part of `compose.yaml`. It calls the API URL from env.
- Android build: Expo EAS, internal distribution (APK).
- If Metro cannot resolve packages under pnpm, add `node-linker=hoisted` to `mobile/.npmrc`.

### Database
- `mvp` and `production`: PostgreSQL in Docker with a named volume.
- `prototype`: SQLite file, or browser storage when there is no backend.
- Models use portable column types, so API tests can run on SQLite.

### Containers
- Docker and Docker Compose. `compose.yaml` at the repo root. Details: `skills/docker-deploy`.
- Services: `db`, `api`, `web`.
- Add `caddy` (HTTPS) only when the user hosts on their own server. A managed host gives HTTPS itself.

### AI features (only when a requirement needs them)
- Call the AI provider from the backend only. Never from web or mobile.
- All AI code lives in `api/app/ai/`. Nothing else imports the provider SDK.
- The key comes from env. Set a timeout and a retry limit.
- Provider errors use the contract error format.
- Never log prompts or responses that can hold PII.
- The architect asks the user which provider and model (`skills/architecture-spec`).

## Layouts
### `api/`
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
    <feature>/           # one folder per feature
      router.py
      service.py
      schemas.py
      models.py
    ai/                  # only if AI features exist
  alembic/
  tests/
  pyproject.toml
  Dockerfile
  .env.example
  README.md
```
- Feature folders do not import each other. Shared code goes in `core/`.
- Every backend has `GET /health` returning `{"status": "ok"}`.

### `web/`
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

### `mobile/`
```
mobile/
  app/                   # Expo Router screens
  src/
    components/
    lib/                 # same sub-folders as web/src/lib
  package.json
  .env.example
```

## Commands
### Backend (run in `api/`)
- Install: `uv sync`
- Run: `uv run uvicorn app.main:app --reload`
- Test: `uv run pytest`
- Lint: `uv run ruff check .` and `uv run ruff format --check .`
- New migration: `uv run alembic revision --autogenerate -m "<message>"`
- Apply migrations: `uv run alembic upgrade head`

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
- web: `NEXT_PUBLIC_API_URL`
- mobile: `EXPO_PUBLIC_API_URL`

## When to change the defaults
- The user names another stack: use theirs. Record it in `docs/architecture.md` Decisions.
- No requirement needs an API: no `api/`, no database, no auth.
- PRD platform is `api-only`: no `web/`.
- PRD platform lists `android` or `ios`: add `mobile/`.
- Background jobs: use FastAPI `BackgroundTasks` first. Add Redis and a worker only if jobs must survive a restart or outlive a request. Name the R-ID.
- File uploads: a local Docker volume for `mvp`. Object storage only when more than one server runs.
- Anything not listed here: keep the default. Do not add a tool because it is popular.

## MUST
- Pick every layer from this file, or record why not.
- Copy the layout and commands you use into `docs/architecture.md`.

## NEVER
- Add a cache, queue, or extra service without an R-ID that needs it.
- Mix two tools for one job (no `npm` next to `pnpm`).
