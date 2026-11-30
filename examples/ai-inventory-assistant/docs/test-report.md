# Test Report
- Verdict: PASS
- Stage: MVP
- Date: 2026-12-01
- Stack started with docker compose: no

Prototype target. No compose file. The API was started with `go run ./cmd/api` in `api/`, using the variables already in `api/.env`. The web app was started with `pnpm dev` in `web/`. Both were up before the tests: `GET /health` returned ok, and `http://localhost:3000` returned 200. The OpenRouter key was not printed or copied.

## Results
- check what needs attention | Journey: J-01 | R-IDs: R-01, R-02, R-03, R-04, R-05 | PASS | First run. Empty chat with the three suggested questions, then goods on hand, goods received, goods sold, running low, out of stock, and a three-day run-out estimate through the chat page.
- decide today's reorder | Journey: J-02 | R-IDs: R-06, R-07, R-08, R-09 | PASS | First run. Top sellers, a follow-up for units left on those products, units left for Rice, and reorder order through the chat page.

## Failures
- None

## Manual checks for the user
- None. This product has no mobile screens.
