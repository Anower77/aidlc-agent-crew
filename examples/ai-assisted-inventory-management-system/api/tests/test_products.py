import uuid

PRODUCT_KEYS = {
    "id",
    "name",
    "quantity_on_hand",
    "units_added",
    "purchase_price",
    "selling_price",
    "supplier_name",
    "minimum_quantity",
    "stock_status",
}


def assert_error(response, status: int, code: str) -> None:
    assert response.status_code == status
    body = response.json()
    assert set(body) == {"error"}
    error = body["error"]
    assert set(error) == {"code", "message", "details"}
    assert error["code"] == code
    assert isinstance(error["details"], list)


def signup(client) -> dict[str, str]:
    email = f"stock-{uuid.uuid4().hex}@shop.test"
    response = client.post(
        "/v1/auth/signup",
        json={"email": email, "password": "password1"},
    )
    assert response.status_code == 201
    return {"Authorization": f"Bearer {response.json()['token']}"}


def create(client, headers, **overrides):
    body = {
        "name": "Rice",
        "quantity_on_hand": 20,
        "purchase_price": "40",
        "selling_price": "55.5",
    }
    body.update(overrides)
    return client.post("/v1/products", headers=headers, json=body)


def test_create_product_success(client):
    headers = signup(client)
    response = create(client, headers, name="  Rice  ", supplier_name="  Karim  ")
    assert response.status_code == 201
    body = response.json()
    assert set(body) == PRODUCT_KEYS
    assert body["name"] == "Rice"
    assert body["quantity_on_hand"] == 20
    assert body["units_added"] == 20
    assert body["purchase_price"] == "40.00"
    assert body["selling_price"] == "55.50"
    assert body["supplier_name"] == "Karim"
    assert body["minimum_quantity"] is None
    assert body["stock_status"] == "ok"

    omitted = create(client, headers, name="Oil", supplier_name="")
    assert omitted.status_code == 201
    assert omitted.json()["supplier_name"] is None


def test_create_product_validation(client):
    headers = signup(client)
    response = create(
        client,
        headers,
        name=" ",
        purchase_price="1.234",
        quantity_on_hand="20",
    )
    assert_error(response, 400, "VALIDATION_ERROR")
    extra = create(client, headers, units_added=5)
    assert_error(extra, 400, "VALIDATION_ERROR")


def test_create_product_auth_failure(client):
    response = create(client, {})
    assert_error(response, 401, "UNAUTHENTICATED")


def test_create_product_name_taken_is_case_insensitive(client):
    headers = signup(client)
    assert create(client, headers, name="Rice").status_code == 201
    taken = create(client, headers, name=" rice ")
    assert_error(taken, 409, "NAME_TAKEN")
    other = signup(client)
    assert create(client, other, name="Rice").status_code == 201


def test_list_products_success_and_filters(client):
    headers = signup(client)
    assert create(client, headers, name="banana", quantity_on_hand=0).status_code == 201
    assert create(client, headers, name="Apple", quantity_on_hand=8).status_code == 201
    apple = client.get("/v1/products", headers=headers).json()["products"]
    apple_id = next(item["id"] for item in apple if item["name"] == "Apple")
    assert (
        client.patch(
            f"/v1/products/{apple_id}",
            headers=headers,
            json={"minimum_quantity": 10},
        ).status_code
        == 200
    )
    hundred = create(client, headers, name="Soap", quantity_on_hand=100)
    assert hundred.status_code == 201
    assert (
        client.patch(
            f"/v1/products/{hundred.json()['id']}",
            headers=headers,
            json={"quantity_on_hand": 10},
        ).status_code
        == 200
    )

    listed = client.get("/v1/products", headers=headers)
    assert listed.status_code == 200
    names = [item["name"] for item in listed.json()["products"]]
    assert names == ["Apple", "banana", "Soap"]
    by_name = {item["name"]: item for item in listed.json()["products"]}
    assert by_name["banana"]["stock_status"] == "out"
    assert by_name["Apple"]["stock_status"] == "low"
    assert by_name["Soap"]["stock_status"] == "low"
    assert by_name["Soap"]["units_added"] == 100
    assert by_name["Soap"]["quantity_on_hand"] == 10

    out = client.get("/v1/products?view=out", headers=headers)
    assert [item["name"] for item in out.json()["products"]] == ["banana"]
    low = client.get("/v1/products?view=low", headers=headers)
    assert [item["name"] for item in low.json()["products"]] == ["Apple", "Soap"]

    other = signup(client)
    assert client.get("/v1/products", headers=other).json() == {"products": []}


def test_list_products_validation(client):
    headers = signup(client)
    response = client.get("/v1/products?view=sold", headers=headers)
    assert_error(response, 400, "VALIDATION_ERROR")
    unknown = client.get("/v1/products?search=rice", headers=headers)
    assert_error(unknown, 400, "VALIDATION_ERROR")


def test_list_products_auth_failure(client):
    assert_error(client.get("/v1/products"), 401, "UNAUTHENTICATED")


def test_patch_details_keep_quantity_and_units_added(client):
    headers = signup(client)
    created = create(client, headers, name="Rice", quantity_on_hand=20)
    product_id = created.json()["id"]
    response = client.patch(
        f"/v1/products/{product_id}",
        headers=headers,
        json={"selling_price": "60", "supplier_name": "Nadia"},
    )
    assert response.status_code == 200
    body = response.json()
    assert body["selling_price"] == "60.00"
    assert body["supplier_name"] == "Nadia"
    assert body["quantity_on_hand"] == 20
    assert body["units_added"] == 20
    assert body["purchase_price"] == "40.00"

    renamed = client.patch(
        f"/v1/products/{product_id}",
        headers=headers,
        json={"name": "Brown rice"},
    )
    assert renamed.status_code == 200
    assert renamed.json()["name"] == "Brown rice"
    assert renamed.json()["quantity_on_hand"] == 20
    assert renamed.json()["units_added"] == 20

    shelf = client.patch(
        f"/v1/products/{product_id}",
        headers=headers,
        json={"quantity_on_hand": 18},
    )
    assert shelf.status_code == 200
    assert shelf.json()["quantity_on_hand"] == 18
    assert shelf.json()["units_added"] == 20


def test_patch_minimum_and_clear(client):
    headers = signup(client)
    created = create(client, headers, name="Milk powder", quantity_on_hand=8)
    product_id = created.json()["id"]
    first = client.patch(
        f"/v1/products/{product_id}",
        headers=headers,
        json={"minimum_quantity": 10},
    )
    assert first.json()["minimum_quantity"] == 10
    assert first.json()["stock_status"] == "low"
    second = client.patch(
        f"/v1/products/{product_id}",
        headers=headers,
        json={"minimum_quantity": 5},
    )
    assert second.json()["minimum_quantity"] == 5
    assert second.json()["stock_status"] == "ok"
    cleared = client.patch(
        f"/v1/products/{product_id}",
        headers=headers,
        json={"supplier_name": "", "minimum_quantity": None},
    )
    assert cleared.status_code == 200
    assert cleared.json()["supplier_name"] is None
    assert cleared.json()["minimum_quantity"] is None


def test_low_ratio_and_minimum_replacement(client):
    headers = signup(client)
    five = create(client, headers, name="Five", quantity_on_hand=5)
    five_id = five.json()["id"]
    one = client.patch(
        f"/v1/products/{five_id}",
        headers=headers,
        json={"quantity_on_hand": 1},
    )
    assert one.json()["stock_status"] == "low"
    assert one.json()["units_added"] == 5
    two = client.patch(
        f"/v1/products/{five_id}",
        headers=headers,
        json={"quantity_on_hand": 2},
    )
    assert two.json()["stock_status"] == "ok"
    replaced = client.patch(
        f"/v1/products/{five_id}",
        headers=headers,
        json={"quantity_on_hand": 1, "minimum_quantity": 0},
    )
    assert replaced.json()["stock_status"] == "ok"


def test_patch_validation(client):
    headers = signup(client)
    created = create(client, headers)
    response = client.patch(f"/v1/products/{created.json()['id']}", headers=headers, json={})
    assert_error(response, 400, "VALIDATION_ERROR")


def test_patch_auth_and_not_found(client):
    headers = signup(client)
    created = create(client, headers)
    product_id = created.json()["id"]
    assert_error(
        client.patch(f"/v1/products/{product_id}", json={"name": "Other"}),
        401,
        "UNAUTHENTICATED",
    )
    other = signup(client)
    missing = client.patch(
        f"/v1/products/{product_id}",
        headers=other,
        json={"name": "Stolen"},
    )
    assert_error(missing, 404, "NOT_FOUND")
    assert_error(
        client.patch(
            f"/v1/products/{uuid.uuid4()}",
            headers=headers,
            json={"name": "Nope"},
        ),
        404,
        "NOT_FOUND",
    )
    still = client.get("/v1/products", headers=headers).json()["products"][0]
    assert still["name"] == "Rice"


def test_patch_name_taken(client):
    headers = signup(client)
    create(client, headers, name="Rice")
    oil = create(client, headers, name="Oil")
    response = client.patch(
        f"/v1/products/{oil.json()['id']}",
        headers=headers,
        json={"name": "RICE"},
    )
    assert_error(response, 409, "NAME_TAKEN")


def test_receipt_success(client):
    headers = signup(client)
    created = create(client, headers, name="Biscuits", quantity_on_hand=10)
    response = client.post(
        f"/v1/products/{created.json()['id']}/receipts",
        headers=headers,
        json={"quantity": 50},
    )
    assert response.status_code == 200
    body = response.json()
    assert body["quantity_on_hand"] == 60
    assert body["units_added"] == 60


def test_receipt_validation_and_cap(client):
    headers = signup(client)
    created = create(client, headers, name="Full", quantity_on_hand=1_000_000)
    product_id = created.json()["id"]
    bad = client.post(
        f"/v1/products/{product_id}/receipts",
        headers=headers,
        json={"quantity": 0},
    )
    assert_error(bad, 400, "VALIDATION_ERROR")
    capped = client.post(
        f"/v1/products/{product_id}/receipts",
        headers=headers,
        json={"quantity": 1},
    )
    assert_error(capped, 400, "VALIDATION_ERROR")
    listed = client.get("/v1/products", headers=headers).json()["products"][0]
    assert listed["quantity_on_hand"] == 1_000_000
    assert listed["units_added"] == 1_000_000


def test_receipt_auth_and_not_found(client):
    headers = signup(client)
    created = create(client, headers)
    product_id = created.json()["id"]
    assert_error(
        client.post(f"/v1/products/{product_id}/receipts", json={"quantity": 1}),
        401,
        "UNAUTHENTICATED",
    )
    other = signup(client)
    missing = client.post(
        f"/v1/products/{product_id}/receipts",
        headers=other,
        json={"quantity": 1},
    )
    assert_error(missing, 404, "NOT_FOUND")


def test_sale_success_order_and_floor(client):
    headers = signup(client)
    oil = create(client, headers, name="Cooking oil", quantity_on_hand=40)
    biscuits = create(client, headers, name="Biscuits", quantity_on_hand=3)
    response = client.post(
        "/v1/sales",
        headers=headers,
        json={
            "lines": [
                {"product_id": biscuits.json()["id"], "quantity": 5},
                {"product_id": oil.json()["id"], "quantity": 3},
            ]
        },
    )
    assert response.status_code == 200
    products = response.json()["products"]
    assert [item["name"] for item in products] == ["Biscuits", "Cooking oil"]
    assert products[0]["quantity_on_hand"] == 0
    assert products[0]["units_added"] == 3
    assert products[1]["quantity_on_hand"] == 37
    assert products[1]["units_added"] == 40
    again = client.post(
        "/v1/sales",
        headers=headers,
        json={"lines": [{"product_id": biscuits.json()["id"], "quantity": 1}]},
    )
    assert again.json()["products"][0]["quantity_on_hand"] == 0


def test_sale_validation(client):
    headers = signup(client)
    created = create(client, headers)
    product_id = created.json()["id"]
    empty = client.post("/v1/sales", headers=headers, json={"lines": []})
    assert_error(empty, 400, "VALIDATION_ERROR")
    duplicate = client.post(
        "/v1/sales",
        headers=headers,
        json={
            "lines": [
                {"product_id": product_id, "quantity": 1},
                {"product_id": product_id.upper(), "quantity": 1},
            ]
        },
    )
    assert_error(duplicate, 400, "VALIDATION_ERROR")
    bad_qty = client.post(
        "/v1/sales",
        headers=headers,
        json={"lines": [{"product_id": product_id, "quantity": 0}]},
    )
    assert_error(bad_qty, 400, "VALIDATION_ERROR")


def test_sale_missing_product_saves_nothing(client):
    headers = signup(client)
    created = create(client, headers, quantity_on_hand=10)
    product_id = created.json()["id"]
    response = client.post(
        "/v1/sales",
        headers=headers,
        json={
            "lines": [
                {"product_id": product_id, "quantity": 4},
                {"product_id": str(uuid.uuid4()), "quantity": 1},
            ]
        },
    )
    assert_error(response, 404, "NOT_FOUND")
    listed = client.get("/v1/products", headers=headers).json()["products"][0]
    assert listed["quantity_on_hand"] == 10


def test_sale_auth_failure(client):
    assert_error(
        client.post(
            "/v1/sales",
            json={"lines": [{"product_id": str(uuid.uuid4()), "quantity": 1}]},
        ),
        401,
        "UNAUTHENTICATED",
    )
