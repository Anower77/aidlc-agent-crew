---
name: task-breakdown
description: Format and status rules for docs/tasks.md. Product-owner creates tasks from requirements; architect assigns agents.
---

# task-breakdown

Output file: `docs/tasks.md`.

```markdown
# Tasks

| ID | Title | R-IDs | Owner | Depends on | Status |
|----|-------|-------|-------|------------|--------|
| T-01 | Auth: sign up and login | R-01 | backend-engineer | - | todo |
| T-02 | Auth screens | R-01 | frontend-engineer | T-01 | todo |
```

## Rules
- ID format: `T-` + two digits. Never renumber.
- Each task maps to one or more R-IDs, and has exactly one owner.
- Task size: one agent can finish it in one session. Split if larger.
- Split every feature that spans UI and API into two tasks: one backend, one frontend. Backend task comes first, frontend depends on it.
- Every R-ID must be covered by at least one task.

## Who writes what
- product-owner: creates rows with ID, Title, R-IDs, Status `todo`. Leaves Owner empty.
- architect: fills Owner and Depends on. Allowed owners: `backend-engineer`, `frontend-engineer`. No other column edits.
- Task statuses are updated by agents as listed below.

## Status values and who sets them
| Status | Set by |
|--------|--------|
| `todo` | product-owner |
| `in-progress` | the owner agent |
| `done-backend` | backend-engineer |
| `done-frontend` | frontend-engineer |
| `blocked` | the owner agent (add handoff ID in Title suffix, e.g. `[H-003]`) |
| `done` | qa-tester (after all tests for its R-IDs pass) |

A feature is ready for QA when its backend task is `done-backend` and its frontend task is `done-frontend`.
