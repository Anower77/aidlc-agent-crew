---
name: e2e-test
description: How to pick end-to-end journeys, write minimal tests, and report results. Used by qa-tester only.
---

# e2e-test

## Entry condition
Run only when every task of the features under test is finished: `done-backend`, `done-frontend`, or `done`. An api-only product has no frontend tasks. A frontend-only product has no backend tasks.

## Choosing tests
1. Take the Key Journeys (J-xx) from `docs/prd.md`. Acceptance criteria are in `docs/prd/R-NN.md`. Test only `APPROVED`, non-deprecated requirements. One happy-path test per journey.
2. Add one happy-path check for each such requirement (MUST or SHOULD) not covered by a journey.
3. Add at most 1-2 negative cases per critical journey (e.g. wrong password, invalid input).
4. MVP: cap about 15 tests. PROD: also check every acceptance criterion of `PROD` requirements; no fixed cap.
5. Skip edge-case matrices, load tests, visual tests.

## Test format
- Folder: `tests/e2e/`. Filename: `j01-<name>.test.<ext>`, or `r05-<name>.test.<ext>` for a requirement outside any journey.
- Tooling: the one chosen in `docs/architecture.md`. If none is chosen, use the simplest one that fits the platform and note it in the report.
- Each test has a header comment: `R-IDs: R-01, R-02` and `Journey: J-01` (or `-`).
- Steps are user actions followed by assertions on visible results. For api-only, requests followed by assertions on responses.
- Use the real running app. No mocks.
- Use fresh test data per run (unique emails, etc.) and clean up if feasible.

## Running
- Start services as documented in the READMEs.
- Run all tests, including earlier ones, to catch regressions.
- On failure, rerun that test once. Record both results. A pass on rerun counts as pass and is noted `flaky`.

## Report: `docs/test-report.md`
```markdown
# Test Report
Verdict: PASS | FAIL
Stage: MVP | PROD
Date: <date>

| Test | Journey | R-IDs | Result | Notes |
|------|---------|-------|--------|-------|

## Failures
### F-01 <title>
- R-ID:
- Steps:
- Expected:
- Actual:
- Responsible: backend-engineer | frontend-engineer | ui-ux-designer | architect | product-owner
```

## Routing failures
Pick `To:` from the routing guide in `handoff-report`.

## After the run
- PASS: set tested tasks to `done`.
- FAIL: one `handoff-report` per failure to the responsible agent. Leave failing tasks not `done`.

## Forbidden
- Editing a test to force a pass. Updating a test because its requirement changed is allowed; note it in the report.
- Deleting or skipping a failing test.
- Fixing application code.
