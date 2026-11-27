---
name: docker-deploy
description: How to write Dockerfiles, compose.yaml, and deploy steps for the default stack so the app starts with one command. Used by devops-engineer only.
---

# docker-deploy

Output: `Dockerfile` and `.dockerignore` in `api/` and `web/`, `compose.yaml` and `.env.example` at the repo root, `docs/deploy.md`. Mobile is not containerized.

## Steps
### 1. Read
- `docs/architecture.md`: roots, ports, env vars, commands, hosting answer.
- The `.env.example` of each root.

### 2. Write the api Dockerfile
- Base: `python:3.12-slim`.
- Copy `uv` from the `ghcr.io/astral-sh/uv` image. Install with `uv sync --frozen --no-dev`.
- Copy `pyproject.toml` and `uv.lock` first, then the code, so layers cache.
- Run as a non-root user. Expose 8000.

### 3. Write the web Dockerfile
- Multi-stage: install, build, run. Base: current Node LTS, major version pinned, `-alpine`.
- `next.config.ts` must have `output: "standalone"`. If it does not, send a handoff to frontend-engineer.
- Run with `node server.js` and set `HOSTNAME=0.0.0.0`.
- `NEXT_PUBLIC_API_URL` is baked in at build time. Pass it as a build arg from compose.
- Run as a non-root user. Expose 3000.

### 4. Write `.dockerignore`
- `node_modules`, `.next`, `.venv`, `__pycache__`, `.env`, `.git`, `tests`

### 5. Write `compose.yaml`
- `db`: `postgres` with a pinned major version, a named volume, a `pg_isready` healthcheck, no published port.
- `api`: build `./api`, `env_file`, `depends_on` db with `condition: service_healthy`, healthcheck on `/health`.
  - Command: `sh -c "alembic upgrade head && uvicorn app.main:app --host 0.0.0.0 --port 8000"`
- `web`: build `./web` with the build arg, `depends_on` api healthy.
- `caddy` (own server only): ports 80 and 443, `Caddyfile` sends the domain to `web` and `/api/*` to `api`, a volume for certificates.
- `restart: unless-stopped` on every service.
- Every secret comes from `.env`. Compose holds no secret values.

### 6. Write the root `.env.example`
- Every variable compose needs, with placeholder values like `change-me`.

### 7. Write `docs/deploy.md`
- Sections: Run locally, Deploy, HTTPS, Backup and restore, Update, Roll back, Logs.
- Each section is a short list of copy-paste commands. No Docker tutorial.
- Backup: `docker compose exec db pg_dump -U <user> <db> > backup.sql`. Restore: the matching `psql` command.
- Deploy: follow the hosting answer in `docs/architecture.md` (managed host or own server).
- Target `production`: add a daily backup cron line and a restore test.

### 8. Verify
- `docker compose config` passes.
- `docker compose up --build -d`. Wait until every service is healthy.
- `curl` the api `/health` and the web root. Both return 200.
- `docker compose down`.
- If you cannot run Docker here: write `NOT VERIFIED` in the RESULT summary and at the top of `docs/deploy.md`. List the commands above for the user.

## Healthcheck notes
- `python:slim` has no `curl`. Use `python -c "import urllib.request; urllib.request.urlopen('http://localhost:8000/health')"`.
- Alpine has `wget`. Use `wget -qO- http://localhost:3000`.

## MUST
- Use only the ports, env vars, and commands in `docs/architecture.md`.
- Pin every image tag to a version.
- Run every container as non-root.
- Mark anything you could not run as `NOT VERIFIED`.

## NEVER
- Deploy, log in to a cloud account, or spend money. Write the steps. The user runs them.
- Put secrets in a Dockerfile, in compose, or in an image.
- Publish the db port to the internet. Local dev may bind it to `127.0.0.1` only.
- Use the `latest` tag.
- Edit application code. A code problem is a handoff.
