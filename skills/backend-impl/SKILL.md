---
name: backend-impl
description: Step-by-step rules for backend tasks, following the architecture layout and the API contract. Used by backend-engineer only.
---

# backend-impl

Examples use the default stack (FastAPI). If `docs/architecture.md` names another stack, use its folders and commands and keep the same rules.

## Steps
### 1. Read
- Set your task `in-progress`.
- Read `docs/architecture.md`: layout, commands, error format, logging.
- Read only your task's endpoints in `contracts/api.md`.
- If your endpoint calls AI, read the Backend integration interface in `contracts/ai.md`.

### 2. Plan the files
- Task title has `Foundation`: build `core/config.py`, `core/logging.py`, `core/errors.py`, `core/security.py`, `db/session.py`, and `GET /health`.
- Every task: one folder per feature with `router.py`, `service.py`, `schemas.py`, `models.py`.

### 3. Build in this order
- Models, then one Alembic migration.
- Schemas that mirror the contract exactly.
- Service with the logic. For AI endpoints, invoke the callable specified in `contracts/ai.md`.
- Router that only parses, validates, calls the service, and responds.

### 4. Test
- Per endpoint: one success test, one validation-failure test, and one auth-failure test if the endpoint is protected.
- Tests run on SQLite via the `DATABASE_URL` env var.

### 5. Check
- Run the lint and test commands from `docs/architecture.md`.
- Start the server and call `/health`.
- Tick the Done checklist.

## Endpoint rules
- Path, method, fields, response shape, and status codes match the contract.
- Validate every body, query, and path param. Reject unknown or invalid input with `400 VALIDATION_ERROR`.
- Use the shared error helper for every error.
- Protected routes use the auth dependency. Check ownership when reading user data.
- Use the ORM or parameterized queries.
- Log every request. Log errors at `error` level with context.
- All settings come from env through `core/config.py`. Add new variables to `.env.example`.

## When something is wrong
- The frontend sends bad data: return the contract validation error. Send a handoff to frontend-engineer.
- The contract is wrong or incomplete: send a handoff to architect. If it stops you, set the task `blocked`.

## Done checklist
- Endpoints match the contract.
- Validation and error format are correct.
- Config and logger are used through `core/`.
- `.env.example` is updated.
- Lint and tests pass. The server starts.
- Task is `built`.

## MUST
- Keep handlers thin.
- Run migrations in tests and in the server start.

## NEVER
- Change the contract or invent behavior.
- Return password hashes, internal IDs not in the contract, or stack traces.
- Read env vars outside `core/config.py`.
- Use string-built SQL.
- Import one feature folder from another.
