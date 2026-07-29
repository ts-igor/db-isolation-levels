-- +goose Up
CREATE TABLE warehouse (
    id          SERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    location    TEXT NOT NULL
);

CREATE TABLE product (
    id          SERIAL PRIMARY KEY,
    sku         TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    price       NUMERIC(10, 2) NOT NULL CHECK (price >= 0)
);

CREATE TABLE stock (
    id              SERIAL PRIMARY KEY,
    warehouse_id    INTEGER NOT NULL REFERENCES warehouse(id),
    product_id      INTEGER NOT NULL REFERENCES product(id),
    quantity        INTEGER NOT NULL CHECK (quantity >= 0),
    reserved        INTEGER NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (warehouse_id, product_id)
);

-- Журнал движений товара — удобно для демонстрации Phantom Read
-- (SELECT COUNT / SUM по условию, которое меняется между двумя чтениями в одной транзакции).
CREATE TABLE stock_movement (
    id              SERIAL PRIMARY KEY,
    stock_id        INTEGER NOT NULL REFERENCES stock(id),
    change_qty      INTEGER NOT NULL,
    reason          TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_stock_movement_stock_id ON stock_movement(stock_id);
CREATE INDEX idx_stock_warehouse_product ON stock(warehouse_id, product_id);

-- +goose Down
DROP INDEX IF EXISTS idx_stock_warehouse_product;
DROP INDEX IF EXISTS idx_stock_movement_stock_id;
DROP TABLE IF EXISTS stock_movement;
DROP TABLE IF EXISTS stock;
DROP TABLE IF EXISTS product;
DROP TABLE IF EXISTS warehouse;
