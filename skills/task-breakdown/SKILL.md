---
name: task-breakdown
description: Format and status rules for docs/tasks.md. Architect creates and assigns tasks from approved requirements.
---

# task-breakdown

Output file: `docs/tasks.md`.

```markdown
# Tasks

| ID | Title | R-IDs | Owner | Depends on | Status |
|----|-------|-------|-------|------------|--------|
| T-01 | Auth: sign up and login | R-01 | backend-engineer | - | todo |
| T-02 | Auth screens | R-01 | frontend-engineer | - | todo |
```

## Rules
- Create tasks only from requirements with Status `APPROVED`, skipping `[DEPRECATED]` ones.
- ID format: `T-` + two digits. Never renumber.
- Each task maps to one or more R-IDs and has exactly one owner: `backend-engineer` or `frontend-engineer`.
- Task size: one agent can finish it in one session. Split if larger.
- A feature that spans UI and API gets two tasks. Neither depends on the other. Both implement the contract.
- A requirement with no API gets a frontend task only. A requirement with no UI gets a backend task only.
- Every approved requirement is covered by at least one task.
- For later requirements (such as production), append new rows. Do not reopen `done` tasks for new requirements.

## Status values and who sets them
| Status | Set by |
|--------|--------|
| `todo` | architect |
| `in-progress` | the owner agent (also when reopening a task to fix a handoff) |
| `done-backend` | backend-engineer |
| `done-frontend` | frontend-engineer |
| `blocked` | the owner agent (add handoff ID as Title suffix, e.g. `[H-003]`) |
| `done` | qa-tester (after all tests for its R-IDs pass) |

A task is finished when it is `done-backend`, `done-frontend`, or `done`. A feature is ready for QA when all its tasks are finished.
