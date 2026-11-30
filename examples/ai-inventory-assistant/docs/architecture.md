# Architecture: AI Inventory Assistant

## 1. Decisions
- Target: prototype
- Storage level: 4. Answers come from one example shop (R-01 to R-09). Levels 1–3 have no shared shop file. SQLite keeps it after a restart.
- User answers: prototype, on this computer. One owner and one browser. The SQLite file survives a restart. No sign-in. Pace and top sellers use the last 7 UTC dates, including today. Reorder is out of stock, then soonest run-out, then other low stock. AI is OpenRouter `openrouter/free`. Backend is Go, as you asked, with React, Tailwind, and SQLite.
- Rejected: FastAPI + SQLite (gives up Go). Go + PostgreSQL (gives up SQLite). The Go default database is PostgreSQL. SQLite stays for this demo. A later move rewrites the SQL.
- Assumptions: seed dates are fixed. "Today" is the UTC date. A product name matches after trim and case-fold. One model call per question.

## 2. Stack
- Backend: go. Echo v5.4.7. Go 1.25. Validator v10.30.6. No JWT and no password hash.
- Web: Next.js 16.4.6, React 19.3.1, TypeScript 5.9.3, Tailwind CSS 4.3.5, ESLint 9.39.5, pnpm. Default web, plus your React and Tailwind choice. TypeScript stays on 5.9.3. ESLint stays on 9 because the Next lint plugins do not accept 10.
- Mobile: none
- Database: SQLite, `modernc.org/sqlite` v1.63.0, `database/sql`. sqlc v1.31.1, engine sqlite. `golang-migrate` v4.20.1 runs on API startup.
- Auth: none
- AI provider: OpenRouter, model `openrouter/free`, `https://openrouter.ai/api/v1`. The server computes the figures. The model writes the sentence. Sent: the question, prior product names, and those figures. Not sent: the API key.
- Containers and hosting: none

## 3. Repo layout
- Backend root: `api/`
- Web root: `web/`
- Mobile root: none

```
api/
  cmd/api/main.go
  internal/config/       # only place that reads env
  internal/logging/      # only place that creates a logger
  internal/httpx/        # contract error format
  internal/db/queries/   # .sql files
  internal/db/gen/       # sqlc output, never edited
  internal/shop/         # seed, calculations, messages handler
  internal/ai/           # the only code that calls OpenRouter
  migrations/
  sqlc.yaml
  go.mod
web/
  src/app/               # one route, /
  src/components/
  src/lib/api/
  src/lib/config.ts
  src/lib/logger.ts
  next.config.ts         # output standalone
```

- `shop` may call `ai` and `db`. Nothing outside `ai/` calls OpenRouter.
- No `internal/auth`. This prototype has no login.
- Web route: `/` only. Empty, thinking, and chat are states of that page.

## 4. Commands
- api, in `api/`: `go mod download`; `sqlc generate`; `go run ./cmd/api`; `go test -race ./...`; `golangci-lint run`; `gofmt -l .` (must print nothing); `go build ./...`
- api migration, in `api/`: `migrate create -ext sql -dir migrations -seq <name>`. The API applies `migrations/` on startup.
- web, in `web/`: `pnpm install`; `pnpm dev`; `pnpm lint`; `pnpm exec tsc --noEmit`; `pnpm build`

## 5. Data model
- Product: id int, name string, name_key string unique, quantity_on_hand int, minimum_quantity int
- Receipt: id int, product_id int, received_on date, quantity int
- Sale: id int, product_id int, sold_on date, quantity int
- On hand / minimum: Rice 40/10, Cooking oil 4/6, Sugar 6/12, Biscuits 0/8, Soap 12/4, Lentils 18/6, Salt 15/5.
- Receipts, 2026: Rice 11-02 60, Cooking oil 11-03 15, Sugar 11-04 33, Biscuits 11-05 18, Soap 11-06 12, Lentils 11-08 28, Salt 11-09 23.
- Sales, 2026: Biscuits 11-10 8; Rice 11-16 6; Cooking oil 11-18 4; Sugar 11-20 6; Biscuits 11-20 6; Rice 11-23 2; Sugar 11-24 3; Lentils 11-25 2; Cooking oil 11-25 1; Salt 11-26 2; Sugar 11-26 3; Rice 11-27 4; Biscuits 11-27 1; Lentils 11-28 3; Cooking oil 11-28 2; Sugar 11-28 3; Rice 11-29 8; Sugar 11-29 12; Lentils 11-29 5; Salt 11-29 6; Cooking oil 11-29 4; Biscuits 11-29 3. Soap has no sales.
- The chat never writes these rows. Delete the file to seed again.

## 6. Auth
- None

## 7. API conventions
- Base path and version: `/v1` on port `8080`
- Error format: `{ "error": { "code": "STRING_CODE", "message": "human text", "details": [] } }`
- Pagination: none
- Contract file: contracts/api.md

## 8. Data flow
- The seed writes the shop once. The shop service calculates. The model only phrases the server's rows. The browser keeps the transcript and sends `prior_product_ids` from the last response.
- Window: today UTC and the six dates before it. Days left = units on hand / (units sold in the window / 7), real division. List a run-out when days left is 3 or fewer. Zero sales in the window means no estimate. Zero on hand is out of stock, not a run-out.
- Top sellers: units sold in that window, highest first, then name A–Z, at most 5. A zero in the window is absent.
- Reorder, each product once: on hand 0, name A–Z; then run-out, soonest then A–Z; then on hand above 0 and at or below the minimum, fewest units then A–Z.
- Example when today is 2026-11-29 (window 23–29 Nov). Sugar sold 21, pace 3 a day, 6 on hand lasts 2 days, so it is listed and called an estimate. Cooking oil sold 7, lasts 4 days, so it is not listed. Soap has no sales, so no estimate. Top sellers: Sugar 21, Rice 14, Lentils 10, Salt 8, Cooking oil 7. Biscuits sold 4 and is off that list. Reorder: Biscuits, Sugar, Cooking oil. Rice is above its minimum and lasts more than 3 days, so it is absent.
- A later UTC date moves the window. The stored dates stay.

## 9. Logging
- Structured JSON, one line per entry, `log/slog` to stderr.
- Levels: debug, info, warn, error.
- Every request log has: request_id, method, path, status, duration_ms.
- Never log the API key, the question, or the model reply.

## 10. Config
- Source: environment variables, loaded and validated once at startup. Fail fast if a required one is missing.
- Required: `DATABASE_URL`, `CORS_ORIGINS`, `OPENROUTER_API_KEY`. Web: `NEXT_PUBLIC_API_URL`.
- Defaults: `OPENROUTER_MODEL=openrouter/free`, `OPENROUTER_BASE_URL=https://openrouter.ai/api/v1`, `PORT=8080`.
- `SECRET_KEY` is not used. Secrets are never committed.

## 11. Run and deploy
- Local API, in `api/`: copy `.env.example` to `.env`, then `go run ./cmd/api`.
- Local web, in `web/`: copy `.env.example` to `.env`, then `pnpm dev`.
- Host: this computer
- Steps: none. No deploy doc in this prototype.

## 12. Limits
- This is the prepared example shop, not the owner's spreadsheets.
- Refresh clears the chat. The shop file remains.
- The 7-day lists change after 29 Nov 2026 because they follow today's UTC date.
- A run-out figure is an estimate, not a promise.
- The free model is about 20 requests a minute and 50 a day. If it fails, the answer is an error. The app does not invent the sentence.
- Peak: one person, under 10 connections, under 1 request a second. The model call times out at 20 seconds, then one retry. Test with `go test -race ./...`. No load test.
- There is no login.

## 13. Upgrade path
- An MVP adds real stock entry, sign-in, a backup step, and `docker compose`. PostgreSQL means rewriting the SQL.
