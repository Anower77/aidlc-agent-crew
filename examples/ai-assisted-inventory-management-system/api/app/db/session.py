from collections.abc import Iterator
from contextlib import contextmanager

from sqlalchemy import create_engine
from sqlalchemy.orm import Session, sessionmaker

from app.core.config import load_settings

_session_factory: sessionmaker[Session] | None = None


def _session_factory_for_settings() -> sessionmaker[Session]:
    global _session_factory
    if _session_factory is None:
        url = load_settings().database_url
        connect_args = {"check_same_thread": False} if url.startswith("sqlite") else {}
        engine = create_engine(url, pool_pre_ping=True, connect_args=connect_args)
        _session_factory = sessionmaker(bind=engine)
    return _session_factory


def get_session() -> Session:
    return _session_factory_for_settings()()


@contextmanager
def session_scope() -> Iterator[Session]:
    session = get_session()
    try:
        yield session
        session.commit()
    except Exception:
        session.rollback()
        raise
    finally:
        session.close()
