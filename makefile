include .env
export

MIGRATION_DIR := ./migrations

.PHONY: migrate-up migrate-down postgres-psql

migrate-up:
	migrate -path $(MIGRATION_DIR) -database $(DATABASE_DSN) up

migrate-down:
	migrate -path $(MIGRATION_DIR) -database $(DATABASE_DSN) down 1

postgres-psql:
	docker compose exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)