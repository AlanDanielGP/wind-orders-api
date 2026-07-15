INSERT INTO products (id, name, price_cents, stock)
VALUES
    ('10000000-0000-4000-8000-000000000001', 'Mechanical Keyboard', 159900, 25),
    ('10000000-0000-4000-8000-000000000002', 'Ergonomic Mouse', 79900, 40),
    ('10000000-0000-4000-8000-000000000003', 'USB-C Dock', 249900, 15),
    ('10000000-0000-4000-8000-000000000004', '27-inch Monitor', 549900, 10),
    ('10000000-0000-4000-8000-000000000005', 'Laptop Stand', 119900, 30)
ON CONFLICT (id) DO UPDATE
SET
    name = EXCLUDED.name,
    price_cents = EXCLUDED.price_cents,
    updated_at = now();

