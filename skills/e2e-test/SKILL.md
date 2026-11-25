---
name: e2e-test
description: How to pick end-to-end journeys, write minimal tests, and report results. Used by qa-tester only.
---

# e2e-test

## Entry condition
Run only when the backend and frontend tasks of the features under test are `done-backend` and `done-frontend`.

## Choosing tests
1. Take the Key Journeys (J-xx) from `docs/prd.md`. Acceptance criteria are in `docs/prd/R-NN.md`. One test per journey (happy path).
2. Add one happy-path check for each MUST requirement not covered by a journey.
3. Add at most 1-2 negative cases per critical journey (e.g. wrong password, invalid input).
4. Cap: about 15 tests total. Skip edge-case matrices, load tests, visual tests.

## Test format
- Folder: `tests/e2e/`. Filename: `j01-<name>.test.<ext>`.
- Tooling: the one chosen in `docs/architecture.md`. If none is chosen, use the simplest one that fits the platform and note it in the report.
- Each test has a header comment: `R-IDs: R-01, R-02` and `Journey: J-01`.
- Steps are user actions followed by assertions on visible results.
- Use real running backend and frontend. No mocks.
- Use fresh test data per run (unique emails, etc.) and clean up if feasible.

## Running
- Start services as documented in the READMEs.
- Run each test. On failure, rerun once to rule out flakiness. Record both results.

## Report: `docs/test-report.md`
```markdown
# Test Report
Verdict: PASS | FAIL
Date: <date>

| Test | Journey | R-IDs | Result | Notes |
|------|---------|-------|--------|-------|

## Failures
### F-01 <title>
- R-ID:
- Steps:
- Expected:
- Actual:
- Responsible: backend-engineer | frontend-engineer | architect | product-owner
```

## Routing failures
Pick `To:` from the routing guide in `handoff-report`.

## After the run
- PASS: set tasks to `done`, handoff to `architect` requesting Ship Check.
- FAIL: one `handoff-report` per failure to the responsible agent. Leave tasks not `done`.

## Forbidden
- Editing a test to force a pass.
- Deleting or skipping a failing test.
- Fixing application code.
