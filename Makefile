.PHONY: config build test up down logs ps reset

config:
	docker compose config --quiet

build:
	docker compose build

test:
	docker build --target test -f services/inventory/Dockerfile .
	docker build --target test -f services/billing/Dockerfile .
	docker build --target test -f apps/web/Dockerfile .

up:
	docker compose up --build --wait

down:
	docker compose down

logs:
	docker compose logs --follow --tail=200

ps:
	docker compose ps

reset:
	docker compose down --volumes --remove-orphans
