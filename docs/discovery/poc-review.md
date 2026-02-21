# POC Review

**Status**: concluded
**Date**: 2026-02-21
**Codebase**: `github.com/tamjid/apply` · Go 1.24 · ~6,300 LOC (41 production + 36 test files)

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
