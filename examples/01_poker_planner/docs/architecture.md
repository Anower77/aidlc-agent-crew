# Architecture: Planning Poker Demo

## 1. Stack
| Layer | Choice | Reason (1 line) |
|-------|--------|-----------------|
| Frontend | One static HTML page | Each browser tab is one PC for the demo. |
| Backend | none | Tabs share one localStorage key. No server. |
| Database | none | The only store is localStorage in the browser. |
| Auth | none | The demo has no accounts. |

## 2. Repo layout
- Backend root: none
- Frontend root: `web/`
- Contract file: none

```
web/
  README.md
  index.html
  styles.css
tests/e2e/
```

No `api/`, `config/`, `logger/`, `auth/`, or backend root. One localStorage key, `votes`. No query string.

## 3. Data model
| Entity | Fields (name: type) | Notes |
|--------|---------------------|-------|
| Votes | Person 1, Person 2, Person 3: "1" \| "2" \| "3" or absent | localStorage key `votes`, one JSON object. Every tab on http://localhost:8765 reads it. A tab that writes also redraws its own summary. Other tabs redraw when the window storage event fires. |

## 4. Auth
- Method: none
- Token/session lifetime: none
- Where stored on client: none
- Protected routes rule: none

## 5. API conventions
- Base path / versioning: none
- Error format: none (no API)
- Pagination: none
- Contract file: none

## 6. Logging
- Format: none
- Levels: none
- Every request log includes: none
- Never log: choices or anything else. The page does not log.

## 7. Config
- Source: none. No environment variables.
- Required vars: none. No `.env` and no `.env.example`.
- Secrets: none

## 8. Conventions
- One page: `web/index.html`. Voters submit on it. Scrum master view is a button on the same page.
- Lint: none. No package and no build.
- E2E: one Playwright script, `npx --yes playwright test` from `tests/e2e/`. Dev-only. Do not add `package.json`.
- States: not submitted, the submitted row, and an error if Submit is clicked with no person or no choice. No loading state.

## 9. Deployment (minimal)
Local: from `web/`, run `python3 -m http.server 8765` and open `http://localhost:8765/` once per person. Three tabs stand in for three PCs. Production is this same static file on any static host over HTTPS.
