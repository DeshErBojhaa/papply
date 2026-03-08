# Apply — System Architecture Overview

**Version**: 2.1
**Date**: 2026-02-22
**Status**: draft

---

### Review Changelog (v2.1)

> Architecture review performed by Claude subagents. Each finding was validated before applying.

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | `SVC <--> WRK` in system diagram implies bidirectional, but workers are dispatched by services (one-way) | Changed to `SVC --> WRK` |
| 2 | JWT rotation / secret rollover not mentioned in auth section | Added JWT rotation note to Section 7.1 |
| 3 | Rate limiting fail-open behavior on Redis failure not documented | Added fail-open note to Section 7.3 |
| 4 | `NX --> UP` line in deployment diagram implies frontend talks to Redis directly (it doesn't in production) | Removed misleading line, added cold-start caveat |
| 5 | Resend cost listed as $0 but 50-200 users sending digests + match alerts may exceed 3K/mo free tier | Updated to ~$0-20 with note on tier boundary |
| 6 | AI cost estimate ($45) misaligned with ai-integration.md ($25) | Reconciled to ~$25-50 range with note |
| 7 | Match recomputation "~1us per pair" and "~1 second for 1M" is 50x too optimistic vs matching.md (~50us) | Fixed to ~50us per pair, ~12s batched for full recompute |
| 8 | Circuit breaker description incomplete — missing per-provider scope and half-open behavior | Expanded circuit breaker description |
| 9 | Job Ingestion subsystem description doesn't mention LinkedIn/Indeed are v1.1+ scope | Added v1.1+ note for LinkedIn/Indeed |

This is the root architecture document. It ties together all subsystem designs and provides the high-level view of how the system works. For deep dives, follow the links in the [Subsystem Architecture Index](#6-subsystem-architecture-index).

---

## 1. Introduction

Apply is an AI-powered job application assistant with a human-in-the-loop workflow. It discovers jobs from ATS platforms, matches them against a user's profile using structured scoring, generates cover letters via LLM, and tracks application status — all while keeping the user in full control of every submission.

**Target audience**: Small community of 50-200 users (job seekers in tech).

**Core principles**:
- **Compliance-first**: Source allowlisting, robots.txt respect, audit trails, explicit user consent at every step.
- **Human-in-the-loop**: The system prepares; the user decides. No automated submission ever.
- **AI-assisted, not AI-dependent**: AI features (cover letters, matching explanations, resume parsing) degrade gracefully when providers are unavailable.

**MVP scope**: Web application only. Browser extension for ATS form autofill ships in v1.1.

---

## 2. Decision Summary

All product and technical decisions made during discovery, for quick reference.

| Decision | Choice |
|----------|--------|
| Target audience | Small community (50-200 users) |
| MVP scope | Web app only; browser extension in v1.1 |
| Timeline | No hard deadline, quality over speed |
| LLM provider | Multi-provider (Anthropic + OpenAI), abstracted behind interface |
| Matching strategy | Structured rules for v1; add vector similarity later |
| Frontend | Next.js 14+ (App Router) + shadcn/ui + Tailwind |
| Deployment | Fly.io (Go API, Frankfurt), Vercel (frontend), Neon (Postgres), Upstash (Redis) |
| GDPR | Light touch: encrypt PII, support data deletion |
| Auth | Go backend JWT in HttpOnly cookie (magic link via Resend + optional Google/GitHub OAuth) |
| File storage | Cloudflare R2 (S3-compatible, zero egress fees) |
| Monetization | Deferred — everyone gets free tier (2 apps/day) in v1 |
| Cost strategy | All infrastructure on free tiers; only LLM API costs (~$40/mo) |
| User-submitted URLs | Design interface now, implement in v1.1 |
| Notifications | Email (new matches + daily digest + weekly recap) + in-app toasts |
| Matching explainability | Show relevance score + match reasons with 7 weighted signals |
| Resume model | Single primary resume per application, changeable per application |
| Resume parsing | AI-powered multi-stage: upload -> text extract -> skill extraction -> profile suggestions |
| Cover letter editing | Light edit (plain textarea) with regenerate + copy actions |
| Onboarding approach | Hybrid: questionnaire (4 steps) + resume upload with AI parsing + AI follow-up (skippable) + completion celebration screen |
| HTTP router | go-chi/chi v5 (middleware chaining, route groups) |
| Application statuses | draft -> submitted -> interviewing (phone_screen, on_site) -> rejected / offer -> accepted / declined / withdrawn |
| Application notes | Timestamped user notes per application with timeline view |
| Saved jobs | Bookmark system with dedicated filter tab on job feed |
| Data stores | Postgres (primary) + Redis (cache, queues, rate limits) |
| Repo structure | Monorepo (Go backend + Next.js frontend) |
| Architecture boundary | Go API (separate process) + Next.js frontend (separate process) |
| Employment types | full_time, contract, part_time, freelance, any |
| Daily limit UX | Dedicated screen with countdown timer, actionable alternatives |
| Error pages | Friendly 404 with navigation recovery |
| Delete account | Type-to-confirm destructive action pattern |
| Toast notifications | Bottom-right desktop, bottom-center mobile, 4s auto-dismiss, optional undo |

---

## 3. Architecture Principles

These principles guide every design decision:

1. **Monolith-first.** Single Go binary serves API + workers. Extract services only when there's a proven scaling bottleneck.

2. **Interface-driven.** Every external dependency (LLM, storage, email, sources) is behind a Go interface. Swap implementations without touching business logic.

3. **Human-in-the-loop.** No automated submission. Every application requires explicit user approval. The system prepares; the user decides.

4. **Compliance-first.** Source allowlisting, audit trails, robots.txt respect. No gray-area scraping.

5. **Offline-safe AI.** AI features (cover letters, matching explanations, resume parsing) degrade gracefully — if the LLM is down, the user can still browse jobs, save them, and apply manually.

6. **Idempotent operations.** Job ingestion uses upsert. Workers are stateless and re-runnable. No side effects from retries.

7. **Progressive enhancement.** Start with structured matching rules, plain text editing, email notifications. Layer on vector search, rich editing, real-time updates later.

8. **Graceful degradation.** Every screen has three states: loading (skeleton shimmer), empty (helpful guidance), and error (recovery actions). No dead ends.

9. **Non-blocking UX.** Long-running operations (AI generation, resume parsing, match computation) show progress states and let users continue interacting with other parts of the app.

---

## 4. System Architecture Diagram

```mermaid
flowchart TD
    subgraph Users
        U[Users - Browser / Mobile]
    end

    subgraph Frontend
        FE["Next.js Frontend\n(App Router + SSR)\n22 screens"]
        EXT["Browser Extension\n(Chrome MV3, v1.1)"]
    end

    subgraph Backend["Go Backend (single binary)"]
        API["REST API\n(go-chi/chi v5)"]
        MW["Middleware Stack\nRecovery | ReqID | Logger\nCORS | Rate Limit | Auth"]
        SVC["Domain Services\nUser | Job | Resume | Application\nMatching | Notification | Compliance"]
        WRK["Background Workers\n(goroutine-based)"]
    end

    subgraph DataStores["Data Stores"]
        PG["PostgreSQL\nCore entities, audit trail\nmatch scores, saved jobs"]
        RD["Redis\nCache, queues\nrate limits, daily limits"]
        R2["Cloudflare R2\nResumes, cover letters\ndata exports"]
    end

    subgraph External["External Services"]
        ANTH["Anthropic API\n(Claude Sonnet/Haiku)"]
        OAI["OpenAI API\n(GPT-4o-mini)"]
        RSND["Resend\n(transactional email)"]
        ATS["ATS APIs\nGreenhouse | Lever\nAshby | RemoteOK"]
    end

    U --> FE
    U --> EXT
    FE -- "HTTPS / REST+JSON" --> API
    EXT -- "HTTPS / REST+JSON" --> API
    API --> MW --> SVC
    SVC --> WRK
    SVC --> PG
    SVC --> RD
    SVC --> R2
    WRK --> ANTH
    WRK --> OAI
    WRK --> RSND
    WRK --> ATS
```

---

## 5. Key Data Flow Diagrams

### 5.1 User Onboarding

```mermaid
sequenceDiagram
    actor User
    participant FE as Next.js Frontend
    participant API as Go Backend
    participant DB as PostgreSQL
    participant R2 as Cloudflare R2
    participant AI as AI Provider

    User->>FE: Visit landing page
    User->>FE: Click "Start Free"
    FE->>API: POST /v1/auth/magic-link {email}
    API->>User: Send magic link via Resend
    User->>API: Click magic link (GET /v1/auth/callback/magic-link?token=xxx)
    API->>DB: JIT user creation (onboarded: false)
    API-->>User: Set-Cookie: apply_session=JWT + redirect to /onboarding

    Note over FE: Onboarding Wizard (4 steps)
    User->>FE: Step 1 - Basic info (name, region, seniority)
    FE->>API: PUT /v1/users/me
    User->>FE: Step 2 - Target roles
    FE->>API: PUT /v1/users/me
    User->>FE: Step 3 - Skills & preferences
    FE->>API: PUT /v1/users/me
    User->>FE: Step 4 - Resume upload (PDF/DOCX)
    FE->>API: POST /v1/resumes (multipart)
    API->>R2: Upload file
    API->>API: Extract text from PDF/DOCX
    API-->>FE: Resume created (parse_status: parsing)

    API->>AI: Parse resume (skills, experience)
    AI-->>API: Extracted skills + experience years
    API->>DB: Update resume (parse_status: complete)
    FE->>API: Poll GET /v1/resumes/{id}/parse-status

    Note over FE: Step 5 - AI Profile Review (optional)
    FE->>API: Get profile suggestions
    API->>AI: Compare resume vs questionnaire
    AI-->>API: Suggestions (missing skills, role updates)
    User->>FE: Accept/reject suggestions
    FE->>API: PUT /v1/users/me (apply accepted)

    User->>FE: Complete onboarding
    FE->>API: POST /v1/users/me/onboarding
    API->>DB: Set onboarded: true
    API->>API: Trigger match computation
    FE->>User: Celebration screen -> Dashboard
```

### 5.2 Job Discovery to Application

```mermaid
sequenceDiagram
    actor User
    participant FE as Next.js Frontend
    participant API as Go Backend
    participant DB as PostgreSQL
    participant RD as Redis
    participant AI as AI Provider

    User->>FE: Browse job feed (filtered, scored)
    FE->>API: GET /v1/jobs?sort=relevance&min_score=0.8
    API->>RD: Check feed cache
    API->>DB: Query jobs + match_scores
    API-->>FE: Job list with score badges

    User->>FE: Click job card
    FE->>API: GET /v1/jobs/{id}
    FE->>API: GET /v1/jobs/{id}/match
    API-->>FE: Job detail + 7-signal match breakdown

    User->>FE: Click "Start Application"
    FE->>API: POST /v1/applications { job_id }
    API->>RD: Check daily limit counter
    alt Limit reached
        API-->>FE: 429 with resets_at
        FE->>User: Daily limit screen (countdown)
    else Limit OK
        API->>DB: Create application (status: draft)
        API-->>FE: Application created

        Note over FE: Generating state
        API->>AI: Generate cover letter (job + profile + resume)
        AI-->>API: Cover letter text
        API->>DB: Update application (cover_letter)
        FE->>API: Poll for cover letter

        Note over FE: Review state
        User->>FE: Edit cover letter, review
        FE->>API: PATCH /v1/applications/{id}
        User->>FE: Click "Submit Application"
        FE->>API: POST /v1/applications/{id}/submit
        API->>DB: Transition draft -> submitted
        API->>RD: Increment daily counter
        API-->>FE: Submitted
        FE->>User: Confirmation screen + next steps
    end
```

### 5.3 Job Ingestion Pipeline

```mermaid
sequenceDiagram
    participant Cron as Cron Scheduler (4x/day)
    participant Gate as Compliance Gate
    participant Pool as Worker Pool (4 concurrent)
    participant ATS as ATS Sources
    participant Enrich as Enrichment Pipeline
    participant AI as AI Provider
    participant DB as PostgreSQL
    participant Match as Match Engine
    participant Email as Notification Service

    Cron->>Gate: Trigger ingestion run
    Gate->>Gate: Check source allowlist

    loop For each allowed source
        Gate->>Pool: Dispatch source fetch
        Pool->>ATS: Fetch jobs (Greenhouse/Lever/Ashby/RemoteOK)
        ATS-->>Pool: Raw job data
    end

    Pool->>Enrich: Raw jobs batch
    Enrich->>AI: Extract required phrases
    AI-->>Enrich: Structured phrases
    Enrich->>Enrich: Salary parse, remote inference
    Enrich->>Enrich: Seniority inference
    Enrich->>Enrich: Requirements vs nice-to-haves split
    Enrich->>Enrich: Dedup fingerprint check

    Enrich->>DB: Batch upsert (100/transaction)

    DB->>Match: New jobs inserted
    Match->>DB: Load all user profiles
    loop For each user x new job
        Match->>Match: Compute 7-signal score
    end
    Match->>DB: Batch upsert match_scores

    Match->>Email: Users with matches >= 85%
    Email->>Email: Send new match alert emails
```

---

## 6. Subsystem Architecture Index

Each subsystem has a dedicated design document with full detail. This table provides orientation.

| Subsystem | Document | Description |
|-----------|----------|-------------|
| Backend Core | [backend/architecture.md](backend/architecture.md) | Go service architecture: single binary, middleware stack, domain services, application state machine, graceful shutdown. |
| Data Layer | [backend/data-model.md](backend/data-model.md) | PostgreSQL schema, Redis integration, Cloudflare R2 file storage, migrations, connection pooling, backup strategy. |
| API Design | [backend/api.md](backend/api.md) | REST API endpoints, authentication flow, pagination, error format, rate limiting, versioning. |
| Job Ingestion | [backend/ingestion.md](backend/ingestion.md) | Cron-based pipeline: ATS source connectors (Greenhouse, Lever, Ashby, RemoteOK in v1; LinkedIn, Indeed targeted for v1.1+), compliance gate, AI enrichment, dedup, batch upsert. |
| Matching Engine | [backend/matching.md](backend/matching.md) | 7-signal structured scoring, rule weights, caching, incremental recomputation, performance analysis. |
| AI Integration | [backend/ai-integration.md](backend/ai-integration.md) | Multi-provider LLM layer: Anthropic + OpenAI, task routing, prompt management, resume parsing, cost control. |
| Frontend | [frontend/architecture.md](frontend/architecture.md) | Next.js 14+ App Router, 22 screens, TanStack Query, UI flows, state management, toast system. |
| Browser Extension | [frontend/extension.md](frontend/extension.md) | Chrome MV3 extension (v1.1): ATS detection, form autofill, review panel, human approval. |

---

## 7. Cross-Cutting Concerns

### 7.1 Authentication & Authorization

```mermaid
sequenceDiagram
    actor User
    participant Browser
    participant NextJS as Next.js
    participant GoAPI as Go Backend
    participant Resend

    User->>NextJS: Enter email on /auth/signin
    NextJS->>GoAPI: POST /v1/auth/magic-link {email}
    GoAPI->>Resend: Send magic link email
    Resend-->>User: Email with callback link

    User->>Browser: Click magic link
    Browser->>GoAPI: GET /v1/auth/callback/magic-link?token=xxx
    GoAPI->>GoAPI: Verify token, find/create user, mint JWT
    Note over GoAPI: JWT: { sub: user_id, email, onboarded, iat, exp }
    GoAPI-->>Browser: Set-Cookie: apply_session=JWT + 302 redirect

    Browser->>GoAPI: API request (apply_session cookie sent automatically)
    GoAPI->>GoAPI: Read cookie → Validate JWT (HS256) → Extract user_id

    alt Non-onboarded user accessing restricted endpoint
        GoAPI->>GoAPI: OnboardingGate middleware → 403 forbidden
    end

    GoAPI-->>Browser: Response with user data
```

- **JWT strategy**: Stateless, symmetric HS256 signing. Go is both the issuer and validator — no cross-service trust boundary.
- **Cookie**: `apply_session` — `HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=86400`. Browser sends it automatically — frontend has zero token handling.
- **JWT rotation**: Secret rotation uses dual-key validation — accept both old and new secrets during a 24h transition window, then retire the old secret.
- **JIT provisioning**: Users are created during the auth flow itself (magic link callback, OAuth callback). Not on first API call.
- **Authorization**: Non-onboarded users restricted to onboarding endpoints via `OnboardingGate` middleware. All resource access is user-scoped.
- **OAuth**: Optional Google/GitHub. Go handles OAuth callbacks, exchanges the code, finds/creates the user, and mints the JWT — same flow as magic link.

### 7.2 Observability

| Layer | Tool | What It Covers |
|-------|------|----------------|
| Logging | Go `slog` (structured JSON) | Every request: method, path, status, duration, user_id, request_id |
| Error tracking | Sentry (free tier) | Frontend: unhandled exceptions, component errors. Backend: panics, critical service errors. |
| Infrastructure metrics | Fly.io built-in (backend) + Vercel Analytics (frontend) | CPU, memory, request count, response times, Web Vitals |
| Business metrics | Postgres tables | Daily application count, AI generation count, ingestion success/failure, match computation duration |

**Alerting thresholds** (to be configured):
- AI provider failure rate > 10% over 5 minutes
- Job ingestion failure for any source > 2 consecutive runs
- API error rate (5xx) > 5% over 10 minutes
- Match computation duration > 60 seconds per user

### 7.3 Security & GDPR

**Security measures**:
- TLS everywhere (Fly.io for API, Vercel for frontend, Neon for DB connections)
- Postgres column-level encryption for email; R2 server-side encryption
- Parameterized queries via pgx (no string interpolation)
- Next.js default escaping + CSP headers for XSS prevention
- SameSite cookies + CORS for CSRF protection
- Redis-backed rate limiting: per-user (100 req/min) + per-IP (30 req/min unauthenticated). **Fail-open on Redis failure**: if Redis is unreachable, requests are allowed through with a WARN log. Availability over strict enforcement at this scale. See [backend/architecture.md](backend/architecture.md#31-rate-limiting) for details.
- JWT validation on every authenticated request
- File upload validation: PDF/DOCX only, 5MB max, SHA-256 hash for integrity

**GDPR (light touch)**:
- **Consent**: Terms acceptance during sign-in, recorded in users table
- **Data access**: `POST /v1/users/me/export` generates JSON with all user data, stored in R2, download link emailed
- **Data deletion**: `DELETE /v1/users/me` with type-to-confirm UI pattern
- **Data minimization**: Only collect what's needed for matching and applications
- **Encryption**: PII encrypted at rest, TLS in transit
- **Retention**: Expired jobs marked inactive after 90 days, deleted after 180 days

**Account deletion cascade**:
1. Delete R2 files: `resumes/{user_id}/**`, `generated/{user_id}/**`, `exports/{user_id}/**`
2. Delete Redis keys: `daily_limit:{user_id}:*`, `feed_cache:{user_id}:*`, `rate_limit:{user_id}:*`, `parse_status:{resume_id}` (for each resume). AI cache keys (`ai_cache:{input_hash}`) are content-addressed and expire via 24h TTL -- no per-user prefix to delete.
3. Database cascade: `ON DELETE CASCADE` handles all FK references (resumes, applications, notes, events, saved_jobs, match_scores)
4. Delete user row
5. Log to audit_log (anonymized): action `account_deleted`, no user_id retained
6. Send confirmation email, then delete email record

### 7.4 Deployment Architecture

```mermaid
flowchart TD
    subgraph Vercel["Vercel"]
        NX["Next.js Frontend\n(edge CDN, SSR)\nPreview deploys on PRs"]
    end

    subgraph FlyIO["Fly.io (Frankfurt)"]
        GO["Go Backend\n(free shared VM, 256MB)\nAPI + Workers"]
    end

    subgraph DataStores["Data Stores"]
        PG["Neon Postgres\n(Frankfurt, 0.5GB free)\nManaged, PITR, connection pooling"]
        UP["Upstash Redis\n(free tier, 10K cmd/day)"]
        R2["Cloudflare R2\n(10GB, zero egress)"]
    end

    subgraph ExtSvc["External Services"]
        RS["Resend"]
        AN["Anthropic API"]
        OA["OpenAI API"]
    end

    NX -- "HTTPS" --> GO
    GO --> PG
    GO --> UP
    GO --> R2
    GO --> RS
    GO --> AN
    GO --> OA
```

**CI/CD Pipeline**:

```mermaid
flowchart LR
    PR["Pull Request"] --> CI["CI (GitHub Actions)\nlint + test + build"]
    CI --> MRG["Merge to main"]
    MRG --> BLD["Docker Build\n(multi-stage)"]
    BLD --> FLY["Deploy backend\nto Fly.io"]
    MRG --> VCL["Deploy frontend\nto Vercel\n(auto on push)"]
```

- **CI** (`ci.yml`): On PR -- golangci-lint + ESLint, Go tests + Jest, build both binaries
- **Deploy backend** (`deploy.yml`): On merge to main -- build Docker image, deploy to Fly.io
- **Deploy frontend**: Vercel GitHub integration -- auto-deploy on push to main, preview deploys on PRs
- **Cold-start caveat**: Fly.io free-tier shared VMs may be stopped after inactivity. First request after idle incurs ~2-5s cold start. The Go backend keeps 2 warm Postgres connections (`MinConns: 2`) to mitigate DB cold-connect latency. Neon has scale-to-zero with ~100ms wake time. Consider Fly.io `auto_stop_machines = false` if cold starts impact UX.

### 7.5 Cost Analysis

Estimated monthly cost at 50-200 users:

| Service | Tier | Est. Cost |
|---------|------|-----------|
| Fly.io Go backend | Free shared VM (256MB, Frankfurt) | $0* |
| Vercel frontend | Free (Hobby tier, 100GB bandwidth, edge CDN) | $0** |
| Neon Postgres | Free (0.5GB storage, 190 compute hrs, Frankfurt) | $0 |
| Upstash Redis | Free (256MB, 10K commands/day) | $0 |
| Cloudflare R2 | Free (10GB, zero egress) | $0 |
| Resend | Free (3K emails/mo, 100/day) | ~$0-20 |
| Anthropic API | Cover letters, resume parsing, match explanations, profile suggestions | ~$20 |
| OpenAI API | Insights + phrase extraction (GPT-4o-mini) | ~$5 |
| **Total** | | **~$25-45/mo** |

> \* Fly free tier may be legacy-only for new orgs. Budget ~$5-10/mo if unavailable.
> \*\* Vercel Hobby is non-commercial. Credit monetization likely requires Pro ($20/mo).
>
> **Resend note**: Free tier is 3K emails/mo. With 200 users receiving daily digests (6K/mo) + weekly recaps + match alerts, the free tier may be exceeded. Budget ~$20/mo for the Starter plan if growth hits upper range. At 50 users, free tier is sufficient.
>
> **AI cost note**: Estimates reconciled with [ai-integration.md](backend/ai-integration.md#104-cost-estimates) detailed breakdown (~$25/mo at current pricing). Range accounts for usage variance and potential model pricing changes.

---

## 8. Repository Structure

Monorepo with clear separation between Go backend and Next.js frontend.

<details>
<summary>Full monorepo layout (click to expand)</summary>

```
apply/
├── backend/                          # Go backend (API + workers)
│   ├── cmd/
│   │   └── server/                   # Single binary: API + workers
│   │       └── main.go
│   │
│   ├── internal/
│   │   ├── config/                   # Environment config parsing
│   │   ├── middleware/               # Auth, logging, CORS, recovery, rate limit
│   │   ├── handler/                  # HTTP handlers (grouped by domain)
│   │   │   ├── auth.go
│   │   │   ├── users.go
│   │   │   ├── jobs.go
│   │   │   ├── saved_jobs.go
│   │   │   ├── resumes.go
│   │   │   ├── applications.go
│   │   │   ├── notes.go
│   │   │   └── health.go
│   │   │
│   │   ├── domain/                   # Domain models and business logic
│   │   │   ├── user/
│   │   │   ├── job/
│   │   │   ├── savedjob/
│   │   │   ├── resume/
│   │   │   ├── application/          # Entity, state machine, service
│   │   │   ├── note/
│   │   │   ├── matching/             # Scoring engine, rules, explanations
│   │   │   └── notification/
│   │   │
│   │   ├── ai/                       # LLM integration layer
│   │   │   ├── provider.go           # Provider interface
│   │   │   ├── anthropic.go
│   │   │   ├── openai.go
│   │   │   ├── router.go             # Task-based provider routing
│   │   │   ├── resumeparser.go
│   │   │   ├── prompts/              # Embedded prompt templates
│   │   │   └── ai_test.go
│   │   │
│   │   ├── ingest/                   # Job ingestion pipeline
│   │   │   ├── runner.go             # Orchestrator with worker pool
│   │   │   ├── enricher.go
│   │   │   ├── dedup.go
│   │   │   └── sources/              # ATS connectors
│   │   │       ├── source.go
│   │   │       ├── greenhouse.go
│   │   │       ├── lever.go
│   │   │       ├── ashby.go
│   │   │       ├── remoteok.go
│   │   │       └── urlparser.go      # v1.1 stub
│   │   │
│   │   ├── compliance/               # Source allowlist + audit
│   │   ├── store/                    # Data access layer
│   │   │   ├── postgres/             # Postgres (migrations, queries)
│   │   │   └── redis/                # Cache, queue, rate limit
│   │   │
│   │   ├── storage/                  # File storage abstraction (R2)
│   │   ├── email/                    # Email service (Resend)
│   │   ├── worker/                   # Background worker orchestration
│   │   └── errs/                     # Typed domain errors
│   │
│   ├── go.mod
│   ├── go.sum
│   └── Makefile
│
├── frontend/                         # Next.js frontend
│   ├── src/
│   │   ├── app/                      # App Router pages (22 screens)
│   │   ├── components/               # UI components by domain
│   │   │   ├── ui/                   # shadcn/ui (auto-generated)
│   │   │   ├── layout/
│   │   │   ├── landing/
│   │   │   ├── jobs/
│   │   │   ├── applications/
│   │   │   ├── resumes/
│   │   │   ├── onboarding/
│   │   │   └── shared/               # Skeletons, empty states, toasts
│   │   ├── lib/                      # API client, auth, utils
│   │   ├── hooks/                    # TanStack Query hooks per domain
│   │   └── types/
│   │
│   ├── public/
│   ├── next.config.ts
│   ├── tailwind.config.ts
│   ├── package.json
│   └── tsconfig.json
│
├── docs/                             # Architecture & design
├── deploy/                           # Dockerfile + fly.toml (backend) + vercel.json (frontend)
├── .github/workflows/                # CI + deploy pipelines
└── CLAUDE.md
```

</details>

---

## 9. Phased Delivery Plan

11 phases ordered by dependency. Each builds on the previous and produces a testable deliverable.

| Phase | Name | Goal | Key Deliverable |
|-------|------|------|-----------------|
| 1 | Scaffolding | Monorepo + CI/CD + DB | Both services deploy, health endpoint, CI passes |
| 2 | Auth | Magic link auth | User sign up -> landing -> auth -> verified -> JIT user creation |
| 3 | Onboarding (Steps 1-4) | Profile wizard + resume upload | 4-step wizard, resume uploaded to R2, text extracted |
| 4 | Resume AI + Onboarding (Steps 5-6) | AI parsing + profile suggestions | Resume skill extraction, AI profile review, onboarding complete |
| 5 | Job Ingestion + Feed | Ingest from 4 ATS, display feed | Jobs from Greenhouse/Lever/Ashby/RemoteOK, paginated feed with filters |
| 6 | Matching Engine | Scored job feed with explainability | 7-signal match scores, score badges, filter by >= 80%, sort by relevance |
| 7 | Application Pipeline | AI cover letters + submit flow | Draft -> AI generate -> edit -> submit, daily limit enforcement |
| 8 | Saved Jobs + Tracker | Bookmarks, app detail, kanban | Bookmark toggle, application notes/timeline, kanban board |
| 9 | Profile + Settings + Polish | Full user management, edge cases | Profile edit, resume manager, settings, GDPR, empty/error/404 states |
| 10 | Notifications + Hardening | Email notifications, production-ready | Welcome/digest/recap emails, rate limiting, Sentry, security audit |
| 11 | Browser Extension (v1.1) | ATS form autofill | Chrome MV3 extension, ATS detection, autofill with human approval |

Full phase details with scope and technical decisions are in the [source architecture document](../01-discovery/architecture-v2.md#23-phased-delivery-plan).

---

## 10. Gaps Addressed in This Version

The following gaps were identified during design review and have been addressed across subsystem documents:

| Gap | Resolution |
|-----|-----------|
| **Graceful shutdown** | Backend shuts down in order: stop accepting new requests, drain in-flight requests (30s timeout), stop cron scheduler, wait for running workers, close DB + Redis connections. |
| **Redis failure handling** | Redis is non-critical. On failure: rate limiting falls back to in-memory sliding window, feed cache bypassed (queries hit Postgres), daily limit checked against Postgres as fallback. |
| **AI circuit breaker / retry** | **Per-provider** circuit breaker: 5 consecutive failures within 60s opens circuit for 30s. Half-open state allows 1 probe request; 2 consecutive successes close the circuit. Retry with exponential backoff (1s → 2s → 4s, ±500ms jitter, max 3 attempts). When primary provider's circuit is open, requests route immediately to fallback provider (skip primary retries). If both providers fail, return `ErrUnavailable` and degrade gracefully. See [ai-integration.md](backend/ai-integration.md#92-circuit-breaker). |
| **Database backup / recovery** | Neon handles automated backups with point-in-time recovery (PITR). 7-day retention on free tier. Documented restore procedure in runbook. |
| **Liveness vs readiness health checks** | `GET /healthz` (liveness): always 200 if process is running. `GET /readyz` (readiness): checks Postgres + Redis connectivity, returns 503 if either is down. |
| **Match recomputation performance** | For 200 users x 10,000 active jobs: ~2M score computations. Each is pure arithmetic with string comparisons (~50μs per pair). Full recompute: ~100s serial, **~12s batched** (8 goroutines). Incremental (50 new jobs x 200 users = 10K pairs): ~0.5s. See [matching.md](backend/matching.md#10-performance-analysis) for detailed benchmarks. |
| **Testing strategy per subsystem** | Unit tests for domain logic + matching rules. Integration tests with testcontainers for DB layer. HTTP handler tests with httptest. AI tests with mock provider. |
| **Cache invalidation** | Feed cache: invalidated on profile update + new ingestion. Match cache: invalidated on profile update. AI cache: keyed by input hash, no explicit invalidation needed. |
| **Deployment rollback** | Backend: Fly.io supports instant rollback via `fly releases rollback`. Frontend: Vercel supports instant rollback to any previous deployment. Database migrations include down files for reversibility. |
| **Monitoring alerting thresholds** | AI failure rate > 10%, ingestion failure > 2 consecutive runs, API 5xx rate > 5%, match computation > 60s per user. |

---

## Open Questions

> Tracked in [Discovery](../01-discovery/). Resolved via [Spikes](../01-discovery/spikes/) and [ADRs](../02-decisions/).
