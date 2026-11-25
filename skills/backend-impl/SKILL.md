---
name: backend-impl
description: Implementation rules for backend tasks following the internal/ layout, centralized config and logging, and the API contract. Used by backend-engineer only.
---

# backend-impl

## Before coding
1. Read the assigned task in `docs/tasks.md`; set status `in-progress`.
2. Read `docs/architecture.md` and the endpoints for this task in `contracts/api.md`.

## Structure (fixed convention)
- One root folder per service. Everything except entrypoint, tests, and config files lives in `internal/`.
- `internal/config/`: the only place that reads env vars. Load and validate once at startup; fail fast if a required var is missing.
- `internal/logger/`: the only place that creates a logger. Everyone imports it.
- `internal/httpx/`: error response helper, request_id middleware, request validation helper.
- `internal/auth/`: token/session logic and auth middleware.
- `internal/db/`: connection and migrations.
- `internal/<feature>/`: handler (HTTP), service (logic), repository (DB), model. Features do not import each other.

## Endpoint rules
- Path, method, request fields, response shape, and status codes must match the contract exactly.
- Validate every request body, query, and path param. Reject unknown or invalid input with `400 VALIDATION_ERROR` in the contract error format.
- Handlers are thin: parse, validate, call service, respond.
- Use the shared error helper for all errors. No ad hoc error shapes.
- Protected routes use the auth middleware. Check ownership when accessing user data.
- Use parameterized queries or the ORM. No string-built SQL.
- Never return password hashes, internal IDs not in the contract, or stack traces.

## Logging
- Use `internal/logger` only. Structured JSON.
- Log every request: request_id, method, path, status, duration_ms.
- Log errors with context at `error` level. Never log passwords, tokens, secrets, or full PII.

## Config
- All settings come from env through `internal/config`. Update `.env.example` when adding a var.
- No hardcoded secrets, URLs, or ports.

## Tests
- Write a few focused tests per endpoint: one success, one validation failure, one auth failure if protected.
- Run them before setting `done-backend`.

## Frontend sends wrong data
Return the contract's validation error. Do not loosen validation. Create a handoff to `frontend-engineer` (see `handoff-report`).

## Contract wrong or incomplete
Do not change the contract or invent behavior. Handoff to `architect`.

## Done checklist
- [ ] Endpoints match contract
- [ ] Validation and error format correct
- [ ] Config and logger used via `internal/`
- [ ] `.env.example` updated
- [ ] Tests pass, server starts
- [ ] Status `done-backend`
