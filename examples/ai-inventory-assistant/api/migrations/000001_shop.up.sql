CREATE TABLE products (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL UNIQUE,
    quantity_on_hand INTEGER NOT NULL,
    minimum_quantity INTEGER NOT NULL
);

CREATE TABLE receipts (
    id INTEGER PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products (id),
    received_on TEXT NOT NULL,
    quantity INTEGER NOT NULL
);

CREATE TABLE sales (
    id INTEGER PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products (id),
    sold_on TEXT NOT NULL,
    quantity INTEGER NOT NULL
);
