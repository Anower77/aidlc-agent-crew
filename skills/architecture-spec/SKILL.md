---
name: architecture-spec
description: Template and decision checklist for docs/architecture.md and the project skeleton. Used by architect only.
---

# architecture-spec

Output: `docs/architecture.md` plus skeleton folders. Keep the whole document under ~150 lines.

## Template
```markdown
# Architecture: <product>

## 1. Stack
| Layer | Choice | Reason (1 line) |
|-------|--------|-----------------|
| Frontend | | |
| Backend | | |
| Database | | |
| Auth | | |

## 2. Repo layout
- Backend root: <folder, or none>
- Frontend root: <folder, or none>
<tree and layout rules>

## 3. Data model
| Entity | Fields (name: type) | Notes |
|--------|---------------------|-------|

## 4. Auth
- Method:
- Token/session lifetime:
- Where stored on client:
- Protected routes rule:

## 5. API conventions
- Base path / versioning:
- Error format (one shape):
- Pagination (only if needed):
- Contract file: contracts/api.md, or none

## 6. Logging
- Format: structured JSON, one line per entry
- Levels: debug, info, warn, error
- Every request log includes: request_id, method, path, status, duration_ms
- Never log: passwords, tokens, secrets, full PII

## 7. Config
- Source: environment variables, loaded and validated once at startup in internal/config; fail fast if a required var is missing
- Required vars: <list in .env.example>
- Secrets: never committed

## 8. Conventions
- Naming, lint/format tools, test tools (including e2e), branch/commit rules (brief)

## 9. Deployment (minimal)
- How to run locally, how to run in prod (one paragraph)
```

Engineers do not read this skill. Copy the layouts and layout rules below into section 2.

## Backend layout (fixed convention)
Each project or service gets one root folder. All other code lives under `internal/`.

```
<service-root>/
  cmd/ or main entry     # entrypoint only, wires things together
  internal/
    config/              # centralized config: load and validate env once
    logger/              # centralized logging: one logger, used everywhere
    auth/                # token/session logic, auth middleware
    <feature>/           # one folder per feature: handler, service, repository, model
    db/                  # connection, migrations
    httpx/               # shared HTTP helpers: error responses, request_id middleware, validation
  tests/                 # backend tests
  .env.example
  README.md
```

Rules:
- Nothing outside `internal/` except entrypoint, tests, config files, README.
- `config` and `logger` are the only places that read env vars or create loggers.
- Feature folders do not import each other. Shared code goes in `httpx/` or a small shared folder inside `internal/`.
- Adapt folder names to the chosen language idioms, but keep `internal/`, `config/`, `logger/`.

## Frontend layout (default, adapt to stack)
```
<app-root>/
  src/
    screens/             # one per design screen, named like the design file
    components/          # shared UI pieces
    navigation/
    api/                 # one client, one function per contract endpoint, named after it
    config/              # centralized config (API base URL etc.), read from env once
    logger/              # centralized client logging, no stray console.log
    auth/                # token storage, auth state
    utils/
  .env.example
```

## Monorepo root
```
docs/  design/  contracts/  handoffs/  tests/e2e/  <backend-root>/  <frontend-root>/
```

## Minimum decisions checklist
- [ ] Stack for each layer, one choice each
- [ ] Data model, entities only
- [ ] Auth method
- [ ] Error format
- [ ] Logging format
- [ ] Config and secrets rule
- [ ] Folder structure
- [ ] Lint/format and test tools
- [ ] How to run locally

## Keep it simple
- Default to a single backend service and a single database.
- If no requirement needs an API, set Backend, Database, and Auth to none and the backend root to none. Skip the backend skeleton and the contract.
- Add no cache, queue, or extra service unless a requirement demands it. If added, write the R-ID that justifies it.
- Prefer boring, well-known tools.

## Skeleton step
First design only: create folders, config stubs, `.env.example`, and README stubs. When a backend root exists, add `internal/config` and `internal/logger` stubs that load and log correctly. No feature code. Later designs add only what new requirements need.
