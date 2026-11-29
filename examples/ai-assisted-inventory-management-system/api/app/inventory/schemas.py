import re
import uuid
from decimal import Decimal
from typing import NoReturn

from pydantic import BaseModel, ConfigDict, Field, field_validator, model_validator


def _one_at_email(value: str) -> str:
    email = value.strip().lower()
    local, separator, domain = email.partition("@")
    if separator != "@" or "@" in domain or not local or not domain:
        raise ValueError("invalid email")
    return email


class SignupRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    email: str
    password: str = Field(min_length=8, max_length=128)

    @field_validator("email")
    @classmethod
    def email_has_one_at(cls, value: str) -> str:
        return _one_at_email(value)


class LoginRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    email: str = Field(min_length=1)
    password: str = Field(min_length=1)

    @field_validator("email")
    @classmethod
    def email_present(cls, value: str) -> str:
        email = value.strip()
        if not email:
            raise ValueError("email is required")
        return email


class ForgotPasswordRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    email: str

    @field_validator("email")
    @classmethod
    def email_has_one_at(cls, value: str) -> str:
        return _one_at_email(value)


class ResetPasswordRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    token: str = Field(min_length=1)
    password: str = Field(min_length=8, max_length=128)


class AuthResponse(BaseModel):
    id: str
    email: str
    token: str


class StatusResponse(BaseModel):
    status: str


_PRICE = re.compile(r"(?:0|[1-9]\d{0,7})(?:\.\d{1,2})?")
_MAX_PRICE = Decimal("99999999.99")


def _reject(message: str) -> NoReturn:
    raise ValueError(message)


def _parse_name(value: object) -> str:
    if not isinstance(value, str):
        _reject("name is required")
    name = value.strip()
    if not name or len(name) > 120:
        _reject("name must be 1 to 120 characters")
    return name


def _parse_price(value: object) -> str:
    if not isinstance(value, str) or not _PRICE.fullmatch(value.strip()):
        _reject("invalid price")
    amount = Decimal(value.strip())
    if amount > _MAX_PRICE:
        _reject("invalid price")
    return f"{amount:.2f}"


def _parse_supplier(value: object) -> str | None:
    if value is None:
        return None
    if not isinstance(value, str):
        _reject("invalid supplier_name")
    name = value.strip()
    if not name:
        return None
    if len(name) > 120:
        _reject("supplier_name must be 1 to 120 characters")
    return name


def _parse_int(value: object, low: int, high: int) -> int:
    if isinstance(value, bool) or not isinstance(value, int):
        _reject("must be an integer")
    if value < low or value > high:
        _reject("out of range")
    return value


def _canonical_product_id(value: str) -> str:
    try:
        return str(uuid.UUID(value))
    except ValueError:
        return value


class CreateProductRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    name: str
    quantity_on_hand: int
    purchase_price: str
    selling_price: str
    supplier_name: str | None = None

    @field_validator("name", mode="before")
    @classmethod
    def name_ok(cls, value: object) -> str:
        return _parse_name(value)

    @field_validator("purchase_price", "selling_price", mode="before")
    @classmethod
    def price_ok(cls, value: object) -> str:
        return _parse_price(value)

    @field_validator("quantity_on_hand", mode="before")
    @classmethod
    def quantity_ok(cls, value: object) -> int:
        return _parse_int(value, 0, 1_000_000)

    @field_validator("supplier_name", mode="before")
    @classmethod
    def supplier_ok(cls, value: object) -> str | None:
        return _parse_supplier(value)


class PatchProductRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    name: str | None = None
    purchase_price: str | None = None
    selling_price: str | None = None
    supplier_name: str | None = None
    quantity_on_hand: int | None = None
    minimum_quantity: int | None = None

    @field_validator("name", mode="before")
    @classmethod
    def name_ok(cls, value: object) -> str:
        return _parse_name(value)

    @field_validator("purchase_price", "selling_price", mode="before")
    @classmethod
    def price_ok(cls, value: object) -> str:
        if value is None:
            raise ValueError("invalid price")
        return _parse_price(value)

    @field_validator("supplier_name", mode="before")
    @classmethod
    def supplier_ok(cls, value: object) -> str | None:
        return _parse_supplier(value)

    @field_validator("quantity_on_hand", mode="before")
    @classmethod
    def quantity_ok(cls, value: object) -> int:
        if value is None:
            raise ValueError("must be an integer")
        return _parse_int(value, 0, 1_000_000)

    @field_validator("minimum_quantity", mode="before")
    @classmethod
    def minimum_ok(cls, value: object) -> int | None:
        if value is None:
            return None
        return _parse_int(value, 0, 1_000_000)

    @model_validator(mode="after")
    def at_least_one_field(self) -> "PatchProductRequest":
        if not self.model_fields_set:
            raise ValueError("at least one field")
        return self


class ReceiptRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    quantity: int

    @field_validator("quantity", mode="before")
    @classmethod
    def quantity_ok(cls, value: object) -> int:
        return _parse_int(value, 1, 1_000_000)


class SaleLineRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    product_id: str
    quantity: int

    @field_validator("product_id", mode="before")
    @classmethod
    def product_id_ok(cls, value: object) -> str:
        if not isinstance(value, str) or not value.strip():
            raise ValueError("product_id is required")
        return value.strip()

    @field_validator("quantity", mode="before")
    @classmethod
    def quantity_ok(cls, value: object) -> int:
        return _parse_int(value, 1, 1_000_000)


class SaleRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    lines: list[SaleLineRequest] = Field(min_length=1, max_length=30)

    @model_validator(mode="after")
    def unique_products(self) -> "SaleRequest":
        seen: set[str] = set()
        for line in self.lines:
            key = _canonical_product_id(line.product_id)
            if key in seen:
                raise ValueError("duplicate product_id")
            seen.add(key)
        return self


class ProductResponse(BaseModel):
    id: str
    name: str
    quantity_on_hand: int
    units_added: int
    purchase_price: str
    selling_price: str
    supplier_name: str | None
    minimum_quantity: int | None
    stock_status: str


class ProductListResponse(BaseModel):
    products: list[ProductResponse]


class ChatRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    text: str

    @field_validator("text", mode="before")
    @classmethod
    def text_ok(cls, value: object) -> str:
        if not isinstance(value, str):
            _reject("text is required")
        text = value.strip()
        if not text or len(text) > 500:
            _reject("text is empty or longer than 500")
        return text


class ChatItem(BaseModel):
    name: str
    quantity_on_hand: int


class ChatResponse(BaseModel):
    reply: str
    items: list[ChatItem]
