import secrets
import smtplib
import uuid
from datetime import UTC, datetime, timedelta
from decimal import Decimal
from email.message import EmailMessage

from sqlalchemy import select
from sqlalchemy.exc import IntegrityError

from app.ai.intent import Intent, ask_model
from app.core.config import load_settings
from app.core.errors import AppError
from app.core.logging import get_logger
from app.core.security import create_access_token, hash_password, hash_token, verify_password
from app.core.stock import on_purchase_list, stock_status
from app.db.session import session_scope
from app.inventory.models import PasswordReset, Product, User
from app.inventory.schemas import (
    AuthResponse,
    ChatItem,
    ChatResponse,
    CreateProductRequest,
    PatchProductRequest,
    ProductListResponse,
    ProductResponse,
    SaleRequest,
)


def signup(email: str, password: str) -> AuthResponse:
    with session_scope() as session:
        existing = session.scalar(select(User).where(User.email == email))
        if existing is not None:
            raise AppError(409, "EMAIL_TAKEN", "an account with that email exists")
        user = User(id=uuid.uuid4(), email=email, password_hash=hash_password(password))
        session.add(user)
        try:
            session.flush()
        except IntegrityError:
            raise AppError(409, "EMAIL_TAKEN", "an account with that email exists") from None
        return AuthResponse(
            id=str(user.id), email=user.email, token=create_access_token(str(user.id))
        )


def login(email: str, password: str) -> AuthResponse:
    normalized = email.strip().lower()
    with session_scope() as session:
        user = session.scalar(select(User).where(User.email == normalized))
        if user is None or not verify_password(password, user.password_hash):
            raise AppError(401, "INVALID_LOGIN", "email or password does not match")
        return AuthResponse(
            id=str(user.id), email=user.email, token=create_access_token(str(user.id))
        )


def forgot_password(email: str) -> dict[str, str]:
    settings = load_settings()
    if not settings.smtp_host.strip():
        raise AppError(503, "EMAIL_UNAVAILABLE", "SMTP is not configured")
    with session_scope() as session:
        user = session.scalar(select(User).where(User.email == email))
        if user is None:
            return {"status": "ok"}
        token = secrets.token_urlsafe(32)
        reset = PasswordReset(
            id=uuid.uuid4(),
            user_id=user.id,
            token_hash=hash_token(token),
            expires_at=datetime.now(UTC) + timedelta(hours=1),
        )
        session.add(reset)
        session.flush()
        link = f"{settings.public_web_url.rstrip('/')}/reset-password?token={token}"
        try:
            send_reset_mail(email, link)
        except (OSError, smtplib.SMTPException) as exc:
            get_logger().error("reset_mail_failed", extra={"error": exc.__class__.__name__})
            raise AppError(500, "INTERNAL_ERROR", "Internal error") from None
        return {"status": "ok"}


def reset_password(token: str, password: str) -> dict[str, str]:
    with session_scope() as session:
        reset = session.scalar(
            select(PasswordReset).where(PasswordReset.token_hash == hash_token(token))
        )
        if reset is None or reset.used_at is not None or _is_expired(reset.expires_at):
            raise AppError(400, "INVALID_RESET", "token is missing, used, or expired")
        user = session.get(User, reset.user_id)
        if user is None:
            raise AppError(400, "INVALID_RESET", "token is missing, used, or expired")
        user.password_hash = hash_password(password)
        reset.used_at = datetime.now(UTC)
        session.flush()
        return {"status": "ok"}


def send_reset_mail(to_email: str, link: str) -> None:
    settings = load_settings()
    message = EmailMessage()
    message["Subject"] = "Reset your password"
    sender = settings.smtp_from or settings.smtp_user or "noreply@localhost"
    message["From"] = sender
    message["To"] = to_email
    message.set_content(f"{link}\n")
    with smtplib.SMTP(settings.smtp_host, settings.smtp_port, timeout=20) as smtp:
        smtp.starttls()
        if settings.smtp_user:
            smtp.login(settings.smtp_user, settings.smtp_password)
        smtp.send_message(message)


def _is_expired(expires_at: datetime) -> bool:
    if expires_at.tzinfo is None:
        expires_at = expires_at.replace(tzinfo=UTC)
    return expires_at <= datetime.now(UTC)


def _not_found() -> AppError:
    return AppError(404, "NOT_FOUND", "this account has no such product")


def _name_taken() -> AppError:
    return AppError(409, "NAME_TAKEN", "this account already has that name")


def _validation(field: str, message: str) -> AppError:
    return AppError(
        400,
        "VALIDATION_ERROR",
        "request breaks the contract",
        [{"field": field, "message": message}],
    )


def _owner_uuid(user_id: str) -> uuid.UUID:
    try:
        return uuid.UUID(user_id)
    except ValueError:
        raise AppError(401, "UNAUTHENTICATED", "missing or invalid token") from None


def _product_uuid(value: str) -> uuid.UUID | None:
    try:
        return uuid.UUID(value)
    except ValueError:
        return None


def _money(value: object) -> str:
    return f"{Decimal(str(value)).quantize(Decimal('0.01')):.2f}"


def _to_product(product: Product) -> ProductResponse:
    return ProductResponse(
        id=str(product.id),
        name=product.name,
        quantity_on_hand=product.quantity_on_hand,
        units_added=product.units_added,
        purchase_price=_money(product.purchase_price),
        selling_price=_money(product.selling_price),
        supplier_name=product.supplier_name,
        minimum_quantity=product.minimum_quantity,
        stock_status=stock_status(
            product.quantity_on_hand,
            product.units_added,
            product.minimum_quantity,
        ),
    )


def _owned_product(session, owner_id: uuid.UUID, product_id: str) -> Product:
    parsed = _product_uuid(product_id)
    product = session.get(Product, parsed) if parsed is not None else None
    if product is None or product.owner_id != owner_id:
        raise _not_found()
    return product


def create_product(user_id: str, body: CreateProductRequest) -> ProductResponse:
    owner_id = _owner_uuid(user_id)
    with session_scope() as session:
        name_key = body.name.casefold()
        existing = session.scalar(
            select(Product.id).where(Product.owner_id == owner_id, Product.name_key == name_key)
        )
        if existing is not None:
            raise _name_taken()
        product = Product(
            id=uuid.uuid4(),
            owner_id=owner_id,
            name=body.name,
            name_key=name_key,
            quantity_on_hand=body.quantity_on_hand,
            units_added=body.quantity_on_hand,
            purchase_price=Decimal(body.purchase_price),
            selling_price=Decimal(body.selling_price),
            supplier_name=body.supplier_name,
            minimum_quantity=None,
        )
        session.add(product)
        try:
            session.flush()
        except IntegrityError:
            raise _name_taken() from None
        return _to_product(product)


def list_products(user_id: str, view: str) -> ProductListResponse:
    owner_id = _owner_uuid(user_id)
    with session_scope() as session:
        rows = session.scalars(
            select(Product).where(Product.owner_id == owner_id).order_by(Product.name_key.asc())
        ).all()
        products = [_to_product(row) for row in rows]
    if view == "out":
        products = [item for item in products if item.stock_status == "out"]
    elif view == "low":
        products = [item for item in products if item.stock_status == "low"]
    return ProductListResponse(products=products)


def update_product(user_id: str, product_id: str, body: PatchProductRequest) -> ProductResponse:
    owner_id = _owner_uuid(user_id)
    with session_scope() as session:
        product = _owned_product(session, owner_id, product_id)
        fields = body.model_fields_set
        if "name" in fields:
            if body.name is None:
                raise _validation("name", "name is required")
            name_key = body.name.casefold()
            existing = session.scalar(
                select(Product.id).where(
                    Product.owner_id == owner_id,
                    Product.name_key == name_key,
                    Product.id != product.id,
                )
            )
            if existing is not None:
                raise _name_taken()
            product.name = body.name
            product.name_key = name_key
        if "purchase_price" in fields:
            if body.purchase_price is None:
                raise _validation("purchase_price", "invalid price")
            product.purchase_price = Decimal(body.purchase_price)
        if "selling_price" in fields:
            if body.selling_price is None:
                raise _validation("selling_price", "invalid price")
            product.selling_price = Decimal(body.selling_price)
        if "supplier_name" in fields:
            product.supplier_name = body.supplier_name
        if "quantity_on_hand" in fields:
            if body.quantity_on_hand is None:
                raise _validation("quantity_on_hand", "must be an integer")
            product.quantity_on_hand = body.quantity_on_hand
        if "minimum_quantity" in fields:
            product.minimum_quantity = body.minimum_quantity
        try:
            session.flush()
        except IntegrityError:
            raise _name_taken() from None
        return _to_product(product)


def receive_stock(user_id: str, product_id: str, quantity: int) -> ProductResponse:
    owner_id = _owner_uuid(user_id)
    with session_scope() as session:
        product = _owned_product(session, owner_id, product_id)
        on_hand = product.quantity_on_hand + quantity
        added = product.units_added + quantity
        if on_hand > 1_000_000 or added > 1_000_000:
            raise _validation("quantity", "stored total would pass 1000000")
        product.quantity_on_hand = on_hand
        product.units_added = added
        session.flush()
        return _to_product(product)


def record_sales(user_id: str, body: SaleRequest) -> ProductListResponse:
    owner_id = _owner_uuid(user_id)
    with session_scope() as session:
        products = [_owned_product(session, owner_id, line.product_id) for line in body.lines]
        for product, line in zip(products, body.lines, strict=True):
            product.quantity_on_hand = max(0, product.quantity_on_hand - line.quantity)
        session.flush()
        return ProductListResponse(products=[_to_product(product) for product in products])


def send_chat(user_id: str, text: str) -> ChatResponse:
    owner_id = _owner_uuid(user_id)
    with session_scope() as session:
        rows = session.scalars(
            select(Product).where(Product.owner_id == owner_id).order_by(Product.name_key.asc())
        ).all()
        records = [
            {
                "name": row.name,
                "quantity_on_hand": row.quantity_on_hand,
                "units_added": row.units_added,
                "minimum_quantity": row.minimum_quantity,
                "stock_status": stock_status(
                    row.quantity_on_hand,
                    row.units_added,
                    row.minimum_quantity,
                ),
            }
            for row in rows
        ]
    return _chat_reply(records, text, ask_model(records, text))


def _is_bangla(text: str) -> bool:
    return any("\u0980" <= char <= "\u09ff" for char in text)


def _chat_items(records: list[dict]) -> list[ChatItem]:
    return [ChatItem(name=row["name"], quantity_on_hand=row["quantity_on_hand"]) for row in records]


def _chat_reply(records: list[dict], text: str, intent: Intent) -> ChatResponse:
    bangla = _is_bangla(text)
    if intent.kind == "count":
        name = (intent.name or "").casefold()
        match = next((row for row in records if row["name"].casefold() == name), None)
        if match is None:
            reply = "এই পণ্য দোকানে নেই।" if bangla else "That product is not in the shop."
        else:
            count = match["quantity_on_hand"]
            reply = f"আপনার কাছে {count}টি আছে।" if bangla else f"You have {count}."
        return ChatResponse(reply=reply, items=[])
    if intent.kind == "below":
        if intent.n is None:
            raise AppError(503, "AI_UNAVAILABLE", "the model did not answer")
        matched = [row for row in records if row["quantity_on_hand"] < intent.n]
        if not matched:
            reply = "কোনোটিই না।" if bangla else "None."
            return ChatResponse(reply=reply, items=[])
        items = _chat_items(matched)
        reply = ", ".join(f"{item.name} {item.quantity_on_hand}" for item in items)
        return ChatResponse(reply=reply, items=items)
    if intent.kind == "purchase":
        matched = [
            row
            for row in records
            if on_purchase_list(
                row["quantity_on_hand"],
                row["units_added"],
                row["minimum_quantity"],
            )
        ]
        if not matched:
            reply = "কোনো পণ্য কেনার দরকার নেই।" if bangla else "Nothing to buy."
            return ChatResponse(reply=reply, items=[])
        items = _chat_items(matched)
        reply = "এই পণ্যগুলো কিনুন।" if bangla else "Buy these."
        return ChatResponse(reply=reply, items=items)
    if intent.kind == "other" and intent.sentence:
        return ChatResponse(reply=intent.sentence, items=[])
    raise AppError(503, "AI_UNAVAILABLE", "the model did not answer")
