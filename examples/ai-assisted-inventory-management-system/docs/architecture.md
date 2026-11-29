# Architecture: Smart Shop Inventory

## 1. Decisions
- Target: mvp
- Storage level: 4. Counts and prices must remain after the owner leaves and after a restart. Levels 1–3 lose them.
- User answers: take the recommended option for a city-shop MVP.
  - Sign-in: email and password. Stock and prices are private.
  - Accounts: open sign-up. The PRD has no admin.
  - Roles: shop owner only. An account sees only its own products.
  - Forgotten password: email reset link.
  - Host: one managed host. The host does HTTPS. Compose starts the app.
  - Peak at once: under 100. Fresh data on load and on save. No staff back office.
  - Database: PostgreSQL. A later SQL database is a URL and migration change. Only inventory services use the session.
  - Client: the website only. The owner installs it on the phone. No Android app.
- Assumptions: one owner per account, a few hundred products, prices are taka.

## 2. Stack
- Backend: fastapi, because R-09 and R-10 are a Python model call. Rejected django: no back office, one role, few entities. Rejected go: under 100 users and no live fan-out.
- Pins: Python 3.12, FastAPI 0.165.0, uvicorn 0.55.0, Pydantic 2.14.4, pydantic-settings 2.16.3, SQLAlchemy 2.1.9, Alembic 1.20.1, psycopg 3.3.9, PyJWT 2.15.1, pwdlib 0.4.2, openai 3.60.0, httpx 0.29.0, pytest 9.2.0, ruff 0.17.6.
- Web: Next.js 16.4.6, React 19.3.1, TypeScript 5.9.3, Tailwind CSS 4.3.5, pnpm. It is the phone app.
- PWA: `src/app/manifest.ts`, name `Your Shop`, display `standalone`, start `/`. Icons `public/icon-192.png` and `public/icon-512.png`. `public/sw.js` is registered on load and does not cache stock. No PWA library.
- Database: PostgreSQL in Docker, named volume. Major version is pinned in compose. Columns stay portable. `name_key` is a normal string, not a database-specific index expression.
- Auth: pwdlib argon2id and JWT. Default for fastapi.
- AI provider: OpenAI, model `gpt-4o-mini`. Sent: product name, quantity on hand, units added, minimum, stock status, and the question. Not sent: prices, supplier, or email.
- Containers and hosting: Compose services `db`, `api`, `web`. No Caddy. No cache, queue, or second service.

## 3. Repo layout
- Backend root: `api/`
- Web root: `web/`
- Mobile root: none

```
api/
  Dockerfile
  app/main.py
  app/core/       # config, logging, errors, stock math
  app/db/         # engine and session only
  app/inventory/  # products, receipts, sales, chat route
  app/ai/         # the only code that calls OpenAI
  alembic/
  tests/
  pyproject.toml
web/
  Dockerfile
  src/app/        # routes and manifest.ts
  src/components/
  src/lib/api/    # one client, one function per endpoint
  src/lib/config.ts
  src/lib/logger.ts
  src/lib/auth/
  public/sw.js
  public/icon-192.png
  public/icon-512.png
  next.config.ts  # output standalone
```

- `inventory` may call `core` and `ai`. No other feature folder exists. Nothing outside `ai/` imports the OpenAI SDK.
- Handlers call inventory services. Those services are the only writers and the only callers of `app/db/session.py`.
- Web routes: `/sign-in`, `/sign-up`, `/forgot-password`, `/reset-password`, `/`, `/products/new`, `/chat`.
- `/` is the products screen, its filters, and the edit, add-stock, and record-sold modals.

## 4. Commands
- api, in `api/`: `uv sync`; `uv run uvicorn app.main:app --reload`; `uv run pytest`; `uv run ruff check .`; `uv run ruff format --check .`
- api migration, in `api/`: `uv run alembic revision --autogenerate -m "<message>"` then `uv run alembic upgrade head`
- web, in `web/`: `pnpm install`; `pnpm dev`; `pnpm lint`; `pnpm exec tsc --noEmit`; `pnpm build`
- Stack, at this example root: `docker compose up --build -d` and `docker compose down`
- End to end, in `tests/e2e/`: `pnpm exec playwright test`

## 5. Data model
- User: id uuid, email string unique, password_hash string
- PasswordReset: id uuid, user_id uuid, token_hash string, expires_at datetime, used_at datetime or null
- Product: id uuid, owner_id uuid, name string, name_key string, quantity_on_hand int, units_added int, purchase_price decimal, selling_price decimal, supplier_name string or null, minimum_quantity int or null
- Unique (owner_id, name_key). name_key is the trimmed, case-folded name.

## 6. Auth
- Sign-in: email and password. The hash is argon2id. The plain password is never stored.
- Accounts created by: open sign-up.
- Roles: shop owner. That owner may create, read, and update only their products. Another account's product is a 404.
- Sessions: JWT, 30 days, header `Authorization: Bearer`. The browser keeps it in localStorage.
- Recovery: the email links to `{PUBLIC_WEB_URL}/reset-password?token=`. The token lasts 1 hour, works once, and only its SHA-256 is stored. Sign out deletes the token on the device.

## 7. API conventions
- Base path: `/v1`. `GET /health` is outside `/v1`.
- Error format: `{ "error": { "code": "STRING_CODE", "message": "human text", "details": [] } }`
- Pagination: none. One response returns that owner's products.
- Contract file: contracts/api.md

## 8. Data flow
- The owner writes quantity on hand by creating a product, setting the shelf count, recording a receipt, or recording a sale. It is stored on the product and shown on the next load and in the save response.
- units_added is the starting quantity plus receipts. A shelf set or a sale does not change it.
- `app/core/stock.py` is the only low, out, and purchase calculator. Chat calls it. The model does not choose a number. Rules: contracts/api.md, Stock rules.
- The model returns an intent only: `count` plus a stored name, `below` plus an integer, `purchase`, or `other`. The server writes the reply for the first three from the database. `other` is the model's sentence from the snapshot.
- Worked sale: 3 on hand and a sale of 5 becomes 0, and units_added stays. A later sale stays 0.
- Worked low: 10 of 100 added, no minimum, is low because 10 * 5 <= 100. 1 of 5 added is low. 2 of 5 is not. A set minimum replaces this ratio.
- Worked purchase: on hand 0 with a minimum is not low, and it is on the purchase list. On hand 0 with no minimum is not.

## 9. Logging
- JSON, one line, created only in `app/core/logging.py`.
- Levels: debug, info, warn, error.
- Every request log has request_id, method, path, status, duration_ms.
- Never log passwords, tokens, secrets, prompts, model replies, or a full email address.

## 10. Config
- Environment variables, loaded once in `app/core/config.py`. A missing `DATABASE_URL` or `SECRET_KEY` stops startup.
- Names are listed in each root's `.env.example`.
- Secrets are never committed. AI calls time out at 20 seconds and retry once.

## 11. Run and deploy
- Local: `docker compose up --build`
- Host: one managed host. HTTPS is the host's. API port 8000. Web port 3000. Do not publish the database port.
- Backup: `docker compose exec db pg_dump -U shop shop > backup.sql`
- Restore: `docker compose exec -T db psql -U shop -d shop < backup.sql`
- `docs/deploy.md` is written by devops-engineer and includes these two commands.

## 12. Limits
- The on-screen chat is lost on refresh. Products, prices, and counts are not.
- Sign out does not cancel a copied token. It works until it expires.
- Reset mail needs SMTP. Chat needs an OpenAI key. Stock screens work without them.
- A Bangla product question is answered only if the model copies the stored name. The reply then uses that name and the stored count.
- A question that is not a count, a fewer-than, or a purchase can be wrong.
- Sale dates are not stored. Selling changes the count, and there is no second cutoff for how often it sells.
- The whole product list is one response. Two phones on one account: the last save wins.
- The web token is readable by a script on the page.
- The installed site still needs the network to load and save stock. Nothing is kept offline.

## 13. Upgrade path
- Move the web token to an httpOnly cookie.
- Add a sale ledger only if a later requirement needs sale dates.
- Swap the SQL database through `DATABASE_URL` and migrations. Do not add another data-access layer.
- Add Caddy only if the app moves to a server we operate.
- Add a store app only if a later requirement asks for one.
