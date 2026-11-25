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
<tree>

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
- Contract file: contracts/api.md

## 6. Logging
- Format: structured JSON, one line per entry
- Levels: debug, info, warn, error
- Every request log includes: request_id, method, path, status, duration_ms
- Never log: passwords, tokens, secrets, full PII

## 7. Config
- Source: environment variables, loaded once in internal/config
- Required vars: <list in .env.example>
- Secrets: never committed

## 8. Conventions
- Naming, lint/format tools, branch/commit rules (brief)

## 9. Deployment (minimal)
- How to run locally, how to run in prod (one paragraph)
```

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
    screens/             # one per design screen
    components/          # shared UI pieces
    navigation/
    api/                 # one client, one function per contract endpoint
    config/              # centralized config (API base URL etc.)
    logger/              # centralized client logging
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
- [ ] Lint/format tool
- [ ] How to run locally

## Keep it simple
- Default to a single backend service and a single database.
- Add no cache, queue, or extra service unless a requirement demands it. If added, write the R-ID that justifies it.
- Prefer boring, well-known tools.

## Skeleton step
Create folders, config stubs, `.env.example`, `internal/config` and `internal/logger` stubs that load and log correctly, and README stubs. No feature code.
