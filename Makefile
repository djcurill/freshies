SHELL:=/bin/bash

# optionally load .env files
-include .env
export

ifndef MIGRATOR_DB_URL
$(error "MIGRATOR_DB_URL must be set in .env file")
endif

GOOSE_MIGRATION_DIR:=./db/migrations
GOOSE := goose -dir $(GOOSE_MIGRATION_DIR)

IMAGE_NAME ?= pwdr
IMAGE_TAG ?= dev

docker-up:
	docker compose up -d

docker-down:
	docker compose down

seed:
	go run ./cmd/seed

scrape:
	go run ./cmd/scrape

migrate-up:
	@echo "Performing migration up..."
	@$(GOOSE) up

migrate-down:
	@echo "Performing migration down..."
	@$(GOOSE) down

migrate-reset:
	@echo "Resetting db"
	@$(GOOSE) reset

