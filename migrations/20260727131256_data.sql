-- +goose Up
INSERT INTO warehouse (name, location) VALUES
    ('Central Warehouse', 'Frankfurt am Main'),
    ('North Warehouse', 'Hamburg'),
    ('South Warehouse', 'Munich');

INSERT INTO product (sku, name, price) VALUES
    ('SKU-001', 'Wireless Mouse', 19.99),
    ('SKU-002', 'Mechanical Keyboard', 79.90),
    ('SKU-003', 'USB-C Hub', 34.50),
    ('SKU-004', 'Monitor Stand', 45.00),
    ('SKU-005', 'Webcam 1080p', 59.99);

INSERT INTO stock (warehouse_id, product_id, quantity, reserved) VALUES
    (1, 1, 100, 0),   -- id=1: Mouse @ Central
    (1, 2, 5,   0),   -- id=2: Keyboard @ Central
    (1, 3, 30,  10),  -- id=3: USB-C Hub @ Central
    (1, 4, 20,  0),   -- id=4: Monitor Stand @ Central
    (1, 5, 15,  5),   -- id=5: Webcam @ Central
    (2, 1, 50,  50),  -- id=6: Mouse @ North (полностью зарезервирован)
    (2, 2, 40,  0),   -- id=7: Keyboard @ North
    (2, 3, 0,   0),   -- id=8: USB-C Hub @ North (нет в наличии)
    (3, 1, 25,  0),   -- id=9: Mouse @ South
    (3, 4, 12,  0);   -- id=10: Monitor Stand @ South

INSERT INTO stock_movement (stock_id, change_qty, reason) VALUES
    (1, 100, 'initial stock'),
    (2, 5,   'initial stock'),
    (3, 30,  'initial stock'),
    (6, 50,  'initial stock'),
    (6, -50, 'reserved for order #1001');

-- +goose Down
DELETE FROM stock_movement;
DELETE FROM stock;
DELETE FROM product;
DELETE FROM warehouse;

ALTER SEQUENCE warehouse_id_seq RESTART WITH 1;
ALTER SEQUENCE product_id_seq RESTART WITH 1;
ALTER SEQUENCE stock_id_seq RESTART WITH 1;
ALTER SEQUENCE stock_movement_id_seq RESTART WITH 1;
