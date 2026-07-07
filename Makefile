include .env
export

.PHONY: up down logs migrate-up migrate-down sqlc-generate seed-admin build

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f api web

migrate-up:
	docker compose run --rm migrate

migrate-down:
	docker run --rm -v "$(CURDIR)/api:/app" -w /app -e DATABASE_URL=$(DATABASE_URL) golang:1.25-alpine sh -c "go install github.com/pressly/goose/v3/cmd/goose@latest && goose -dir db/migrations postgres \"$$DATABASE_URL\" down"

sqlc-generate:
	docker run --rm -v "$(CURDIR)/api:/src" -w /src sqlc/sqlc generate

seed-admin:
	docker compose run --rm api go run ./cmd/seed

build:
	docker compose build
