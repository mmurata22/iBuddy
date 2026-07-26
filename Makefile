.PHONY: run build test migrate-up migrate-down

MIGRATIONS_DIR := db/migrations

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

# Requires the golang-migrate CLI (https://github.com/golang-migrate/migrate)
# and DATABASE_URL set in your shell (see .env.example).
migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" down 1
