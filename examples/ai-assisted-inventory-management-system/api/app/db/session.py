from sqlalchemy import create_engine
from sqlalchemy.orm import Session, sessionmaker

from app.core.config import load_settings

_session_factory: sessionmaker[Session] | None = None


def get_session() -> Session:
    global _session_factory
    if _session_factory is None:
        engine = create_engine(load_settings().database_url, pool_pre_ping=True)
        _session_factory = sessionmaker(bind=engine)
    return _session_factory()
