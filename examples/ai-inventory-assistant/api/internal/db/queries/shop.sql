-- name: CountProducts :one
SELECT COUNT(*) FROM products;

-- name: InsertProduct :one
INSERT INTO products (name, name_key, quantity_on_hand, minimum_quantity)
VALUES (?, ?, ?, ?)
RETURNING id;

-- name: InsertReceipt :exec
INSERT INTO receipts (product_id, received_on, quantity)
VALUES (?, ?, ?);

-- name: InsertSale :exec
INSERT INTO sales (product_id, sold_on, quantity)
VALUES (?, ?, ?);

-- name: ListProducts :many
SELECT id, name, name_key, quantity_on_hand, minimum_quantity
FROM products
ORDER BY id;

-- name: ListReceipts :many
SELECT id, product_id, received_on, quantity
FROM receipts
ORDER BY id;

-- name: ListSales :many
SELECT id, product_id, sold_on, quantity
FROM sales
ORDER BY id;
