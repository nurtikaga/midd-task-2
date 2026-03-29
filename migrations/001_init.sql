CREATE TABLE IF NOT EXISTS orders (
    id           TEXT PRIMARY KEY,
    customer_id  TEXT        NOT NULL,
    status       TEXT        NOT NULL DEFAULT 'PENDING',
    total_cents  BIGINT      NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id         BIGSERIAL PRIMARY KEY,
    order_id   TEXT        NOT NULL REFERENCES orders(id),
    event      TEXT        NOT NULL,
    payload    TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed data so you can test right away
INSERT INTO orders (id, customer_id, status, total_cents) VALUES
    ('order-001', 'customer-A', 'CONFIRMED', 9900),
    ('order-002', 'customer-A', 'CONFIRMED', 4500),
    ('order-003', 'customer-B', 'CONFIRMED', 12000),
    ('order-004', 'customer-C', 'PENDING',   3300)
ON CONFLICT DO NOTHING;
