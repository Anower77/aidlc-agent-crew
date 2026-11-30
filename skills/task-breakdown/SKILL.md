---
name: task-breakdown
description: Format and rules for docs/tasks.md. The architect creates and assigns tasks from approved requirements.
---

# task-breakdown

Output: `docs/tasks.md`. Used by the architect.

## Steps
### 1. List the approved requirements
- Only status `APPROVED`. Skip `[DEPRECATED]`.

### 2. Split by owner
- Feature with UI and API: one backend task and one frontend task. Neither depends on the other. Both follow the contract.
- Feature with AI/LLM: one ai-engineer task for the AI integration (tools, prewritten tool queries via `db/session`, RAG retriever and embeddings, provider, entrypoint callable). It depends on the backend foundation task (database models and config must exist). If `contracts/ai.md` assigns prewritten queries to `db/queries/` instead of `ai/`, the ai-engineer task also depends on the backend task that writes those queries.
- Backend endpoint that calls AI (e.g. chat router): one backend-engineer task. It depends on the ai-engineer integration task so the exported callable exists to import.
- Frontend screen for AI/chat: one frontend-engineer task. It follows contracts/api.md and depends only on the frontend foundation task.
- Requirement with no API: frontend task only.
- Requirement with no UI: backend task only.
- Web and mobile are separate frontend tasks.
- One task is one agent in one session. Split if larger.

### 3. Add the foundation
- The first backend task has `Foundation +` in its title. It also builds config, logging, error format, and `/health`.
- The first frontend task per root (`web`, `mobile`) does the same for that app: config, logger, API client.
- The first AI task has `Foundation +` in its title. It builds the provider client, embeddings or schema loader, and tool registry.
- Every later task for that root depends on its foundation task.

### 4. Add the devops task
- Target `mvp` or `production`: add one task. Owner `devops-engineer`. Title `Docker and deploy`.
- It depends on every backend and frontend task.
- Target `prototype`: no devops task, unless the user asked for Docker.
- Later designs: append `Update Docker and deploy` only when new tasks change services, ports, or env vars.

### 5. Check coverage
- Every approved requirement is in at least one task.

## Format
```
# Tasks

## T-01 Foundation + Auth API
- R-IDs: R-01
- Owner: backend-engineer
- Depends on: -
- Status: todo

## T-02 Foundation + Auth screens (web)
- R-IDs: R-01
- Owner: frontend-engineer
- Depends on: -
- Status: todo

## T-03 Foundation + AI chat service
- R-IDs: R-03
- Owner: ai-engineer
- Depends on: T-01
- Status: todo

## T-04 Chat API router
- R-IDs: R-03
- Owner: backend-engineer
- Depends on: T-03
- Status: todo

## T-05 Chat screen (web)
- R-IDs: R-03
- Owner: frontend-engineer
- Depends on: T-02
- Status: todo

## T-06 Docker and deploy
- R-IDs: -
- Owner: devops-engineer
- Depends on: T-01, T-02, T-03, T-04, T-05
- Status: todo
```

## Status
- `todo`: set by the architect.
- `in-progress`: set by the owner when starting, or when reopening to fix a handoff.
- `blocked`: set by the owner. Add `[H-NNN]` to the title.
- `built`: set by the owner when the work is finished.
- `done`: set by qa-tester after the tests for its R-IDs pass.
- A feature is ready for QA when all its tasks are `built` or `done`.

## MUST
- IDs are `T-` and two digits. Never renumber.
- Each task has exactly one Owner: backend-engineer, frontend-engineer, ai-engineer, or devops-engineer.
- Append new rows for later requirements.

## NEVER
- Reopen a `done` task for a new requirement.
- Make a task bigger than one session.
- Assign a task to the architect, product-owner, ui-ux-designer, or qa-tester.
