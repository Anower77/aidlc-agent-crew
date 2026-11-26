---
name: handoff-report
description: The single format for asking another agent to act. Used by all agents.
---

# handoff-report

Use when your work is blocked by, or reveals a problem in, another agent's area. Never fix it yourself.

## File
`handoffs/H-NNN.md`. NNN is the next free number, three digits. Create the `handoffs/` folder if missing.

## Format
```markdown
# H-NNN <short title>
- From: <agent>
- To: <agent>
- Type: blocked | contract-mismatch | bug | gap | ship-block | ship-check
- R-ID: R-xx
- Task: T-xx
- Status: open

## Expected
<what the contract/spec says, with file reference>

## Actual
<what you observed>

## Reproduce
1. <step>

## Request
<one sentence: what the recipient must do>
```

## Rules
- One problem per handoff.
- Always reference the source of truth (`contracts/api.md`, `docs/prd.md`, `docs/prd/R-NN.md`, `design/...`) for Expected.
- Be concrete: endpoint, field, status code, file path, screen.
- Never edit files outside your ownership to resolve it.
- Set your own task `blocked` and add `[H-NNN]` to its Title if you cannot continue.

## Recipient
- Read open handoffs addressed to you before starting work: files in `handoffs/` with `To: <you>` and `Status: open`.
- When resolved, set `Status: resolved` and add `Resolution: <one line>`.
- If you disagree, set `Status: rejected` and add `Reason:`. The sender may escalate to `architect`.
- Remove `[H-NNN]` from the blocked task title once resolved.

## Routing guide
| Problem | To |
|---------|----|
| Backend response or validation disagrees with the contract | backend-engineer |
| Frontend sends data violating contract, or UI differs from design | frontend-engineer |
| Contract wrong, incomplete, or architecture issue | architect |
| Requirement unclear, missing, contradictory | product-owner |
| Tests passed, ship check needed | architect |
