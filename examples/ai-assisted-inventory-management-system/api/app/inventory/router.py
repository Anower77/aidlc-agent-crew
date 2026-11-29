from typing import Annotated

from fastapi import APIRouter, Depends, Request

from app.core.errors import AppError
from app.core.security import get_current_user_id
from app.inventory import service
from app.inventory.schemas import (
    AuthResponse,
    ChatRequest,
    ChatResponse,
    CreateProductRequest,
    ForgotPasswordRequest,
    LoginRequest,
    PatchProductRequest,
    ProductListResponse,
    ProductResponse,
    ReceiptRequest,
    ResetPasswordRequest,
    SaleRequest,
    SignupRequest,
    StatusResponse,
)

router = APIRouter()
_VIEWS = {"all", "out", "low"}


@router.post("/auth/signup", status_code=201, response_model=AuthResponse)
def signup(body: SignupRequest) -> AuthResponse:
    return service.signup(body.email, body.password)


@router.post("/auth/login", response_model=AuthResponse)
def login(body: LoginRequest) -> AuthResponse:
    return service.login(body.email, body.password)


@router.post("/auth/forgot-password", response_model=StatusResponse)
def forgot_password(body: ForgotPasswordRequest) -> StatusResponse:
    return StatusResponse.model_validate(service.forgot_password(body.email))


@router.post("/auth/reset-password", response_model=StatusResponse)
def reset_password(body: ResetPasswordRequest) -> StatusResponse:
    return StatusResponse.model_validate(service.reset_password(body.token, body.password))


@router.post("/products", status_code=201, response_model=ProductResponse)
def create_product(
    body: CreateProductRequest,
    user_id: Annotated[str, Depends(get_current_user_id)],
) -> ProductResponse:
    return service.create_product(user_id, body)


@router.get("/products", response_model=ProductListResponse)
def list_products(
    request: Request,
    user_id: Annotated[str, Depends(get_current_user_id)],
    view: str = "all",
) -> ProductListResponse:
    unknown = set(request.query_params.keys()) - {"view"}
    if unknown or view not in _VIEWS:
        raise AppError(
            400,
            "VALIDATION_ERROR",
            "request breaks the contract",
            [{"field": "view", "message": "view is not all, out, or low"}],
        )
    return service.list_products(user_id, view)


@router.patch("/products/{product_id}", response_model=ProductResponse)
def update_product(
    product_id: str,
    body: PatchProductRequest,
    user_id: Annotated[str, Depends(get_current_user_id)],
) -> ProductResponse:
    return service.update_product(user_id, product_id, body)


@router.post("/products/{product_id}/receipts", response_model=ProductResponse)
def receive_stock(
    product_id: str,
    body: ReceiptRequest,
    user_id: Annotated[str, Depends(get_current_user_id)],
) -> ProductResponse:
    return service.receive_stock(user_id, product_id, body.quantity)


@router.post("/sales", response_model=ProductListResponse)
def record_sales(
    body: SaleRequest,
    user_id: Annotated[str, Depends(get_current_user_id)],
) -> ProductListResponse:
    return service.record_sales(user_id, body)


@router.post("/chat/messages", response_model=ChatResponse)
def chat_message(
    body: ChatRequest,
    user_id: Annotated[str, Depends(get_current_user_id)],
) -> ChatResponse:
    return service.send_chat(user_id, body.text)
