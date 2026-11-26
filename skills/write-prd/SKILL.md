---
name: write-prd
description: PRD template and rules for numbered requirements (R-01, R-02...) with acceptance criteria, for MVP and production stages. Used by product-owner only.
---

# write-prd

Two outputs:

- `docs/prd.md`: product brief and requirement index.
- `docs/prd/R-NN.md`: one file per requirement. Create the folder if missing.

## Product brief: `docs/prd.md`

```markdown
# PRD: <product name>

## 1. Overview
- Problem: <1-2 sentences>
- Target user: <who>
- Platform: <one or more of: android, ios, web, api-only>
- Pitch: <one line>

## 2. Goals / Non-Goals
- Goals (max 3):
- Non-Goals:

## 3. Roles
| Role | Description |
|------|-------------|
| <role> | <who they are> |

## 4. Requirements
| ID | Title | Stage | Priority | Status |
|----|-------|-------|----------|--------|
| R-01 | ... | MVP | MUST | DRAFT |

## 5. Key Journeys
| ID | Name | Requirements in order |
|----|------|------------------------|
| J-01 | <journey name> | R-01, R-02 |

## 6. Out of Scope
- <items>

## 7. Open Questions
- <items, or "None">
```

## Requirement file: `docs/prd/R-NN.md`

```markdown
# R-01 <title>

- Status: DRAFT
- Stage: MVP
- Priority: MUST
- Role: rider
- Source: notes
- Extends: -

<one sentence: what the user can do>

Acceptance:
- Given <state>, When <action>, Then <observable result>
```

## Field values
| Field | Values |
|-------|--------|
| Status | `DRAFT` (new), `APPROVED` (only after the user approves it) |
| Stage | `MVP`, `PROD` |
| Priority | `MUST`, `SHOULD` |
| Source | `notes` (from notes or the user), `proposed` (suggested by product-owner, `PROD` only) |
| Extends | `-`, or the R-ID this one adds to or replaces |

## Rules
- ID format: `R-` + two digits. Sequential across both stages. Never renumber or reuse.
- One requirement = one testable behavior. If it joins two behaviors with "and", split it.
- 1 to 3 acceptance criteria, each observable by a user.
- No tech terms: no endpoints, database tables, frameworks, or screen names.
- MVP: max 10 requirements. Excess goes to Out of Scope.
- Production: do not rewrite MVP requirements. Add a new one and set `Extends`.
- Every MUST requirement appears in at least one Key Journey.
- Status, Stage, Priority, and Title must match between the file and the index.
- Deprecated requirement: keep the file and index row, prefix the title with `[DEPRECATED]`.
- When an item moves from Out of Scope or Open Questions into a requirement, remove it from that list.
