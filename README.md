# midd-task-2 — Order Service

## Quick Start

```bash
# 1. Clone and enter the repo
git clone <your-repo-url> && cd midd-task-2

# 2. Start Postgres + app (builds the Go binary inside Docker)
make up

# 3. Check that everything is healthy
curl http://localhost:8080/healthz
# {"status":"ok"}
```

The migration (`migrations/001_init.sql`) runs automatically on first start and seeds four orders.

---

## Endpoints

### GET /healthz
```bash
curl http://localhost:8080/healthz
```

### POST /orders/{id}/complete
Complete a single CONFIRMED order.

```bash
curl -X POST http://localhost:8080/orders/order-001/complete
# {"order_id":"order-001","status":"completed"}

# Error — order is PENDING, not CONFIRMED
curl -X POST http://localhost:8080/orders/order-004/complete
# {"error":"complete_order: order: invalid status transition"}
```

### POST /orders/bulk-complete
Complete multiple orders concurrently.

```bash
curl -X POST http://localhost:8080/orders/bulk-complete \
  -H "Content-Type: application/json" \
  -d '{"order_ids": ["order-002", "order-003"]}'
# {"completed":2,"status":"ok"}
```

### POST /orders/{id}/transfer
Transfer an order to a different customer (atomically updates + writes audit log).

```bash
curl -X POST http://localhost:8080/orders/order-001/transfer \
  -H "Content-Type: application/json" \
  -d '{"new_customer_id": "customer-Z"}'
# {"order_id":"order-001","status":"transferred"}
```

---

## Other Make targets

```bash
make down      # stop containers (volume data preserved)
make logs      # tail logs from postgres + app
make psql      # open psql inside the postgres container
make seed      # reset order-001..003 back to CONFIRMED so you can complete them again
```

---

## Seeded data

| id        | customer_id | status    | total_cents |
|-----------|-------------|-----------|-------------|
| order-001 | customer-A  | CONFIRMED | 9900        |
| order-002 | customer-A  | CONFIRMED | 4500        |
| order-003 | customer-B  | CONFIRMED | 12000       |
| order-004 | customer-C  | PENDING   | 3300        |

Run `make seed` to reset the first three back to CONFIRMED after completing them.
