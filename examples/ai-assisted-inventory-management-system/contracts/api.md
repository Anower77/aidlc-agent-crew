# API Contract
- Base URL: `http://localhost:8000` locally. The web app uses `NEXT_PUBLIC_API_URL`.
- Auth: `Authorization: Bearer <token>` unless the endpoint says none
- Content type: application/json
- Naming: snake_case
- Version: v1

## Error format (all errors)
{ "error": { "code": "STRING_CODE", "message": "human text", "details": [] } }

## Common errors
- 400 VALIDATION_ERROR: request breaks the contract
- 401 UNAUTHENTICATED: missing or invalid token
- 401 INVALID_LOGIN: email or password does not match
- 403 FORBIDDEN: not allowed
- 404 NOT_FOUND: this account has no such product
- 409 EMAIL_TAKEN: an account with that email exists
- 409 NAME_TAKEN: this account already has that name
- 503 AI_UNAVAILABLE: the model key is missing, or the model did not answer
- 503 EMAIL_UNAVAILABLE: SMTP is not configured
- 500 INTERNAL_ERROR

## Stock rules
- `out`: `quantity_on_hand` is 0. `stock_status` is `out`. It is not low.
- `low`: `quantity_on_hand` is greater than 0, and either the minimum is set and `quantity_on_hand` is less than or equal to it, or the minimum is null and `quantity_on_hand * 5 <= units_added`. `stock_status` is `low`.
- Otherwise `stock_status` is `ok`. A set minimum replaces the ratio. The ratio is not also applied.
- `units_added` changes only on create and on a receipt. A shelf set or a sale does not change it.
- A sale sets `quantity_on_hand` to the current count minus the sold count, and never below 0. The sale is still accepted.
- Purchase list: every low product, plus every out product whose minimum is set. Out with no minimum is not on it.
- Fewer than N: `quantity_on_hand` is less than N, including 0. This is not the low list.
- The client shows `stock_status` from the response. It does not calculate these rules again.
- List order is name, ascending, case-insensitive.

## Product
{
  "id": "string",
  "name": "string",
  "quantity_on_hand": 0,
  "units_added": 0,
  "purchase_price": "0.00",
  "selling_price": "0.00",
  "supplier_name": "string or null",
  "minimum_quantity": 0,
  "stock_status": "ok"
}
- `minimum_quantity` is an integer or null. null means no minimum.
- Prices are strings with two decimal places in every response. They are taka.
- The client never sends `id`, `units_added`, or `stock_status`.

## GET /health
- Auth: none
- Success: 200 { "status": "ok" }

### POST /v1/auth/signup
- R-IDs: -
- Auth: none
- Request body:
  - email: string, required, one `@`, stored lowercased
  - password: string, required, 8 to 128 characters
- Success: 201
  { "id": "string", "email": "string", "token": "string" }
- Errors:
  - 409 EMAIL_TAKEN: email already exists
  - 400 VALIDATION_ERROR: invalid field

### POST /v1/auth/login
- R-IDs: -
- Auth: none
- Request body:
  - email: string, required
  - password: string, required
- Success: 200
  { "id": "string", "email": "string", "token": "string" }
- Errors:
  - 401 INVALID_LOGIN: email or password does not match

### POST /v1/auth/forgot-password
- R-IDs: -
- Auth: none
- Request body:
  - email: string, required
- Success: 200 { "status": "ok" }
- The response is the same when the email has no account.
- When the account exists, the mail links to `{PUBLIC_WEB_URL}/reset-password?token=`.
- Errors:
  - 503 EMAIL_UNAVAILABLE: SMTP is not configured
  - 400 VALIDATION_ERROR: invalid email

### POST /v1/auth/reset-password
- R-IDs: -
- Auth: none
- Request body:
  - token: string, required
  - password: string, required, 8 to 128 characters
- Success: 200 { "status": "ok" }
- Errors:
  - 400 INVALID_RESET: token is missing, used, or expired
  - 400 VALIDATION_ERROR: password is too short or too long

### POST /v1/products
- R-IDs: R-01
- Auth: bearer
- Request body:
  - name: string, required, 1 to 120 characters after trim
  - quantity_on_hand: integer, required, 0 to 1000000. This is the starting quantity.
  - purchase_price: string, required, taka, 0 to 99999999.99, up to 2 decimal places
  - selling_price: string, required, same price rules
  - supplier_name: string, optional, 1 to 120 characters after trim. Omit, empty, or null stores null.
- The server sets `units_added` to the starting quantity.
- Success: 201, one Product
- Errors:
  - 409 NAME_TAKEN: this account already has that name
  - 400 VALIDATION_ERROR: invalid field
  - 401 UNAUTHENTICATED

### GET /v1/products
- R-IDs: R-03, R-07, R-08
- Auth: bearer
- Query:
  - view: string, optional, `all` (default), `out`, or `low`
- Search is done on the device from this list. There is no search query.
- Success: 200 { "products": [ Product, ... ] }
- Errors:
  - 400 VALIDATION_ERROR: view is not all, out, or low
  - 401 UNAUTHENTICATED

### PATCH /v1/products/{id}
- R-IDs: R-02, R-03, R-06
- Auth: bearer
- Request body, at least one field:
  - name: string, optional, 1 to 120 characters after trim
  - purchase_price: string, optional, price rules
  - selling_price: string, optional, price rules
  - supplier_name: string or null, optional. null or empty clears it.
  - quantity_on_hand: integer, optional, 0 to 1000000. This is a shelf set. It does not change `units_added`.
  - minimum_quantity: integer or null, optional, 0 to 1000000. null clears the minimum.
- A field that is left out stays as it is. Sending `quantity_on_hand` does not record a receipt or a sale.
- Success: 200, one Product
- Errors:
  - 404 NOT_FOUND
  - 409 NAME_TAKEN
  - 400 VALIDATION_ERROR: no fields, or a field breaks the rules
  - 401 UNAUTHENTICATED

### POST /v1/products/{id}/receipts
- R-IDs: R-04
- Auth: bearer
- Request body:
  - quantity: integer, required, 1 to 1000000
- Adds `quantity` to both `quantity_on_hand` and `units_added`.
- Success: 200, one Product
- Errors:
  - 404 NOT_FOUND
  - 400 VALIDATION_ERROR: quantity is not an integer in range, or the stored total would pass 1000000
  - 401 UNAUTHENTICATED

### POST /v1/sales
- R-IDs: R-05
- Auth: bearer
- Request body:
  - lines: array, required, 1 to 30 items
  - lines[].product_id: string, required
  - lines[].quantity: integer, required, 1 to 1000000
- The same `product_id` must not appear twice.
- All lines save or none save. Each line lowers that product's `quantity_on_hand` and stops at 0.
- Success: 200 { "products": [ Product, ... ] } in the same order as `lines`
- Errors:
  - 404 NOT_FOUND: a line names a missing product. Nothing is saved.
  - 400 VALIDATION_ERROR: empty, too many lines, a duplicate, or a bad quantity
  - 401 UNAUTHENTICATED

### POST /v1/chat/messages
- R-IDs: R-09, R-10
- Auth: bearer
- Request body:
  - text: string, required, 1 to 500 characters after trim
- The server asks the model for an intent, then fills numbers from Stock rules. A question with a character in the Bangla block U+0980–U+09FF uses the Bangla sentence. Any other question uses the English sentence.
- Success: 200
  { "reply": "string", "items": [ { "name": "string", "quantity_on_hand": 0 } ] }
- `items` is empty for a single count and for a question that is not a list.
- Count, product found, English: `You have {n}.`
- Count, product found, Bangla: `আপনার কাছে {n}টি আছে।`
- Count, name not in the shop, English: `That product is not in the shop.`
- Count, name not in the shop, Bangla: `এই পণ্য দোকানে নেই।`
- Fewer than N, English and Bangla: `{name} {n}` for each match, joined with `, `, in list order. No other product is included. `items` is that same list.
- Fewer than N, none, English: `None.`
- Fewer than N, none, Bangla: `কোনোটিই না।`
- Purchase, English reply: `Buy these.`
- Purchase, Bangla reply: `এই পণ্যগুলো কিনুন।`
- Purchase `items` are the purchase list. An empty purchase list uses reply `Nothing to buy.` or `কোনো পণ্য কেনার দরকার নেই।` and `items` is empty.
- A question that is none of these returns the model's sentence and empty `items`.
- Errors:
  - 400 VALIDATION_ERROR: text is empty or longer than 500
  - 401 UNAUTHENTICATED
  - 503 AI_UNAVAILABLE: key missing, timeout, or the model did not return an intent
