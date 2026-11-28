---
name: flow
description: Shared rules for one agent run - input checks, decisions, handoffs, and the RESULT block. Used by every working agent.
---

# flow

The rules for one run. Who runs next is the orchestrator's job, not yours.

## Steps
### 1. Log the input
- Before anything else, append the complete prompt received for this run verbatim to `prompt_log/YYYY_MM_DD.txt`, using the date from the timestamp.
- Format each entry as `[<ISO-8601 timestamp with offset>] [prompt]`, followed by the verbatim message and a blank line.
- Create the folder or daily file if missing. Never edit earlier entries.

### 2. Check the input
- `T-NN`: you must be the Owner. Every task in Depends on must be finished (`built` or `done`). If not, change nothing and return `failed` with the reason.
- `H-NNN`: read `handoffs/H-NNN.md`. Fix only what it reports.
- Other inputs (`design`, `ship-check`, `approve R-NN`, notes): use them only if your agent file lists them.
- No Stage in the input: use `MVP`.

### 3. Check Requires
- Every file under Requires in your agent file must exist.
- If one is missing, create nothing. Return `failed`, name the missing file, and name the agent that normally writes it.
- Never invent a missing architecture, contract, task list, screen, or skeleton.

### 4. Read open handoffs
- Open files in `handoffs/` with `To: <you>`.
- Handle them first if they block your input.

### 5. Do the work
- Follow the Workflow in your agent file, in order.

### 6. Decide or ask
- Use Decisions below.

### 7. Finish
- Update your task status if you have a task.
- End with the RESULT block.

## Decisions
A decision exists when two or more options are reasonable and the files do not settle it.

### Decide and log when
- It is easy to change later: names, copy, spacing, file layout inside your own area.
- `skills/stack-defaults` or `docs/architecture.md` already answers it.
- Log one line in `docs/decisions.md`: `<agent> | <input> | chose X over Y | <reason>`

### Ask when
- It changes scope, API, data model, auth, or the stack.
- It is hard to undo.
- Stage is `PROD` and the files do not settle it.
- To ask: stop, leave files usable, return `question` with the options and your recommendation. Send all open questions together.

### Always ask before
- Deleting data
- Deploying
- Spending money

## Handoffs
- Use `skills/handoff-report`.
- If the problem stops your task: set it `blocked` and add `[H-NNN]` to its title. Remove it when you resume.

## Format: RESULT block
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
Question: <question, options, recommendation, or ->
```
- `done`: the work is finished.
- `blocked`: waiting on a handoff.
- `question`: needs the user. The orchestrator asks, then runs you again with the answer.
- `failed`: wrong input or missing file. Say why.

## MUST
- Do one input per run.
- Log every decision you make.
- End with RESULT.

## NEVER
- Do another agent's work.
- Start another agent.
- Guess when the decision belongs under Ask.
