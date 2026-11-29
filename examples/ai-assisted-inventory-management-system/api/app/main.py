import sys
import time
import uuid
from pathlib import Path

from alembic.config import Config
from fastapi import FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware

from alembic import command
from app.core.config import load_settings
from app.core.errors import register_exception_handlers
from app.core.logging import get_logger
from app.inventory.router import router


def run_migrations() -> None:
    api_root = Path(__file__).resolve().parents[1]
    root = str(api_root)
    if root not in sys.path:
        sys.path.insert(0, root)
    config = Config(str(api_root / "alembic.ini"))
    command.upgrade(config, "head")


def create_app() -> FastAPI:
    settings = load_settings()
    run_migrations()
    logger = get_logger()
    app = FastAPI()
    register_exception_handlers(app)

    @app.middleware("http")
    async def log_requests(request: Request, call_next):
        request_id = str(uuid.uuid4())
        request.state.request_id = request_id
        started = time.perf_counter()
        status = 500
        try:
            response = await call_next(request)
            status = response.status_code
            return response
        finally:
            duration_ms = int((time.perf_counter() - started) * 1000)
            logger.info(
                "request",
                extra={
                    "request_id": request_id,
                    "method": request.method,
                    "path": request.url.path,
                    "status": status,
                    "duration_ms": duration_ms,
                },
            )

    origins = [item.strip() for item in settings.cors_origins.split(",") if item.strip()]
    app.add_middleware(
        CORSMiddleware,
        allow_origins=origins,
        allow_methods=["*"],
        allow_headers=["*"],
    )
    app.include_router(router, prefix="/v1")

    @app.get("/health")
    def health() -> dict[str, str]:
        return {"status": "ok"}

    logger.info("api_start")
    return app


app = create_app()
