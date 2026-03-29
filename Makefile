.PHONY: up down logs ps seed psql

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

psql:
	docker compose exec postgres psql -U orders -d orders

seed:
	docker compose exec postgres psql -U orders -d orders -c \
		"UPDATE orders SET status='CONFIRMED' WHERE id IN ('order-001','order-002','order-003');"
