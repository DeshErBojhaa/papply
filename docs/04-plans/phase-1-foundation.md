# Phase 1: Repository, CI/CD & Database Foundation — Implementation Plan

**Status**: Complete (1A–1G)
**Last Updated**: 2026-03-07
**Phase Duration**: ~7 days
**Prerequisites**: None (this is the first phase)

---

## Context for AI Agents

> **What is this file?** This is the implementation plan for Phase 1 of the Apply project — an AI-powered job application assistant. This phase establishes all foundational infrastructure: monorepo structure, CI/CD pipeline, database setup, cache layer, file storage, health checks, and deployment configuration.
>
> **How to use this file:** Work through each sub-phase in order (1A → 1B → 1C → 1D → 1E → 1F → 1G). Within each sub-phase, steps are mostly independent and can be done in parallel unless noted. Mark each checkbox `[x]` when complete. If a sub-phase is blocked, note the reason next to it.
>
> **Where to find context:**
> - Product spec: `docs/02-product_spec/` (especially `01-product-overview.md`, `05-data-models-and-api.md`, `07-non-functional-requirements.md`)
> - Tech design: `docs/03-tech_design/overview.md`, `docs/03-tech_design/backend/architecture.md`, `docs/03-tech_design/backend/data-model.md`
> - Frontend design: `docs/03-tech_design/frontend/architecture.md`
> - Phased delivery overview: `docs/02-product_spec/08-phased-delivery.md`
>
> **Key tech decisions already made:**
> - **Backend**: Go 1.24, go-chi/chi v5, pgx/v5, golang-migrate, slog (structured logging)
> - **Frontend**: Next.js 14+ (App Router), shadcn/ui, Tailwind CSS, TanStack Query
> - **Database**: PostgreSQL (Neon, Frankfurt), Redis (Upstash)
> - **File Storage**: Cloudflare R2 (S3-compatible)
> - **Deployment**: Northflank (backend, Frankfurt, free Developer Sandbox) / Vercel (frontend, free Hobby plan). Full hosting comparison: `docs/04-plans/forge_raw/hosting_research_v3_final.md`
> - **CI/CD**: GitHub Actions
> - **Monorepo**: `backend/` (Go) + `frontend/` (Next.js) at repo root
> - **Config**: Environment variables only — no config files, no hardcoded values
>
> **Deliverable**: An empty application that builds, tests, deploys, and responds to health checks on both backend and frontend.

---

## Phase Overview

```mermaid
flowchart LR
    subgraph "Phase 1A"
        A0[Archive POC] --> A1[Monorepo Structure] --> A2[Formatting & Git Hooks]
    end
    subgraph "Phase 1B"
        B1[Backend Scaffold]
        B2[Frontend Scaffold]
    end
    subgraph "Phase 1C"
        C1[Config Management]
        C2[Docker Compose]
    end
    subgraph "Phase 1D"
        D1[Database Layer]
        D2[Redis Layer]
        D3[R2 Storage Layer]
    end
    subgraph "Phase 1E"
        E1[Health Checks]
        E2[Middleware Stack]
    end
    subgraph "Phase 1F"
        F1[CI/CD Pipeline]
    end
    subgraph "Phase 1G"
        G1[Deployment Config]
    end

    A1 --> B1 & B2
    B1 --> C1
    C1 --> C2
    B1 --> D1 & D2 & D3
    D1 & D2 --> E1 & E2
    B1 & B2 --> F1
    F1 --> G1
```

---

## Sub-Phase 1A: Monorepo Structure

**Goal**: Establish the directory layout for a Go + Next.js monorepo.

### Target Directory Structure

> Step 1A.1 archives all POC artifacts first. Steps 1A.2–1A.6 then build this structure from scratch.

```
apply/
├── backend/                        # Go backend (NEW — created in 1A.2)
│   ├── cmd/
│   │   └── server/
│   │       └── main.go             # Single binary entry point
│   ├── internal/
│   │   ├── config/                 # Environment config loader
│   │   │   └── config.go
│   │   ├── server/                 # HTTP server setup
│   │   │   └── server.go
│   │   ├── handler/                # HTTP handlers
│   │   │   └── health.go
│   │   ├── middleware/             # HTTP middleware stack
│   │   │   ├── requestid.go
│   │   │   ├── logger.go
│   │   │   ├── recovery.go
│   │   │   ├── timeout.go
│   │   │   ├── bodylimit.go
│   │   │   ├── secheaders.go
│   │   │   └── cors.go
│   │   ├── store/
│   │   │   ├── postgres/
│   │   │   │   ├── postgres.go     # Connection pool setup
│   │   │   │   ├── migrate.go      # Migration runner
│   │   │   │   └── migrations/     # SQL migration files
│   │   │   │       ├── 001_initial.up.sql
│   │   │   │       └── 001_initial.down.sql
│   │   │   └── redis/
│   │   │       └── redis.go        # Redis client wrapper
│   │   ├── storage/
│   │   │   └── r2.go               # Cloudflare R2 client
│   │   └── errs/
│   │       └── errors.go           # Typed domain errors
│   ├── go.mod
│   ├── go.sum
│   ├── Makefile
│   ├── Dockerfile
│   ├── .dockerignore
│   ├── .golangci.yml
│   └── .env.example            # Template for local environment variables
├── frontend/                       # Next.js frontend (NEW — created in 1A.3)
│   ├── src/
│   │   ├── app/
│   │   │   ├── layout.tsx
│   │   │   ├── page.tsx
│   │   │   └── api/
│   │   │       └── health/
│   │   │           └── route.ts
│   │   └── test/
│   │       └── setup.ts            # Vitest setup
│   ├── public/
│   ├── package.json
│   ├── tsconfig.json
│   ├── next.config.ts
│   ├── tailwind.config.ts
│   ├── postcss.config.mjs
│   ├── vitest.config.ts
│   ├── vercel.json
│   └── .env.example
├── archive/                        # POC reference code (do not modify)
│   ├── cmd/                        # POC binaries (api, worker)
│   ├── db/, ingest/, models/, ...  # POC internal packages
│   ├── go.mod, go.sum              # POC Go module (github.com/tamjid/apply)
│   ├── Makefile, .golangci.yml     # POC build config
│   ├── ci.yml                      # POC CI workflow
│   └── *.md                        # POC-era design docs
├── docs/                           # Canonical design documentation
├── docker-compose.yml              # Local dev: Postgres + Redis
├── .github/
│   └── workflows/
│       ├── backend.yml             # Backend CI
│       └── frontend.yml            # Frontend CI
├── .env.example                    # Root env template
├── .gitignore                      # Replaced with monorepo version
├── lefthook.yml                    # Git hooks: format + lint on pre-commit
├── .prettierrc                     # Prettier config (frontend formatting)
├── Makefile                        # Root Makefile (orchestrates both)
├── CLAUDE.md                       # Claude Code instructions (kept)
└── CURSOR.md                       # Cursor IDE config (kept)
```

### Steps

> **Order matters**: Step 1A.1 archives everything first to give a clean slate. Steps 1A.2+ build the new monorepo from scratch.

- [x] **1A.1** — Archive ALL existing POC artifacts (fresh start)
  - **Goal**: Move everything from the POC era into `archive/` so the repo root is clean for the new monorepo. Only `docs/`, `archive/`, `CLAUDE.md`, `CURSOR.md`, `.gitignore`, and `.git/` survive at root.
  - **Current state**: POC internals were already moved to `archive/` (commit `48fe0f6`), but many POC-era files remain at root.

  **Move to `archive/`** (preserve as reference, do not delete):
  | Item | Why it's POC | Destination |
  |------|-------------|-------------|
  | `go.mod`, `go.sum` | Module `github.com/tamjid/apply` — POC module path | `archive/go.mod`, `archive/go.sum` |
  | `cmd/` | POC binaries (`api/`, `worker/`) | `archive/cmd/` |
  | `Makefile` | Targets POC Go code at root | `archive/Makefile` |
  | `.golangci.yml` | References `github.com/tamjid/apply`, POC linter config | `archive/.golangci.yml` |
  | `.github/workflows/ci.yml` | Targets POC root Go module — replaced by 1F.1/1F.2 | `archive/ci.yml` |
  | `ARCHITECTURE.md` | POC-era design doc — superseded by `docs/03-tech_design/overview.md` | `archive/ARCHITECTURE.md` |
  | `BACKEND_ARCHITECTURE.md` | POC-era doc — superseded by `docs/03-tech_design/backend/architecture.md` | `archive/BACKEND_ARCHITECTURE.md` |
  | `FEATURES.md` | POC-era doc — superseded by `docs/02-product_spec/04-features.md` | `archive/FEATURES.md` |
  | `DATA_MODEL.md` | POC-era doc — superseded by `docs/03-tech_design/backend/data-model.md` | `archive/DATA_MODEL.md` |
  | `MVP.md` | POC-era doc — superseded by `docs/02-product_spec/08-phased-delivery.md` | `archive/MVP.md` |
  | `README.md` | POC-era readme — will be replaced with new one | `archive/README.md` |

  **Keep at root** (still active):
  | Item | Reason |
  |------|--------|
  | `CLAUDE.md` | Active project instructions for Claude Code |
  | `CURSOR.md` | Active IDE config for Cursor |
  | `docs/` | Canonical design documentation |
  | `archive/` | POC reference code |
  | `.gitignore` | Will be **replaced** with new content in step 1A.4 |
  | `.git/` | Git history |

  **After this step, root should contain only:**
  ```
  apply/
  ├── archive/          # All POC code and config
  ├── docs/             # Design documentation
  ├── CLAUDE.md         # Claude Code instructions
  ├── CURSOR.md         # Cursor IDE config
  ├── .gitignore        # (existing, will be replaced in 1A.4)
  └── .git/
  ```

  - The new backend module path is `github.com/DeshErBojhaa/apply/backend`
  - All subsequent steps build the new monorepo from scratch on this clean slate

- [x] **1A.2** — Create `backend/` directory with Go module
  - Run `mkdir -p backend/cmd/server` and `cd backend && go mod init github.com/DeshErBojhaa/apply/backend`
  - Go version in `go.mod`: `go 1.24`
  - Create subdirectories: `internal/{config,server,handler,middleware,store/postgres/migrations,store/redis,storage,errs}`

- [x] **1A.3** — Create `frontend/` directory with Next.js app
  - Run `npx create-next-app@latest frontend --typescript --tailwind --eslint --app --src-dir --import-alias "@/*"`
  - This creates the standard Next.js 14+ App Router structure
  - Verify `package.json` has correct scripts: `dev`, `build`, `start`, `lint`

- [x] **1A.4** — Replace root `.gitignore` (existing one targets POC structure)
  ```gitignore
  # Go
  backend/bin/
  backend/tmp/
  backend/*.exe
  backend/*.test
  backend/coverage.out
  backend/.cache/

  # Node
  frontend/node_modules/
  frontend/.next/
  frontend/out/

  # Environment
  .env
  .env.local
  .env.*.local

  # IDE
  .idea/
  .vscode/
  *.swp
  *.swo

  # OS
  .DS_Store
  Thumbs.db

  # Docker
  docker-compose.override.yml
  ```

- [x] **1A.5** — Create root `.env.example` (template for all required env vars)
  ```env
  # === Backend ===
  # Server
  PORT=8080
  ENVIRONMENT=development
  LOG_LEVEL=debug
  SHUTDOWN_TIMEOUT=30
  FRONTEND_URL=http://localhost:3000

  # Database (Postgres)
  DATABASE_URL=postgres://apply:apply@localhost:5432/apply?sslmode=disable

  # Cache (Redis)
  REDIS_URL=redis://localhost:6379

  # Storage (Cloudflare R2)
  R2_ENDPOINT=
  R2_ACCESS_KEY=
  R2_SECRET_KEY=
  R2_BUCKET=apply-files

  # Auth (NextAuth JWT validation)
  JWT_SECRET=dev-jwt-secret-change-in-production
  NEXTAUTH_URL=http://localhost:3000

  # AI Providers (not needed for Phase 1)
  ANTHROPIC_API_KEY=
  OPENAI_API_KEY=

  # Email (not needed for Phase 1)
  RESEND_API_KEY=

  # Encryption
  EMAIL_ENCRYPTION_KEY=dev-encryption-key-change-in-production

  # === Frontend ===
  NEXT_PUBLIC_API_URL=http://localhost:8080
  NEXTAUTH_SECRET=dev-nextauth-secret-change-in-production
  ```

- [x] **1A.6** — Create root `Makefile` (orchestrates both backend and frontend)
  ```makefile
  .PHONY: dev dev-backend dev-frontend build test lint fmt ci setup db-up db-down migrate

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
  ```

- [x] **1A.7** — Set up formatting & linting git hooks (lefthook)
  - **Why**: Auto-formatters on pre-commit mean AI agents and developers never produce formatting violations. Lint on pre-commit catches issues in seconds instead of waiting for CI roundtrip.
  - Install lefthook (Go binary, no Node/Python runtime dependency):
    ```bash
    # macOS
    brew install lefthook
    # or via Go
    go install github.com/evilmartians/lefthook@latest
    ```
  - Install goimports (Go import organizer + formatter, superset of gofmt):
    ```bash
    go install golang.org/x/tools/cmd/goimports@latest
    ```
  - Create root `lefthook.yml`:
    ```yaml
    pre-commit:
      parallel: true
      commands:
        go-format:
          glob: "backend/**/*.go"
          run: cd backend && goimports -w {staged_files} && git add {staged_files}
        go-lint:
          glob: "backend/**/*.go"
          run: cd backend && golangci-lint run --config .golangci.yml --new-from-rev=HEAD {staged_files}
        frontend-format:
          glob: "frontend/**/*.{ts,tsx,js,jsx,json,css,md}"
          run: cd frontend && npx prettier --write {staged_files} && git add {staged_files}
        frontend-lint:
          glob: "frontend/**/*.{ts,tsx}"
          run: cd frontend && npx eslint --fix {staged_files} && git add {staged_files}
    ```
  - Create root `.prettierrc`:
    ```json
    {
      "semi": true,
      "singleQuote": true,
      "trailingComma": "all",
      "tabWidth": 2,
      "printWidth": 100
    }
    ```
  - Install prettier as a frontend dev dependency:
    ```bash
    cd frontend && npm install -D prettier
    ```
  - Add prettier scripts to `frontend/package.json`:
    ```json
    "scripts": {
      "format": "prettier --write 'src/**/*.{ts,tsx,json,css,md}'",
      "format:check": "prettier --check 'src/**/*.{ts,tsx,json,css,md}'"
    }
    ```
  - Activate hooks: `lefthook install` (creates `.git/hooks/pre-commit`)
  - Update root `Makefile` `setup` target to include lefthook:
    ```makefile
    setup:
    	cd frontend && npm install
    	cd backend && go mod download
    	lefthook install
    ```
  - Verify: make a formatting-violating change, `git commit` → hook auto-fixes and stages the corrected file

  **Design notes:**
  - `lefthook` over `husky`: no Node.js dependency for Go-side hooks, single binary, monorepo-native `glob` support
  - `goimports` over `gofmt`: also sorts and groups imports (stdlib / external / internal)
  - `parallel: true`: Go and frontend hooks run concurrently — keeps pre-commit fast (~2-3s)
  - `--new-from-rev=HEAD` on golangci-lint: only lint new/changed code, not the entire codebase — fast on large commits
  - Hooks run on staged files only (`{staged_files}`), not the entire project
  - `lefthook.yml` is committed to repo — any contributor or AI agent gets hooks after `lefthook install`

  **How the pre-commit flow works:**

  ```
  git commit -m "feat(...): ..."
       │
       ▼
  lefthook pre-commit fires (parallel)
       │
       ├── Go files staged? ──────────────────────────────────────┐
       │   1. goimports -w {staged_files}   ← auto-fix formatting │
       │   2. git add {staged_files}        ← re-stage fixed files │
       │   3. golangci-lint (staged only)   ← block on real errors │
       │                                                           │
       ├── TS/TSX/JSON/CSS files staged? ─────────────────────────┤
       │   1. prettier --write {staged_files}  ← auto-fix style   │
       │   2. eslint --fix {staged_files}      ← auto-fix lint    │
       │   3. git add {staged_files}           ← re-stage fixed   │
       └──────────────────────────────────────────────────────────┘
       │
       ▼
  All hooks pass? ──No──► Commit blocked (unfixable lint error — agent fixes and retries)
       │
      Yes
       │
       ▼
  Commit succeeds (code is auto-formatted)
  ```

  **What each tool auto-fixes vs blocks on:**

  | Tool | Auto-fixes | Blocks commit on |
  |------|-----------|-----------------|
  | `goimports` | Import ordering/grouping, all gofmt formatting | Nothing — always succeeds |
  | `golangci-lint` | Nothing — read-only | Unused vars, unchecked errors, type issues |
  | `prettier` | Quotes, semicolons, indentation, line width | Nothing — always succeeds |
  | `eslint --fix` | Some rules (unused imports, simple fixes) | Rules that can't be auto-fixed |

  **Why this matters for AI agents:** The agent writes code without worrying about formatting. On `git commit`, hooks auto-fix style in ~2s. If there's a real lint error (unused variable, etc.), the commit fails immediately — the agent fixes it right there instead of discovering it minutes later via CI.

  **CI as safety net:** If hooks are bypassed (`--no-verify`), CI catches it — backend runs `goimports -l` (fail on unformatted), frontend runs `prettier --check` (fail on unformatted).

  **Setup for new contributor/agent:**
  ```bash
  make setup   # npm install + go mod download + lefthook install
  ```
  One command — hooks are active for all future commits.

---

## Sub-Phase 1B: Backend & Frontend Scaffold

**Goal**: Minimal compilable Go server and Next.js app that start and respond.

### Steps

- [x] **1B.1** — Create `backend/cmd/server/main.go`
  - This is the single binary entry point per the architecture
  - Startup sequence (from `docs/03-tech_design/backend/architecture.md` Section 2):
    1. Load config (`config.Load()`)
    2. Open Postgres pool
    3. Open Redis client
    4. Init external clients (R2 — skip LLM/Resend for Phase 1)
    5. Construct domain services (empty for Phase 1)
    6. Configure chi router (middleware + health routes)
    7. Register background workers (none for Phase 1)
    8. Start HTTP server + signal listener → graceful shutdown
  - For Phase 1: steps 4, 5, 7 are stubs or no-ops
  - Parse CLI flags: `-migrate-only` (run migrations then exit) and `-migrate-down` (rollback migrations then exit) — used by `make migrate` / `make migrate-down` targets
  - Use `log/slog` for structured logging throughout
  - Graceful shutdown on `SIGINT`/`SIGTERM` per architecture doc

  ```go
  // Pseudocode structure for main.go
  func main() {
      cfg := config.MustLoad()
      logger := setupLogger(cfg.LogLevel)

      // Infrastructure
      pgPool := must(postgres.NewPool(ctx, cfg.DatabaseURL))
      defer pgPool.Close()

      redisClient := redisstore.NewClient(cfg.RedisURL)
      defer redisClient.Close()

      // Run migrations
      must(postgres.RunMigrations(cfg.DatabaseURL))

      // Router
      r := chi.NewRouter()
      // ... middleware registration
      // ... health check routes

      // Server
      srv := server.New(cfg, r, pgPool, redisClient)
      srv.ListenAndServe()  // blocks, handles signals
  }
  ```

- [x] **1B.2** — Install Go dependencies
  ```bash
  cd backend
  go get github.com/go-chi/chi/v5
  go get github.com/rs/cors
  go get github.com/jackc/pgx/v5
  go get github.com/golang-migrate/migrate/v4
  go get github.com/golang-migrate/migrate/v4/database/pgx5
  go get github.com/golang-migrate/migrate/v4/source/iofs
  go get github.com/redis/go-redis/v9
  go get github.com/aws/aws-sdk-go-v2
  go get github.com/aws/aws-sdk-go-v2/service/s3
  go get github.com/aws/aws-sdk-go-v2/credentials
  go get github.com/google/uuid
  go get github.com/joho/godotenv
  # Test dependencies
  go get github.com/testcontainers/testcontainers-go
  go get github.com/testcontainers/testcontainers-go/modules/postgres
  go get github.com/alicebob/miniredis/v2
  ```

- [x] **1B.3** — Create `backend/Makefile`
  ```makefile
  SHELL := /bin/sh
  GO ?= go
  GOLANGCI_LINT ?= golangci-lint
  GOLANGCI_LINT_CACHE ?= $(CURDIR)/.cache/golangci-lint
  GOFLAGS ?= -mod=readonly
  TEST_FLAGS ?= -count=1 -shuffle=on -race
  LINT_FLAGS ?= --config .golangci.yml

  .PHONY: build test lint ci fmt tidy run migrate migrate-down

  build:
  	$(GO) build $(GOFLAGS) -o bin/server ./cmd/server

  test:
  	$(GO) test $(TEST_FLAGS) ./...

  test-short:
  	$(GO) test $(TEST_FLAGS) -short ./...

  lint:
  	mkdir -p $(GOLANGCI_LINT_CACHE) && \
  	GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) $(GOLANGCI_LINT) run $(LINT_FLAGS)

  ci: lint test build

  fmt:
  	goimports -w .

  tidy:
  	$(GO) mod tidy

  run:
  	$(GO) run ./cmd/server

  migrate:
  	$(GO) run ./cmd/server -migrate-only

  migrate-down:
  	$(GO) run ./cmd/server -migrate-down
  ```

- [x] **1B.4** — Create `backend/.golangci.yml` (linter config)
  ```yaml
  version: "2"
  run:
    timeout: 5m
  linters:
    enable:
      - errcheck
      - govet
      - staticcheck
      - unused
      - gosimple
      - ineffassign
      - typecheck
      - gocritic
      - revive
      - misspell
      - gofmt
  linters-settings:
    revive:
      rules:
        - name: exported
          disabled: true
    gocritic:
      enabled-checks:
        - dupImport
        - ifElseChain
  issues:
    exclude-dirs:
      - vendor
  ```

- [x] **1B.5** — Set up frontend scaffolding
  - After `create-next-app` in 1A.3, customize:
  - Create `frontend/.env.example`:
    ```env
    NEXT_PUBLIC_API_URL=http://localhost:8080
    NEXTAUTH_SECRET=dev-nextauth-secret-change-in-production
    NEXTAUTH_URL=http://localhost:3000
    ```
  - Create a minimal landing page at `frontend/src/app/page.tsx`:
    ```tsx
    export default function Home() {
      return (
        <main className="flex min-h-screen items-center justify-center">
          <h1 className="text-4xl font-bold">Apply</h1>
        </main>
      );
    }
    ```
  - Create `frontend/src/app/api/health/route.ts` (frontend health check):
    ```ts
    export async function GET() {
      return Response.json({ ok: true, service: "frontend" });
    }
    ```
  - Install shadcn/ui: `npx shadcn@latest init` (select defaults, New York style, neutral color)

- [x] **1B.6** — Set up frontend test framework
  - `create-next-app` does NOT include a test runner by default. Add Vitest:
    ```bash
    cd frontend
    npm install -D vitest @vitejs/plugin-react jsdom @testing-library/react @testing-library/jest-dom
    ```
  - Create `frontend/vitest.config.ts`:
    ```ts
    import path from 'path';
    import { defineConfig } from 'vitest/config';
    import react from '@vitejs/plugin-react';

    export default defineConfig({
      plugins: [react()],
      resolve: {
        alias: {
          '@': path.resolve(__dirname, './src'),
        },
      },
      test: {
        environment: 'jsdom',
        setupFiles: ['./src/test/setup.ts'],
        passWithNoTests: true,
      },
    });
    ```
  - Create `frontend/src/test/setup.ts`:
    ```ts
    import '@testing-library/jest-dom/vitest';
    ```
  - Add `"test"` script to `package.json`:
    ```json
    "scripts": {
      "test": "vitest run",
      "test:watch": "vitest"
    }
    ```
  - Verify: `npm test` should pass (zero tests found, exit 0)

- [x] **1B.7** — Verify both services compile and start
  - Backend: `cd backend && go build ./...` should succeed
  - Frontend: `cd frontend && npm run build` should succeed

---

## Sub-Phase 1C: Configuration Management & Docker Compose

**Goal**: Type-safe config loading from environment variables, local dev infrastructure via Docker Compose.

### Steps

- [x] **1C.1** — Create `backend/internal/config/config.go`
  - All config from env vars, no config files
  - Validate all required vars at startup — report ALL missing vars, not just the first
  - Support `.env` file loading in development only (use `github.com/joho/godotenv` or similar)
  - Environment-aware: `development` | `staging` | `production`

  ```go
  // Config holds all application configuration loaded from environment variables.
  type Config struct {
      // Server
      Port            int    // PORT, default: 8080
      Environment     string // ENVIRONMENT, default: "development"
      LogLevel        string // LOG_LEVEL, default: "info"
      ShutdownTimeout int    // SHUTDOWN_TIMEOUT (seconds), default: 30
      FrontendURL     string // FRONTEND_URL, required

      // Database
      DatabaseURL string // DATABASE_URL, required

      // Cache
      RedisURL string // REDIS_URL, required

      // Storage (Cloudflare R2)
      R2Endpoint  string // R2_ENDPOINT, optional in dev
      R2AccessKey string // R2_ACCESS_KEY, optional in dev
      R2SecretKey string // R2_SECRET_KEY, optional in dev
      R2Bucket    string // R2_BUCKET, default: "apply-files"

      // Auth
      JWTSecret   string // JWT_SECRET, required
      NextAuthURL string // NEXTAUTH_URL, required

      // AI Providers (Phase 3+)
      AnthropicAPIKey string // ANTHROPIC_API_KEY, optional in Phase 1
      OpenAIAPIKey    string // OPENAI_API_KEY, optional in Phase 1

      // Email (Phase 2+)
      ResendAPIKey string // RESEND_API_KEY, optional in Phase 1

      // Encryption
      EmailEncryptionKey string // EMAIL_ENCRYPTION_KEY, optional in Phase 1 (required for email PII encryption)
  }
  ```

  **Validation rules:**
  - `DatabaseURL`, `RedisURL`, `FrontendURL`, `JWTSecret`, `NextAuthURL`: **always required**
  - `R2Endpoint`, `R2AccessKey`, `R2SecretKey`: required in `staging`/`production`, optional in `development`
  - `AnthropicAPIKey`, `OpenAIAPIKey`, `ResendAPIKey`: optional in Phase 1 (will become required later)
  - `Port` must be 1–65535
  - `Environment` must be one of: `development`, `staging`, `production`
  - `LogLevel` must be one of: `debug`, `info`, `warn`, `error`

  **`MustLoad()` function**: calls `Load()`, if error → log ALL missing/invalid vars with their names and descriptions (not just the first failure), then `os.Exit(1)`. This lets the developer fix all config issues in one pass rather than playing whack-a-mole.

- [x] **1C.2** — Write unit tests for config
  - `backend/internal/config/config_test.go`
  - Test: all required vars present → success
  - Test: missing single required var → lists it in error
  - Test: missing multiple required vars → lists ALL in error
  - Test: defaults applied when optional vars missing
  - Test: invalid PORT value → error
  - Test: invalid ENVIRONMENT value → error
  - Test: R2 vars required in production environment

- [x] **1C.3** — Create `docker-compose.yml` at repo root
  ```yaml
  services:
    postgres:
      image: postgres:17-alpine
      container_name: apply-postgres
      environment:
        POSTGRES_USER: apply
        POSTGRES_PASSWORD: apply
        POSTGRES_DB: apply
      ports:
        - "5432:5432"
      volumes:
        - pgdata:/var/lib/postgresql/data
      healthcheck:
        test: ["CMD-SHELL", "pg_isready -U apply"]
        interval: 5s
        timeout: 3s
        retries: 5

    redis:
      image: redis:7-alpine
      container_name: apply-redis
      ports:
        - "6379:6379"
      healthcheck:
        test: ["CMD", "redis-cli", "ping"]
        interval: 5s
        timeout: 3s
        retries: 5

  volumes:
    pgdata:
  ```

  **Design notes:**
  - No `minio` for R2 in Phase 1 — R2 client is optional in dev. Add MinIO in Phase 3 when resume upload needs local testing.
  - Postgres 17 matches Neon's offering
  - Alpine images for small footprint
  - Health checks enable `depends_on` with condition in future services

- [x] **1C.4** — Create `backend/.env` for local development (gitignored)
  - Copy from root `.env.example` and fill in local values
  - `DATABASE_URL=postgres://apply:apply@localhost:5432/apply?sslmode=disable`
  - `REDIS_URL=redis://localhost:6379`

---

## Sub-Phase 1D: Database, Cache & Storage Layers

**Goal**: Postgres with migrations, Redis client wrapper, R2 storage client — all behind interfaces.

### Steps

- [x] **1D.1** — Create `backend/internal/store/postgres/postgres.go` (connection pool)
  - Use `pgxpool` for connection pooling
  - Pool configuration per `docs/03-tech_design/backend/data-model.md` Section 2.4:
    ```go
    poolConfig.MaxConns = 10
    poolConfig.MinConns = 2
    poolConfig.MaxConnLifetime = 1 * time.Hour
    poolConfig.MaxConnLifetimeJitter = 5 * time.Minute
    poolConfig.MaxConnIdleTime = 30 * time.Minute
    poolConfig.HealthCheckPeriod = 1 * time.Minute
    poolConfig.ConnConfig.ConnectTimeout = 5 * time.Second
    ```
  - Expose `NewPool(ctx, databaseURL) (*pgxpool.Pool, error)` function
  - Log connection success/failure with slog
  - Verify connectivity with `pool.Ping(ctx)` before returning

- [x] **1D.2** — Create initial SQL migration files
  - Location: `backend/internal/store/postgres/migrations/`
  - File: `001_initial.up.sql` — the full schema from `docs/03-tech_design/backend/data-model.md` Section 2.1
  - File: `001_initial.down.sql` — drops all tables in reverse dependency order

  **`001_initial.up.sql`** must include ALL tables, CHECK constraints, and indexes:

  **Tables (in dependency order):**
  - `users` table with CHECK constraints on `plan_tier`, `seniority`, `remote_pref`, **`employment_pref`** (see note below)
  - `resumes` table with FK cascade, `parse_status` CHECK
  - `jobs` table with unique constraint on `(source, source_job_id)`, CHECK constraints
  - `saved_jobs` table with unique constraint on `(user_id, job_id)`
  - `match_scores` table with unique constraint on `(user_id, job_id)`, REAL score
  - `applications` table with `status` CHECK, unique constraint on `(user_id, job_id)`
  - `application_notes` table
  - `application_events` table
  - `audit_log` table
  - `match_notifications_sent` table

  **All indexes (from data-model.md Section 2.1 — do not omit any):**
  - `idx_resumes_user_id` on `resumes(user_id)`
  - `idx_jobs_source` on `jobs(source)`
  - `idx_jobs_active` on `jobs(is_active)` WHERE `is_active = TRUE` (partial)
  - `idx_jobs_posted_at` on `jobs(posted_at DESC)`
  - `idx_saved_jobs_user` on `saved_jobs(user_id, created_at DESC)`
  - `idx_match_scores_user_score` on `match_scores(user_id, score DESC)`
  - `idx_applications_user_id` on `applications(user_id)`
  - `idx_applications_status` on `applications(user_id, status)` (composite)
  - `idx_applications_job_id` on `applications(job_id)`
  - `idx_applications_submitted` on `applications(user_id, submitted_at)` WHERE `submitted_at IS NOT NULL` (partial)
  - `idx_app_notes_app_id` on `application_notes(application_id, created_at DESC)`
  - `idx_app_events_app_id` on `application_events(application_id, created_at DESC)`
  - `idx_audit_log_user` on `audit_log(user_id)`
  - `idx_audit_log_action` on `audit_log(action, created_at DESC)`
  - `idx_audit_log_entity` on `audit_log(entity_type, entity_id)`
  - `idx_match_scores_job_id` on `match_scores(job_id)` (for cascade delete perf)
  - `idx_match_notif_user` on `match_notifications_sent(user_id, sent_at DESC)`

  > **Schema notes:**
  > - **`employment_pref` CHECK constraint (mandatory):** The `users` table includes the `employment_pref` column (data-model.md line 62) but the data model doc omits a CHECK constraint for it, unlike the other enum-like columns (`plan_tier`, `seniority`, `remote_pref` all have CHECK constraints). Add `CONSTRAINT chk_users_employment_pref CHECK (employment_pref IN ('any', 'full_time', 'contract', 'part_time', 'freelance'))` directly in the migration SQL for consistency. Also update data-model.md to include this constraint.
  > - The `dismissed_jobs` table is referenced in Phase 8 scope but is not yet defined in `data-model.md`. Add the table definition to the data model doc before Phase 8 begins. For Phase 1, do **not** include it in the initial migration — it will be added in a future migration when Phase 8 is implemented.

  **`001_initial.down.sql`**:
  ```sql
  DROP TABLE IF EXISTS match_notifications_sent CASCADE;
  DROP TABLE IF EXISTS audit_log CASCADE;
  DROP TABLE IF EXISTS application_events CASCADE;
  DROP TABLE IF EXISTS application_notes CASCADE;
  DROP TABLE IF EXISTS applications CASCADE;
  DROP TABLE IF EXISTS match_scores CASCADE;
  DROP TABLE IF EXISTS saved_jobs CASCADE;
  DROP TABLE IF EXISTS jobs CASCADE;
  DROP TABLE IF EXISTS resumes CASCADE;
  DROP TABLE IF EXISTS users CASCADE;
  ```

- [x] **1D.3** — Create migration runner
  - `backend/internal/store/postgres/migrate.go`
  - Use `golang-migrate/migrate/v4` with `iofs` source driver (embed migrations via `embed.FS`)
  - Expose `RunMigrations(databaseURL string) error`
  - Migrations run automatically at startup (per architecture doc)
  - Log migration version before/after
  - Handle "no change" (already up-to-date) gracefully

  ```go
  //go:embed migrations/*.sql
  var migrationsFS embed.FS

  func RunMigrations(databaseURL string) error {
      // Create the iofs source from embedded migrations
      source, err := iofs.New(migrationsFS, "migrations")
      if err != nil {
          return fmt.Errorf("creating migration source: %w", err)
      }

      // Create the pgx5 database driver instance
      // Note: golang-migrate uses its own connection, separate from the app pool
      m, err := migrate.NewWithSourceInstance("iofs", source, databaseURL)
      if err != nil {
          return fmt.Errorf("creating migrate instance: %w", err)
      }
      defer m.Close()

      if err := m.Up(); err != nil && err != migrate.ErrNoChange {
          return fmt.Errorf("migration failed: %w", err)
      }
      return nil
  }
  ```

  > **Note**: The `databaseURL` must use the `pgx5://` scheme prefix for golang-migrate's pgx5 driver (e.g., replace `postgres://` with `pgx5://` when passing to `migrate.New()`). Alternatively, use `migrate.NewWithDatabaseInstance()` with a pre-opened `pgx5` driver. Refer to `github.com/golang-migrate/migrate/v4/database/pgx5` for the driver API.

- [x] **1D.4** — Write database integration tests
  - `backend/internal/store/postgres/postgres_test.go`
  - Use `testcontainers-go` for ephemeral Postgres
  - Test: pool connects successfully
  - Test: migrations run up → tables exist
  - Test: migrations run down → tables dropped
  - Test: migrations up → down → up (idempotency)
  - Guard with `testing.Short()` — skip when `-short` flag is set (no Docker)

- [x] **1D.5** — Create `backend/internal/store/redis/redis.go` (Redis client wrapper)
  - Use `github.com/redis/go-redis/v9`
  - **Important**: Upstash Redis uses TLS and requires authentication. Use `redis.ParseURL()` to parse the connection URL (handles `rediss://` scheme, password, TLS automatically):
    ```go
    opt, err := redis.ParseURL(redisURL)
    if err != nil {
        return nil, fmt.Errorf("invalid redis URL: %w", err)
    }
    opt.PoolSize = 5
    opt.ReadTimeout = 3 * time.Second
    opt.WriteTimeout = 3 * time.Second
    opt.MaxRetries = 3
    opt.MinRetryBackoff = 100 * time.Millisecond
    opt.MaxRetryBackoff = 2 * time.Second
    client := redis.NewClient(opt)
    ```
  - Configuration values per `docs/03-tech_design/backend/data-model.md` Section 3.4
  - Expose `NewClient(redisURL string) (*redis.Client, error)`
  - Verify connectivity with `client.Ping(ctx)`
  - Log connection success/failure
  - Expose `Ping(ctx) error` method for health checks

- [x] **1D.6** — Write Redis client tests
  - `backend/internal/store/redis/redis_test.go`
  - Use `github.com/alicebob/miniredis/v2` for in-memory Redis (no external dependency)
  - Test: client connects to miniredis
  - Test: Ping returns nil on healthy connection
  - Test: basic get/set operations work

- [x] **1D.7** — Create `backend/internal/storage/r2.go` (Cloudflare R2 client)
  - Implement the `FileStorage` interface from the data model doc:
    ```go
    type FileStorage interface {
        Upload(ctx context.Context, key string, data io.Reader, contentType string) error
        Download(ctx context.Context, key string) (io.ReadCloser, error)
        Delete(ctx context.Context, key string) error
        SignedURL(ctx context.Context, key string, expiry time.Duration) (string, error)
        DeletePrefix(ctx context.Context, prefix string) error
    }
    ```
  - Use `aws-sdk-go-v2` with custom endpoint resolver for R2
  - Expose `NewR2Client(endpoint, accessKey, secretKey, bucket string) (*R2Client, error)`
  - If endpoint is empty (dev without R2), return a no-op implementation that logs warnings

- [x] **1D.8** — Create `backend/internal/errs/errors.go` (typed domain errors)
  - Per `docs/03-tech_design/backend/architecture.md` Section 8:
    ```go
    type DomainError struct {
        Code    string
        Message string
        Status  int
    }

    var (
        ErrNotFound      = &DomainError{Code: "not_found", Status: 404}
        ErrValidation    = &DomainError{Code: "validation", Status: 400}
        ErrForbidden     = &DomainError{Code: "forbidden", Status: 403}
        ErrConflict      = &DomainError{Code: "conflict", Status: 409}
        ErrLimitExceeded = &DomainError{Code: "limit_exceeded", Status: 429}
        ErrUnavailable   = &DomainError{Code: "unavailable", Status: 503}
        ErrTimeout       = &DomainError{Code: "timeout", Status: 504}
    )
    ```
  - Implement `Error() string` and wrapping utilities
  - Provide `NewNotFound(format, args...)`, `NewValidation(format, args...)` constructors
  - Provide `func HTTPStatus(err error) int` helper that extracts status from error chain

---

## Sub-Phase 1E: Health Checks & Middleware Stack

**Goal**: Health check endpoints and the full middleware chain per architecture spec.

### Health Check Specification

Per `docs/03-tech_design/backend/architecture.md` Section 9:

| Endpoint | Type | Checks | Response |
|----------|------|--------|----------|
| `GET /healthz` | Liveness | None (process alive?) | `200 {"ok":true,"version":"..."}` |
| `GET /readyz` | Readiness | Postgres ping (2s), Redis ping (2s), R2 HeadBucket (2s, optional), shutdown flag | `200` or `503` with per-check status |

### Middleware Stack Order

Per `docs/03-tech_design/backend/architecture.md` Section 3:

| Order | Middleware | Purpose |
|-------|-----------|---------|
| 1 | Recovery | Catch panics, return 500, log stack trace |
| 2 | Request ID | Generate UUID v4, set `X-Request-ID` header |
| 3 | Logger | Structured JSON: method, path, status, duration, request_id |
| 4 | Request Timeout | 30s deadline for standard routes |
| 5 | Body Size Limit | 1MB for JSON endpoints |
| 6 | Security Headers | `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy` |
| 7 | CORS | Allow frontend origin only |

> **Note**: Rate Limit (order 8) and Auth (order 9) middleware are implemented in Phase 2 and Phase 10. Only orders 1–7 are Phase 1 scope.

### Steps

- [x] **1E.1** — Create `backend/internal/handler/health.go`
  - `GET /healthz` → always returns `200 {"ok": true, "version": "0.1.0"}`
  - `GET /readyz` → checks infrastructure connectivity
    - **Important**: Each infrastructure check must use a **dedicated short-lived context** (2s timeout), NOT the request context (which has a 30s timeout from the timeout middleware). Create via `context.WithTimeout(context.Background(), 2*time.Second)`.
    - Postgres check: `pool.Ping(checkCtx)` with 2s timeout
    - Redis check: `client.Ping(checkCtx)` with 2s timeout
    - R2 check: optional — only if R2 client is configured (skip in development when R2 credentials absent). When present, perform a lightweight `HeadBucket` call with 2s timeout. This is a Plan enhancement beyond the original architecture spec (which only specifies Postgres + Redis), but is prudent for production readiness.
    - Response when healthy: `200 {"status": "ready", "checks": {"postgres": "ok", "redis": "ok", "r2": "ok"}}`
    - Response when degraded: `503 {"status": "not_ready", "checks": {"postgres": "ok", "redis": "failed", "r2": "skipped"}}`
    - Checks that are skipped (not configured) should report `"skipped"` rather than `"ok"` or `"failed"`
  - Accept a `shutdownFlag *atomic.Bool` — when set to true, `/readyz` returns 503 immediately (used during graceful shutdown)

- [x] **1E.2** — Write health check tests
  - `backend/internal/handler/health_test.go`
  - Test: `/healthz` returns 200 with expected body
  - Test: `/readyz` returns 200 when all checks pass (mock Postgres + Redis pings)
  - Test: `/readyz` returns 503 when Postgres ping fails
  - Test: `/readyz` returns 503 when Redis ping fails
  - Test: `/readyz` returns 503 when shutdown flag is set
  - Test: `/readyz` reports R2 as `"skipped"` when R2 client is nil (development mode)
  - Use `httptest.NewRecorder` for handler testing

- [x] **1E.3** — Create middleware: `backend/internal/middleware/recovery.go`
  - Catch panics, log stack trace via slog, return `500 Internal Server Error`
  - Include request_id in panic log if available in context

- [x] **1E.4** — Create middleware: `backend/internal/middleware/requestid.go`
  - Generate UUID v4 per request
  - Set `X-Request-ID` response header
  - Store in `context.Context` for downstream use
  - If incoming request has `X-Request-ID` header, use that instead (for tracing across services)

- [x] **1E.5** — Create middleware: `backend/internal/middleware/logger.go`
  - Use `log/slog` structured JSON output
  - Log on response: `method`, `path`, `status`, `duration_ms`, `request_id`, `user_agent`, `remote_addr`
  - Use a response writer wrapper to capture status code
  - Skip logging for `/healthz` to reduce noise

- [x] **1E.6** — Create middleware: `backend/internal/middleware/timeout.go`
  - Set `context.WithTimeout` on each request
  - Default: 30 seconds
  - Return `504 Gateway Timeout` if deadline exceeded

- [x] **1E.7** — Create middleware: `backend/internal/middleware/bodylimit.go`
  - Use `http.MaxBytesReader` to limit request body
  - Default: 1MB for JSON endpoints
  - Return `413 Request Entity Too Large` on exceed

- [x] **1E.8** — Create middleware: `backend/internal/middleware/secheaders.go`
  - Set security headers on every response:
    - `X-Content-Type-Options: nosniff`
    - `X-Frame-Options: DENY`
    - `Referrer-Policy: strict-origin-when-cross-origin`
    - `X-XSS-Protection: 0` (modern browsers handle this, header is deprecated but harmless)

- [x] **1E.9** — Create middleware: `backend/internal/middleware/cors.go`
  - Use `github.com/rs/cors` (per architecture doc Section 12: Key Dependencies)
  - Config per architecture doc Section 3.2:
    - Allowed Origins: `FRONTEND_URL` env var
    - Allowed Methods: `GET, POST, PUT, PATCH, DELETE, OPTIONS`
    - Allowed Headers: `Authorization, Content-Type, X-Request-ID`
    - Credentials: `true`
    - Max Age: 3600 (1h preflight cache)

- [x] **1E.10** — Write middleware tests
  - `backend/internal/middleware/middleware_test.go`
  - Test: recovery middleware catches panic and returns 500
  - Test: request ID is generated and set in header
  - Test: existing X-Request-ID is preserved
  - Test: logger captures correct fields (mock slog handler)
  - Test: timeout returns 504 on slow handler
  - Test: body limit returns 413 on oversized body
  - Test: security headers are set
  - Test: CORS headers are set correctly for allowed origin
  - Test: CORS rejects disallowed origin

- [x] **1E.11** — Create `backend/internal/server/server.go` (HTTP server setup)
  - Constructs chi router with middleware in correct order
  - Registers health check routes (outside middleware that requires auth)
  - **Shutdown flag wiring**: The server owns a `shutdownFlag *atomic.Bool` that is shared with the health handler. During construction, pass the same pointer to the health handler (via struct field or constructor param). On signal receipt, the server sets this flag to `true` before initiating HTTP shutdown — this causes `/readyz` to return 503 immediately, draining traffic at the load balancer level (Northflank checks `/readyz`).
  - Starts HTTP server with graceful shutdown per architecture doc Section 2.1:

  **Shutdown sequence (Phase 1 phases):**
  | Phase | Action | Timeout |
  |-------|--------|---------|
  | 1 | `/readyz` starts returning 503 (set shutdown flag) | Immediate |
  | 2 | HTTP server stops accepting new connections | Immediate |
  | 3 | Drain in-flight HTTP requests | 30s (`SHUTDOWN_TIMEOUT`) |
  | 4 | _(Cron scheduler — not applicable in Phase 1)_ | — |
  | 5 | _(Background workers — not applicable in Phase 1)_ | — |
  | 6 | _(AI calls — not applicable in Phase 1)_ | — |
  | 7 | Close Redis pool | 5s |
  | 8 | Close Postgres pool | 5s |

  > **Note**: Phases 4-6 will be added when background workers and AI integration are implemented in later phases.

  - Log server start/stop events with timestamps and durations

- [x] **1E.12** — Write server integration test
  - `backend/internal/server/server_test.go`
  - Test: server starts and responds to `/healthz`
  - Test: server shuts down gracefully on signal
  - Use `httptest.NewServer` or start real server on random port

---

## Sub-Phase 1F: CI/CD Pipeline

**Goal**: GitHub Actions workflows for backend and frontend CI.

### Steps

- [x] **1F.0** — Verify `.github/workflows/` is clean
  - The old `ci.yml` was archived in step 1A.1. Verify that `.github/workflows/` is empty (or doesn't exist yet) before creating the new workflows.
  - If `.github/workflows/` doesn't exist, create it: `mkdir -p .github/workflows`

- [x] **1F.1** — Create `.github/workflows/backend.yml` (at repo root)

  ```yaml
  name: Backend CI

  on:
    push:
      paths:
        - 'backend/**'
        - 'docker-compose.yml'
        - 'Makefile'
        - '.env.example'
        - '.github/workflows/backend.yml'
    pull_request:
      paths:
        - 'backend/**'
        - 'docker-compose.yml'
        - 'Makefile'
        - '.env.example'
        - '.github/workflows/backend.yml'

  defaults:
    run:
      working-directory: backend

  jobs:
    ci:
      runs-on: ubuntu-latest

      services:
        postgres:
          image: postgres:17-alpine
          env:
            POSTGRES_USER: apply
            POSTGRES_PASSWORD: apply
            POSTGRES_DB: apply_test
          ports:
            - 5432:5432
          options: >-
            --health-cmd "pg_isready -U apply"
            --health-interval 10s
            --health-timeout 5s
            --health-retries 5

        redis:
          image: redis:7-alpine
          ports:
            - 6379:6379
          options: >-
            --health-cmd "redis-cli ping"
            --health-interval 10s
            --health-timeout 5s
            --health-retries 5

      steps:
        - uses: actions/checkout@v4

        - name: Set up Go
          uses: actions/setup-go@v5
          with:
            go-version-file: backend/go.mod
            cache-dependency-path: backend/go.sum

        - name: Download dependencies
          run: go mod download

        - name: Check formatting
          run: |
            go install golang.org/x/tools/cmd/goimports@latest
            test -z "$(goimports -l .)" || (echo "Run goimports -w ." && goimports -l . && exit 1)

        - name: Run linter
          uses: golangci/golangci-lint-action@v7
          with:
            version: v2.11
            working-directory: backend

        - name: Run tests
          run: go test -count=1 -shuffle=on -race -coverprofile=coverage.out ./...
          env:
            DATABASE_URL: postgres://apply:apply@localhost:5432/apply_test?sslmode=disable
            REDIS_URL: redis://localhost:6379
            FRONTEND_URL: http://localhost:3000
            JWT_SECRET: ci-test-secret
            NEXTAUTH_URL: http://localhost:3000
            ENVIRONMENT: development

        - name: Build
          run: go build -o bin/server ./cmd/server
  ```

- [x] **1F.2** — Create `.github/workflows/frontend.yml`
  ```yaml
  name: Frontend CI

  on:
    push:
      paths:
        - 'frontend/**'
        - '.github/workflows/frontend.yml'
    pull_request:
      paths:
        - 'frontend/**'
        - '.github/workflows/frontend.yml'

  defaults:
    run:
      working-directory: frontend

  jobs:
    ci:
      runs-on: ubuntu-latest

      steps:
        - uses: actions/checkout@v4

        - name: Set up Node.js
          uses: actions/setup-node@v4
          with:
            node-version: 22
            cache: 'npm'
            cache-dependency-path: frontend/package-lock.json

        - name: Install dependencies
          run: npm ci

        - name: Check formatting
          run: npm run format:check

        - name: Run linter
          run: npm run lint

        - name: Run tests
          run: npm test

        - name: Build
          run: npm run build
          env:
            NEXT_PUBLIC_API_URL: http://localhost:8080
  ```

- [x] **1F.3** — Verify CI works (manual — push to feature branch and confirm workflows trigger)
  - Push to a feature branch
  - Confirm both workflows trigger on path-filtered changes
  - Confirm backend CI: lint → test (with Postgres/Redis services) → build
  - Confirm frontend CI: install → lint → build

---

## Sub-Phase 1G: Deployment Configuration

**Goal**: Dockerized backend for Northflank, Vercel config for frontend, Neon database provisioned.

> **Note on hosting choice**: Fly.io no longer offers a free tier for new organizations (discontinued October 2024). Northflank was selected as the replacement after evaluating 7+ platforms. See `docs/04-plans/forge_raw/hosting_research_v3_final.md` for the full comparison.

### Architecture Diagram — Deployment

```mermaid
flowchart TB
    subgraph Internet
        User([User Browser])
    end

    subgraph Vercel["Vercel (Edge CDN)"]
        FE[Next.js Frontend]
    end

    subgraph Northflank["Northflank (Frankfurt)"]
        BE[Go Backend<br/>Docker Container]
        CJ1[Cron Job 1<br/>Job Ingestion]
        CJ2[Cron Job 2<br/>Digest Workers]
    end

    subgraph Neon["Neon (Frankfurt)"]
        PG[(PostgreSQL 17)]
    end

    subgraph Upstash["Upstash"]
        RD[(Redis)]
    end

    subgraph Cloudflare["Cloudflare"]
        R2[(R2 Object Storage)]
    end

    User -->|HTTPS| FE
    User -->|HTTPS| BE
    FE -->|API calls| BE
    BE -->|pgx| PG
    BE -->|redis| RD
    BE -->|S3 API| R2
    CJ1 -->|HTTP trigger| BE
    CJ2 -->|HTTP trigger| BE
```

### Steps

- [x] **1G.1** — Create `backend/Dockerfile`
  ```dockerfile
  # Build stage
  FROM --platform=${BUILDPLATFORM:-linux/amd64} golang:1.24-alpine AS builder

  ARG TARGETOS=linux
  ARG TARGETARCH=amd64

  RUN apk add --no-cache git ca-certificates

  WORKDIR /app

  COPY go.mod go.sum ./
  RUN go mod download

  COPY . .
  RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -mod=readonly -o /server ./cmd/server

  # Runtime stage
  FROM alpine:3.20

  RUN apk add --no-cache ca-certificates tzdata

  COPY --from=builder /server /server

  EXPOSE 8080

  ENTRYPOINT ["/server"]
  ```

  **Design notes:**
  - Multi-stage build: Go build in builder, copy binary to minimal Alpine
  - Uses `BUILDPLATFORM` / `TARGETOS` / `TARGETARCH` build args for portability. Defaults to `linux/amd64`. Override for other platforms: `docker build --platform linux/arm64 .`
  - `CGO_ENABLED=0` for static binary — no glibc dependency
  - `-mod=readonly` prevents accidental dependency changes during build
  - `ca-certificates` for HTTPS calls to external services
  - `tzdata` for timezone-aware operations
  - No `CMD` — the binary is the entrypoint
  - Same Dockerfile works on Northflank, Koyeb, Render, ECS, or any container platform

- [x] **1G.2** — Create `backend/.dockerignore`
  ```
  .cache/
  bin/
  tmp/
  *.test
  coverage.out
  .env
  .env.local
  ```

- [ ] **1G.3** — Configure Northflank service (replaces `fly.toml`)

  Northflank uses dashboard/API configuration, not a config file in the repo. The equivalent settings:

  | Fly.io (`fly.toml`) | Northflank equivalent |
  |---|---|
  | `app = "apply-api"` | Service name in dashboard |
  | `primary_region = "fra"` | Region: `europe-west-frankfurt` |
  | `internal_port = 8080` | Exposed port: 8080 |
  | `auto_stop_machines = "stop"` | N/A — Northflank free sandbox is always-on (no sleep) |
  | `min_machines_running = 0` | N/A — always 1 instance running |
  | Health checks | Configure in service settings (see setup guide below) |
  | `[env]` section | Environment variables in Northflank dashboard |
  | `fly secrets set` | Northflank secret environment variables (encrypted) |

  **Key difference from Fly.io**: No config file in the repo. All configuration lives in Northflank's dashboard or can be managed via their CLI/API. This is a **pro** — no platform-specific files in the codebase.

  **Health check configuration** (set in Northflank dashboard):
  - **Readiness**: `GET /readyz` — port 8080, interval 15s, timeout 5s
  - **Liveness**: `GET /healthz` — port 8080, interval 30s, timeout 5s

  If you previously created `backend/fly.toml`, archive or delete it — it's no longer needed.

- [x] **1G.4** — Create `frontend/vercel.json` (minimal Vercel config)
  ```json
  {
    "framework": "nextjs",
    "buildCommand": "npm run build",
    "outputDirectory": ".next",
    "installCommand": "npm ci"
  }
  ```

  **Notes:**
  - Vercel auto-detects Next.js, but explicit config prevents surprises
  - **Do NOT set `env` in vercel.json** — Vercel marks `env`/`build.env` in vercel.json as legacy. Manage all environment variables via Vercel Project Settings dashboard instead.
  - Required Vercel env vars (set in dashboard): `NEXT_PUBLIC_API_URL`, `NEXTAUTH_SECRET`, `NEXTAUTH_URL`
  - Hobby plan is sufficient for the free tier

- [ ] **1G.5** — Document external service setup (manual — Neon, Upstash, R2, Northflank provisioning)
  - These are one-time manual setup steps that cannot be automated in code.

  **Neon (PostgreSQL)**:
  1. Create project at neon.tech → region: Frankfurt (eu-central-1)
  2. Note the connection string (use non-pooled for migrations, pooled for runtime)
  3. Set as `DATABASE_URL` in Northflank environment variables (frontend does not access the database directly)

  **Upstash (Redis)**:
  1. Create database at upstash.com → region: Frankfurt
  2. Note the connection URL (with password)
  3. Set as `REDIS_URL` in Northflank environment variables

  **Cloudflare R2**:
  1. Create bucket `apply-files` in Cloudflare dashboard
  2. Generate R2 API token with read/write access
  3. Note endpoint, access key, secret key
  4. Set as `R2_ENDPOINT`, `R2_ACCESS_KEY`, `R2_SECRET_KEY` in Northflank environment variables

  ---

  <!-- ============================================================
       DEVELOPER REFERENCE: Northflank Setup Guide
       This section is for the human developer to read and follow
       manually. It is NOT intended for AI agent implementation.
       ============================================================ -->

  ### Northflank — Developer Setup Guide

  > **For the developer**: This is a walkthrough for setting up Northflank from scratch. Read through it before starting. AI agents should skip this section — the actionable steps are in the checklist items above.

  #### What is Northflank?
  Northflank is a PaaS for deploying Docker containers, databases, and cron jobs. It builds your Dockerfile in the cloud, deploys containers to managed infrastructure, and provides a dashboard for monitoring, logs, and environment variables. For this project, we use the free Developer Sandbox tier in the Frankfurt region, co-located with our Neon Postgres database.

  #### Why Northflank (not Fly.io)?
  Fly.io discontinued its free tier for new organizations in October 2024. After evaluating 7+ alternatives, Northflank was selected because:
  - **Truly always-on** — no sleep, no scale-to-zero on the free sandbox (critical for background workers)
  - **Frankfurt region** — co-located with Neon Postgres
  - **No credit card** required
  - **2 free services + 2 cron jobs** — room to grow
  - Full comparison: `docs/04-plans/forge_raw/hosting_research_v3_final.md`

  #### Pricing (as of 2026)
  - **Developer Sandbox** (free): 2 services (0.1 vCPU, 256MB RAM each), 2 cron jobs, 1 database addon (0.1 vCPU, 256MB, 4GB disk), 2GB persistent storage. Always-on, no sleep. Sufficient for this project.
  - **Starter** ($10/month): More resources, multiple regions, priority builds.
  - No credit card required for the free sandbox.
  - Full pricing: https://northflank.com/pricing

  #### Account Setup
  1. Go to https://app.northflank.com/signup
  2. **Sign up with GitHub** (recommended — enables automatic builds from your repo)
  3. Verify email if prompted
  4. You'll land on your Northflank dashboard — your free Developer Sandbox is active immediately

  #### Install the CLI (optional — dashboard is sufficient)
  ```bash
  # macOS (Homebrew)
  brew install northflank/tap/northflank

  # npm (cross-platform)
  npm i -g @northflank/cli

  # Verify installation
  northflank version
  ```

  > The CLI is optional. Everything can be done via the dashboard. The CLI is useful for scripting and CI/CD integration.

  #### Authentication (CLI)
  ```bash
  # Generate an API token in the dashboard: Account → API → Create Token
  northflank login --token <your-api-token>

  # Verify
  northflank whoami
  ```

  #### Create a Project
  1. In the dashboard, click **"Create Project"**
  2. Name: `apply` (or `apply-api`)
  3. Region: **Frankfurt** (`europe-west-frankfurt`)
  4. This project will contain your build, services, and cron jobs

  ```bash
  # CLI equivalent
  northflank create project --name apply --region europe-west-frankfurt
  ```

  #### Connect GitHub Repository
  1. Go to **Project → Settings → Git**
  2. Click **"Connect GitHub"** and authorize the Northflank GitHub app
  3. Select the `DeshErBojhaa/apply` repository

  #### Create a Build
  1. Go to **Project → Builds → Create Build**
  2. Configure:
     - **Name**: `backend-build`
     - **Repository**: `DeshErBojhaa/apply`
     - **Branch**: `main`
     - **Build type**: Dockerfile
     - **Dockerfile path**: `backend/Dockerfile`
     - **Context path**: `backend/`
     - **Auto-build**: Enable (builds on every push to `main`)
  3. Click **"Create"** — the first build triggers immediately

  ```bash
  # CLI equivalent
  northflank create build \
    --project apply \
    --name backend-build \
    --repo DeshErBojhaa/apply \
    --branch main \
    --dockerfile backend/Dockerfile \
    --context backend/ \
    --auto-build
  ```

  > **Build minutes**: The free sandbox includes build minutes. At ~3-5 min/build, you get roughly 100+ builds/month. Check your usage in the dashboard under Project → Usage.

  #### Create the Web Service
  1. Go to **Project → Services → Create Service**
  2. Configure:
     - **Name**: `apply-api`
     - **Type**: Combined (build + run)
     - **Build**: Select `backend-build` from above
     - **Instance**: Free Sandbox (0.1 vCPU, 256MB RAM)
     - **Region**: `europe-west-frankfurt` (should be inherited from project)
     - **Port**: `8080` (HTTP)
     - **Health check path**: `/healthz`
  3. Click **"Create"** — deploys automatically after the build completes

  ```bash
  # CLI equivalent
  northflank create service \
    --project apply \
    --name apply-api \
    --build backend-build \
    --port 8080 \
    --port-protocol HTTP
  ```

  #### Set Environment Variables
  Northflank environment variables are encrypted at rest and injected at runtime, similar to Fly.io secrets.

  1. Go to **Project → Services → apply-api → Environment**
  2. Add the following variables:

  | Variable | Value | Type |
  |----------|-------|------|
  | `DATABASE_URL` | `postgres://...` (from Neon) | Secret |
  | `REDIS_URL` | `rediss://default:...@....upstash.io:6379` (from Upstash) | Secret |
  | `JWT_SECRET` | `<run: openssl rand -base64 32>` | Secret |
  | `FRONTEND_URL` | `https://<your-vercel-domain>.vercel.app` | Variable |
  | `R2_ENDPOINT` | `https://<account-id>.r2.cloudflarestorage.com` | Variable |
  | `R2_ACCESS_KEY` | `...` (from Cloudflare) | Secret |
  | `R2_SECRET_KEY` | `...` (from Cloudflare) | Secret |
  | `R2_BUCKET` | `apply-files` | Variable |
  | `EMAIL_ENCRYPTION_KEY` | `<run: openssl rand -base64 32>` | Secret |
  | `PORT` | `8080` | Variable |
  | `ENVIRONMENT` | `production` | Variable |
  | `LOG_LEVEL` | `info` | Variable |

  3. Click **"Update & Restart"** — the service restarts with the new variables

  > **Important**: `REDIS_URL` from Upstash uses `rediss://` (with double 's') for TLS. Do NOT strip the extra 's'.

  > **Tip**: You can also use Northflank's "Secret Groups" to share secrets across multiple services. This is useful if you later separate API and workers into two services.

  #### Configure Health Checks
  1. Go to **Project → Services → apply-api → Health Checks**
  2. Configure:
     - **Readiness probe**: HTTP GET `/readyz`, port 8080, initial delay 10s, interval 15s, timeout 5s
     - **Liveness probe**: HTTP GET `/healthz`, port 8080, initial delay 30s, interval 30s, timeout 5s
  3. Save

  #### Set Up Cron Jobs (Optional — for scheduled job ingestion)
  Northflank includes 2 free cron jobs on the sandbox tier. These can trigger your backend's ingestion endpoint on a schedule.

  1. Go to **Project → Jobs → Create Job**
  2. Configure:
     - **Name**: `job-ingestion-trigger`
     - **Type**: Cron
     - **Schedule**: `0 */6 * * *` (every 6 hours — adjust as needed)
     - **Command**: `curl -s -X POST https://<your-service>.northflank.app/api/internal/ingest`
     - Or use a minimal Docker image like `curlimages/curl` with the curl command
  3. Repeat for a second cron job if needed (e.g., digest generation)

  > **Why external triggers?** Even on an always-on platform, services can restart during deploys or maintenance. An external cron trigger ensures jobs fire regardless. The backend should still have catch-up logic (check "last successful run" on startup).

  #### Verify Deployment
  ```bash
  # Your service URL is shown in the Northflank dashboard under the service's "Ports" section
  # Format: https://<service-name>--<project-name>--<random>.code.run
  # Or use a custom domain (see below)

  # Health check
  curl https://<your-service-url>/healthz
  # Should return: {"ok":true,"version":"..."}

  # Readiness check
  curl https://<your-service-url>/readyz
  # Should return: {"status":"ready","checks":{...}}
  ```

  You can also check health from the dashboard:
  - **Project → Services → apply-api → Runtime** — shows running instances, CPU/memory usage
  - **Project → Services → apply-api → Logs** — streaming logs

  #### Useful Day-to-Day Commands
  ```bash
  # View service status
  northflank get service --project apply --name apply-api

  # View logs (streaming)
  northflank logs --project apply --service apply-api --follow

  # Restart the service
  northflank restart service --project apply --name apply-api

  # Trigger a new build manually
  northflank trigger build --project apply --name backend-build

  # List environment variables (values hidden for secrets)
  northflank get env --project apply --service apply-api
  ```

  Or use the dashboard — most developers prefer it for day-to-day operations.

  #### Custom Domain (optional, can do later)
  1. Go to **Project → Services → apply-api → Ports**
  2. Click **"Add Domain"**
  3. Enter your domain (e.g., `api.yourdomain.com`)
  4. Northflank provides a CNAME target — add a CNAME record in your DNS:
     ```
     api.yourdomain.com → <provided-cname>.northflank.app
     ```
  5. SSL certificate is provisioned automatically via Let's Encrypt
  6. The free sandbox supports up to 5 custom domains

  #### Troubleshooting
  - **Build fails**: Check build logs in **Project → Builds → backend-build → Build History**. Common: Dockerfile syntax, missing go.sum, dependency resolution.
  - **Service won't start**: Check runtime logs in **Project → Services → apply-api → Logs**. Common: missing env vars, database connection refused, port mismatch.
  - **Health check failing**: Verify the health check path and port match your app configuration. Check logs for startup errors.
  - **Out of memory (256MB)**: Monitor memory in the dashboard. Go binaries are typically ~50-100MB at runtime. If you consistently hit 256MB, consider optimizing or upgrading to a paid tier.
  - **Build minutes exhausted**: Check **Project → Usage**. Reduce build frequency or optimize Dockerfile caching (the existing multi-stage build with `go mod download` as a separate layer already helps).

  #### Documentation
  - Getting started: https://northflank.com/docs/v1/application/getting-started
  - CLI reference: https://northflank.com/docs/v1/api/cli
  - Environment variables: https://northflank.com/docs/v1/application/environment/environment-variables
  - Health checks: https://northflank.com/docs/v1/application/run/health-checks
  - Cron jobs: https://northflank.com/docs/v1/application/run/jobs
  - Regions: https://northflank.com/docs/v1/application/run/deploy-to-a-region

  ---

  <!-- ============================================================
       DEVELOPER REFERENCE: Vercel Setup Guide
       This section is for the human developer to read and follow
       manually. It is NOT intended for AI agent implementation.
       ============================================================ -->

  ### Vercel — Developer Setup Guide

  > **For the developer**: This is a walkthrough for setting up Vercel from scratch. Read through it before starting. AI agents should skip this section — the actionable steps are in the checklist items above.

  #### What is Vercel?
  Vercel is the company behind Next.js. Their platform provides zero-config deployment for Next.js apps with a global CDN, serverless functions, and automatic preview deployments on every PR.

  #### Pricing (as of 2026)
  - **Hobby plan** (free): 1 project per user, 100GB bandwidth/month, serverless function limits. Sufficient for this project.
  - **Pro plan** ($20/month): More bandwidth, team features, analytics. Not needed initially.
  - No credit card required for Hobby plan.
  - Full pricing: https://vercel.com/pricing

  #### Account Setup
  1. Go to https://vercel.com/signup
  2. **Sign up with GitHub** (strongly recommended — enables automatic deployments)
  3. Authorize the Vercel GitHub app when prompted
  4. Choose "Hobby" plan (free)
  5. You'll land on your Vercel dashboard

  #### Import the Project
  1. Click **"Add New..."** → **"Project"** from the dashboard
  2. Select your GitHub repo (`DeshErBojhaa/apply`)
  3. **Configure the project:**
     - **Framework Preset**: Next.js (should be auto-detected)
     - **Root Directory**: Click "Edit" → set to `frontend/` ← **critical, don't skip this**
     - **Build Command**: `npm run build` (auto-detected from `vercel.json`)
     - **Output Directory**: `.next` (auto-detected)
     - **Install Command**: `npm ci` (auto-detected)
  4. **Environment Variables** (add these before first deploy):
     | Variable | Value | Environment |
     |----------|-------|-------------|
     | `NEXT_PUBLIC_API_URL` | `https://<your-northflank-service-url>` (from Northflank dashboard → Service → Ports) | Production, Preview, Development |
     | `NEXTAUTH_SECRET` | `<run: openssl rand -base64 32>` | Production, Preview |
     | `NEXTAUTH_URL` | `https://<your-vercel-domain>.vercel.app` | Production |

     > **Note**: `NEXT_PUBLIC_API_URL` is exposed to the browser (the `NEXT_PUBLIC_` prefix makes it public). All other env vars are server-side only.

  5. Click **"Deploy"** — first deployment takes ~1-2 minutes
  6. You'll get a URL like `https://apply-<hash>.vercel.app`

  #### How Deployments Work
  - **Production**: Every push to `main` branch auto-deploys to production URL
  - **Preview**: Every PR gets its own preview URL (e.g., `https://apply-git-feature-xyz.vercel.app`)
  - **Instant Rollback**: Click any previous deployment in the dashboard to roll back
  - No CLI needed — everything happens via Git integration

  #### Verify Deployment
  ```bash
  # Health check
  curl https://your-app.vercel.app/api/health

  # Should return: {"ok":true,"service":"frontend"}
  ```

  #### Vercel CLI (optional — for advanced use)
  ```bash
  # Install globally
  npm i -g vercel

  # Login
  vercel login

  # Preview deploy from local (useful for testing before pushing)
  cd frontend
  vercel

  # Production deploy from local (bypass Git)
  vercel --prod

  # Pull env vars to local .env
  vercel env pull .env.local

  # List deployments
  vercel ls
  ```

  #### Managing Environment Variables
  - **Dashboard** (recommended): Project Settings → Environment Variables
  - **CLI**: `vercel env add VARIABLE_NAME`
  - Changes to env vars require a redeploy to take effect
  - Use "Preview" environment for PR-specific overrides (e.g., different API URL for staging)

  #### Custom Domain (optional, can do later)
  1. Go to Project Settings → Domains
  2. Add your domain (e.g., `app.yourdomain.com`)
  3. Vercel provides DNS instructions:
     - **Option A**: Use Vercel's nameservers (recommended — enables edge optimizations)
     - **Option B**: Add a CNAME record pointing to `cname.vercel-dns.com`
  4. SSL certificate is provisioned automatically

  #### Troubleshooting
  - **Build fails**: Check build logs in the deployment detail page. Common: missing env vars, TypeScript errors.
  - **API routes return 500**: Check Function Logs in the dashboard (Project → Deployments → Functions tab).
  - **`NEXT_PUBLIC_` vars not working**: These are baked in at build time. If you change them, you must redeploy.
  - **Root directory wrong**: If Vercel tries to build from repo root, go to Project Settings → General → Root Directory → set to `frontend/`.

  #### Documentation
  - Getting started: https://vercel.com/docs/getting-started
  - Next.js on Vercel: https://vercel.com/docs/frameworks/nextjs
  - Environment variables: https://vercel.com/docs/environment-variables
  - Deployments: https://vercel.com/docs/deployments/overview

- [ ] **1G.6** — Create deploy scripts (optional convenience)
  - `scripts/deploy-backend.sh`:
    ```bash
    #!/bin/bash
    set -euo pipefail
    echo "Backend deploys automatically via Northflank Git integration."
    echo "Push to main branch to trigger build and deployment."
    echo ""
    echo "Manual trigger: northflank trigger build --project apply --name backend-build"
    ```
  - `scripts/deploy-frontend.sh`:
    ```bash
    #!/bin/bash
    set -euo pipefail
    echo "Frontend deploys automatically via Vercel Git integration."
    echo "Push to main branch to trigger deployment."
    ```

  > **Note**: Unlike Fly.io which required `fly deploy` for manual deployments, Northflank auto-deploys on push to `main`. Both backend (Northflank) and frontend (Vercel) are fully Git-integrated.

- [ ] **1G.7** — Add GitHub Actions deploy workflow (optional, can be Phase 2)
  - With Northflank's Git integration, CI/CD deploy workflows are less critical — pushes to `main` auto-deploy.
  - If explicit control is needed, use the Northflank CLI in a GitHub Action:
    ```yaml
    - name: Deploy backend
      run: northflank trigger build --project apply --name backend-build
      env:
        NORTHFLANK_API_TOKEN: ${{ secrets.NORTHFLANK_API_TOKEN }}
    ```
  - Frontend deploys automatically via Vercel's Git integration (no manual action)
  - This step is optional for Phase 1 — auto-deploy on push is sufficient initially

---

## Acceptance Criteria

Before marking Phase 1 as complete, verify:

- [ ] **AC1**: `docker compose up -d` starts Postgres and Redis locally
- [ ] **AC2**: `cd backend && make build` compiles the Go binary
- [ ] **AC3**: `cd backend && make test` passes all tests (with Docker for DB tests)
- [ ] **AC4**: `cd backend && make test-short` passes non-DB tests (no Docker needed)
- [ ] **AC5**: `cd backend && make lint` passes with zero warnings
- [ ] **AC6**: `cd frontend && npm run build` builds the Next.js app
- [ ] **AC7**: `cd frontend && npm run lint` passes
- [ ] **AC8**: Starting the backend → `GET /healthz` returns `200 {"ok": true, "version": "..."}`
- [ ] **AC9**: Starting the backend with Postgres + Redis → `GET /readyz` returns `200 {"status": "ready"}`
- [ ] **AC10**: Starting the backend without Redis → `GET /readyz` returns `503` with redis check failed
- [ ] **AC11**: `X-Request-ID` header is present on all responses
- [ ] **AC12**: Security headers (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`) present on responses
- [ ] **AC13**: CORS allows requests from configured `FRONTEND_URL` only
- [ ] **AC14**: Database migrations run on startup — all tables exist
- [ ] **AC15**: GitHub Actions CI passes for both backend and frontend
- [ ] **AC16**: `cd backend && docker build -t apply-api .` builds the backend Docker image successfully
- [ ] **AC17**: Frontend health check at `/api/health` returns `200`

---

## Configuration Reference

All environment variables used in Phase 1:

| Variable | Required | Default | Used By | Description |
|----------|----------|---------|---------|-------------|
| `PORT` | No | `8080` | Backend | HTTP server port |
| `ENVIRONMENT` | No | `development` | Backend | `development` / `staging` / `production` |
| `LOG_LEVEL` | No | `info` | Backend | `debug` / `info` / `warn` / `error` |
| `SHUTDOWN_TIMEOUT` | No | `30` | Backend | Graceful shutdown timeout in seconds |
| `FRONTEND_URL` | Yes | — | Backend | Frontend origin for CORS |
| `DATABASE_URL` | Yes | — | Backend | Postgres connection string |
| `REDIS_URL` | Yes | — | Backend | Redis connection string |
| `R2_ENDPOINT` | Dev: No | — | Backend | Cloudflare R2 endpoint |
| `R2_ACCESS_KEY` | Dev: No | — | Backend | R2 access key |
| `R2_SECRET_KEY` | Dev: No | — | Backend | R2 secret key |
| `R2_BUCKET` | No | `apply-files` | Backend | R2 bucket name |
| `JWT_SECRET` | Yes | — | Backend | JWT validation secret (must match `NEXTAUTH_SECRET` — see note below) |
| `NEXTAUTH_URL` | Yes | — | Backend | NextAuth issuer URL (used for JWT audience/issuer validation) |
| `NEXT_PUBLIC_API_URL` | Yes | — | Frontend | Backend API base URL |
| `NEXTAUTH_SECRET` | Yes | — | Frontend | NextAuth.js session secret (signs JWTs the backend validates) |

> **Auth secret relationship**: `JWT_SECRET` (backend) and `NEXTAUTH_SECRET` (frontend) must be the **same value**. NextAuth.js v5 signs JWTs using `NEXTAUTH_SECRET`. The Go backend validates those JWTs using `JWT_SECRET`. They are separate env vars because each service has its own naming convention, but they must hold the same secret string. In production, generate once with `openssl rand -base64 32` and set in both Northflank environment variables and Vercel env vars.

---

## Dependency Graph

```mermaid
graph TD
    A["1A: Archive POC + Monorepo + Hooks"] --> B1["1B.1-4: Backend Scaffold"]
    A --> B5["1B.5: Frontend Scaffold"]
    B1 --> C1["1C.1-2: Config Management"]
    C1 --> C3["1C.3-4: Docker Compose"]
    B1 --> D1["1D.1-4: Postgres Layer"]
    B1 --> D5["1D.5-6: Redis Layer"]
    B1 --> D7["1D.7: R2 Layer"]
    B1 --> D8["1D.8: Error Types"]
    D1 & D5 --> E1["1E.1-2: Health Checks"]
    D8 --> E3["1E.3-10: Middleware"]
    E1 & E3 --> E11["1E.11-12: Server Assembly"]
    E11 & B5 --> F["1F: CI/CD Pipeline"]
    F --> G["1G: Deployment Config"]

    style A fill:#e1f5fe
    style G fill:#c8e6c9
```

## Notes for Implementation

1. **Module path**: The Go module is `github.com/DeshErBojhaa/apply/backend` — matches the repo structure.

2. **No hardcoded config**: Every configuration value comes from environment variables. Use `.env` files locally, GitHub Secrets in CI, Northflank environment variables / Vercel env vars in production.

3. **Docker portability**: The Dockerfile produces a standard container image. Northflank is the current deployment target, but the same image runs on any container platform (Koyeb, Render, Railway, ECS, etc.).

4. **Migration strategy**: Using `golang-migrate` with embedded SQL files (via `embed.FS`). Migrations run automatically at startup. This is simpler than a separate migration command for Phase 1, but can be extracted later if needed. **Gotcha**: The `databaseURL` passed to golang-migrate must use the `pgx5://` scheme (not `postgres://`). See 1D.3 note for details.

5. **R2 in development**: The R2 client is optional in development mode. A no-op implementation is used when R2 credentials are not set. MinIO can be added to docker-compose.yml when resume upload testing is needed (Phase 3).

6. **Frontend is minimal**: Phase 1 frontend is just the scaffold — a landing page and health check endpoint. Real UI work begins in Phase 2 (Auth) and Phase 3 (Onboarding).

7. **Testing pyramid**: Unit tests use mocks/miniredis (no external deps). Integration tests use testcontainers (need Docker). CI runs both. Local development can run `make test-short` without Docker.

8. **Commit strategy**: One commit per logical step. Use conventional commits: `feat(backend): add config loader`, `feat(backend): add postgres connection pool`, etc.

---

## 1G.5 — External Service Provisioning Guide

> **For the developer**: Copy the prompt below and give it to any LLM. It will walk you through provisioning all production services step by step. This is a one-time manual setup.

### LLM Prompt

```
You are guiding me through provisioning production infrastructure for a web application. Walk me through each service one at a time. After each step, wait for me to confirm before moving on. If I hit an error, help me debug it.

## Context

I'm deploying an app called "Apply" with this architecture:
- **Backend**: Go HTTP server deployed to **Northflank** (Frankfurt region, Developer Sandbox free tier)
- **Frontend**: Next.js deployed to **Vercel**
- **Database**: PostgreSQL 17 on **Neon** (Frankfurt)
- **Cache**: Redis on **Upstash** (Frankfurt)
- **File Storage**: S3-compatible bucket on **Cloudflare R2**

All services should use FREE TIER. Backend infra must be in Frankfurt (eu-central-1 / europe-west-frankfurt) for co-location.

After all services are provisioned, I need to set these environment variables on Northflank (backend):

DATABASE_URL        — Neon pooled connection string
REDIS_URL           — Upstash Redis URL (must be rediss:// with TLS)
JWT_SECRET          — random 32-byte base64 string
NEXTAUTH_URL        — my Vercel frontend URL
FRONTEND_URL        — same as NEXTAUTH_URL
R2_ENDPOINT         — Cloudflare R2 S3-compatible endpoint
R2_ACCESS_KEY       — Cloudflare R2 API token access key
R2_SECRET_KEY       — Cloudflare R2 API token secret key
R2_BUCKET           — "apply-files"
EMAIL_ENCRYPTION_KEY — random 32-byte base64 string

And these on Vercel (frontend):

NEXT_PUBLIC_API_URL — Northflank service URL (from dashboard → Service → Ports)
NEXTAUTH_SECRET     — same value as JWT_SECRET (backend and frontend share this secret)
NEXTAUTH_URL        — Vercel deployment URL

## Instructions for you

Guide me through these 5 services IN THIS ORDER. For each service:
1. Tell me exactly where to go (URLs, dashboard paths)
2. Tell me exactly what to click/select — be specific about dropdowns, regions, options
3. Tell me what to copy/save and WHERE to save it (I'll need values later)
4. Confirm free tier limits so I know what I'm working with
5. Call out any gotchas or common mistakes

DO NOT use placeholder values. Give me real commands I can copy-paste.
DO NOT skip ahead. One service at a time, wait for my confirmation.
If I already have an account somewhere, skip account creation.

---

### Service 1: Neon (PostgreSQL)

Walk me through:
- Creating a project. Region MUST be Frankfurt (eu-central-1).
- Finding TWO connection strings: **pooled** (for app runtime via pgbouncer) and **non-pooled / direct** (for migrations). Explain the difference and when to use each.
- The connection string format should be: postgres://user:password@host/dbname?sslmode=require
- Free tier limits (compute hours, storage, branches)

### Service 2: Upstash (Redis)

Walk me through:
- Creating a Redis database. Region MUST be Frankfurt (eu-central-1).
- Getting the connection URL.
- CRITICAL: The URL MUST use `rediss://` (double 's') for TLS. My Go app parses this to enable TLS. If it's just `redis://`, TLS won't work and connections will fail. Verify the URL format.
- Free tier limits (commands/day, storage, max connections)

### Service 3: Cloudflare R2 (Object Storage)

Walk me through:
- Creating an R2 bucket named exactly `apply-files`
- Generating an R2 API token scoped to this bucket only, with read+write (Object Read & Write) permission
- Getting three values: S3-compatible endpoint URL, access key ID, secret access key
- The endpoint format should be: https://<account-id>.r2.cloudflarestorage.com
- Free tier limits (storage, Class A/B operations)

### Service 4: Northflank (Backend Hosting)

Walk me through:
- Creating a Northflank account (sign up with GitHub recommended). No credit card needed.
- Creating a project named `apply`. Region MUST be Frankfurt (`europe-west-frankfurt`).
- Connecting my GitHub repo `DeshErBojhaa/apply`.
- Creating a **Build** from `backend/Dockerfile` (context: `backend/`, branch: `main`, auto-build enabled).
- Creating a **Combined Service** named `apply-api` using the build above. Instance: Free Sandbox (0.1 vCPU, 256MB RAM). Exposed port: 8080.
- Northflank is always-on (no scale-to-zero on free sandbox) — confirm this is correct.
- Setting ALL environment variables at once in the service settings using the values collected from Services 1-3. For JWT_SECRET and EMAIL_ENCRYPTION_KEY, generate them with `openssl rand -base64 32`. Mark sensitive values as "Secret" type.
- Configuring health checks: readiness probe on `/readyz` (port 8080), liveness probe on `/healthz` (port 8080).
- Triggering the first deploy and verifying: check the service URL from dashboard → Service → Ports, then `curl https://<service-url>/healthz`
- If healthz doesn't return `{"ok":true}`, help me debug (check Northflank logs in dashboard → Service → Logs)
- (Optional) Setting up 2 cron jobs for scheduled job ingestion triggers

### Service 5: Vercel (Frontend Hosting)

Walk me through:
- Importing my GitHub repo `DeshErBojhaa/apply` to Vercel
- Setting root directory to `frontend/`
- Setting framework preset to Next.js
- Adding environment variables in the Vercel dashboard (NEXT_PUBLIC_API_URL, NEXTAUTH_SECRET, NEXTAUTH_URL) using the Northflank service URL from Service 4
- IMPORTANT: NEXTAUTH_SECRET must be the SAME value as JWT_SECRET set in Northflank. The backend validates JWTs signed by NextAuth using this shared secret.
- Triggering first deploy and verifying the frontend health endpoint: https://<vercel-domain>/api/health

---

## End-to-End Verification

After all 5 services are up, give me a checklist to verify everything is connected:
1. Backend healthz returns 200: `curl https://<northflank-service-url>/healthz`
2. Backend readyz returns 200 (confirms Postgres + Redis connectivity): `curl https://<northflank-service-url>/readyz`
3. Frontend loads in browser: `https://<vercel-domain>.vercel.app`
4. Frontend /api/health returns 200: `curl https://<vercel-domain>.vercel.app/api/health`
5. CORS check — frontend origin can reach backend

If any check fails, help me debug step by step.
```
