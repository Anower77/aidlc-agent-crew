# API Contract
- Base URL: `http://localhost:8080`
- Auth: none
- Content type: application/json
- Naming: snake_case
- Version: v1

## Error format (all errors)
{ "error": { "code": "STRING_CODE", "message": "human text", "details": [] } }

`details` is an array of strings.

## Common errors
- 400 VALIDATION_ERROR: request breaks the contract
- 404 NOT_FOUND
- 500 INTERNAL_ERROR
- 502 AI_PROVIDER_ERROR: the model provider failed
- 503 AI_PROVIDER_TIMEOUT: the model provider timed out

There is no 401.

## GET /health
- Auth: none
- Success: 200 { "status": "ok" }

### POST /v1/messages
- R-IDs: R-01, R-02, R-03, R-04, R-05, R-06, R-07, R-08, R-09
- Auth: none
- Request body:
  - text: string, required, trimmed length 1 to 500
  - prior_product_ids: array of integers, optional. Product ids from the previous response, in that order. Omit or send `[]` when there is no earlier answer.
- Success: 200
  { "reply": "string", "product_ids": [1], "parts": [ { "type": "text", "text": "string" }, { "type": "lines", "title": "string", "rows": [ { "label": "string", "value": "string", "detail": "string" } ] } ] }
- `detail` is optional and only used on "On hand" rows.
- The screen renders `parts` in order. `reply` is the same answer as plain text. Do not show both.
- `product_ids` are the products this answer named, in display order.
- The model chooses one predefined tool. The backend runs that tool's checked-in query. Tools are in `contracts/ai.md`. The model is not sent the schema or any rows.
- No tool, or a question that is not a stock question: one text part asks for a stock question about this shop. `product_ids` is `[]`.
- Changed: 2026-12-01 the model chooses a predefined tool. The backend runs that tool's checked-in query. No query generation. The OpenRouter key stays required.
- Errors:
  - 400 VALIDATION_ERROR: `text` missing, blank, or over 500 characters, or `prior_product_ids` is not an array of integers
  - 502 AI_PROVIDER_ERROR: the provider failed
  - 503 AI_PROVIDER_TIMEOUT: the provider timed out
  - 500 INTERNAL_ERROR

## What the parts contain
Dates in labels use `D Mon` in English, such as `2 Nov`. The shop list order is seed order.

- Goods on hand: a text part, then lines titled `On hand`. `label` is the product name. `detail` is `min <minimum>`. `value` is the units on hand. `product_ids` is every product.
- Goods received: lines titled `Goods received`, oldest first. `label` is `<name> · <D Mon>`. `value` is the quantity received. `product_ids` is the products mentioned, first-seen order.
- Goods sold: a text part naming the current 7-day UTC window, then lines titled `Goods sold`, oldest first, every sale in the shop. `label` is `<name> · <D Mon>`. `value` is the quantity sold. `product_ids` is the products mentioned, first-seen order.
- Out of stock: one text part. It names each product with no units left. `product_ids` is those products. Order is not significant.
- Running low: one text part. It names each product that still has units at or below its minimum, and how many are left. It does not call a zero-unit product running low. `product_ids` is those products. Order is not significant.
- Run out in three days: one text part. It names each listed product, says the figure is an estimate from past sales, and gives the days left. Rules are in `docs/architecture.md`. `product_ids` is the listed products, soonest first.
- Top sellers: a text part, then lines in rank order. `label` is `<rank>. <name>`. `value` is `<units> sold`. At most 5. `product_ids` follows that rank.
- Units left, product found: one text part with the product name and the units on hand. `product_ids` has that id.
- Units left, product missing: one text part that says that product is not in the shop. `product_ids` is `[]`.
- Reorder: lines in the architecture's reorder order. `label` is `<rank>. <name>`. `value` is `None left`, `About <n> days`, or `<units> left`. `<n>` is days left rounded to the nearest whole number. The text part calls a run-out row an estimate. `product_ids` follows the list.
- Follow-up with prior ids: one text part, or lines, with a quantity for each known prior id, in that same order. `product_ids` echoes the known ids.
- Follow-up with no prior ids: one text part that asks which products are meant. `product_ids` is `[]`.
- No match: one text part that asks for a stock question about this shop. `product_ids` is `[]`.
