---
name: write-prd
description: PRD template and rules for numbering requirements (R-01, R-02...) with acceptance criteria. Used by product-owner only.
---

# write-prd

Two outputs:

- `docs/prd.md` — product brief and requirement index.
- `docs/prd/R-NN.md` — one file per requirement. Status is `TODO` or `DONE`.

## Product brief: `docs/prd.md`

```markdown
# PRD: <product name>

## 1. Overview
- Problem: <1-2 sentences>
- Target user: <who>
- Platform: <android | ios | web | api-only>
- Pitch: <one line>

## 2. Goals / Non-Goals
- Goals (max 3):
- Non-Goals:

## 3. Roles
| Role | Description |
|------|-------------|
| <role> | <who they are> |

## 4. Requirements
| ID | File | Title | Priority | Status |
|----|------|-------|----------|--------|
| R-01 | docs/prd/R-01.md | ... | MUST | TODO |

## 5. Key Journeys
| ID | Name | Requirements in order |
|----|------|------------------------|
| J-01 | <journey name> | R-01, R-02 |

## 6. Out of Scope
- <items>

## 7. Open Questions
- <items, or "None">
```

## Requirement file: `docs/prd/R-01.md`

Filename is the ID only (`R-01.md`). Create the `docs/prd/` folder if missing.

```markdown
# R-01 <title>

- Status: TODO
- Priority: MUST
- Role: rider

<one sentence: what the user can do>

Acceptance:
- Given <state>, When <action>, Then <observable result>
- (max 3 criteria)
```

## Rules
- ID format: `R-` + two digits. Sequential. Never renumber or reuse.
- One requirement = one file = one testable behavior. If it has "and", split it.
- Status is only `TODO` or `DONE`. New files start `TODO`. Set `DONE` only after the user approves that requirement. The Status line and the index row must match.
- Priority: `MUST` or `SHOULD` only.
- Max 10 requirements for an MVP. Excess goes to Out of Scope.
- No tech terms: no endpoints, database tables, frameworks, or screen names.
- Acceptance criteria must be observable by a user.
- Every MUST requirement appears in at least one Key Journey.
- Deprecated requirement: keep the file and the index row, set Title to `[DEPRECATED] <title>`. Do not add a third status.
