.PHONY: up down logs ps seed psql

## Start everything (Postgres + app)
up:
	docker compose up --build -d

## Stop and remove containers (data is preserved in the volume)
down:
	docker compose down

## Tail logs from both services
logs:
	docker compose logs -f

## Show running containers
ps:
	docker compose ps

## Open a psql shell inside the Postgres container
psql:
	docker compose exec postgres psql -U orders -d orders

## Re-seed orders (reset to CONFIRMED so you can complete them again)
seed:
	docker compose exec postgres psql -U orders -d orders -c \
		"UPDATE orders SET status='CONFIRMED' WHERE id IN ('order-001','order-002','order-003');"
