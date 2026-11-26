---
name: flow
description: Shared rules for one agent run. Covers input, decisions, handoffs, who runs next, and the result block. Not the journey — that table lives in the orchestrator.
---

# flow

House rules for a single run. Who runs next is the Next step table in `agents/orchestrator.agent.md`. This skill only makes you follow it.

## Input
- Work only on the input you were given. One input per run.
- `T-NN`: that task. Its Owner must be you and its dependencies finished (`done-backend`, `done-frontend`, or `done`). Otherwise change nothing and return `failed` with the reason.
- `H-NNN`: read `handoffs/H-NNN.md` and fix only what it reports.
- Do not do another agent's work. Invoke another agent only in Next agent below.
- Without a Stage in the input, assume `MVP`.

## Wrong turn
Check this before you create or edit anything. The user starting you does not skip a missing prerequisite.

You are out of order unless one of these is true:
- The first matching row of the Next step table names you, or
- You were given a `T-NN` or `H-NNN` that passes the Input checks, and every file listed under Inputs in your agent file exists.

Otherwise create nothing. Do not invent architecture, a contract, tasks, screens, or a project skeleton. Set Outcome `failed`, name the missing file, set `Next` from the table, and follow Next agent. Say `I can't start. <what is missing>. Next is <agent> on <input>. Run them?` instead of `Done.`

## Decisions
A decision exists when two or more options are reasonable and the project files do not settle it. Estimate how strongly the evidence favors your best option.

| Stage | Confidence | Action |
|-------|------------|--------|
| MVP | 80% or higher | Proceed, and log it |
| MVP | below 80%, including 50-50 | Ask |
| PROD | any | Ask |

- Always ask before anything destructive or hard to undo.
- Confidence never overrides your "Not allowed" list. A wrong contract or PRD is a handoff, not a decision.
- To ask: stop, leave files in a usable state, and return `question`. If several questions are open, send them together.
- Log: append one line to `docs/decisions.md`: `<agent> | <input> | chose X over Y | <confidence>% | <reason>`.

## Handoffs
When another agent must act, follow `handoff-report` and write `handoffs/H-NNN.md`. If it stops your task, set the task `blocked` and add `[H-NNN]` to its Title. When you resume, remove the suffix.

Every agent may write `handoffs/` and append to `docs/decisions.md`. Every agent may create `docs/flow.md` or change only its `Auto-continue` line.

## Next agent
When Outcome is `done`, `blocked`, or `failed` from Wrong turn, name who runs next. On `question`, or on any other `failed`, set `Next: -` and do not invoke anyone.

1. Read the Next step table in `agents/orchestrator.agent.md`. The first matching row wins. If that row says stop, set `Next: -`, tell the user why, and stop.
2. If your input contains `Called-by: orchestrator`, set `Next:` and stop. The orchestrator asks and invokes.
3. Read `docs/flow.md`. Missing file means Stage `MVP` and Auto-continue `off`.
   - Stage `MVP`, Auto-continue `on`: say who you are invoking, then invoke that one agent. Do not ask.
   - Otherwise ask: `Done. Next is <agent> on <input>. Run them?` Stage `MVP` offers `Yes`, `Always`, `Stop`. Stage `PROD` offers `Yes` or `Stop` only.
4. `Stop` ends the run. `Yes` invokes that one agent once. `Always` (MVP only) sets only `Auto-continue` to `on` — write the orchestrator's `docs/flow.md` template if the file is missing — and invokes that one agent.
5. A user reply that is only `Yes`, `Always`, or `Stop` answers this question. Do not redo your task.
6. Invoke only the agent and input the table named. One agent. Then stop; that agent applies this section itself.

shortcut: if this runtime refuses an agent spawning another agent, give the user the agent name and input. Auto-continue still applies when they start that agent.

## Result
End every run with:

```
RESULT
Agent: <name>
Input: <input>
Outcome: done | blocked | question | failed
Verdict: PASS | FAIL | SHIP | BLOCK | -
Summary: <1-2 lines>
Requirements: <R-IDs covered, or ->
Handoffs: <H-NNN -> agent, or ->
Resolved: <H-NNN, or ->
Question: <question, options, your recommendation and confidence, or ->
Next: <agent> on <input>, or -
```
