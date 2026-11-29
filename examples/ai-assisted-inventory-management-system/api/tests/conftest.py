import os
import tempfile
from pathlib import Path

import pytest

_db_path = Path(tempfile.gettempdir()) / "shop-api-t01.sqlite3"
if _db_path.exists():
    _db_path.unlink()

os.environ["DATABASE_URL"] = f"sqlite:///{_db_path}"
os.environ["SECRET_KEY"] = "test-secret-key"
os.environ["PUBLIC_WEB_URL"] = "http://localhost:3000"
os.environ["SMTP_HOST"] = "localhost"
os.environ["SMTP_PORT"] = "587"
os.environ["SMTP_USER"] = ""
os.environ["SMTP_PASSWORD"] = ""
os.environ["SMTP_FROM"] = ""
os.environ["CORS_ORIGINS"] = "http://localhost:3000"
os.environ["OPENAI_API_KEY"] = ""
os.environ["OPENAI_MODEL"] = "gpt-4o-mini"


@pytest.fixture(scope="session")
def client():
    from fastapi.testclient import TestClient

    from app.main import app

    with TestClient(app) as test_client:
        yield test_client
