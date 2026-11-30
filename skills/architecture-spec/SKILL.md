---
name: architecture-spec
description: Template and checklist for docs/architecture.md and the project skeleton. Used by the architect only.
---

# architecture-spec

Output: `docs/architecture.md` and the skeleton. Keep the document under 150 lines.
Engineers read only `docs/architecture.md`, so copy into it everything they need from `skills/stack-defaults`.

## Steps
### 1. Fill the template
- Fill every section. Write `none` or `n/a` instead of leaving one empty.
### 2. Copy from stack-defaults
- Section 3: the layout of each root you use, including a `Dockerfile` in every backend and web app root.
- Section 4: the commands of each root you use.
### 3. Check the list
- One stack choice per layer.
- Data model lists entities only.
- Auth, error format, logging format, config rule are written.
- How to run locally is written.
### 4. Build the skeleton (first design only)
- Create folders, config stubs, `.env.example`, README stubs.
- Backend: `app/core/config.py` and `app/core/logging.py` stubs that load and log correctly.
- Later designs add only what new requirements need.

## Format
```
# Architecture: <product>

## 1. Decisions
- Target: <prototype | mvp | production>
- Storage level: <1-5> and why not lower
- User answers: <question: answer>
- Assumptions: <list>

## 2. Stack
- Backend: <choice> - <reason>
- Web:
- Mobile:
- Database:
- Auth:
- AI provider: <name, or none>
- Containers and hosting:

## 3. Repo layout
- Backend root: <folder, or none>
- Web root: <folder, or none>
- Mobile root: <folder, or none>
- Dockerfiles: <one per backend and web app root, or none>
<tree and layout rules>

## 4. Commands
- <install, run, test, lint, build for each root>

## 5. Data model
- <Entity>: <field: type, field: type> - <notes>

## 6. Auth
- Sign-in:
- Accounts created by:
- Roles, and who may do each restricted action:
- Sessions: token lifetime, where stored on each client
- Recovery:
- (prototype: "None")

## 7. API conventions
- Base path and version:
- Error format (one shape):
- Pagination (only if needed):
- Contract file: contracts/api.md, or none
- AI contract file: contracts/ai.md, or none

## 8. Data flow
- Per shared or calculated value: writer, storage, calculator, visibility, sync, reset.
- One worked example with edge cases per calculation.

## 9. Logging
- Structured JSON, one line per entry.
- Levels: debug, info, warn, error.
- Every request log has: request_id, method, path, status, duration_ms.
- Never log passwords, tokens, secrets, or full PII.

## 10. Config
- Source: environment variables, loaded and validated once at startup. Fail fast if a required one is missing.
- Required variables: listed in each root's `.env.example`.
- Secrets are never committed.

## 11. Run and deploy
- Local: `docker compose up --build`
- Host: <answer from the user>
- Steps: `docs/deploy.md` (devops-engineer writes it)

## 12. Limits
- What is faked, lost, or breaks. In the client's language.

## 13. Upgrade path
- What must change for a higher target. No tasks. Omit for production.
```

## MUST
- Name which requirement forces any extra service (cache, queue, worker).
- Default to one backend service and one database.
- Prefer boring, well-known tools.

## NEVER
- Add infrastructure "for later".
- Leave two options open in the Stack section.
- Put tasks in the upgrade path.
