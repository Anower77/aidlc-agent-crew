import smtplib
import uuid
from datetime import UTC, datetime, timedelta

import jwt
import pytest
from sqlalchemy import select

from app.core.config import load_settings
from app.core.errors import AppError
from app.core.security import get_current_user_id, hash_token
from app.db.session import get_session
from app.inventory.models import PasswordReset, User


def assert_error(response, status: int, code: str) -> None:
    assert response.status_code == status
    body = response.json()
    assert set(body) == {"error"}
    error = body["error"]
    assert set(error) == {"code", "message", "details"}
    assert error["code"] == code
    assert isinstance(error["message"], str) and error["message"]
    assert isinstance(error["details"], list)


def test_signup_success(client):
    email = f"Owner-{uuid.uuid4().hex}@Shop.test"
    response = client.post(
        "/v1/auth/signup",
        json={"email": email, "password": "password1"},
    )
    assert response.status_code == 201
    body = response.json()
    assert set(body) == {"id", "email", "token"}
    assert body["email"] == email.lower()
    payload = jwt.decode(body["token"], "test-secret-key", algorithms=["HS256"])
    assert payload["sub"] == body["id"]
    expires = datetime.fromtimestamp(payload["exp"], UTC)
    remaining = expires - datetime.now(UTC)
    assert timedelta(days=29) < remaining < timedelta(days=31)

    session = get_session()
    try:
        user = session.get(User, uuid.UUID(body["id"]))
        assert user is not None
        assert user.password_hash != "password1"
        assert user.password_hash.startswith("$argon2id$")
    finally:
        session.close()


def test_signup_validation(client):
    response = client.post(
        "/v1/auth/signup",
        json={"email": "not-an-email", "password": "short"},
    )
    assert_error(response, 400, "VALIDATION_ERROR")


def test_signup_rejects_unknown_field(client):
    response = client.post(
        "/v1/auth/signup",
        json={"email": "a@b.com", "password": "password1", "role": "admin"},
    )
    assert_error(response, 400, "VALIDATION_ERROR")


def test_signup_email_taken(client):
    email = f"taken-{uuid.uuid4().hex}@shop.test"
    first = client.post("/v1/auth/signup", json={"email": email, "password": "password1"})
    assert first.status_code == 201
    second = client.post(
        "/v1/auth/signup",
        json={"email": email.upper(), "password": "password2"},
    )
    assert_error(second, 409, "EMAIL_TAKEN")


def test_login_success(client):
    email = f"Login-{uuid.uuid4().hex}@Shop.test"
    created = client.post(
        "/v1/auth/signup",
        json={"email": email, "password": "password1"},
    )
    assert created.status_code == 201
    response = client.post(
        "/v1/auth/login",
        json={"email": email.lower(), "password": "password1"},
    )
    assert response.status_code == 200
    body = response.json()
    assert set(body) == {"id", "email", "token"}
    assert body["id"] == created.json()["id"]
    assert body["email"] == email.lower()


def test_login_validation(client):
    response = client.post("/v1/auth/login", json={"email": "a@b.com"})
    assert_error(response, 400, "VALIDATION_ERROR")


def test_login_invalid(client):
    response = client.post(
        "/v1/auth/login",
        json={"email": f"missing-{uuid.uuid4().hex}@shop.test", "password": "password1"},
    )
    assert_error(response, 401, "INVALID_LOGIN")


def test_forgot_password_success_and_reset(client, monkeypatch):
    sent = {}

    def fake_send(to_email: str, link: str) -> None:
        sent["to"] = to_email
        sent["link"] = link

    monkeypatch.setattr("app.inventory.service.send_reset_mail", fake_send)
    email = f"reset-{uuid.uuid4().hex}@shop.test"
    created = client.post(
        "/v1/auth/signup",
        json={"email": email, "password": "password1"},
    )
    assert created.status_code == 201
    forgot = client.post("/v1/auth/forgot-password", json={"email": email})
    assert forgot.status_code == 200
    assert forgot.json() == {"status": "ok"}
    assert sent["to"] == email
    prefix = "http://localhost:3000/reset-password?token="
    assert sent["link"].startswith(prefix)
    token = sent["link"].removeprefix(prefix)

    session = get_session()
    try:
        row = session.scalar(
            select(PasswordReset).where(PasswordReset.token_hash == hash_token(token))
        )
        assert row is not None
        assert row.token_hash != token
        assert row.used_at is None
    finally:
        session.close()

    reset = client.post(
        "/v1/auth/reset-password",
        json={"token": token, "password": "newpassword1"},
    )
    assert reset.status_code == 200
    assert reset.json() == {"status": "ok"}
    old_login = client.post(
        "/v1/auth/login",
        json={"email": email, "password": "password1"},
    )
    assert_error(old_login, 401, "INVALID_LOGIN")
    new_login = client.post(
        "/v1/auth/login",
        json={"email": email, "password": "newpassword1"},
    )
    assert new_login.status_code == 200
    used_again = client.post(
        "/v1/auth/reset-password",
        json={"token": token, "password": "anotherpass1"},
    )
    assert_error(used_again, 400, "INVALID_RESET")


def test_forgot_unknown_email_is_ok(client, monkeypatch):
    called = {"value": False}

    def fake_send(to_email: str, link: str) -> None:
        called["value"] = True

    monkeypatch.setattr("app.inventory.service.send_reset_mail", fake_send)
    response = client.post(
        "/v1/auth/forgot-password",
        json={"email": f"nobody-{uuid.uuid4().hex}@shop.test"},
    )
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}
    assert called["value"] is False


def test_forgot_validation(client):
    response = client.post("/v1/auth/forgot-password", json={"email": "not-an-email"})
    assert_error(response, 400, "VALIDATION_ERROR")


def test_forgot_smtp_unavailable(client):
    settings = load_settings()
    original = settings.smtp_host
    settings.smtp_host = ""
    try:
        response = client.post("/v1/auth/forgot-password", json={"email": "a@b.com"})
        assert_error(response, 503, "EMAIL_UNAVAILABLE")
    finally:
        settings.smtp_host = original


def test_reset_validation(client):
    response = client.post(
        "/v1/auth/reset-password",
        json={"token": "abc", "password": "short"},
    )
    assert_error(response, 400, "VALIDATION_ERROR")


def test_reset_invalid_token(client):
    response = client.post(
        "/v1/auth/reset-password",
        json={"token": "missing-token", "password": "password1"},
    )
    assert_error(response, 400, "INVALID_RESET")


def test_reset_expired_token(client, monkeypatch):
    sent = {}

    def fake_send(to_email: str, link: str) -> None:
        sent["link"] = link

    monkeypatch.setattr("app.inventory.service.send_reset_mail", fake_send)
    email = f"expired-{uuid.uuid4().hex}@shop.test"
    assert (
        client.post(
            "/v1/auth/signup",
            json={"email": email, "password": "password1"},
        ).status_code
        == 201
    )
    assert client.post("/v1/auth/forgot-password", json={"email": email}).status_code == 200
    token = sent["link"].split("token=", 1)[1]
    session = get_session()
    try:
        row = session.scalar(
            select(PasswordReset).where(PasswordReset.token_hash == hash_token(token))
        )
        assert row is not None
        row.expires_at = datetime.now(UTC) - timedelta(minutes=1)
        session.commit()
    finally:
        session.close()
    response = client.post(
        "/v1/auth/reset-password",
        json={"token": token, "password": "password2"},
    )
    assert_error(response, 400, "INVALID_RESET")


def test_forgot_mail_failure_hides_details(client, monkeypatch):
    def fake_send(to_email: str, link: str) -> None:
        raise smtplib.SMTPException(f"smtp failed for {to_email}")

    monkeypatch.setattr("app.inventory.service.send_reset_mail", fake_send)
    email = f"mailfail-{uuid.uuid4().hex}@shop.test"
    assert (
        client.post(
            "/v1/auth/signup",
            json={"email": email, "password": "password1"},
        ).status_code
        == 201
    )
    response = client.post("/v1/auth/forgot-password", json={"email": email})
    assert_error(response, 500, "INTERNAL_ERROR")
    assert email not in response.text


def test_auth_dependency_missing_token():
    with pytest.raises(AppError) as caught:
        get_current_user_id(None)
    assert caught.value.status_code == 401
    assert caught.value.code == "UNAUTHENTICATED"


def test_auth_dependency_accepts_signup_token(client):
    email = f"bearer-{uuid.uuid4().hex}@shop.test"
    response = client.post(
        "/v1/auth/signup",
        json={"email": email, "password": "password1"},
    )
    token = response.json()["token"]
    assert get_current_user_id(f"Bearer {token}") == response.json()["id"]
    with pytest.raises(AppError) as caught:
        get_current_user_id("Bearer not-a-token")
    assert caught.value.code == "UNAUTHENTICATED"
