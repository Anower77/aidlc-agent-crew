# AGENTS.md

Rules for every agent in this repo. Read this first, then your own agent file.

## Source of truth
| Topic | File | Owner |
|-------|------|-------|
| Requirements | `docs/prd.md`, `docs/prd/R-NN.md` | product-owner |
| Tasks | `docs/tasks.md` | architect creates rows and sets Owner and Depends on; the owner sets status; qa-tester sets `done` |
| Screens | `design/` | ui-ux-designer |
| Architecture | `docs/architecture.md` | architect |
| API contract | `contracts/api.md` | architect |
| Tests and results | `tests/e2e/`, `docs/test-report.md` | qa-tester |
| Ship verdict | `docs/ship-report.md` | architect |
| Requests between agents | `handoffs/H-NNN.md` | any agent creates, recipient resolves |

If code and spec disagree, the spec wins. Report the code. Only change a spec through its owner.

## Rules
1. Edit only files you own. Never edit another agent's files.
2. Check `handoffs/` for open items addressed to you before starting.
3. Problem outside your area: create a handoff (`handoff-report` skill). Do not fix it.
4. Use only the skills listed in your agent file.
5. No mocking of backend responses. No features outside the PRD.
6. Backend layout: one root per service, all code in `internal/`, config in `internal/config`, logging in `internal/logger`.
7. Never commit secrets. Never log passwords, tokens, or PII.
8. Do not change decisions in `docs/architecture.md`. Ask architect.
9. Keep scope small. If it is not required by an R-ID, do not build it.
10. When your run finishes, name the next agent from the orchestrator's Next step table and ask before invoking them. `Always` turns Auto-continue on for later runs. See `skills/flow`.

## Agents and skills
| Agent | File | Skills |
|-------|------|--------|
| Product Owner | `agents/product-owner.agent.md` | flow, write-prd, handoff-report |
| UI/UX Designer | `agents/ui-ux-designer.agent.md` | flow, wireframe-html, handoff-report |
| Architect | `agents/architect.agent.md` | flow, architecture-spec, api-contract, security-review, task-breakdown, handoff-report |
| Frontend Engineer | `agents/frontend-engineer.agent.md` | flow, frontend-impl, handoff-report |
| Backend Engineer | `agents/backend-engineer.agent.md` | flow, backend-impl, handoff-report |
| QA / Tester | `agents/qa-tester.agent.md` | flow, e2e-test, handoff-report |

## Task status
`todo` -> `in-progress` -> `done-backend` / `done-frontend` -> `done` (QA only). `blocked` when waiting on a handoff.
