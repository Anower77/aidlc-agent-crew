import hashlib
from datetime import UTC, datetime, timedelta
from typing import Annotated

import jwt
from fastapi import Header
from pwdlib import PasswordHash
from pwdlib.exceptions import HashVerificationError, UnknownHashError
from pwdlib.hashers.argon2 import Argon2Hasher

from app.core.config import load_settings
from app.core.errors import AppError

_password_hash = PasswordHash((Argon2Hasher(),))
_ACCESS_DAYS = 30


def hash_password(password: str) -> str:
    return _password_hash.hash(password)


def verify_password(password: str, password_hash: str) -> bool:
    try:
        return _password_hash.verify(password, password_hash)
    except (HashVerificationError, UnknownHashError):
        return False


def create_access_token(user_id: str) -> str:
    expires = datetime.now(UTC) + timedelta(days=_ACCESS_DAYS)
    token = jwt.encode(
        {"sub": user_id, "exp": expires},
        load_settings().secret_key,
        algorithm="HS256",
    )
    if isinstance(token, bytes):
        return token.decode()
    return token


def hash_token(token: str) -> str:
    return hashlib.sha256(token.encode()).hexdigest()


def user_id_from_authorization(authorization: str | None) -> str:
    if authorization is None or not authorization.startswith("Bearer "):
        raise AppError(401, "UNAUTHENTICATED", "missing or invalid token")
    token = authorization.removeprefix("Bearer ").strip()
    if not token:
        raise AppError(401, "UNAUTHENTICATED", "missing or invalid token")
    try:
        payload = jwt.decode(token, load_settings().secret_key, algorithms=["HS256"])
    except jwt.PyJWTError:
        raise AppError(401, "UNAUTHENTICATED", "missing or invalid token") from None
    subject = payload.get("sub")
    if not isinstance(subject, str) or not subject:
        raise AppError(401, "UNAUTHENTICATED", "missing or invalid token")
    return subject


def get_current_user_id(authorization: Annotated[str | None, Header()] = None) -> str:
    return user_id_from_authorization(authorization)
