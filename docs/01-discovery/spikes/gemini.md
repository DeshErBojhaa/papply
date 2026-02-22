# High-Level Architecture: Apply (AI Job Assistant)

**Version:** 1.0 (Production Blueprint)
**Date:** February 2026

## 1. System Overview & Goals
**Apply** is a compliant, human-in-the-loop job discovery and application assistant. It automates job discovery from compliant ATS sources, matches jobs using vector search, generates customized cover letters/answers via AI, and uses a browser extension to autofill forms—ensuring a human reviews and submits every application.

### Core Principles
1. **Consolidated Infrastructure:** Keep the stack "boring" and robust. PostgreSQL handles relational data, vector embeddings (`pgvector`), and the job queue (`river`). No Redis or dedicated vector DBs needed.
2. **Dynamic Extension:** The Chrome extension is "dumb." It fetches DOM mapping instructions from the backend, avoiding Chrome Web Store review delays when ATS UIs change.
3. **Strict State Enforcement:** Applications follow a strict state machine. Nothing is submitted without human approval.
4. **Idempotency & Limits:** Background jobs are retryable and idempotent. Usage is strictly capped per calendar day (midnight UTC).

---

## 2. System Architecture

```mermaid
graph TD
    subgraph Client Tier
        Web[Next.js Web App]
        Ext[Chrome MV3 Extension]
    end

    subgraph API Tier
        API[Go 1.24 REST API]
        Mux[http.ServeMux]
        API --- Mux
    end

    subgraph Data & Async Tier
        DB[(PostgreSQL 16+)]
        subgraph Postgres Internals
            Rel[Relational Tables]
            Vec[pgvector]
            RiverQ[River Queue Tables]
        end
        DB --- Rel & Vec & RiverQ
        
        Worker[Go Background Workers]
    end

    subgraph External Services
        OAI[OpenAI GPT-4o]
        S3[AWS S3 / Cloudflare R2]
        Stripe[Stripe Billing]
        ATS[ATS APIs: Greenhouse, Lever...]
    end

    %% Client Connections
    Web <-->|HTTPS + JWT Cookie| API
    Ext <-->|HTTPS + JWT Header| API

    %% API Connections
    API <-->|pgx pool| DB
    API -->|Enqueue Jobs| RiverQ

    %% Worker Connections
    Worker <-->|Poll & Process| RiverQ
    Worker <-->|Read/Write| DB
    Worker <-->|Fetch Jobs| ATS
    Worker <-->|Generate Text/Embeddings| OAI
    Worker <-->|Upload Resumes| S3

    %% Stripe Webhook
    Stripe -->|Webhooks| API
```

---

## 3. Component Specifications

### 3.1. Go Backend (The Core)
* **Routing:** standard library `http.ServeMux`.
* **Database Driver:** `jackc/pgx/v5` (no ORMs, raw parameterized SQL).
* **Middleware Stack:** Panic Recovery, Structured Logging (`log/slog`), CORS, IP/User Rate Limiting.
* **Authentication:** Stateless JWT. 
  * *Web App:* Stored in secure `HttpOnly` cookies.
  * *Extension:* Stored in Chrome's secure local storage, passed via `Authorization: Bearer <token>`.
* **Dynamic DOM API:** Exposes `GET /v1/ats-mappings` to serve JSON schemas to the extension detailing how to query DOM nodes for ATS sites (e.g., `{"greenhouse": {"firstName": "input#first_name"}}`).

### 3.2. Worker & Queue System (`river` + PostgreSQL)
Instead of unbounded goroutines, all async work runs through the `river` queue system, providing transactional enqueuing and automatic retries.
* **Job Processors:**
  * `IngestJob`: Triggered via cron (e.g., every 4 hours). Fetches ATS APIs and upserts jobs to Postgres idempotently.
  * `EmbedJob`: Triggered on new job creation. Generates embeddings via OpenAI (`text-embedding-3-small`) and stores them in `pgvector`.
  * `GenerateAppJob`: Calls GPT-4o to write cover letters and form answers. Transitions application state upon completion.

### 3.3. Chrome Extension (MV3)
* **Background Script:** Manages the JWT, listens for tab updates, and detects supported ATS URLs.
* **Content Script:** Injects the "Apply via Assistant" UI into the ATS page.
* **Action Flow:** Fetches dynamic DOM mappings, reads ATS page inputs, autofills AI-generated answers, uploads the S3 resume URL as a JS `File` object, and waits for the human to click the native "Submit" button.

### 3.4. Next.js Web App
* **Stack:** App Router, TailwindCSS, React Query.
* **Job Feed:** Calls backend to retrieve jobs sorted by cosine similarity (`pgvector`) against the user's profile.
* **Application Workspace:** Split-screen UI. Left side: Job Description. Right side: AI-generated cover letter and form answers (editable).

---

## 4. Data Model & State Machine

### Core Database Entities

```mermaid
erDiagram
    USERS ||--o{ RESUMES : owns
    USERS ||--o{ APPLICATIONS : makes
    JOBS ||--o{ APPLICATIONS : receives
    APPLICATIONS ||--o{ APPLICATION_EVENTS : logs

    USERS {
        uuid id PK
        string email UK
        string plan_tier "free | paid"
        string stripe_customer_id
        vector profile_embedding
    }
    JOBS {
        uuid id PK
        string source
        string source_job_id
        vector job_embedding
        timestamp ingested_at
    }
    RESUMES {
        uuid id PK
        string s3_url
        boolean is_primary
    }
    APPLICATIONS {
        uuid id PK
        string status "draft | needs_review | approved | submitted"
        jsonb form_answers
        text cover_letter
        timestamp submitted_at
    }
```

### Application State Machine
Applications follow a strict, enforced lifecycle to ensure humans remain in the loop.

```mermaid
stateDiagram-v2
    [*] --> draft: User clicks "Apply"
    draft --> needs_review: Worker finishes GPT-4o generation
    needs_review --> approved: User reviews and edits in Next.js
    approved --> submitted: User submits via Chrome Extension
    submitted --> [*]
    
    needs_review --> draft: User rejects AI generation
```

---

## 5. Security, Limits, & Monetization

* **Daily Limits Reset:** Calculated dynamically using `SELECT count(*) WHERE user_id = $1 AND submitted_at >= current_date AT TIME ZONE 'UTC'`. Resets exactly at midnight UTC.
* **Tier Management:** Users default to `free` (2 apps/day). Stripe webhooks (`customer.subscription.updated`) hit the backend to update the `plan_tier` to `paid` (10 apps/day).
* **Idempotency:** * Job ingestion relies on `INSERT ... ON CONFLICT (source, source_job_id) DO UPDATE`.
  * LLM generation checks if `cover_letter` is non-null before consuming OpenAI tokens.

---

## 6. Project Directory Structure

To ensure consistent code generation, the repository must strictly follow this Go standard layout combined with our frontend clients. 

```text
apply/
├── cmd/
│   ├── api/                 
│   │   └── main.go          # REST API entrypoint (loads config, starts http.ServeMux)
│   └── worker/              
│       └── main.go          # Background worker entrypoint (starts River queue consumers)
│
├── internal/
│   ├── api/                 # HTTP presentation layer
│   │   ├── middleware.go    # Rate limiting, Auth (JWT check), CORS, Logger
│   │   ├── router.go        # http.ServeMux route registration
│   │   └── handlers/        # HTTP handlers (parse requests, call domain, write JSON)
│   │
│   ├── domain/              # Core business logic & interfaces (No HTTP or DB imports here)
│   │   ├── users.go         # User models and service interface
│   │   ├── jobs.go          # Job models, matching logic
│   │   └── applications.go  # State machine enforcement (Draft -> Approved)
│   │
│   ├── db/                  # Data access layer
│   │   ├── postgres.go      # pgxpool connection setup
│   │   └── queries/         # Raw parameterized SQL (including pgvector queries)
│   │
│   ├── queue/               # Asynchronous task definitions
│   │   ├── river.go         # River client setup
│   │   └── workers/         # Job execution logic
│   │       ├── ingest.go    # Fetches ATS jobs and upserts
│   │       ├── embed.go     # Calls OpenAI to generate pgvector embeddings
│   │       └── generate.go  # Calls GPT-4o for cover letters
│   │
│   ├── clients/             # External API integrations
│   │   ├── openai/          # LLM and embedding client
│   │   ├── s3/              # Resume upload client
│   │   ├── stripe/          # Billing client
│   │   └── ats/             # Source connectors (Greenhouse, Lever, etc.)
│   │
│   └── config/              # Environment variable parsing and validation
│
├── migrations/              # Raw SQL migration files (e.g., goose or golang-migrate)
│   ├── 001_initial.sql      # Creates tables, pgvector, and River queue tables
│   └── 002_add_stripe.sql   
│
├── web/                     # Next.js App Router project
│   ├── app/                 # Pages and layouts
│   ├── components/          # React components
│   └── lib/                 # API client for Go backend
│
├── extension/               # Chrome MV3 Extension
│   ├── manifest.json
│   ├── background.js        # Service worker (JWT management)
│   ├── content.js           # ATS DOM parser & autofill logic
│   └── popup/               # React UI for the extension
│
├── go.mod                   # Go dependencies (pgx, river, etc.)
├── Makefile                 # Commands for build, test, migrate, and run
└── docker-compose.yml       # Local dev setup (Postgres + pgvector)
```

---

## 7. Implementation Mandate for LLMs/Developers
When executing code generation against this architecture, adhere to these strict rules:
1. **No New Infrastructure:** Do not introduce Redis, MongoDB, Pinecone, or external message brokers. Use PostgreSQL for everything (relational, queues via `river`, vectors via `pgvector`).
2. **Go Stdlib Priority:** Use Go 1.24 `http.ServeMux`. Do not use Gin, Fiber, or Echo.
3. **Queue Discipline:** Never execute external HTTP calls (OpenAI, S3 uploads, ATS fetching) inside an HTTP handler. All external calls must be pushed to a `river` job.
4. **Auditability:** Every application state change must insert an immutable row into `application_events` (e.g., event: `status_changed`, metadata: `{"from": "draft", "to": "needs_review"}`).
5. **The Dependency Rule:** Packages in `internal/api` and `internal/queue` can import `internal/domain`. `internal/domain` must **never** import `api`, `db`, or `queue`.