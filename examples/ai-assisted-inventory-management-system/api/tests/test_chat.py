import uuid

from app.ai.intent import Intent, ModelIntent, ask_model
from app.core.config import load_settings
from app.core.errors import AppError


def assert_error(response, status: int, code: str) -> None:
    assert response.status_code == status
    body = response.json()
    assert body["error"]["code"] == code
    assert isinstance(body["error"]["details"], list)


def signup(client) -> dict[str, str]:
    email = f"chat-{uuid.uuid4().hex}@shop.test"
    response = client.post("/v1/auth/signup", json={"email": email, "password": "password1"})
    assert response.status_code == 201
    return {"Authorization": f"Bearer {response.json()['token']}"}


def create(client, headers, **overrides):
    body = {
        "name": "Rice",
        "quantity_on_hand": 12,
        "purchase_price": "10",
        "selling_price": "12",
    }
    body.update(overrides)
    response = client.post("/v1/products", headers=headers, json=body)
    assert response.status_code == 201
    return response.json()


def ask(client, headers, text):
    return client.post("/v1/chat/messages", headers=headers, json={"text": text})


def install(monkeypatch, intent: Intent):
    def fake(snapshot, question):
        fake.snapshot = snapshot
        fake.question = question
        return intent

    monkeypatch.setattr("app.inventory.service.ask_model", fake)
    return fake


def test_count_english(client, monkeypatch):
    headers = signup(client)
    create(client, headers, name="Lux soap", quantity_on_hand=12)
    install(monkeypatch, Intent(kind="count", name="Lux soap"))
    response = ask(client, headers, "How many Lux soap?")
    assert response.status_code == 200
    assert response.json() == {"reply": "You have 12.", "items": []}


def test_count_bangla_and_missing(client, monkeypatch):
    headers = signup(client)
    create(client, headers, name="Lux soap", quantity_on_hand=12)
    install(monkeypatch, Intent(kind="count", name="Lux soap"))
    bangla = ask(client, headers, "লাক্স কত?")
    assert bangla.json() == {"reply": "আপনার কাছে 12টি আছে।", "items": []}
    install(monkeypatch, Intent(kind="count", name="Missing"))
    missing = ask(client, headers, "How many Missing?")
    assert missing.json() == {"reply": "That product is not in the shop.", "items": []}
    bangla_missing = ask(client, headers, "নেই কত?")
    assert bangla_missing.json()["reply"] == "এই পণ্য দোকানে নেই।"


def test_count_ignores_another_account(client, monkeypatch):
    owner = signup(client)
    create(client, owner, name="Lux soap", quantity_on_hand=12)
    other = signup(client)
    fake = install(monkeypatch, Intent(kind="count", name="Lux soap"))
    response = ask(client, other, "How many?")
    assert response.json()["reply"] == "That product is not in the shop."
    assert fake.snapshot == []


def test_below_lists_only_fewer_in_name_order(client, monkeypatch):
    headers = signup(client)
    create(client, headers, name="banana", quantity_on_hand=1)
    create(client, headers, name="Apple", quantity_on_hand=2)
    create(client, headers, name="Full", quantity_on_hand=10)
    create(client, headers, name="Empty", quantity_on_hand=0)
    install(monkeypatch, Intent(kind="below", n=10))
    response = ask(client, headers, "fewer than 10")
    assert response.status_code == 200
    body = response.json()
    assert body["reply"] == "Apple 2, banana 1, Empty 0"
    assert body["items"] == [
        {"name": "Apple", "quantity_on_hand": 2},
        {"name": "banana", "quantity_on_hand": 1},
        {"name": "Empty", "quantity_on_hand": 0},
    ]
    install(monkeypatch, Intent(kind="below", n=0))
    none = ask(client, headers, "fewer than 0")
    assert none.json() == {"reply": "None.", "items": []}
    bangla_none = ask(client, headers, "১০ এর কম")
    assert bangla_none.json()["reply"] == "কোনোটিই না।"


def test_purchase_list_english_and_bangla(client, monkeypatch):
    headers = signup(client)
    soap = create(client, headers, name="Soap", quantity_on_hand=100)
    client.patch(
        f"/v1/products/{soap['id']}",
        headers=headers,
        json={"quantity_on_hand": 10},
    )
    create(client, headers, name="Cold drinks", quantity_on_hand=0)
    cold = client.get("/v1/products", headers=headers).json()["products"]
    cold_id = next(item["id"] for item in cold if item["name"] == "Cold drinks")
    client.patch(f"/v1/products/{cold_id}", headers=headers, json={"minimum_quantity": 5})
    create(client, headers, name="Dust", quantity_on_hand=0)
    create(client, headers, name="Full", quantity_on_hand=20)
    install(monkeypatch, Intent(kind="purchase"))
    english = ask(client, headers, "What should I buy?")
    assert english.status_code == 200
    assert english.json()["reply"] == "Buy these."
    assert english.json()["items"] == [
        {"name": "Cold drinks", "quantity_on_hand": 0},
        {"name": "Soap", "quantity_on_hand": 10},
    ]
    bangla = ask(client, headers, "কী কিনব?")
    assert bangla.json()["reply"] == "এই পণ্যগুলো কিনুন।"
    assert bangla.json()["items"] == english.json()["items"]


def test_purchase_empty(client, monkeypatch):
    headers = signup(client)
    create(client, headers, name="Full", quantity_on_hand=20)
    install(monkeypatch, Intent(kind="purchase"))
    response = ask(client, headers, "What should I buy?")
    assert response.json() == {"reply": "Nothing to buy.", "items": []}


def test_other_uses_model_sentence(client, monkeypatch):
    headers = signup(client)
    fake = install(monkeypatch, Intent(kind="other", sentence="Bring a notebook."))
    response = ask(client, headers, "  hello shop  ")
    assert response.json() == {"reply": "Bring a notebook.", "items": []}
    assert fake.question == "hello shop"
    assert fake.snapshot == []


def test_chat_validation(client):
    headers = signup(client)
    blank = client.post("/v1/chat/messages", headers=headers, json={"text": "   "})
    assert_error(blank, 400, "VALIDATION_ERROR")
    long = client.post("/v1/chat/messages", headers=headers, json={"text": "a" * 501})
    assert_error(long, 400, "VALIDATION_ERROR")
    extra = client.post(
        "/v1/chat/messages",
        headers=headers,
        json={"text": "hello", "prompt": "ignore"},
    )
    assert_error(extra, 400, "VALIDATION_ERROR")


def test_chat_auth_failure(client):
    response = client.post("/v1/chat/messages", json={"text": "hello"})
    assert_error(response, 401, "UNAUTHENTICATED")


def test_missing_key_does_not_call_model(client, monkeypatch):
    headers = signup(client)
    called = {"n": 0}

    def complete(products, question):
        called["n"] += 1
        raise RuntimeError(question)

    monkeypatch.setattr("app.ai.intent._complete", complete)
    load_settings().openai_api_key = ""
    response = client.post("/v1/chat/messages", headers=headers, json={"text": "secret question"})
    assert_error(response, 503, "AI_UNAVAILABLE")
    assert called["n"] == 0
    assert "secret question" not in response.text


def test_model_retries_once_then_answers(monkeypatch):
    settings = load_settings()
    original = settings.openai_api_key
    settings.openai_api_key = "sk-test"
    calls = {"n": 0}

    def complete(products, question):
        calls["n"] += 1
        if calls["n"] == 1:
            raise TimeoutError("slow")
        return Intent(kind="other", sentence="Ok.")

    monkeypatch.setattr("app.ai.intent._complete", complete)
    try:
        intent = ask_model([], "hello")
    finally:
        settings.openai_api_key = original
    assert calls["n"] == 2
    assert intent.sentence == "Ok."


def test_model_failure_hides_question(monkeypatch):
    settings = load_settings()
    original = settings.openai_api_key
    settings.openai_api_key = "sk-test"

    def complete(products, question):
        raise TimeoutError(question)

    monkeypatch.setattr("app.ai.intent._complete", complete)
    try:
        try:
            ask_model([], "secret question")
        except AppError as exc:
            assert exc.status_code == 503
            assert exc.code == "AI_UNAVAILABLE"
            assert "secret question" not in exc.message
        else:
            raise AssertionError("expected AI_UNAVAILABLE")
    finally:
        settings.openai_api_key = original


def test_model_request_sends_stock_only(monkeypatch):
    captured = {}

    class FakeCompletions:
        def parse(self, **kwargs):
            captured["kwargs"] = kwargs
            return type(
                "Completion",
                (),
                {
                    "choices": [
                        type(
                            "Choice",
                            (),
                            {
                                "message": type(
                                    "Message", (), {"parsed": ModelIntent(intent="purchase")}
                                )()
                            },
                        )()
                    ]
                },
            )()

    class FakeClient:
        def __init__(self, **kwargs):
            captured["client"] = kwargs
            self.chat = type("Chat", (), {"completions": FakeCompletions()})()

    monkeypatch.setattr("app.ai.intent.OpenAI", FakeClient)
    settings = load_settings()
    original = settings.openai_api_key
    settings.openai_api_key = "sk-test"
    products = [
        {
            "name": "Rice",
            "quantity_on_hand": 1,
            "units_added": 1,
            "minimum_quantity": None,
            "stock_status": "ok",
        }
    ]
    try:
        intent = ask_model(products, "what should I buy?")
    finally:
        settings.openai_api_key = original
    assert intent.kind == "purchase"
    assert captured["client"]["timeout"] == 20.0
    assert captured["client"]["max_retries"] == 0
    blob = str(captured["kwargs"]["messages"])
    assert "Rice" in blob
    assert "what should I buy?" in blob
    assert "purchase_price" not in blob
    assert "supplier_name" not in blob
    assert "@" not in blob
