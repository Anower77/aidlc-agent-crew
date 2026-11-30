---
name: write-prd
description: PRD template and rules for numbered user stories (R-01, R-02...) with acceptance criteria. Used by product-owner only.
---

# write-prd

Two outputs:
- `docs/prd.md`: the product brief and the user story index.
- `docs/stories/R-NN.md`: one file per user story. Create the folder if missing.

## Steps
### 1. Write or update the brief
- Use the Brief format below.

### 2. Write one file per user story
- Use the User story format below.
- One story is one testable behavior. If it joins two behaviors with "and", split it.
- 1 to 3 acceptance criteria, each one observable by a user.

### 3. Update the index
- Every user story has one line in section 4 of the brief.
- Title, Stage, Priority, and Status match the user story file.

### 4. Tidy the lists
- When an item moves from Out of Scope or Open Questions into a user story, remove it from that list.

## Format: brief
```
# PRD: <product name>

## 1. Overview
- Problem: <1-2 sentences>
- Target user: <who>
- Platform: <one or more of: android, ios, web, api-only>
- Pitch: <one line>

## 2. Goals and non-goals
- Goals (max 3): <list>
- Non-goals: <list>

## 3. Roles
- <role>: <who they are>

## 4. User stories
- R-01 <title> [MVP] [MUST] [DRAFT]

## 5. Key journeys
- J-01 <name>: R-01 -> R-02

## 6. Out of scope
- <items>

## 7. Open questions
- <items, or "None">
```

## Format: user story
```
# R-01 <title>

- Status: DRAFT
- Stage: MVP
- Priority: MUST
- Source: notes
- Extends: -

As a <role>, I want <goal>, so that <benefit>.

Acceptance:
- Given <state>, When <action>, Then <observable result>
```

## Field values
- Status: `DRAFT` (new), `APPROVED` (only after the user approves).
- Stage: `MVP` or `PROD`.
- Priority: `MUST` or `SHOULD`.
- Source: `notes` (from the notes or the user), or `proposed` (from product-owner, `PROD` only).
- Extends: `-`, or the R-ID this one adds to or replaces.

## MUST
- IDs are `R-` and two digits, sequential across both stages. Never renumber or reuse.
- Stage `MVP`: at most 10 user stories. Extra ones go to Out of Scope.
- Every `MUST` user story appears in at least one key journey.
- Mark a deprecated user story by prefixing its title with `[DEPRECATED]`. Keep the file and the index line.
- Stage `PROD`: add a new user story and set `Extends`.

## NEVER
- Use tech terms: endpoints, tables, frameworks, screen names.
- Rewrite an MVP user story for `PROD`.
- Set `APPROVED` without the user's approval.
