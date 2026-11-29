from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

from app.core.logging import get_logger


class AppError(Exception):
    def __init__(
        self,
        status_code: int,
        code: str,
        message: str,
        details: list | None = None,
    ) -> None:
        super().__init__(message)
        self.status_code = status_code
        self.code = code
        self.message = message
        self.details = details or []


def error_body(code: str, message: str, details: list | None = None) -> dict:
    return {"error": {"code": code, "message": message, "details": details or []}}


def register_exception_handlers(app: FastAPI) -> None:
    @app.exception_handler(AppError)
    async def app_error_handler(request: Request, exc: AppError) -> JSONResponse:
        if exc.status_code >= 500:
            get_logger().error(
                "app_error",
                extra={
                    "code": exc.code,
                    "path": request.url.path,
                    "status": exc.status_code,
                    "request_id": getattr(request.state, "request_id", None),
                },
            )
        return JSONResponse(
            status_code=exc.status_code,
            content=error_body(exc.code, exc.message, exc.details),
        )

    @app.exception_handler(RequestValidationError)
    async def validation_handler(request: Request, exc: RequestValidationError) -> JSONResponse:
        details = []
        for item in exc.errors():
            loc = [str(part) for part in item.get("loc", []) if part != "body"]
            field = ".".join(loc) if loc else "body"
            details.append({"field": field, "message": item.get("msg", "invalid")})
        return JSONResponse(
            status_code=400,
            content=error_body("VALIDATION_ERROR", "request breaks the contract", details),
        )

    @app.exception_handler(Exception)
    async def unhandled_handler(request: Request, exc: Exception) -> JSONResponse:
        get_logger().error(
            "unhandled_error",
            extra={
                "path": request.url.path,
                "status": 500,
                "request_id": getattr(request.state, "request_id", None),
                "error": exc.__class__.__name__,
            },
        )
        return JSONResponse(
            status_code=500,
            content=error_body("INTERNAL_ERROR", "Internal error"),
        )
