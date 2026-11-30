# AI Inventory Assistant

One example grocery shop. Ask stock questions in the browser. OpenRouter picks one predefined tool. The API runs that tool's checked-in query. Needs Go 1.26, pnpm, and an OpenRouter key.

## Run

API, in `api/`. The process reads the environment. It does not load `.env` by itself.

```bash
cp .env.example .env
# set OPENROUTER_API_KEY in .env
set -a && source .env && set +a
go mod download
go run ./cmd/api
```

`go run ./cmd/api` applies migrations, seeds the shop once, and listens on port 8080. `GET http://localhost:8080/health` returns 200. Delete `api/data/shop.db` to seed again.

Web, in `web/`, in a second terminal:

```bash
cp .env.example .env
pnpm install
pnpm dev
```

Open http://localhost:3000. `web/.env` sets `NEXT_PUBLIC_API_URL=http://localhost:8080`.

## Prompts to test

Type these in order. The API log line `tool chosen` names the tool.

- What goods do we have on hand? — `goods_on_hand`. Rice 40, Cooking oil 4, Sugar 6, Biscuits 0, Soap 12, Lentils 18, Salt 15.
- What goods have we received? — `goods_received`. One receipt per product, November 2026.
- What goods have we sold? — `goods_sold`. Soap has no sales.
- Which products are running low? — `running_low`. Cooking oil and Sugar. Biscuits is out, so it is absent.
- Which products are out of stock? — `out_of_stock`. Biscuits.
- Which products might run out within the next three days? — `run_out_in_three_days`. On 2026-11-29 UTC this is Sugar (about 2 days). Cooking oil lasts about 4 days, so it is absent.
- Which products sold the most over the last 7 days? — `top_sellers`. On 2026-11-29 UTC: Sugar 21, Rice 14, Lentils 10, Salt 8, Cooking oil 7.
- How many units of those products are remaining? — `follow_up`. Units left for the products in the previous answer. Ask this right after top sellers.
- How many units of Rice are remaining? — `units_left`. Rice has 40.
- Which products should I reorder first? — `reorder`. On 2026-11-29 UTC: Biscuits, then Sugar, then Cooking oil. Rice is absent.
- What is the weather? — no tool. The reply asks for a stock question about this shop.

The three buttons on the empty chat are out of stock, running low, and reorder.

The 7-day window is today UTC plus the six dates before it. Sales in the seed stop on 2026-11-29, so top sellers, run-out, and reorder change after that date. On-hand counts stay the same.
