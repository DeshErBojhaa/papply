.PHONY: dev dev-backend dev-frontend build test lint fmt ci setup db-up db-down migrate migrate-down

# Run all services for local development
dev:
	docker compose up -d
	@echo "Postgres: localhost:5432, Redis: localhost:6379"
	$(MAKE) dev-backend & $(MAKE) dev-frontend & wait

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

build:
	cd backend && $(MAKE) build
	cd frontend && npm run build

test:
	cd backend && $(MAKE) test
	cd frontend && npm test

lint:
	cd backend && $(MAKE) lint
	cd frontend && npm run lint

fmt:
	cd backend && goimports -w .
	cd frontend && npm run format

ci:
	cd backend && $(MAKE) ci
	cd frontend && npm run lint && npm test && npm run build

setup:
	cd frontend && npm install
	cd backend && go mod download
	lefthook install

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

migrate:
	cd backend && $(MAKE) migrate

migrate-down:
	cd backend && $(MAKE) migrate-down
