# Load local env (gitignored). Required for run-server / migrate / seed / test.
ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: up down test lint run-server run-worker run-seed import-deck-pms migrate migrate-up migrate-down migrate-status sqlc web-dev

up:
	docker compose up -d
	@echo "Waiting for postgres to be healthy..."
	@docker compose exec -T postgres sh -c 'until pg_isready -U best -d best_fleet; do sleep 1; done'

down:
	docker compose down

test:
	@if [ -z "$$TEST_DATABASE_URL" ]; then \
		echo "TEST_DATABASE_URL is required (see .env.example)"; \
		exit 1; \
	fi
	DATABASE_URL="$$TEST_DATABASE_URL" go run ./cmd/migrate up
	go test ./cmd/... ./internal/... ./migrations/...

lint:
	golangci-lint run

run-server:
	go run ./cmd/server

run-worker:
	go run ./cmd/worker

run-seed:
	go run ./cmd/seed

import-deck-pms:
	@if [ -z "$$DECK_PMS_CSV" ]; then \
		echo "DECK_PMS_CSV is required"; \
		exit 1; \
	fi
	go run ./cmd/import-deck-pms -file "$$DECK_PMS_CSV"

migrate: migrate-up

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

sqlc:
	sqlc generate

web-dev:
	cd web && npm run dev
