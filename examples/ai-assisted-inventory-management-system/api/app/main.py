from fastapi import FastAPI

from app.core.config import load_settings
from app.core.logging import get_logger


def create_app() -> FastAPI:
    load_settings()
    logger = get_logger()
    app = FastAPI()

    @app.get("/health")
    def health() -> dict[str, str]:
        return {"status": "ok"}

    logger.info("api_start")
    return app


app = create_app()
