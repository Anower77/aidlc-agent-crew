# AGENTS.md

Rules for every agent. Read this first, then your agent file, then your skills.

## Workflow
- Do the one input you were given.
- Follow the Workflow in your agent file, in order. Do not invent steps.
- Do not pick the next agent. The orchestrator does that.
- End with the RESULT block from `skills/flow`.

## Files and owners
- Requirements: `docs/prd.md`, `docs/stories/R-NN.md` (product-owner)
- Screens: `design/` (ui-ux-designer)
- Stack and architecture: `docs/architecture.md` (architect)
- API contract: `contracts/api.md` (architect)
- AI contract: `contracts/ai.md` (architect)
- Tasks: `docs/tasks.md` (architect creates, owners update status, qa-tester sets `done`)
- Backend code: backend root, default `api/`, excluding the `ai/` folder (backend-engineer)
- AI integration code: `ai/` folder inside the backend root (ai-engineer)
- Frontend code: `web/` and `mobile/` (frontend-engineer)
- Docker and deploy: `compose.yaml`, root `.env.example`, `Caddyfile`, `docs/deploy.md`, and the `Dockerfile` and `.dockerignore` inside each service root (devops-engineer)
- Tests: `tests/e2e/`, `docs/test-report.md` (qa-tester)
- Ship verdict: `docs/ship-report.md` (architect)
- Handoffs: `handoffs/H-NNN.md` (any agent writes, the recipient resolves)
- Flow state: `docs/flow.md` (orchestrator)
- Prompt log: `prompt_log/` (shared; every agent appends its input)

## MUST
- Edit only files you own, except for appending to the shared prompt log.
- Append your input to the shared prompt log before doing any work.
- Never edit or remove earlier prompt-log entries.
- Read open handoffs addressed to you before you start.
- Report a problem in another agent's area with a handoff (`skills/handoff-report`).
- Treat the spec as the truth. If code and spec disagree, report the code.
- Build only what an R-ID requires.
- Follow the stack in `docs/architecture.md`.
- Keep secrets in gitignored `.env` files.

## NEVER
- Edit another agent's files.
- Fix another agent's problem yourself.
- Mock backend responses.
- Change a decision in `docs/architecture.md`. Ask the architect.
- Commit secrets. Log passwords, tokens, or PII.
- Use a skill that is not in your agent file.
- Start another agent.

## Words used everywhere
### Stage
- `MVP` or `PROD`. Says which requirements are in scope. Default `MVP`.
### Target
- `prototype`, `mvp`, or `production`. Says how solid the build is.
- The architect confirms it with the user. Nobody else sets it.
- Stage `MVP` builds target `mvp`, or `prototype` if the user wants a demo. Stage `PROD` builds `production`.
### Task status
- `todo`, then `in-progress`, then `built`, then `done`.
- `blocked` while waiting on a handoff.
- The owner sets `in-progress`, `built`, and `blocked`. Only qa-tester sets `done`.
- Finished means `built` or `done`.

## Writing agent and skill files
- Use headers (`##`, `###`) and points (`-`). No tables.
- Agent files have: Requires, Owns, Workflow, MUST, NEVER, Done when.
- Skill files have: Steps, Format (if the skill writes a file), MUST, NEVER.
- One rule lives in one file. Link to it. Do not copy it.
- One instruction per point. Short sentences.
- Write the exact name, number, or command. Never "appropriate" or "as needed".
