# AI Contract
- Provider: OpenRouter
- Model: openrouter/free
- Backend module: api/internal/ai/
- Chat endpoint: POST /v1/messages
- Auth: none
- Timeout: 15 seconds
- Retries: 1
- Changed: 2026-12-01 the model chooses one predefined tool. The backend runs that tool's checked-in query. No query generation. The key stays required.
- Changed: 2026-12-01 R-01 and R-03 through R-09 are tool-call. Tool names stay. An unknown question, or no tool, asks for a stock question about this shop.

## Capability map
- R-02: tool-call (the model chooses one predefined stock tool from the question)
- R-01: tool-call (goods_on_hand, goods_received, and goods_sold)
- R-03: tool-call (out_of_stock)
- R-04: tool-call (running_low)
- R-05: tool-call (run_out_in_three_days)
- R-06: tool-call (top_sellers)
- R-07: tool-call (units_left)
- R-08: tool-call (reorder)
- R-09: tool-call (follow_up)

## Memory
- Mode: stateless
- Max turns: n/a
- Source: the model receives only the current question and the tool list. It is not sent the schema, any rows, prior answers, or `prior_product_ids`. The client sends `prior_product_ids` on `POST /v1/messages` for the follow-up tool.

## Backend integration interface
- Entrypoint: api/internal/ai/service.go
- Callable: `ChooseTool(ctx context.Context, question string) (ToolChoice, error)`
- `ToolChoice.Name`: one of `goods_on_hand`, `goods_received`, `goods_sold`, `out_of_stock`, `running_low`, `run_out_in_three_days`, `top_sellers`, `units_left`, `reorder`, `follow_up`. Empty means no tool.
- `ToolChoice.ProductName`: set only for `units_left`. Empty for every other tool.
- A name outside that list is no tool. `ChooseTool` returns an empty `Name` and a nil error.
- `shop` calls `ChooseTool`, then runs that tool's checked-in query. `ai` does not run SQL.
- There is no `select_shop` tool.

## System prompt
You help a shop owner by choosing one stock tool. Call exactly one tool when the question is about this shop's stock. For units left, pass the product name. For a follow-up about the previous answer, call follow_up and pass no arguments. If the question is not one of these stock questions, call no tool. Do not write SQL. Do not ask for the schema. Do not ask for rows.

## Error format (AI errors)
- Provider timeout: return 503 AI_PROVIDER_TIMEOUT
- Provider error: return 502 AI_PROVIDER_ERROR
- No tool, or an unknown tool: 200. One text part asks for a stock question about this shop. `product_ids` is `[]`.

### Tool: goods_on_hand
- R-IDs: R-01, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Goods on hand for every product in this shop
- Parameters: none
- Returns:
  { "products": [{ "id": 0, "name": "string", "quantity_on_hand": 0, "minimum_quantity": 0 }] }
- Errors: none. The screen parts are in `contracts/api.md`.

### Tool: goods_received
- R-IDs: R-01, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Each goods-received entry, oldest first
- Parameters: none
- Returns:
  { "receipts": [{ "product_id": 0, "name": "string", "received_on": "YYYY-MM-DD", "quantity": 0 }] }
- Errors: none. The screen parts are in `contracts/api.md`.

### Tool: goods_sold
- R-IDs: R-01, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Every sale in the shop, oldest first, plus the current 7-day UTC window
- Parameters: none
- Returns:
  { "window_start": "YYYY-MM-DD", "window_end": "YYYY-MM-DD", "sales": [{ "product_id": 0, "name": "string", "sold_on": "YYYY-MM-DD", "quantity": 0 }] }
- Errors: none. The screen parts are in `contracts/api.md`.

### Tool: out_of_stock
- R-IDs: R-03, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Products with no units left
- Parameters: none
- Returns:
  { "products": [{ "id": 0, "name": "string" }] }
- Errors: none. The screen parts are in `contracts/api.md`.

### Tool: running_low
- R-IDs: R-04, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Products that still have units at or below the minimum
- Parameters: none
- Returns:
  { "products": [{ "id": 0, "name": "string", "quantity_on_hand": 0 }] }
- Errors: none. A zero-unit product is absent. The screen parts are in `contracts/api.md`.

### Tool: run_out_in_three_days
- R-IDs: R-05, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Products estimated to run out in three days
- Parameters: none
- Returns:
  { "products": [{ "id": 0, "name": "string", "days_left": 0.0 }] }
- Errors: none. Days left and the window are in `docs/architecture.md`. The screen parts are in `contracts/api.md`.

### Tool: top_sellers
- R-IDs: R-06, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: At most five products by units sold in the 7-day UTC window
- Parameters: none
- Returns:
  { "products": [{ "id": 0, "name": "string", "units_sold": 0 }] }
- Errors: none. Rank rules are in `docs/architecture.md`. The screen parts are in `contracts/api.md`.

### Tool: units_left
- R-IDs: R-07, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Units on hand for one named product
- Parameters:
  - product_name: string, required, trimmed. `shop` case-folds it and matches `name_key`.
- Returns:
  { "found": true, "id": 0, "name": "string", "quantity_on_hand": 0 }
- `found` is false, and `id` is 0, when no product matches.
- Missing `product_name`: treat as no tool. Ask for a stock question about this shop.
- Errors: none. The screen parts are in `contracts/api.md`.

### Tool: reorder
- R-IDs: R-08, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: What to reorder, in the architecture order
- Parameters: none
- Returns:
  { "products": [{ "id": 0, "name": "string", "reason": "out_of_stock", "quantity_on_hand": 0, "days_left": 0.0 }] }
- `reason` is `out_of_stock`, `run_out`, or `low`. `days_left` is set only for `run_out`.
- Errors: none. Order rules are in `docs/architecture.md`. The screen parts are in `contracts/api.md`.

### Tool: follow_up
- R-IDs: R-09, R-02
- Execution: checked-in query in `api/internal/db/queries/`, run by `internal/shop`. `ai` does not run SQL.
- Description: Units on hand for the products named in the previous answer
- Parameters: none. The model does not receive `prior_product_ids`. `shop` reads them from the request.
- Returns:
  { "products": [{ "id": 0, "name": "string", "quantity_on_hand": 0 }] }
- No prior ids, or an empty list: `shop` does not run a query. The reply asks which products are meant. `product_ids` is `[]`.
- Errors: none. The screen parts are in `contracts/api.md`.
