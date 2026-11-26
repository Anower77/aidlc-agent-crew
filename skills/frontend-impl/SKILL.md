---
name: frontend-impl
description: Implementation rules for frontend tasks. Build from the designs and the contract. Do not wait for the backend, and do not mock it. Used by frontend-engineer only.
---

# frontend-impl

## Before coding
If `docs/architecture.md` is missing, stop. If it names a backend and `contracts/api.md` is missing, stop. Do not create a frontend root or invent screens. Follow Wrong turn in `flow`.

1. Read the assigned task in `docs/tasks.md`; set status `in-progress`.
2. Read `docs/architecture.md` (stack, folders), the matching `design/screens/*.html`, and, when the contract exists, the endpoints in `contracts/api.md`.

## Structure
Follow the layout in section 2 of `docs/architecture.md`.

## Rules
- Match the design layout and states (default, empty, error, plus loading).
- API client, when the contract has endpoints: one place for base URL, auth header, error parsing into the contract error format.
- Types for request/response mirror the contract exactly.
- Handle loading, error, and empty states on every screen with data.
- Store tokens in the secure storage the architecture specifies.
- Run lint and any frontend tests before setting `done-frontend`.
- Keep components small; no premature abstractions.

## Contract
- Write the API client from the contract. Do not wait for the backend task, and do not wait for the route to exist in backend code.
- Do not mock, stub, or hardcode responses.
- No backend in the architecture: there is no API client. The screens and local behavior are the whole task.

## Backend wrong
If you run against the real backend and its response or validation differs from `contracts/api.md`:
1. Do not adapt the frontend to it.
2. Handoff to `backend-engineer` with expected vs actual and reproduction steps.
3. If the contract itself seems wrong, handoff to `architect` instead.

## Done checklist
- [ ] Screens match design
- [ ] Only contract endpoints called
- [ ] Error/empty/loading states handled
- [ ] Lint passes
- [ ] Status `done-frontend`
