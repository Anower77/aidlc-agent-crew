import json
from dataclasses import dataclass
from typing import NoReturn

from openai import OpenAI, OpenAIError
from pydantic import BaseModel, ConfigDict, field_validator

from app.core.config import load_settings
from app.core.errors import AppError
from app.core.logging import get_logger

_ATTEMPTS = 2
_TIMEOUT_SECONDS = 20.0


@dataclass(frozen=True)
class Intent:
    kind: str
    name: str | None = None
    n: int | None = None
    sentence: str | None = None


class ModelIntent(BaseModel):
    model_config = ConfigDict(extra="ignore")

    intent: str
    name: str | None = None
    n: int | None = None
    sentence: str | None = None

    @field_validator("n", mode="before")
    @classmethod
    def n_is_int(cls, value: object) -> int | None:
        if value is None:
            return None
        if isinstance(value, bool) or not isinstance(value, int):
            _bad("n must be an integer")
        return value


def ask_model(products: list[dict], question: str) -> Intent:
    if not load_settings().openai_api_key.strip():
        raise AppError(503, "AI_UNAVAILABLE", "the model key is missing")
    for attempt in range(1, _ATTEMPTS + 1):
        try:
            return _complete(products, question)
        except (OpenAIError, TimeoutError, ValueError, OSError) as exc:
            get_logger().error("ai_call_failed", extra={"error": exc.__class__.__name__})
            if attempt == _ATTEMPTS:
                raise AppError(503, "AI_UNAVAILABLE", "the model did not answer") from None
    raise AppError(503, "AI_UNAVAILABLE", "the model did not answer")


def _complete(products: list[dict], question: str) -> Intent:
    settings = load_settings()
    client = OpenAI(api_key=settings.openai_api_key, timeout=_TIMEOUT_SECONDS, max_retries=0)
    completion = client.chat.completions.parse(
        model=settings.openai_model,
        messages=[
            {
                "role": "system",
                "content": (
                    "Classify one shop stock question. Return one intent only. "
                    "count: how many of one product; name is copied from a snapshot name. "
                    "below: products fewer than an integer; n is that integer. "
                    "purchase: what to buy. "
                    "other: anything else; sentence answers from the snapshot only. "
                    "The snapshot has name, quantity_on_hand, units_added, "
                    "minimum_quantity, and stock_status. Do not invent a quantity."
                ),
            },
            {
                "role": "user",
                "content": json.dumps(
                    {"question": question, "products": products},
                    ensure_ascii=False,
                ),
            },
        ],
        response_format=ModelIntent,
    )
    parsed = completion.choices[0].message.parsed
    if not isinstance(parsed, ModelIntent):
        _bad("missing intent")
    return _to_intent(parsed)


def _to_intent(parsed: ModelIntent) -> Intent:
    if parsed.intent == "count":
        if parsed.name is None or not parsed.name.strip():
            _bad("count needs a name")
        return Intent(kind="count", name=parsed.name.strip())
    if parsed.intent == "below":
        if parsed.n is None:
            _bad("below needs an integer")
        return Intent(kind="below", n=parsed.n)
    if parsed.intent == "purchase":
        return Intent(kind="purchase")
    if parsed.intent == "other":
        if parsed.sentence is None or not parsed.sentence.strip():
            _bad("other needs a sentence")
        return Intent(kind="other", sentence=parsed.sentence.strip())
    _bad("unknown intent")


def _bad(message: str) -> NoReturn:
    raise ValueError(message)
