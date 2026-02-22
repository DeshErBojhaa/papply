# POC Review

**Status**: concluded
**Date**: 2026-02-21
**Codebase**: `github.com/tamjid/apply` · Go 1.24 · ~6,300 LOC (41 production + 36 test files)

---

## What Is "Apply"?

**Apply** is an AI-powered job application assistant. It automates the tedious parts of job hunting — discovering openings, matching them to your profile, generating cover letters, and filling out application forms — while keeping the human in full control of every submission.

Think of it as a pipeline: jobs flow in from dozens of company career pages, get ranked against your skills and preferences, and surface as ready-to-submit applications that you review and approve before anything is sent.

### The Problem It Solves

Applying to jobs today is manual, repetitive, and time-consuming:

1. **Discovery is scattered.** Job seekers check 5-10 different platforms (Greenhouse, Lever, LinkedIn, Indeed, company career pages) daily. Each has different formats, search UX, and notification quality.

2. **Applications are repetitive.** Every ATS (Applicant Tracking System) asks the same questions in slightly different formats. Cover letters need to be customized per company. Form fields need to be filled one-by-one, every time.

3. **Tracking is manual.** Which jobs did I apply to? When? What status? Most people use spreadsheets or lose track entirely.

4. **Quality suffers at scale.** The trade-off between volume and personalization means most applications are either generic (low conversion) or hand-crafted (low volume).

Apply solves this by automating discovery and preparation while keeping submission under human control.

### Core Principles

- **Compliance-first**: Only ingest from approved job sources. Respect robots.txt, terms of service. Maintain audit trails. No scraping gray areas.
- **Human-in-the-loop**: The system prepares applications, but nothing is ever submitted without explicit user approval. The user reviews every cover letter, every form answer, every submission.
- **Multi-tenant with limits**: Free tier (2 applications/day) and paid tier (10 applications/day) to manage costs and prevent abuse.

### Target Users

| Persona | Description | Key Need |
|---------|-------------|----------|
| **Active Job Seeker** | Currently job hunting, applying to 5-20 jobs/week | Reduce time per application from 30min to 5min |
| **Passive Job Seeker** | Employed but open to opportunities | Low-effort monitoring, only act on strong matches |
| **Career Switcher** | Moving between industries/roles | Multiple resume variants, role-specific matching |

### End-to-End User Journey

This is the full product vision. The POC implements steps 1-3 and parts of step 5.

```
Step 1: INGEST                  Step 2: MATCH & RANK           Step 3: PREPARE
─────────────────               ──────────────────             ──────────────

  Greenhouse ─┐                 User Profile                   For each matched job:
  Lever ──────┤                 ┌─────────────────┐            ┌─────────────────┐
  Ashby ──────┼─→ Job Pool ──→ │ Preferred roles  │──→ Ranked │ Generate cover   │
  RemoteOK ───┤     (DB)       │ Skills/experience│    Jobs   │   letter (AI)    │
  LinkedIn ───┤                │ Location/remote  │   List    │ Pre-fill form    │
  Indeed ─────┘                │ Resume keywords  │           │   answers (AI)   │
                               └─────────────────┘            │ Attach resume    │
                                                              └────────┬────────┘
                                                                       │
Step 4: REVIEW & APPROVE        Step 5: TRACK                         │
────────────────────────        ─────────────                         │
                                                                       ▼
  User sees prepared app ──→    ┌─────────────────┐     ┌─────────────────────┐
  ┌──────────────────────┐      │ Application log  │     │ Browser Extension   │
  │ Review cover letter  │      │ Status tracking  │◄────│ (autofills ATS      │
  │ Edit form answers    │      │ Event history    │     │  forms on the       │
  │ Choose resume        │      │ Daily limit      │     │  actual career      │
  │                      │      │   enforcement    │     │  page)              │
  │  [Approve] [Skip]   │      └─────────────────┘     └─────────────────────┘
  └──────────────────────┘
     Nothing submitted
     without this click
```

### Domain Glossary

These terms appear throughout the codebase and documentation:

| Term | Meaning |
|------|---------|
| **ATS** | Applicant Tracking System — software companies use to manage hiring (Greenhouse, Lever, Ashby, etc.) |
| **Source / Connector** | An integration that fetches jobs from a specific ATS platform's API |
| **Source Job ID** | The external ID for a job on its origin platform (e.g., Greenhouse job #12345) |
| **Ingestion** | The process of fetching jobs from sources, enriching them, and storing them in our database |
| **Compliance Gate** | A filter that only allows approved sources to be fetched — enforced before any HTTP calls |
| **Enrichment** | Post-fetch processing: extract required phrases, infer remote type, set timestamps |
| **Required Phrases** | Hidden keywords in job descriptions (e.g., "include the phrase 'blue sky'") used to filter bot applications — we extract and surface them to users |
| **Upsert** | Insert-or-update: if a job from the same source with the same external ID exists, update it; otherwise create it |
| **Application Event** | An immutable audit log entry for an application (created, submitted, rejected, etc.) |
| **Plan Tier** | User subscription level: `free` (2 apps/day) or `paid` (10 apps/day) |
| **Partner API** | APIs that require formal business agreements (LinkedIn, Indeed) — currently stubbed |

---

## POC Scope & Goals

### What This POC Set Out to Prove

1. **Multi-source ingestion works.** Can we reliably pull jobs from 4+ ATS platforms with different APIs into a unified data model?
2. **Compliance gating is feasible.** Can we enforce source allowlists before fetching, and is the architecture clean enough to audit?
3. **The data model supports the full lifecycle.** Users → Resumes → Jobs → Applications → Events — does the relational schema hold up?
4. **REST API surface is viable.** Can we expose CRUD for all entities with Go stdlib?

### What the POC Achieved

| Goal | Status | Evidence |
|------|--------|----------|
| Multi-source ingestion | **Proven** | 4 functional connectors (Greenhouse, Lever, Ashby, RemoteOK) with parallel fetch |
| Compliance gating | **Proven** | Allowlist enforcement with normalization, tested |
| Data model | **Proven** | 5-table schema with proper FK relationships, JSONB for flexible fields |
| REST API | **Proven** | 31 endpoints covering all CRUD operations |
| Job enrichment | **Partial** | Regex-based phrase extraction works but needs AI replacement |
| Authentication | **Not started** | Empty stub |
| Job matching/ranking | **Not started** | Empty stub |
| AI generation (cover letters, form answers) | **Not started** | No AI integration |
| Browser extension | **Not started** | Not in POC scope |
| Rate limiting | **Not started** | Constants defined (2/day free, 10/day paid) but not enforced |

### What the POC Is NOT

- **Not production-ready.** No auth, no middleware, no observability, no rate limiting.
- **Not the final architecture.** The production system is being designed separately in `docs/03-design/`. This POC is a reference implementation.
- **Not a monolith commitment.** The two-binary split (API + Worker) is a starting point; production may use different service boundaries.

---

## How to Run the POC Locally

### Prerequisites

- Go 1.24+
- Docker (for Postgres via testcontainers, or bring your own Postgres)
- Make

### Quick Start

```bash
# Build everything
make build

# Run tests (no Docker needed for most tests)
make test

# Run only non-DB tests (no Docker)
go test -count=1 -shuffle=on -short $(go list ./... | grep -v /internal/db)

# Run DB tests (needs Docker for testcontainers)
go test -count=1 -run TestStore ./internal/db/...

# Run a single test
go test -count=1 -run TestFunctionName ./internal/package/...

# Lint
make lint

# Full CI pipeline (lint + test + build)
make ci
```

### Running the API Server

```bash
# Without database (health check only, services return 503)
PORT=8080 go run ./cmd/api

# With database
DATABASE_URL="postgres://user:pass@localhost:5432/apply?sslmode=disable" \
PORT=8080 \
go run ./cmd/api
```

### Running the Worker (Job Ingestion)

```bash
# Minimal: ingest from RemoteOK only
DATABASE_URL="postgres://user:pass@localhost:5432/apply?sslmode=disable" \
REMOTEOK_ENABLED=true \
go run ./cmd/worker

# Full: ingest from multiple sources
DATABASE_URL="postgres://user:pass@localhost:5432/apply?sslmode=disable" \
GREENHOUSE_BOARDS="acme,globex" \
LEVER_SITES="stripe,figma" \
ASHBY_BOARDS="ramp,notion" \
APPROVED_JOB_SOURCES="remoteok,greenhouse,lever,ashby" \
go run ./cmd/worker
```

The worker runs once and exits. In production, you'd schedule it via cron or a job scheduler.

### Running Live Connector Tests

```bash
# Test real ATS APIs (requires network access)
RUN_LIVE_TESTS=1 \
GREENHOUSE_BOARDS="acme" \
LEVER_SITES="stripe" \
ASHBY_BOARDS="ramp" \
go test -count=1 -run Live ./internal/sources/...
```

---

## Project Structure

```
apply/
├── cmd/                          # Binary entry points
│   ├── api/                      # HTTP API server
│   │   ├── main.go               # Startup, signal handling, graceful shutdown
│   │   └── main_test.go
│   └── worker/                   # Job ingestion worker (one-shot, cron-triggered)
│       ├── main.go               # Orchestrates full ingestion cycle
│       └── main_test.go
│
├── internal/                     # All application code (not importable externally)
│   ├── app/                      # Application container (config + DB)
│   ├── auth/                     # [STUB] Authentication service
│   ├── audit/                    # [STUB] Audit trail service
│   ├── config/                   # Environment variable parsing
│   ├── compliance/               # Source allowlist enforcement
│   ├── db/                       # Database layer (Postgres)
│   │   ├── db.go                 #   Connection management, pool config
│   │   ├── store.go              #   Store struct, helpers, ErrNotFound
│   │   ├── migrate.go            #   Inline CREATE TABLE IF NOT EXISTS
│   │   ├── users.go              #   User CRUD queries
│   │   ├── jobs.go               #   Job CRUD + Upsert queries
│   │   ├── resumes.go            #   Resume CRUD queries
│   │   ├── applications.go       #   Application CRUD queries
│   │   ├── application_events.go #   Event CRUD queries
│   │   └── drivers.go            #   pgx driver registration
│   ├── httpapi/                  # HTTP routing and handlers (31 endpoints)
│   │   ├── router.go             #   Route registration, handlers, JSON utils
│   │   └── router_test.go
│   ├── ingest/                   # Job ingestion pipeline
│   │   ├── crawler.go            #   Source interface, parallel Runner
│   │   ├── normalize.go          #   EnrichJob: phrases, timestamps, remote type
│   │   ├── required_phrases.go   #   Regex-based phrase extraction
│   │   └── errors.go             #   ErrRequiresPartnerAPI sentinel
│   ├── models/                   # Domain entities (Job, User, Resume, Application)
│   ├── sources/                  # ATS platform connectors
│   │   ├── greenhouse/           #   Greenhouse Boards API
│   │   ├── lever/                #   Lever Postings API
│   │   ├── ashby/                #   Ashby Job Board API
│   │   ├── remoteok/             #   RemoteOK JSON API
│   │   ├── linkedin/             #   [STUB] Requires partner API
│   │   └── indeed/               #   [STUB] Requires partner API
│   │
│   │── # Domain services (thin wrappers around db.Store)
│   ├── users/                    # User CRUD service
│   ├── jobs/                     # Job CRUD + Upsert service
│   ├── resumes/                  # Resume CRUD service
│   ├── applications/             # Application + Event CRUD service
│   │
│   │── # Stubbed services (interfaces or constants only)
│   ├── matching/                 # [STUB] Job-to-user matching/ranking
│   ├── profiles/                 # [STUB] User profile management
│   ├── limits/                   # [STUB] Rate limiting (constants: 2/day free, 10/day paid)
│   ├── notifications/            # [STUB] Email/push notifications
│   ├── storage/                  # [INTERFACE] ObjectStore (Put/Get/Delete) for file uploads
│   └── queue/                    # [INTERFACE] Queue (Enqueue) for async events
│
├── docs/                         # Architecture documentation (separate from POC code)
│   ├── 01-discovery/             # Scope, tech eval, this POC review, spikes
│   ├── 02-decisions/             # ADRs
│   ├── 03-design/                # System architecture, backend, frontend
│   ├── 04-plans/                 # Phased delivery
│   └── 05-api/                   # OpenAPI specs
│
├── go.mod                        # 2 direct deps: pgx/v5, testcontainers-go
├── Makefile                      # build, test, lint, ci, fmt, tidy
└── CLAUDE.md                     # AI assistant instructions
```

---

## Technical Review

Everything below is the detailed technical analysis of each component.

---

## Overview

End-to-end review of the existing POC — two Go binaries (`cmd/api`, `cmd/worker`) sharing a Postgres-backed data layer. The POC proves core feasibility: multi-source job ingestion with compliance gating, CRUD APIs for users/jobs/resumes/applications, and an event-based application audit trail.

---

## System Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         ENVIRONMENT VARIABLES                          │
│  DATABASE_URL · PORT · APPROVED_JOB_SOURCES · GREENHOUSE_BOARDS · ...  │
└──────────────┬──────────────────────────────────────────┬───────────────┘
               │                                          │
               ▼                                          ▼
  ┌────────────────────────┐               ┌─────────────────────────────┐
  │     cmd/api (HTTP)     │               │   cmd/worker (Ingestion)    │
  │                        │               │                             │
  │  config.Load()         │               │  config.Load()              │
  │  db.Open() + Migrate() │               │  db.Open() + Migrate()     │
  │  httpapi.New(          │               │  buildSources(cfg)          │
  │    WithStore(store))   │               │  compliance.New(opts...)    │
  │  http.ListenAndServe() │               │  filterApprovedSources()    │
  │                        │               │  ingest.Runner.Run()        │
  │  Signal: SIGTERM/INT   │               │  upsert jobs → DB          │
  │  Graceful shutdown     │               │  exit (one-shot / cron)     │
  └───────────┬────────────┘               └──────────────┬──────────────┘
              │                                           │
              ▼                                           ▼
  ┌──────────────────────────────────────────────────────────────────────┐
  │                      SHARED DATA LAYER                               │
  │                                                                      │
  │  internal/db                                                         │
  │  ┌────────┐  ┌────────┐  ┌──────────┐  ┌──────────────┐  ┌───────┐ │
  │  │ users  │  │  jobs  │  │ resumes  │  │ applications │  │events │ │
  │  └────────┘  └────────┘  └──────────┘  └──────────────┘  └───────┘ │
  │                                                                      │
  │  Postgres (pgx) · Inline migrations · 32-char hex IDs               │
  └──────────────────────────────────────────────────────────────────────┘
```

---

## Code Flow: Job Ingestion Pipeline

This is the most complete and novel part of the POC. The worker runs a single ingestion cycle per invocation (designed for cron/orchestration, not a long-running daemon).

```
                       cmd/worker main.go
                              │
                    ┌─────────▼──────────┐
                    │   config.Load()    │  Read all env vars
                    └─────────┬──────────┘
                              │
                    ┌─────────▼──────────┐
                    │   db.Open()        │  Connect to Postgres
                    │   db.Migrate()     │  CREATE TABLE IF NOT EXISTS
                    └─────────┬──────────┘
                              │
                    ┌─────────▼──────────┐
                    │  buildSources()    │  Instantiate 6 source clients
                    │                    │  from config (boards, sites,
                    │                    │  partner keys, user-agent)
                    └─────────┬──────────┘
                              │
                    ┌─────────▼──────────────────────┐
                    │  Compliance Gate                │
                    │                                 │
                    │  compliance.New(opts...)         │
                    │  filterApprovedSources(          │
                    │    policy, configuredSources)    │
                    │                                 │
                    │  ✓ approved → proceed            │
                    │  ✗ blocked → log + skip          │
                    │  Normalized: case-insensitive,   │
                    │  deduplicated                    │
                    └─────────┬───────────────────────┘
                              │
                    ┌─────────▼──────────────────────────────────┐
                    │  ingest.Runner.Run(ctx)                    │
                    │                                            │
                    │  For each approved source (parallel):      │
                    │  ┌──────────────────────────────────┐      │
                    │  │  go source.Fetch(ctx)            │──┐   │
                    │  │  → HTTP GET to ATS API           │  │   │
                    │  │  → Parse JSON response           │  │   │
                    │  │  → Map to []models.Job           │  │   │
                    │  └──────────────────────────────────┘  │   │
                    │  ┌──────────────────────────────────┐  │   │
                    │  │  go source.Fetch(ctx)            │──┤   │
                    │  └──────────────────────────────────┘  │   │
                    │  ┌──────────────────────────────────┐  │   │
                    │  │  go source.Fetch(ctx)            │──┤   │
                    │  └──────────────────────────────────┘  │   │
                    │                                        │   │
                    │  sync.WaitGroup + sync.Mutex           │   │
                    │  Error: first non-partner err wins     │   │
                    │  Partner API errors → non-fatal        │   │
                    └───────────────────────┬────────────────┘   │
                                            │                    │
                    ┌───────────────────────▼─────────┐          │
                    │  EnrichJob() (per job)          │◄─────────┘
                    │                                 │
                    │  1. ExtractRequiredPhrases()     │
                    │     → 5 regex patterns match     │
                    │       "include phrase", "use     │
                    │       word", "mention word",     │
                    │       "add code", "include       │
                    │       keyword"                   │
                    │     → Deduped, ordered           │
                    │                                 │
                    │  2. IngestedAt = time.Now().UTC()│
                    │                                 │
                    │  3. Infer RemoteType from        │
                    │     Location (if empty)          │
                    └─────────────┬───────────────────┘
                                  │
                    ┌─────────────▼───────────────────┐
                    │  Upsert to Postgres             │
                    │                                 │
                    │  INSERT ... ON CONFLICT          │
                    │    (source, source_job_id)       │
                    │  DO UPDATE SET ...               │
                    │                                 │
                    │  Idempotent: same job from same  │
                    │  source updates, never duplicates│
                    └─────────────┬───────────────────┘
                                  │
                    ┌─────────────▼───────────────────┐
                    │  Log Summary                    │
                    │                                 │
                    │  configured_sources=6            │
                    │  approved_sources=5              │
                    │  blocked_sources=1               │
                    │  fetched_jobs=350                │
                    │  upserted_jobs=350               │
                    │  partner_api_warnings=1          │
                    └─────────────────────────────────┘
```

---

## Code Flow: HTTP API Request Lifecycle

```
  HTTP Request
       │
       ▼
  ┌──────────────────────────────────┐
  │  http.ServeMux (Go 1.22+)       │
  │                                  │
  │  Pattern matching:               │
  │  "GET /v1/users/{id}"            │
  │  "POST /v1/applications"         │
  │  etc. (31 routes total)          │
  │                                  │
  │  NO middleware chain:            │
  │  No auth, no logging, no CORS,  │
  │  no tracing, no recovery        │
  └──────────────┬───────────────────┘
                 │
       ┌─────────▼──────────┐
       │  Handler Function  │
       │                    │
       │  1. Extract params │  r.PathValue("id"), r.URL.Query()
       │  2. Validate input │  parseLimit(), missing fields
       │  3. Decode body    │  decodeJSONBody() — 1MB max,
       │     (POST/PUT)     │  strict: unknown fields rejected,
       │                    │  single JSON object enforced
       └─────────┬──────────┘
                 │
       ┌─────────▼──────────┐
       │  Service Method    │  s.users.Create(), s.jobs.Upsert()
       │                    │  s.applications.AddEvent(), etc.
       │  Interfaces:       │
       │  - UserService     │
       │  - JobService      │
       │  - ResumeService   │
       │  - ApplicationSvc  │
       └─────────┬──────────┘
                 │
       ┌─────────▼──────────────────────┐
       │  Domain Service (thin wrapper) │  users.Service, jobs.Service...
       │  requireStore() check          │
       │  Delegates to db.Store         │
       └─────────┬──────────────────────┘
                 │
       ┌─────────▼──────────┐
       │  db.Store          │  Raw SQL via pgx
       │  - Parameterized   │
       │  - JSON encode/    │
       │    decode for JSONB │
       │  - ErrNotFound     │
       └─────────┬──────────┘
                 │
       ┌─────────▼──────────────────────┐
       │  Response                      │
       │                                │
       │  writeJSON(w, status, value)   │
       │  writeServiceError(w, err):    │
       │    ErrNotFound    → 404        │
       │    "not configured"→ 503       │
       │    "required/invalid"→ 400     │
       │    default        → 500        │
       │  writeError(w, status, msg)    │
       │    → {"error": "message"}      │
       └────────────────────────────────┘
```

---

## Database Schema (ER Diagram)

```
┌──────────────────────┐          ┌──────────────────────────────────┐
│        users         │          │              jobs                │
├──────────────────────┤          ├──────────────────────────────────┤
│ id         TEXT  PK  │          │ id              TEXT  PK         │
│ email      TEXT  UQ  │          │ source          TEXT  NOT NULL   │
│ plan_tier  TEXT      │          │ source_job_id   TEXT  NOT NULL   │
│   def: 'free'        │          │ url             TEXT             │
│ region     TEXT      │          │ apply_url       TEXT             │
│ preferred_ JSONB []  │          │ title           TEXT             │
│   roles              │          │ company         TEXT             │
│ remote_only BOOLEAN  │          │ location        TEXT             │
│ created_at TSTZ      │          │ remote_type     TEXT             │
│ updated_at TSTZ      │          │ seniority       TEXT             │
└──────┬───────────────┘          │ employment_type TEXT             │
       │                          │ description     TEXT             │
       │ 1:N CASCADE              │ requirements    JSONB []         │
       │                          │ tags            JSONB []         │
       ▼                          │ required_phrases JSONB []        │
┌──────────────────────┐          │ posted_at       TSTZ             │
│       resumes        │          │ ingested_at     TSTZ  NOT NULL   │
├──────────────────────┤          │                                  │
│ id         TEXT  PK  │          │ UNIQUE(source, source_job_id)    │
│ user_id    TEXT  FK──┤          │ INDEX(source)                    │
│ label      TEXT      │          └──────────────┬───────────────────┘
│ focus_role TEXT      │                         │
│ file_url   TEXT      │          1:N CASCADE     │
│ file_hash  TEXT      │                         │
│ is_primary BOOLEAN   │                         │
│ created_at TSTZ      │                         │
│ updated_at TSTZ      │                         │
│                      │                         │
│ INDEX(user_id)       │                         │
└──────┬───────────────┘                         │
       │                                         │
       │ 1:N SET NULL                            │
       │ (resume deleted →                       │
       │  app.resume_id = NULL)                  │
       │                                         │
       ▼                                         ▼
┌──────────────────────────────────────────────────────┐
│                    applications                       │
├──────────────────────────────────────────────────────┤
│ id            TEXT  PK                                │
│ user_id       TEXT  FK → users (CASCADE)              │
│ job_id        TEXT  FK → jobs  (CASCADE)              │
│ resume_id     TEXT  FK → resumes (SET NULL), nullable │
│ status        TEXT  NOT NULL  (default: 'draft')      │
│ cover_letter  TEXT                                    │
│ form_answers  JSONB {}  (map[string]string)           │
│ submitted_at  TSTZ  nullable                          │
│ created_at    TSTZ                                    │
│ updated_at    TSTZ                                    │
│                                                       │
│ INDEX(user_id)                                        │
└───────────────────────────┬──────────────────────────┘
                            │
                            │ 1:N CASCADE
                            ▼
┌──────────────────────────────────────────────┐
│            application_events                │
├──────────────────────────────────────────────┤
│ id              TEXT  PK                     │
│ application_id  TEXT  FK → applications      │
│ event_type      TEXT  NOT NULL               │
│ metadata        JSONB {}  (map[string]string)│
│ created_at      TSTZ                         │
│                                              │
│ INDEX(application_id)                        │
│ Append-only audit trail                      │
└──────────────────────────────────────────────┘
```

**Cascade Rules:**
- Delete user → cascades to resumes + applications → cascades to events
- Delete job → cascades to applications → cascades to events
- Delete resume → applications survive (resume_id set to NULL)
- Delete application → cascades to events

---

## Source Connectors

Six connectors registered, four functional, two stubs awaiting partner API access.

### Connector Status Matrix

| Connector | Status | Fetch Method | Pagination | Config | Key Fields Populated |
|-----------|--------|-------------|------------|--------|---------------------|
| **RemoteOK** | Functional | REST API (global endpoint) | None | None needed | Title, Company, Tags, PostedAt (multi-format) |
| **Greenhouse** | Functional | REST API (per board) | None | `GREENHOUSE_BOARDS` | Title, Company, Location (multi-office), Description (HTML) |
| **Lever** | Functional | REST API (per site) | None | `LEVER_SITES` | Title, Company, Seniority, EmploymentType, Tags, Description |
| **Ashby** | Functional | REST API (per board) | None | `ASHBY_BOARDS` | Title, Company, RemoteType, EmploymentType, Description |
| **LinkedIn** | Stub | — | — | `LINKEDIN_PARTNER_KEY` | Returns `ErrRequiresPartnerAPI` |
| **Indeed** | Stub | — | — | `INDEED_PARTNER_KEY` | Returns `ErrRequiresPartnerAPI` |

### Connector Interface

```go
// internal/ingest/crawler.go
type Source interface {
    Name() string
    Fetch(ctx context.Context) ([]models.Job, error)
}
```

All functional connectors share a common pattern:
- `Client` struct with `*http.Client`, `UserAgent`, and source-specific config
- HTTP GET → JSON decode → map to `[]models.Job`
- 20-second HTTP client timeout
- Custom User-Agent header (`apply-worker/1.0` default)

### Notable Variations

| Aspect | RemoteOK | Greenhouse | Lever | Ashby |
|--------|----------|-----------|-------|-------|
| **SourceJobID** | API `id` (int→string) | API `id` (int→string) | API `id` (string) | Derived from URL or title+location |
| **Date parsing** | Epoch + 3 format fallbacks | RFC3339 | Epoch milliseconds | RFC3339 |
| **Description** | Plain text | HTML (`content`) | Plain preferred, HTML fallback | Plain preferred, HTML fallback |
| **Remote detection** | Hardcoded "remote" | Not extracted | Not extracted | `isRemote` bool + location match |
| **Filtering** | Skips id=0, empty title/company, legal entries | None | None | None |
| **Multi-config** | Single global API | Multiple boards | Multiple sites | Multiple boards |

---

## HTTP API Endpoints (31 total)

### Health
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/healthz` | Returns `{"ok": true}` |

### Users (8 routes)
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/v1/users` | List users (`?limit=N`, default 100) |
| POST | `/v1/users` | Create user |
| GET | `/v1/users/{id}` | Get user by ID |
| PUT | `/v1/users/{id}` | Update user |
| DELETE | `/v1/users/{id}` | Delete user (cascades) |
| GET | `/v1/users/{id}/resumes` | List user's resumes |
| GET | `/v1/users/{id}/applications` | List user's applications |
| POST | `/v1/users/{id}/applications` | Create application for user |

### Jobs (5 routes)
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/v1/jobs` | List jobs (`?limit=N`) |
| POST | `/v1/jobs` | Create/upsert job |
| GET | `/v1/jobs/{id}` | Get job by ID |
| PUT | `/v1/jobs/{id}` | Update/upsert job |
| DELETE | `/v1/jobs/{id}` | Delete job (cascades to applications) |

### Resumes (5 routes)
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/v1/resumes` | List resumes (`?user_id=`) |
| POST | `/v1/resumes` | Create resume |
| GET | `/v1/resumes/{id}` | Get resume |
| PUT | `/v1/resumes/{id}` | Update resume |
| DELETE | `/v1/resumes/{id}` | Delete resume (orphans applications) |

### Applications (8 routes)
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/v1/applications` | List applications (`?user_id=&limit=N`) |
| POST | `/v1/applications` | Create application |
| GET | `/v1/applications/{id}` | Get application |
| PUT | `/v1/applications/{id}` | Update application |
| DELETE | `/v1/applications/{id}` | Delete application (cascades to events) |
| GET | `/v1/applications/{id}/events` | List application events |
| POST | `/v1/applications/{id}/events` | Create application event |
| DELETE | `/v1/application-events/{id}` | Delete event by ID |

### Request/Response Patterns
- **Body limit**: 1 MB max
- **JSON parsing**: Strict — unknown fields rejected, single object enforced
- **Error format**: `{"error": "message"}` with appropriate HTTP status
- **No auth**: All endpoints are public
- **No middleware**: No logging, CORS, tracing, or recovery

---

## Package Dependency Map

```
cmd/api/main.go
  ├─ internal/config         config.Load()
  ├─ internal/db             db.Open(), db.Migrate(), conn.Store()
  └─ internal/httpapi        httpapi.New(WithStore(store))
       ├─ internal/users     users.NewWithStore(store)
       ├─ internal/jobs      jobs.NewWithStore(store)
       ├─ internal/resumes   resumes.NewWithStore(store)
       └─ internal/applications  applications.NewWithStore(store)

cmd/worker/main.go
  ├─ internal/config         config.Load()
  ├─ internal/db             db.Open(), db.Migrate()
  ├─ internal/app            app.New(cfg, app.WithDB(conn))
  ├─ internal/compliance     compliance.New(opts...)
  ├─ internal/ingest         ingest.Runner.Run()
  │    └─ internal/models    models.Job (enrichment target)
  ├─ internal/jobs           jobs.NewWithStore(store) [as jobUpserter]
  └─ internal/sources/*      Source clients
       ├─ remoteok
       ├─ greenhouse
       ├─ lever
       ├─ ashby
       ├─ linkedin (stub)
       └─ indeed (stub)

internal/httpapi/router.go
  ├─ internal/db             db.ErrNotFound, db.Store
  ├─ internal/users          UserService interface
  ├─ internal/jobs           JobService interface
  ├─ internal/resumes        ResumeService interface
  └─ internal/applications   ApplicationService interface

internal/db/*
  └─ internal/models         All entity types (Job, User, Resume, Application, ApplicationEvent)
```

---

## Design Patterns Demonstrated

### 1. Functional Options for DI
```go
// HTTP server
server := httpapi.New(
    httpapi.WithStore(store),
    httpapi.WithServices(httpapi.Services{Users: fakeUsers}),
)

// Compliance
policy := compliance.New(
    compliance.WithApprovedSources(cfg.ApprovedJobSources),
)

// App container
app := app.New(cfg, app.WithDB(conn))
```
Clean, extensible, testable. Default no-op services allow graceful degradation.

### 2. Dual Constructor Pattern
Every service has `New()` (no-op) and `NewWithStore(store)` (production). Enables testing without DB and runtime injection.

### 3. Interface-Driven Testing
- `ingest.Source` for mock connectors
- `jobUpserter` for mock DB sink
- Service interfaces in `httpapi` for handler testing
- Tests use function-pointer fakes, not mock libraries

### 4. Idempotent Upsert
Jobs use `INSERT ... ON CONFLICT (source, source_job_id) DO UPDATE` — re-running ingestion updates rather than duplicates.

### 5. Inline Migrations
`CREATE TABLE IF NOT EXISTS` / `CREATE INDEX IF NOT EXISTS` — idempotent, no migration tooling required, no version tracking.

### 6. Compliance-First Architecture
Sources are blocked at the filter level before any HTTP calls. Normalization (lowercase, trim, dedup) prevents bypass via casing tricks.

---

## Service Implementation Status

| Service | Package | Status | Notes |
|---------|---------|--------|-------|
| **Users** | `internal/users` | Implemented | Full CRUD, delegates to Store |
| **Jobs** | `internal/jobs` | Implemented | Full CRUD + Upsert, delegates to Store |
| **Resumes** | `internal/resumes` | Implemented | Full CRUD, delegates to Store |
| **Applications** | `internal/applications` | Implemented | Full CRUD + Events, delegates to Store |
| **Compliance** | `internal/compliance` | Implemented | Source allowlist, filtering, normalization |
| **Ingestion** | `internal/ingest` | Implemented | Parallel runner, enrichment, phrase extraction |
| **Config** | `internal/config` | Implemented | Env var parsing with defaults |
| **DB** | `internal/db` | Implemented | Store, migrations, connection pool |
| Auth | `internal/auth` | **Stub** | Empty struct, no implementation |
| Matching | `internal/matching` | **Stub** | Empty struct |
| Profiles | `internal/profiles` | **Stub** | Empty struct |
| Limits | `internal/limits` | **Stub** | Constants only: Free=2/day, Paid=10/day |
| Audit | `internal/audit` | **Stub** | Empty struct |
| Notifications | `internal/notifications` | **Stub** | Empty struct |
| Storage | `internal/storage` | **Interface only** | `ObjectStore` interface (Put/Get/Delete) |
| Queue | `internal/queue` | **Interface only** | `Queue` interface (Enqueue) |

---

## Test Infrastructure & Coverage

### Test Statistics
- **36 test files**, **41 production files**
- DB tests use **testcontainers** (Postgres 16 Alpine in Docker)
- Test helper: auto-migrate + truncate all tables between tests
- Live connector tests gated by `RUN_LIVE_TESTS=1`

### What's Well-Tested

| Area | Coverage | Highlights |
|------|----------|-----------|
| Worker ingestion cycle | Strong | Compliance filtering, partner API handling, error propagation |
| Compliance service | Strong | Defaults, overrides, case normalization, dedup |
| Ingest enrichment | Strong | Phrase extraction, timestamp, remote inference, nil safety |
| Crawler concurrency | Good | Parallel fetch, error prioritization, race conditions |
| Source connectors (unit) | Good | Field mapping, date parsing, error cases, filtering |
| Source connectors (live) | Good | Real API calls gated behind env flag |
| DB Store (integration) | Good | Full lifecycle tests with real Postgres via testcontainers |
| HTTP router | Partial | Health, create, not-found, default services; missing PUT/DELETE |
| Config parsing | Good | Defaults, env overrides, bool parsing |

### What's Not Tested

| Area | Gap |
|------|-----|
| HTTP handlers | PUT, DELETE, resume endpoints, job endpoints untested |
| Server lifecycle | Signal handling, graceful shutdown not covered |
| End-to-end | No test connecting worker → DB → API read path |
| Service layer | Pure delegation = nothing to test; but no business logic exists to validate |

---

## Configuration

All config via environment variables (`internal/config`). No config files, no flags.

| Variable | Type | Default | Used By |
|----------|------|---------|---------|
| `DATABASE_URL` | string | `""` (optional) | Both binaries — skip DB if empty |
| `PORT` | string | `"8080"` | API server |
| `ENV` | string | `"dev"` | Environment name |
| `APPROVED_JOB_SOURCES` | csv | All 6 sources | Worker compliance gate |
| `REMOTEOK_ENABLED` | bool | `true` | Worker source selection |
| `GREENHOUSE_BOARDS` | csv | `[]` | Worker — board tokens |
| `LEVER_SITES` | csv | `[]` | Worker — site slugs |
| `ASHBY_BOARDS` | csv | `[]` | Worker — board names |
| `LINKEDIN_PARTNER_KEY` | string | `""` | Worker (stub) |
| `INDEED_PARTNER_KEY` | string | `""` | Worker (stub) |
| `SOURCE_USER_AGENT` | string | `"apply-worker/1.0"` | Worker HTTP client |
| `REDIS_URL` | string | `""` | Unused (declared) |
| `OBJECT_STORE_BUCKET` | string | `""` | Unused (declared) |

---

## What Works Well

### Ingestion Pipeline — The Core Achievement
The multi-source parallel ingestion with compliance gating is production-worthy in concept. The flow is clean: configure → filter → fetch (parallel) → enrich → upsert. Compliance is non-negotiable (blocked before any HTTP call). Partner API stubs degrade gracefully without blocking the cycle.

### Data Model
5-table relational schema covers the full domain: users, jobs, resumes, applications, and an append-only event audit trail. Foreign key cascades are well thought out (delete user cascades, delete resume orphans applications rather than destroying them). JSONB columns for flexible arrays/maps.

### Interface-Driven Architecture
`ingest.Source`, `jobUpserter`, `ObjectStore`, `Queue` — clean contract boundaries make testing easy and future replacement straightforward. Functional options DI is idiomatic Go.

### Upsert Strategy
`ON CONFLICT (source, source_job_id) DO UPDATE` is the right approach — re-running ingestion is safe and idempotent.

### Source Connector Quality
Greenhouse, Lever, Ashby, and RemoteOK connectors are complete: proper field mapping, date parsing with fallbacks, error handling, configurable boards/sites, custom User-Agent. Each has both unit tests (mock HTTP) and live integration tests (gated by env).

### Test Infrastructure
Testcontainers-based DB tests with auto-migration and table truncation are solid. Live connector tests with env-gated execution are a good pattern.

### Graceful Degradation
- No `DATABASE_URL` → both binaries exit cleanly (no crash)
- Default services return 503 "service unavailable" rather than panicking
- Partner API errors are non-fatal warnings

---

## What Needs Rethinking

### No Authentication
`internal/auth` is an empty struct. All 31 API endpoints are public. No JWT, no API keys, no session management.

### No Middleware
HTTP layer has zero middleware — no request logging, no CORS, no tracing, no panic recovery, no auth enforcement. Error classification uses string matching (`"required"`, `"invalid"`, `"not configured"`) instead of typed errors.

### Services Are Pure Delegation
Every domain service (users, jobs, resumes, applications) is a passthrough to `db.Store` with zero business logic. No validation beyond what the DB layer does, no cross-service coordination, no state machine enforcement on application status.

### No Transaction Support
All DB operations are single auto-committed queries. Cannot atomically create user + resume + application. No `BeginTx()` wrapper.

### No Pagination Beyond Limit
Only `?limit=N` (default 100). No offset, no cursor, no total count. Insufficient for any non-trivial UI.

### Concurrency — Unbounded and Lossy
`ingest.Runner` spawns one goroutine per source with no pooling or limits. Only the first error is captured; other sources' errors are silently lost. Code has a TODO acknowledging this.

### No Retry or Rate Limiting
Single fetch attempt per source, no backoff, no retry. No rate limiting on outbound HTTP calls. Depends entirely on 20-second client timeout.

### Required Phrases — Regex Only
5 hardcoded regex patterns (`include phrase`, `use word`, etc.). Code has a TODO: "Use AI to extract required phrases." Current approach will miss most real-world variants.

### Missing Indexes
- No `applications(user_id, job_id)` — can't efficiently check "already applied?"
- No `applications(user_id, submitted_at)` — can't efficiently enforce daily limits
- No unique constraint preventing duplicate applications for same user+job

---

## Carry Forward

These patterns and implementations are worth keeping or adapting for production:

| What | Why |
|------|-----|
| **Ingestion pipeline architecture** | Source → Compliance → Parallel fetch → Enrich → Upsert flow is clean |
| **`ingest.Source` interface** | Simple, testable contract for connectors |
| **Functional options DI** | Idiomatic, extensible, test-friendly |
| **Upsert on composite key** | Idempotent ingestion is the right strategy |
| **Compliance service** | Normalization + allowlist + filtering pattern |
| **Enrichment pipeline** | Post-fetch centralized enrichment (expand with AI) |
| **4 functional connectors** | Greenhouse, Lever, Ashby, RemoteOK field mapping is production-usable |
| **Database schema** | 5-table ER model is a solid foundation; relationships are correct |
| **Testcontainers setup** | Real Postgres testing infra, reusable |
| **Graceful degradation** | Optional DB, non-fatal partner errors, default no-op services |
| **One-shot worker** | Stateless, cron-triggered design — simple, composable |

---

## Drop

| What | Why |
|------|-----|
| **String-based error classification** | Replace with typed domain errors (e.g., `ErrValidation`, `ErrNotConfigured`) |
| **Passthrough services** | Services should own business logic, not just delegate to Store |
| **Inline migrations** | Replace with versioned migration tool (e.g., `golang-migrate`, `goose`) for production |
| **Regex-only phrase extraction** | Needs AI/NLP replacement as the TODO notes |
| **Single-error concurrency** | Replace with error channel or multi-error aggregation |
| **No-middleware HTTP** | Need proper middleware stack (auth, logging, CORS, recovery, tracing) |
| **Unbounded goroutines** | Need worker pool with concurrency limits |

---

## Summary

The POC successfully demonstrates the **core domain**: multi-source job ingestion with compliance enforcement, a relational data model for the full user→job→application lifecycle, and a REST API surface covering all CRUD operations. The ingestion pipeline is the strongest piece — well-designed, well-tested, and conceptually production-worthy.

The primary gaps are in **cross-cutting concerns** (auth, middleware, observability, transactions) and **business logic** (matching, limits enforcement, status state machine, AI enrichment) — which are exactly the areas where the production architecture design should focus.

**Lines of code**: ~6,300 across 77 Go files
**Direct dependencies**: 2 (`pgx/v5`, `testcontainers-go`)
**Tables**: 5 | **Endpoints**: 31 | **Source connectors**: 4 functional + 2 stubs
**Implemented services**: 8 | **Stubbed services**: 6
