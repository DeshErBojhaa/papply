# Backend Core Architecture

**Status**: draft
**Date**: 2026-02-22
**Source**: [architecture-v2.md](../../01-discovery/architecture-v2.md) sections 5, 13, 20-21

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | Missing middleware: body size limit, request timeout, security headers | Added to middleware stack (Section 3) |
| 2 | Shutdown phases 5/6 ambiguity — workers vs AI calls ordering unclear | Clarified: workers finish current job first, then in-flight AI calls are cancelled |
| 3 | Missing `offer → withdrawn` state transition | Added to state machine and transition rules |
| 4 | Cover letter described as both sync and async in different sections | Clarified as async-only with polling |
| 5 | Daily limit race condition — check + increment not atomic | Added atomic Redis INCR + rollback pattern |
| 6 | Worker health monitoring gap — no visibility into worker liveness | Added worker health note to health checks |
| 7 | Missing `ErrTimeout` typed error | Added to error types table |
| 8 | Notification dedup tracking gap | Added cross-reference to data-model match_notifications_sent |
| 9 | Shutdown phases 5/6 ambiguity — unclear if AI timeout extends beyond worker timeout | Clarified: AI timeout is nested within worker timeout |
| 10 | Upstash command budget — sliding window rate limiter uses 3 commands/req, may exceed free tier | Added budget analysis and fixed-window recommendation |

---

## 1. Overview

Single Go binary serving HTTP API + background workers. Monolith-first — extract services only when a proven scaling bottleneck exists.

- **Router**: `go-chi/chi` v5 (middleware chaining, route groups, stdlib-compatible)
- **Interface-driven**: every external dependency (LLM, storage, email, DB) behind a Go interface
- **Single process, two modes**: HTTP server for synchronous requests; cron scheduler for background workers
- **Deployment**: Docker container on Fly.io free tier (256MB, Frankfurt)

The backend does **not** serve frontend assets. Next.js runs as a separate process.

---

## 2. Startup Sequence

Eight deterministic steps. Each depends on the previous — if any fails, the process exits non-zero.

| Step | Action | On Failure |
|------|--------|------------|
| 1 | Load config (`config.Load()`) | Fatal: missing required vars |
| 2 | Open Postgres pool (`pgx`) | Fatal: cannot reach database |
| 3 | Open Redis client (Upstash) | Fatal: cannot reach cache |
| 4 | Init external clients (R2, Resend, LLM providers) | Fatal: invalid credentials |
| 5 | Construct domain services (dependency injection) | Fatal: nil dependency |
| 6 | Configure chi router (middleware + routes) | Fatal: route conflict |
| 7 | Register background workers with cron scheduler | Fatal: invalid schedule |
| 8 | Start HTTP server + scheduler, listen for signals | — |

```mermaid
flowchart TD
    A[main.go] --> B[Load Config]
    B --> C[Open Postgres Pool]
    C --> D[Open Redis Client]
    D --> E[Init External Clients<br/>R2 / Resend / LLM]
    E --> F[Construct Domain Services]
    F --> G[Configure chi Router]
    G --> H[Register Workers]
    H --> I{Start Concurrently}
    I --> J[HTTP Server]
    I --> K[Cron Scheduler]
    I --> L[Signal Listener<br/>SIGTERM / SIGINT]
    L --> M[Graceful Shutdown]
    style A fill:#e1f5fe
    style M fill:#ffebee
```

### 2.1 Graceful Shutdown

On `SIGTERM` or `SIGINT`, the shutdown sequence executes in order:

| Phase | Action | Timeout |
|-------|--------|---------|
| 1 | `/readyz` starts returning 503 | Immediate |
| 2 | HTTP server stops accepting new connections | Immediate |
| 3 | Drain in-flight HTTP requests | 30s (`SHUTDOWN_TIMEOUT`) |
| 4 | Cron scheduler stops (no new jobs picked) | Immediate |
| 5 | Background workers finish current job | 60s |
| 6 | In-flight AI calls: wait or cancel context | 15s |
| 7 | Close Redis pool | 5s |
| 8 | Close Postgres pool | 5s |

If any phase exceeds its timeout, the context is cancelled and forced termination is logged.

**Phase 5/6 relationship**: Phase 6 (AI calls: 15s) is a nested sub-timeout within Phase 5 (workers: 60s). A worker making an AI call gets up to 60s total, but the AI call's context has a 15s deadline derived from the worker's context. If the AI call times out at 15s, the worker can still clean up within its remaining 45s. The AI timeout never extends beyond the worker timeout.

---

## 3. Middleware Stack

Onion order: outermost runs first on request, last on response.

| Order | Middleware | Purpose |
|-------|-----------|---------|
| 1 | Recovery | Catch panics, return 500, log stack trace + Sentry |
| 2 | Request ID | Generate UUID v4, set `X-Request-ID` header, add to context |
| 3 | Logger | Structured JSON: method, path, status, duration, user_id, request_id |
| 4 | Request Timeout | Context deadline: 30s for standard routes, 60s for AI-tier routes. Returns 504 on timeout. |
| 5 | Body Size Limit | `http.MaxBytesReader`: 1MB for JSON endpoints, 5MB for multipart (resume upload). Returns 413 on exceed. |
| 6 | Security Headers | `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin` |
| 7 | CORS | Allow frontend origin, credentials, standard headers |
| 8 | Rate Limit | Redis-backed sliding window, per-user + per-IP |
| 9 | Auth | Validate JWT from `apply_session` cookie (HS256, Go-issued), extract user ID. Skip public routes. |

```mermaid
flowchart LR
    REQ([Request]) --> R[Recovery] --> RID[Request ID] --> LOG[Logger]
    LOG --> TO[Timeout] --> BSL[Body Limit] --> SEC[Sec Headers]
    SEC --> CORS[CORS] --> RL[Rate Limit] --> AUTH[Auth] --> H[Handler]
    H --> AUTH --> RL --> CORS --> SEC --> BSL --> TO --> LOG --> RID --> R --> RES([Response])
    style REQ fill:#e8f5e9
    style RES fill:#fff3e0
    style H fill:#e1f5fe
```

### 3.1 Rate Limiting

**Algorithm**: Sliding window counter (Redis). Smoother enforcement than token bucket — no burst abuse.

| Scope | Limit | Key |
|-------|-------|-----|
| Authenticated user | 100 req/min | `rate:{user_id}:{window}` |
| Unauthenticated IP | 30 req/min | `rate:{ip}:{window}` |

Response headers: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` (Unix timestamp). Exceeded: `429` with `Retry-After`.

**Upstash command budget**: The sliding window algorithm uses 3 Redis commands per request (`ZREMRANGEBYSCORE`, `ZADD`, `ZCARD`). At 200 users averaging 50 req/day each = 10K requests × 3 = 30K commands — exceeding the Upstash free tier (10K commands/day). **Mitigation options**: (1) switch to fixed-window counters (1 `INCR` per request, 3x cheaper), (2) upgrade to Upstash Pro ($2/mo for 10K commands/day per paid DB), or (3) increase rate limit window to reduce check frequency. For v1, fixed-window counters are recommended — they're simpler and sufficient at this scale. Reserve sliding window for when burst abuse becomes a real problem.

### 3.2 CORS

| Setting | Value |
|---------|-------|
| Allowed Origins | `FRONTEND_URL` env var |
| Allowed Methods | `GET, POST, PUT, PATCH, DELETE, OPTIONS` |
| Allowed Headers | `Authorization, Content-Type, X-Request-ID` |
| Credentials | `true` |
| Max Age | 3600 (1h preflight cache) |

---

## 4. Domain Services

Services encapsulate business logic per domain. Never access each other's stores directly — communicate through method calls. All dependencies injected at construction.

| Service | Responsibilities | Dependencies |
|---------|-----------------|--------------|
| `user.Service` | Profile CRUD, onboarding, preferences, GDPR export/delete | `UserStore` |
| `job.Service` | Job CRUD, feed (filter/sort/paginate), limit checks | `JobStore`, `Cache` |
| `savedjob.Service` | Idempotent bookmark toggle, list saved, count | `SavedJobStore` |
| `resume.Service` | Upload (R2 + text extract), delete (cascade), set primary, list with skills | `ResumeStore`, `FileStorage`, `AIProvider` |
| `application.Service` | Create draft, AI gen trigger, edit, submit (state machine), status transitions | `ApplicationStore`, `AIProvider`, `MatchingEngine`, `Cache` |
| `note.Service` | Timestamped notes on applications | `NoteStore` |
| `matching.Engine` | Score user x job (7 signals, 0-100), batch recompute, explanations | `MatchStore`, `UserStore`, `JobStore` |
| `notification.Service` | Welcome, new-match, digest, weekly recap emails | `EmailService`, `UserStore`, `MatchStore` |
| `compliance.Gate` | Source allowlist, audit log, robots.txt enforcement | `AuditStore` |

**Key business rules**:
- **application**: No draft if daily limit reached. Submit only from `draft`. Duplicate rejected (unique `user_id + job_id`). Cover letter generated async.
- **resume**: Delete cascades to R2. At least one must remain if active applications exist.
- **matching**: 7 weighted signals. Recomputes on profile update and new job ingestion.
- **savedjob**: Idempotent toggle — saving already-saved is a no-op success.
- **compliance**: Every source fetch preceded by allowlist check. No exceptions.

```mermaid
flowchart TD
    subgraph Handlers
        H1[auth] & H2[jobs] & H3[applications] & H4[resumes] & H5[notes] & H6[saved_jobs]
    end
    subgraph Services
        US[user] & JS[job] & SJ[savedjob] & RS[resume]
        AS[application] & NS[note] & ME[matching] & NO[notification] & CG[compliance]
    end
    subgraph Stores
        PG[(Postgres)] & RD[(Redis)] & R2[(R2)]
    end
    subgraph External
        AI[LLM Providers] & EM[Resend]
    end
    H1 --> US; H2 --> JS; H2 --> SJ; H3 --> AS; H4 --> RS; H5 --> NS; H6 --> SJ
    US & JS & SJ & NS & ME & CG --> PG
    JS & AS --> RD
    RS --> PG & R2 & AI
    AS --> PG & AI & ME
    NO --> EM & PG
```

---

## 5. Application State Machine

Every application progresses through defined states. The state machine validates all transitions and emits an audit event on each change.

```mermaid
stateDiagram-v2
    [*] --> draft : Start Application
    draft --> submitted : User approves
    draft --> withdrawn : User cancels
    submitted --> interviewing : Company responds
    submitted --> rejected : Company rejects
    submitted --> withdrawn : User withdraws
    state interviewing {
        [*] --> phone_screen
        phone_screen --> on_site
        phone_screen --> technical
        on_site --> final_round
        technical --> final_round
    }
    interviewing --> offer : Offer extended
    interviewing --> rejected : Rejected
    interviewing --> withdrawn : Withdrawn
    offer --> accepted : Accept
    offer --> declined : Decline
    offer --> withdrawn : Withdrawn
    accepted --> [*]
    declined --> [*]
    rejected --> [*]
    withdrawn --> [*]
```

**Transition rules**: `draft` -> `submitted|withdrawn`. `submitted` -> `interviewing|rejected|withdrawn`. `interviewing` -> `offer|rejected|withdrawn`. `offer` -> `accepted|declined|withdrawn`. Terminal states: `accepted`, `declined`, `rejected`, `withdrawn`.

**Interviewing sub-statuses** (`phone_screen`, `on_site`, `technical`, `final_round`) are stored in `metadata` JSON column. They affect UI display but not state machine transitions.

**Validation**: a `validTransitions` map defines allowed target states per source state. Invalid transitions return `ErrValidation`.

**Audit events** written to `application_events`: `application_id`, `event_type` (created/submitted/status_changed/note_added), `old_status`, `new_status`, `metadata` (sub_status, hashed IP), `created_at`.

---

## 6. Application Pipeline

```mermaid
sequenceDiagram
    actor User
    participant FE as Frontend
    participant API as Backend API
    participant Redis
    participant PG as Postgres
    participant AI as LLM Provider

    User->>FE: Click "Start Application"
    FE->>API: POST /v1/applications {job_id, resume_id?}
    API->>Redis: Check daily limit
    alt Limit Reached
        API-->>FE: 429 {limit_exceeded, resets_at}
        FE-->>User: Daily limit screen + countdown
    end
    API->>PG: Check duplicate (UNIQUE user_id + job_id)
    API->>PG: Get profile + resume
    API->>PG: INSERT application (status: draft)
    API->>PG: INSERT audit: "created"
    API-->>FE: 201 {application, cover_letter: null}
    FE-->>User: "Generating cover letter..."
    API->>AI: Generate cover letter (job + profile + resume)
    AI-->>API: cover letter text
    API->>PG: UPDATE cover_letter
    FE->>API: GET /v1/applications/{id} (poll)
    API-->>FE: {application, cover_letter: "..."}
    FE-->>User: Editable cover letter
    User->>FE: Edit + click "Submit"
    FE->>API: POST /v1/applications/{id}/submit
    API->>PG: Validate status == draft, UPDATE to submitted
    API->>Redis: INCR daily counter
    API->>PG: INCR resume.usage_count + audit: "submitted"
    API-->>FE: 200 {status: submitted}
    FE-->>User: Confirmation + next steps
```

**Daily limit**: Redis counter `daily_limit:{user_id}:{date}` (TTL 24h). Incremented on **submit** (not draft creation) so abandoned drafts do not consume allocation. `GET /v1/users/me/daily-limit` returns `{remaining, limit, resets_at}`.

**Race condition prevention**: The check-and-increment uses a single Redis `INCR` call. If the resulting count exceeds the limit, the submit is rejected and the counter is decremented (`DECR`). This avoids the TOCTOU race where two concurrent submits both pass the check but exceed the limit. On Redis failure, the daily limit falls back to `ApplicationStore.CountByUserAndDate()` — a Postgres `SELECT COUNT(*)` within the same transaction as the submit, ensuring consistency.

---

## 7. Dependency Injection

Services constructed at startup in `main.go`. No service locator, no globals, no DI container.

```go
// Interface in domain package
type JobStore interface {
    GetByID(ctx context.Context, id string) (*Job, error)
    List(ctx context.Context, query JobFeedQuery) ([]Job, PageInfo, error)
    Upsert(ctx context.Context, job *Job) error
}

// Constructor accepts interfaces, returns concrete
type JobService struct {
    store JobStore
    cache Cache
}

func NewJobService(store JobStore, cache Cache) *JobService {
    return &JobService{store: store, cache: cache}
}
```

**Wiring in `main.go`** follows a strict order — each layer depends only on the layer above:

```go
// 1. Infrastructure
pgPool := postgres.NewPool(cfg.DatabaseURL)
redisClient := redis.NewClient(cfg.RedisURL)
r2Client := storage.NewR2(cfg.R2Endpoint, cfg.R2AccessKey, cfg.R2SecretKey, cfg.R2Bucket)
aiRouter := ai.NewRouter(cfg.AnthropicKey, cfg.OpenAIKey)

// 2. Stores (implement domain interfaces)
jobStore := postgres.NewJobStore(pgPool)
appStore := postgres.NewApplicationStore(pgPool)
cache := redis.NewCache(redisClient)

// 3. Domain services (receive only what they need)
matchEngine := matching.NewEngine(matchStore, userStore, jobStore)
jobSvc := job.NewService(jobStore, cache)
appSvc := application.NewService(appStore, aiRouter, matchEngine, cache)

// 4. Router + workers
r := chi.NewRouter()
// ... middleware, routes, handler registration
sched := worker.NewScheduler()
sched.Register("ingest", "0 */6 * * *", worker.NewIngestJob(...))
```

Benefits: (1) testability via interface mocks, (2) explicit dependencies visible in constructors, (3) compiler-enforced — adding a dependency requires updating the constructor.

---

## 8. Error Handling

### 8.1 Typed Domain Errors

Centralized in `internal/errs/`. Services return typed errors; handlers translate to HTTP.

| Error Type | Code | HTTP | When |
|------------|------|------|------|
| `ErrNotFound` | `not_found` | 404 | Resource does not exist |
| `ErrValidation` | `validation` | 400 | Invalid input, missing fields |
| `ErrForbidden` | `forbidden` | 403 | Accessing another user's resource |
| `ErrConflict` | `conflict` | 409 | Duplicate application to same job |
| `ErrLimitExceeded` | `limit_exceeded` | 429 | Daily limit or rate limit |
| `ErrUnavailable` | `unavailable` | 503 | External service down |
| `ErrTimeout` | `timeout` | 504 | Request exceeded deadline (middleware-enforced) |

### 8.2 Error Propagation

Errors gain context at each layer via `fmt.Errorf` with `%w` wrapping:

```
Store:   errs.NewNotFound("job %s", id)                    -- typed error
Service: fmt.Errorf("job.Service.GetJob: %w", err)         -- adds context
Handler: errors.As(err, &domainErr) → writeJSON(w, status) -- translates to HTTP
```

The handler's `writeError` method uses `errors.As()` to inspect the error chain. If no typed error is found, it falls back to 500 Internal Server Error.

### 8.3 Response JSON

```json
{
  "error": {
    "code": "limit_exceeded",
    "message": "Daily application limit reached",
    "request_id": "550e8400-e29b-41d4-a716-446655440000",
    "details": { "limit": 2, "resets_at": "2026-02-23T00:00:00Z" }
  }
}
```

### 8.4 Log Levels

| Status | Level | Fields |
|--------|-------|--------|
| 4xx | WARN | request_id, user_id, path, error code |
| 5xx | ERROR | + stack trace, input params (PII redacted) |
| Panic | ERROR + Sentry | Full stack trace, captured by Recovery middleware |

---

## 9. Health Checks

| Endpoint | Type | Checks | Returns |
|----------|------|--------|---------|
| `GET /healthz` | Liveness | None (process alive?) | Always 200 `{"ok":true,"version":"..."}` |
| `GET /readyz` | Readiness | Postgres ping (2s), Redis ping (2s), shutdown flag | 200 or 503 with per-check status |

Readiness response when healthy:
```json
{ "status": "ready", "checks": { "postgres": "ok", "redis": "ok" } }
```

Readiness response when degraded or shutting down:
```json
{ "status": "not_ready", "checks": { "postgres": "ok", "redis": "failed" } }
```

Fly.io uses `/healthz` for restart decisions and `/readyz` for traffic routing. During shutdown, `/readyz` returns 503 immediately so the load balancer drains before HTTP server stops.

**Worker health**: Background workers (cron scheduler, ingestion) are not exposed via health endpoints since they run in the same process. Worker liveness is monitored via structured logs (`ingestion_run_complete`, `digest_job_complete`). If no worker log appears within 2x the expected schedule interval, the alerting threshold triggers. Future: add a `GET /readyz` check for "last successful worker run within expected window".

---

## 10. Configuration

Env vars only. `config.Load()` validates all required vars at startup — lists all missing (not just the first).

| Variable | Required | Description |
|----------|----------|-------------|
| `DATABASE_URL` | Yes | Postgres connection string |
| `REDIS_URL` | Yes | Redis/Upstash connection string |
| `JWT_SECRET` | Yes | HS256 signing key for JWTs (Go issues and validates) |
| `EMAIL_ENCRYPTION_KEY` | Yes | AES-256 key for email encryption (32 bytes, hex-encoded) |
| `RESEND_API_KEY` | Yes | Resend API key for magic link emails |
| `R2_ENDPOINT` | Yes | Cloudflare R2 endpoint |
| `R2_ACCESS_KEY` | Yes | R2 access key |
| `R2_SECRET_KEY` | Yes | R2 secret key |
| `R2_BUCKET` | Yes | R2 bucket name |
| `ANTHROPIC_API_KEY` | Yes | Claude API key |
| `OPENAI_API_KEY` | Yes | OpenAI API key |
| `RESEND_API_KEY` | Yes | Resend email API key |
| `FRONTEND_URL` | Yes | Frontend origin for CORS |
| `ENVIRONMENT` | No | `development` / `staging` / `production` (default: `development`) |
| `LOG_LEVEL` | No | `debug` / `info` / `warn` / `error` (default: `info`) |
| `PORT` | No | HTTP port (default: `8080`) |
| `SHUTDOWN_TIMEOUT` | No | Graceful shutdown seconds (default: `30`) |

Additional env vars for subsystems are documented in their respective design docs: [ingestion.md](ingestion.md#15-configuration) (pipeline + source config), [ai-integration.md](ai-integration.md#12-configuration) (AI provider config).

---

## 11. Testing Strategy

| Layer | What | How | Needs |
|-------|------|-----|-------|
| Unit | Service logic, state machine, matching | Table-driven tests, mocked store interfaces | Nothing |
| Integration | Handlers, middleware, request/response | `httptest.NewServer` with real router, mocked services | Nothing |
| Database | SQL queries, migrations, constraints | `testcontainers-go` with real Postgres | Docker |
| AI | Prompt rendering, response parsing | Template tests with fixture inputs | Nothing |

**Patterns**: Interface mocking (services accept interfaces -> tests inject doubles). Factory functions in `internal/testutil/` for test data (`NewJob()`, `NewUser()`, `NewApplication()` with functional options).

**Coverage targets**: Domain services >80%, handlers >60%, stores >70%, middleware >60%.

```bash
go test -count=1 -shuffle=on -short ./backend/...  # skip DB tests
go test -count=1 -shuffle=on ./backend/...          # all (needs Docker)
go test -count=1 -run TestName ./backend/internal/domain/application/...
```

---

## 12. Key Dependencies

| Package | Purpose |
|---------|---------|
| `pgx/v5` | Postgres driver + connection pooling |
| `golang-migrate` | Versioned SQL migrations |
| `go-chi/chi` v5 | HTTP router + middleware |
| `rs/cors` | CORS middleware |
| `golang-jwt/jwt` | JWT validation |
| `aws/aws-sdk-go-v2` | S3-compatible client (Cloudflare R2) |
| `resend/resend-go` | Transactional email |
| `anthropics/anthropic-sdk-go` | Claude API |
| `sashabaranov/go-openai` | OpenAI API |
| `robfig/cron` | Background worker scheduling |
| `slog` (stdlib) | Structured JSON logging |
| `testcontainers-go` | Ephemeral Postgres for DB tests |

---

## 13. Integration Points

```mermaid
flowchart LR
    FE[Frontend] -->|HTTP/JSON| API[Backend API]
    EXT[Extension v1.1] -->|HTTP/JSON| API
    API --> PG[(Postgres)] & RD[(Redis)] & R2[(R2)]
    API --> AI[LLM Providers] & EM[Resend]
    CRON[Workers] --> SRC[ATS Sources] & EM
    style API fill:#e1f5fe
    style CRON fill:#f3e5f5
```

| Integration | Direction | Protocol | Notes |
|-------------|-----------|----------|-------|
| Frontend / Extension | Inbound | HTTP/JSON | All state changes via REST API |
| AI Integration | Outbound | HTTPS | Cover letters, resume parsing, match explanations |
| Postgres | Outbound | TCP (pgx) | Primary persistence, ACID transactions |
| Redis | Outbound | TCP | Rate limits, daily counters, cache |
| R2 | Outbound | HTTPS (S3) | Resume PDFs, presigned URLs |
| Resend | Outbound | HTTPS | Welcome, digest, recap, match notifications |
| ATS Sources | Outbound | HTTPS | Job ingestion (Greenhouse, Lever, Ashby, RemoteOK) |
| Matching Engine | Internal | Function call | Triggered by profile updates + new job ingestion |

---

## 14. Email Notification System

The `notification.Service` dispatches email notifications via Resend. All emails use embedded Go HTML templates (`internal/email/templates/`).

### 14.1 Email Types

| Email | Trigger | Content | Schedule |
|-------|---------|---------|----------|
| **Magic link** | Auth sign-in | Login link sent via Go backend + Resend | On demand |
| **Welcome** | After onboarding complete | Welcome message, quick tips, what to expect | On demand |
| **New match alerts** | After ingestion, if user has matches >= 85% | Top new high-score matches (max 5 per email) | After each ingestion |
| **Daily digest** | Cron worker: daily at 8am UTC | New matches, pending drafts count, status updates summary | `0 8 * * *` |
| **Weekly recap** | Cron worker: Monday at 8am UTC | Applications submitted, currently interviewing, new matches this week, market insights | `0 8 * * 1` |

### 14.2 Daily Digest Content

- **New matches section**: Top 3 new matches with company, title, location, and match percentage
- **Drafts pending**: Count of draft applications awaiting review
- **Weekly summary stats**: Applications submitted, currently interviewing, new matches this week
- **CTA**: "Open Apply" button linking to dashboard
- **Footer**: Unsubscribe link + manage preferences link

### 14.3 Notification Preferences

Users control three independent toggles in Settings (stored in `users.notification_prefs` JSONB):

| Preference | Default | Description |
|-----------|---------|-------------|
| `daily_digest` | true | Summary of new matches and application updates |
| `new_matches` | true | Email when a job scores >= 85% match |
| `weekly_recap` | true | Application stats and market insights |

Workers query each user's preferences before sending. Unsubscribe links in every email update the preference directly.

### 14.4 Worker Scheduling

| Worker | Cron | Description |
|--------|------|-------------|
| `digest_job.go` | `0 8 * * *` | Daily digest at 8am UTC |
| `recap_job.go` | `0 8 * * 1` | Weekly recap every Monday 8am UTC |
| New match alerts | Post-ingestion | Triggered by ingestion worker after match recomputation |

### 14.5 Implementation Notes

- Templates are embedded via Go `embed.FS` in `internal/email/templates/`
- Resend free tier: 3,000 emails/month (sufficient for 50-200 users)
- New match alerts are guarded: user must have `notification_prefs.new_matches = true`, must not have been previously notified for this job, max 5 new-match emails per user per day
- Welcome email sent via the onboarding completion handler, not a background worker

---

## Open Questions

- **WebSocket vs polling** for AI generation status? Polling is simpler but adds latency.
- **Worker failure handling**: exponential backoff retry or dead-letter table for manual inspection?
- **Cache invalidation**: proactive invalidation on job update or TTL expiry?
