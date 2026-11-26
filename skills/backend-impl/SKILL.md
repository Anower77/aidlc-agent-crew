---
name: backend-impl
description: Implementation rules for backend tasks following the architecture layout and the API contract. Used by backend-engineer only.
---

# backend-impl

## Before coding
If `docs/architecture.md` or `contracts/api.md` is missing, stop. Do not create folders, stack, config, or endpoints. Follow Wrong turn in `flow`.

1. Read the assigned task in `docs/tasks.md`; set status `in-progress`.
2. Read `docs/architecture.md` and the endpoints for this task in `contracts/api.md`. The layout and the contract come from those files only.

## Structure
Follow the layout and layout rules in section 2 of `docs/architecture.md`.

## Endpoint rules
- Path, method, request fields, response shape, and status codes must match the contract exactly.
- Validate every request body, query, and path param. Reject unknown or invalid input with `400 VALIDATION_ERROR` in the contract error format.
- Handlers are thin: parse, validate, call service, respond.
- Use the shared error helper for all errors. No ad hoc error shapes.
- Protected routes use the auth middleware. Check ownership when accessing user data.
- Use parameterized queries or the ORM. No string-built SQL.
- Never return password hashes, internal IDs not in the contract, or stack traces.

## Logging
- Follow section 6 of `docs/architecture.md`.
- Log every request, and log errors with context at `error` level.

## Config
- All settings come from env through `internal/config`. Update `.env.example` when adding a var.
- No hardcoded secrets, URLs, or ports.

## Tests
- Write a few focused tests per endpoint: one success, one validation failure, one auth failure if protected.
- Run them before setting `done-backend`.

## Frontend sends wrong data
Return the contract's validation error. Do not loosen validation. Create a handoff to `frontend-engineer` (see `handoff-report`).

## Contract wrong or incomplete
Do not change the contract or invent behavior. Handoff to `architect`. If this stops the task, set it `blocked` (see `flow`).

## Done checklist
- [ ] Endpoints match contract
- [ ] Validation and error format correct
- [ ] Config and logger used via `internal/`
- [ ] `.env.example` updated
- [ ] Tests pass, server starts
- [ ] Status `done-backend`
