# API

FastAPI skeleton. Feature work is T-01, T-02, and T-03 in `docs/tasks.md`.

- Copy `.env.example` to `.env`.
- Install: `uv sync`
- Run: `uv run uvicorn app.main:app --reload`
- `GET /health` returns `{"status": "ok"}`.
- Database access goes through `app/db/session.py` only.
