def stock_status(quantity_on_hand: int, units_added: int, minimum_quantity: int | None) -> str:
    if quantity_on_hand == 0:
        return "out"
    if minimum_quantity is not None:
        if quantity_on_hand <= minimum_quantity:
            return "low"
        return "ok"
    if quantity_on_hand * 5 <= units_added:
        return "low"
    return "ok"


def on_purchase_list(quantity_on_hand: int, units_added: int, minimum_quantity: int | None) -> bool:
    status = stock_status(quantity_on_hand, units_added, minimum_quantity)
    if status == "low":
        return True
    return status == "out" and minimum_quantity is not None
