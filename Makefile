.PHONY: dev dev-backend dev-frontend build test lint ci setup db-up db-down migrate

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

ci:
	cd backend && $(MAKE) ci
	cd frontend && npm run lint && npm run build

setup:
	cd frontend && npm install
	cd backend && go mod download

db-up:
	docker compose up -d postgres

db-down:
	docker compose down
