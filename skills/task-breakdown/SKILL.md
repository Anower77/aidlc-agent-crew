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
- Requirement with no API: frontend task only.
- Requirement with no UI: backend task only.
- Web and mobile are separate frontend tasks.
- One task is one agent in one session. Split if larger.

### 3. Add the foundation
- The first backend task has `Foundation +` in its title. It also builds config, logging, error format, and `/health`.
- The first frontend task per root (`web`, `mobile`) does the same for that app: config, logger, API client.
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

## T-03 Docker and deploy
- R-IDs: -
- Owner: devops-engineer
- Depends on: T-01, T-02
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
- Each task has exactly one Owner: backend-engineer, frontend-engineer, or devops-engineer.
- Append new rows for later requirements.

## NEVER
- Reopen a `done` task for a new requirement.
- Make a task bigger than one session.
- Assign a task to the architect, product-owner, ui-ux-designer, or qa-tester.
