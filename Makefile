.PHONY: dev dev-backend dev-frontend build test lint fmt ci setup db-up db-down migrate migrate-down help

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# Run all services for local development
dev: ## Start all services (Docker + backend + frontend)
	docker compose up -d
	@echo "Postgres: localhost:5432, Redis: localhost:6379"
	$(MAKE) dev-backend & $(MAKE) dev-frontend & wait

dev-backend: ## Run backend server only
	cd backend && go run ./cmd/server

dev-frontend: ## Run frontend dev server only
	cd frontend && npm run dev

build: ## Build backend and frontend for production
	cd backend && $(MAKE) build
	cd frontend && npm run build

test: ## Run all tests (backend + frontend)
	cd backend && $(MAKE) test
	cd frontend && npm test

lint: ## Run linters (backend + frontend)
	cd backend && $(MAKE) lint
	cd frontend && npm run lint

fmt: ## Format code (backend + frontend)
	cd backend && goimports -w .
	cd frontend && npm run format

ci: ## Run full CI pipeline (lint + test + build)
	cd backend && $(MAKE) ci
	cd frontend && npm run lint && npm test && npm run build

setup: ## Install all dependencies (first-time setup)
	cd frontend && npm install
	cd backend && go mod download
	lefthook install

db-up: ## Start Postgres container only
	docker compose up -d postgres

db-down: ## Stop and remove all Docker containers
	docker compose down

migrate: ## Run database migrations
	cd backend && $(MAKE) migrate

migrate-down: ## Rollback database migrations
	cd backend && $(MAKE) migrate-down
