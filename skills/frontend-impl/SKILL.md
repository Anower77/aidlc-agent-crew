---
name: frontend-impl
description: Implementation rules for frontend tasks, including the no-mock rule and backend readiness check. Used by frontend-engineer only.
---

# frontend-impl

## Before coding
1. Read the assigned task in `docs/tasks.md`; set status `in-progress`.
2. Read `docs/architecture.md` (stack, folders), the matching `design/screens/*.html`, and the endpoints in `contracts/api.md`.
3. Check backend readiness for every endpoint you will call:
   - Backend task for it is `done-backend` in `docs/tasks.md`, AND
   - The route exists in backend code (grep).
   If not ready: follow "Backend not ready" below.

## Structure
Follow the frontend layout in `docs/architecture.md`. Defaults:
- `screens/` one per design screen, named like the design file
- `components/` shared UI
- `api/` one client; one function per contract endpoint, named after the endpoint
- `config/` base URL and constants, read from env once
- `logger/` single client logger; use it, no stray `console.log`
- `auth/` token storage and auth state

## Rules
- Match the design layout and states (default, empty, error, plus loading).
- API client: one place for base URL, auth header, error parsing into the contract error format.
- Types for request/response mirror the contract exactly.
- Handle loading, error, and empty states on every screen with data.
- Store tokens in the secure storage the architecture specifies.
- Never log tokens, passwords, or PII.
- Run lint and any frontend tests before setting `done-frontend`.
- Keep components small; no premature abstractions.

## Backend not ready
Do not mock, stub, or hardcode responses. Instead:
1. Create `handoffs/H-NNN.md` to `backend-engineer` (see `handoff-report`).
2. Set the task to `blocked` and add `[H-NNN]` to its Title.
3. Build non-API parts (layout, navigation, local state, form validation per contract rules).
4. Resume when the backend task is `done-backend`.

## Backend wrong
If the real response or validation differs from `contracts/api.md`:
1. Do not adapt the frontend to it.
2. Handoff to `backend-engineer` with expected vs actual and reproduction steps.
3. If the contract itself seems wrong, handoff to `architect` instead.

## Done checklist
- [ ] Screens match design
- [ ] Only contract endpoints called
- [ ] Error/empty/loading states handled
- [ ] Lint passes
- [ ] Status `done-frontend`
