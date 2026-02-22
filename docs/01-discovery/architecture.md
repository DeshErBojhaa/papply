# Apply — System Architecture Document

**Version**: 1.0
**Date**: 2026-02-22
**Status**: Design Complete — Ready for Implementation

---

## Table of Contents

1. [Decision Summary](#1-decision-summary)
2. [System Overview](#2-system-overview)
3. [Architecture Principles](#3-architecture-principles)
4. [Repository Structure](#4-repository-structure)
5. [Backend Architecture (Go)](#5-backend-architecture-go)
6. [Frontend Architecture (Next.js)](#6-frontend-architecture-nextjs)
7. [Database Design](#7-database-design)
8. [API Design](#8-api-design)
9. [Authentication & Authorization](#9-authentication--authorization)
10. [AI / LLM Integration](#10-ai--llm-integration)
11. [Job Ingestion Pipeline](#11-job-ingestion-pipeline)
12. [Matching Engine](#12-matching-engine)
13. [Application Pipeline](#13-application-pipeline)
14. [File Storage](#14-file-storage)
15. [Email Notifications](#15-email-notifications)
16. [Deployment & Infrastructure](#16-deployment--infrastructure)
17. [Observability](#17-observability)
18. [Security & GDPR](#18-security--gdpr)
19. [Phased Delivery Plan](#19-phased-delivery-plan)
20. [Extension Architecture (v1.1)](#20-extension-architecture-v11)

---

## 1. Decision Summary

All product and technical decisions made during discovery, for quick reference.

| Decision | Choice |
|----------|--------|
| Target audience | Small community (50–200 users) |
| MVP scope | Web app only; browser extension in v1.1 |
| Timeline | No hard deadline, quality over speed |
| LLM provider | Multi-provider (Anthropic + OpenAI), abstracted behind interface |
| Matching strategy | Structured rules for v1; add vector similarity later |
| Frontend | Next.js 14+ (App Router) + shadcn/ui + Tailwind |
| Deployment | Fly.io free tier (Go API + Postgres + Redis), migrate if costs grow |
| GDPR | Light touch: encrypt PII, support data deletion |
| Auth | NextAuth.js (email magic link + optional Google/GitHub OAuth) |
| File storage | Cloudflare R2 (S3-compatible, zero egress fees) |
| Monetization | Deferred — everyone gets free tier (2 apps/day) in v1 |
| Cost strategy | All infrastructure on free tiers; only LLM API costs (~$40/mo) |
| User-submitted URLs | Design interface now, implement in v1.1 |
| Notifications | Email only (new matches + daily digest) |
| Matching explainability | Show relevance score + match reasons |
| Resume model | Single primary resume per application; multi-resume in v1.1 |
| Cover letter editing | Light edit (plain textarea) |
| Onboarding approach | Hybrid: questionnaire (4 steps) + resume upload + AI follow-up (skippable) |
| HTTP router | go-chi/chi v5 (middleware chaining, route groups) |
| Application statuses | draft → submitted → interviewing → rejected / offer → accepted |
| Data stores | Postgres (primary) + Redis (cache, queues, rate limits) |
| Repo structure | Monorepo (Go backend + Next.js frontend) |
| Architecture boundary | Go API (separate process) + Next.js frontend (separate process) |

---

## 2. System Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                           USERS                                     │
│                     (Browser / Mobile)                               │
└──────────────┬──────────────────────────────────┬───────────────────┘
               │                                  │
               ▼                                  ▼
┌──────────────────────────┐       ┌──────────────────────────────┐
│   Next.js Frontend       │       │   Browser Extension (v1.1)   │
│   (App Router + SSR)     │       │   Chrome MV3                 │
│                          │       │                              │
│   - Onboarding           │       │   - ATS field detection      │
│   - Job feed + filters   │       │   - Autofill + resume upload │
│   - Application workspace│       │   - Review panel             │
│   - Tracker dashboard    │       │   - Submit with approval     │
│   - Profile & resumes    │       └──────────────┬───────────────┘
└──────────────┬───────────┘                      │
               │ HTTPS                            │ HTTPS
               ▼                                  ▼
┌──────────────────────────────────────────────────────────────────┐
│                        Go Backend API                            │
│                     (REST/JSON, single binary)                   │
│                                                                  │
│  ┌────────────┐ ┌────────────┐ ┌──────────────┐ ┌────────────┐ │
│  │   Auth     │ │  Profile   │ │  Application │ │  AI/LLM    │ │
│  │  Middleware│ │  + Resume  │ │  Pipeline    │ │  Service   │ │
│  └────────────┘ └────────────┘ └──────────────┘ └────────────┘ │
│  ┌────────────┐ ┌────────────┐ ┌──────────────┐ ┌────────────┐ │
│  │   Jobs     │ │  Matching  │ │  Compliance  │ │ Notification│ │
│  │   Feed     │ │  Engine    │ │  + Audit     │ │  Service   │ │
│  └────────────┘ └────────────┘ └──────────────┘ └────────────┘ │
│                    Router: go-chi/chi v5                         │
└───────────┬──────────────┬──────────────┬───────────────────────┘
            │              │              │
            ▼              ▼              ▼
┌────────────────┐ ┌──────────────┐ ┌────────────────┐
│   PostgreSQL   │ │    Redis     │ │  Cloudflare R2 │
│                │ │              │ │                │
│  Core entities │ │  Job queues  │ │  Resume files  │
│  Audit trail   │ │  Rate limits │ │  Cover letters │
│  Matching data │ │  Cache       │ │  Generated docs│
└────────────────┘ └──────────────┘ └────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│                    Background Workers                             │
│                  (same binary, goroutine-based)                   │
│                                                                  │
│  ┌──────────────────┐  ┌──────────────┐  ┌────────────────────┐ │
│  │  Job Ingestion   │  │  Match       │  │  Email Digest      │ │
│  │  (cron: 4x/day)  │  │  Recompute   │  │  (cron: daily 8am) │ │
│  │                  │  │  (on ingest)  │  │                    │ │
│  │  Sources:        │  │              │  │  - New matches     │ │
│  │  - Greenhouse    │  │  Structured  │  │  - Status updates  │ │
│  │  - Lever         │  │  scoring per │  │  - Digest summary  │ │
│  │  - Ashby         │  │  user        │  │                    │ │
│  │  - RemoteOK      │  │              │  │                    │ │
│  └──────────────────┘  └──────────────┘  └────────────────────┘ │
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│                    External Services                              │
│                                                                  │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────────────────┐│
│  │ Anthropic API│  │  OpenAI API  │  │  Resend (transactional  ││
│  │ (Claude)     │  │  (GPT-4o)    │  │   email)                ││
│  └──────────────┘  └──────────────┘  └─────────────────────────┘│
└──────────────────────────────────────────────────────────────────┘
```

---

## 3. Architecture Principles

These principles guide every design decision:

1. **Monolith-first.** Single Go binary serves API + workers. Extract services only when there's a proven scaling bottleneck.

2. **Interface-driven.** Every external dependency (LLM, storage, email, sources) is behind a Go interface. Swap implementations without touching business logic.

3. **Human-in-the-loop.** No automated submission. Every application requires explicit user approval. The system prepares; the user decides.

4. **Compliance-first.** Source allowlisting, audit trails, robots.txt respect. No gray-area scraping.

5. **Offline-safe AI.** AI features (cover letters, matching explanations) degrade gracefully — if the LLM is down, the user can still browse jobs and apply manually.

6. **Idempotent operations.** Job ingestion uses upsert. Workers are stateless and re-runnable. No side effects from retries.

7. **Progressive enhancement.** Start with structured matching rules, plain text editing, email notifications. Layer on vector search, rich editing, real-time updates later.

---

## 4. Repository Structure

Monorepo with clear separation between Go backend and Next.js frontend.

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
│   │   │   ├── resumes.go
│   │   │   ├── applications.go
│   │   │   └── health.go
│   │   │
│   │   ├── domain/                   # Domain models and business logic
│   │   │   ├── user/                 # User entity, validation, service
│   │   │   ├── job/                  # Job entity, validation, service
│   │   │   ├── resume/               # Resume entity, validation, service
│   │   │   ├── application/          # Application entity, state machine, service
│   │   │   ├── matching/             # Matching engine (structured rules)
│   │   │   │   ├── engine.go         # Scoring logic
│   │   │   │   ├── rules.go          # Individual rule definitions
│   │   │   │   ├── explain.go        # Generate human-readable match reasons
│   │   │   │   └── engine_test.go
│   │   │   └── notification/         # Notification logic + templates
│   │   │
│   │   ├── ai/                       # LLM integration layer
│   │   │   ├── provider.go           # Provider interface
│   │   │   ├── anthropic.go          # Claude implementation
│   │   │   ├── openai.go             # OpenAI implementation
│   │   │   ├── router.go             # Task-based provider routing
│   │   │   ├── prompts/              # Prompt templates (embedded)
│   │   │   │   ├── cover_letter.tmpl
│   │   │   │   ├── form_answer.tmpl
│   │   │   │   ├── job_insight.tmpl
│   │   │   │   └── phrase_extract.tmpl
│   │   │   └── ai_test.go
│   │   │
│   │   ├── ingest/                   # Job ingestion pipeline
│   │   │   ├── runner.go             # Orchestrator with worker pool
│   │   │   ├── enricher.go           # Post-fetch enrichment (AI + rules)
│   │   │   ├── dedup.go              # Duplicate detection
│   │   │   └── sources/              # ATS connectors
│   │   │       ├── source.go         # Source interface
│   │   │       ├── greenhouse.go
│   │   │       ├── lever.go
│   │   │       ├── ashby.go
│   │   │       ├── remoteok.go
│   │   │       └── urlparser.go      # User-submitted URL parser (v1.1 stub)
│   │   │
│   │   ├── compliance/               # Source allowlist + audit
│   │   │   ├── gate.go
│   │   │   └── audit.go
│   │   │
│   │   ├── store/                    # Data access layer
│   │   │   ├── postgres/             # Postgres implementation
│   │   │   │   ├── db.go             # Connection pool + migrations
│   │   │   │   ├── migrations/       # Versioned SQL migrations
│   │   │   │   │   ├── 001_initial.up.sql
│   │   │   │   │   ├── 001_initial.down.sql
│   │   │   │   │   └── ...
│   │   │   │   ├── users.go
│   │   │   │   ├── jobs.go
│   │   │   │   ├── resumes.go
│   │   │   │   ├── applications.go
│   │   │   │   ├── match_scores.go
│   │   │   │   └── audit_log.go
│   │   │   └── redis/                # Redis implementation
│   │   │       ├── cache.go
│   │   │       ├── queue.go
│   │   │       └── ratelimit.go
│   │   │
│   │   ├── storage/                  # File storage abstraction
│   │   │   ├── storage.go            # Interface
│   │   │   └── r2.go                 # Cloudflare R2 implementation
│   │   │
│   │   ├── email/                    # Email service
│   │   │   ├── email.go              # Interface
│   │   │   ├── resend.go             # Resend implementation
│   │   │   └── templates/            # Email HTML templates (embedded)
│   │   │       ├── digest.html
│   │   │       ├── new_matches.html
│   │   │       └── welcome.html
│   │   │
│   │   ├── worker/                   # Background worker orchestration
│   │   │   ├── scheduler.go          # Cron-like scheduler
│   │   │   ├── ingest_job.go         # Job ingestion worker
│   │   │   ├── match_job.go          # Match recomputation worker
│   │   │   └── digest_job.go         # Daily digest worker
│   │   │
│   │   └── errs/                     # Typed domain errors
│   │       └── errors.go             # ErrNotFound, ErrValidation, ErrForbidden, etc.
│   │
│   ├── go.mod
│   ├── go.sum
│   └── Makefile
│
├── frontend/                         # Next.js frontend
│   ├── src/
│   │   ├── app/                      # App Router pages
│   │   │   ├── layout.tsx            # Root layout with auth provider
│   │   │   ├── page.tsx              # Landing / redirect to dashboard
│   │   │   ├── auth/
│   │   │   │   ├── signin/page.tsx
│   │   │   │   └── verify/page.tsx   # Magic link verification
│   │   │   ├── onboarding/
│   │   │   │   └── page.tsx          # Step-by-step onboarding wizard
│   │   │   ├── dashboard/
│   │   │   │   ├── page.tsx          # Overview: stats, recent matches, quick actions
│   │   │   │   ├── jobs/
│   │   │   │   │   ├── page.tsx      # Job feed with filters + relevance scores
│   │   │   │   │   └── [id]/page.tsx # Job detail + match explanation + apply CTA
│   │   │   │   ├── applications/
│   │   │   │   │   ├── page.tsx      # Application tracker (kanban or list view)
│   │   │   │   │   └── [id]/page.tsx # Application detail: cover letter, form answers, status
│   │   │   │   ├── profile/
│   │   │   │   │   └── page.tsx      # Edit profile, skills, preferences
│   │   │   │   ├── resumes/
│   │   │   │   │   └── page.tsx      # Manage resumes, upload, set primary
│   │   │   │   └── settings/
│   │   │   │       └── page.tsx      # Account settings, notification prefs, data export/delete
│   │   │   └── api/
│   │   │       └── auth/
│   │   │           └── [...nextauth]/route.ts  # NextAuth API routes
│   │   │
│   │   ├── components/
│   │   │   ├── ui/                   # shadcn/ui components (auto-generated)
│   │   │   ├── layout/
│   │   │   │   ├── sidebar.tsx
│   │   │   │   ├── header.tsx
│   │   │   │   └── mobile-nav.tsx
│   │   │   ├── jobs/
│   │   │   │   ├── job-card.tsx      # Job listing card with score badge
│   │   │   │   ├── job-filters.tsx   # Filter sidebar (role, location, remote, source)
│   │   │   │   ├── match-reasons.tsx # Explainable match display
│   │   │   │   └── job-detail.tsx
│   │   │   ├── applications/
│   │   │   │   ├── application-card.tsx
│   │   │   │   ├── cover-letter-editor.tsx  # Plain textarea with AI generate button
│   │   │   │   ├── form-answers-editor.tsx
│   │   │   │   ├── status-badge.tsx
│   │   │   │   └── tracker-board.tsx
│   │   │   ├── resumes/
│   │   │   │   ├── resume-upload.tsx
│   │   │   │   └── resume-card.tsx
│   │   │   ├── onboarding/
│   │   │   │   ├── role-picker.tsx
│   │   │   │   ├── skills-input.tsx
│   │   │   │   └── location-prefs.tsx
│   │   │   └── shared/
│   │   │       ├── loading.tsx
│   │   │       ├── empty-state.tsx
│   │   │       └── confirm-dialog.tsx
│   │   │
│   │   ├── lib/
│   │   │   ├── api.ts               # API client (fetch wrapper with auth headers)
│   │   │   ├── auth.ts              # NextAuth config
│   │   │   └── utils.ts             # Shared utilities
│   │   │
│   │   ├── hooks/
│   │   │   ├── use-jobs.ts          # Job feed with SWR/React Query
│   │   │   ├── use-applications.ts
│   │   │   └── use-profile.ts
│   │   │
│   │   └── types/
│   │       └── index.ts             # Shared TypeScript types matching API contracts
│   │
│   ├── public/
│   ├── next.config.ts
│   ├── tailwind.config.ts
│   ├── package.json
│   └── tsconfig.json
│
├── docs/                             # Architecture docs (you're reading one)
│   ├── architecture.md              # This document
│   ├── api-spec.md                  # OpenAPI-style endpoint reference
│   ├── decisions/                   # ADRs
│   └── runbooks/                    # Operational guides
│
├── deploy/                           # Deployment configs
│   ├── fly.toml                     # Fly.io config for Go backend
│   ├── fly-frontend.toml            # Fly.io config for Next.js
│   └── docker/
│       ├── Dockerfile.backend
│       └── Dockerfile.frontend
│
├── .github/
│   └── workflows/
│       ├── ci.yml                   # Lint + test + build
│       └── deploy.yml               # Deploy to Fly.io
│
└── CLAUDE.md                         # AI assistant instructions
```

---

## 5. Backend Architecture (Go)

### 5.1 Single Binary, Multiple Modes

The backend runs as a single binary that starts both the HTTP server and background workers. This avoids deployment complexity while maintaining logical separation.

```go
// cmd/server/main.go (simplified)
func main() {
    cfg := config.Load()
    db  := postgres.Open(cfg.DatabaseURL)
    rdb := redis.Open(cfg.RedisURL)
    r2  := storage.NewR2(cfg.R2Config)
    ai  := ai.NewRouter(cfg.AIConfig)
    mail := email.NewResend(cfg.ResendKey)

    // Domain services
    userSvc := user.NewService(db)
    jobSvc  := job.NewService(db)
    resumeSvc := resume.NewService(db, r2)
    matchSvc := matching.NewEngine(db)
    appSvc  := application.NewService(db, ai, matchSvc)
    notifSvc := notification.NewService(db, mail)

    // HTTP server (chi router)
    r := chi.NewRouter()
    r.Use(middleware.Recovery, middleware.RequestID, middleware.Logger,
          middleware.CORS(cfg.FrontendURL), middleware.RateLimit(rdb),
          middleware.Auth(cfg.AuthSecret))
    handler.Register(r, handler.Deps{
        Users: userSvc, Jobs: jobSvc, Resumes: resumeSvc,
        Applications: appSvc, Matching: matchSvc, AI: ai,
    })

    // Background workers
    sched := worker.NewScheduler()
    sched.Register("ingest",  "0 */6 * * *", worker.IngestJob(cfg, db, jobSvc))
    sched.Register("digest",  "0 8 * * *",   worker.DigestJob(db, notifSvc))
    go sched.Start(ctx)

    // Serve
    srv := &http.Server{Addr: ":" + cfg.Port, Handler: mux}
    graceful.Run(srv, sched)
}
```

### 5.2 Middleware Stack

Ordered from outermost to innermost:

| Order | Middleware | Purpose |
|-------|-----------|---------|
| 1 | Recovery | Catch panics, return 500, log stack trace |
| 2 | Request ID | Generate unique ID, add to context + response header |
| 3 | Logger | Structured JSON logging (method, path, status, duration) |
| 4 | CORS | Allow frontend origin, credentials, standard headers |
| 5 | Rate Limit | Redis-backed, per-user (100 req/min) + per-IP (30 req/min unauthenticated) |
| 6 | Auth | Validate JWT from NextAuth, extract user ID into context. Skip for public routes (/healthz, /auth/*) |

### 5.3 Typed Domain Errors

Replace the POC's string-matching error classification:

```go
// internal/errs/errors.go
type AppError struct {
    Code    string // machine-readable: "not_found", "validation", "forbidden"
    Message string // human-readable
    Status  int    // HTTP status code
    Err     error  // wrapped original error
}

var (
    ErrNotFound      = &AppError{Code: "not_found", Status: 404}
    ErrValidation    = &AppError{Code: "validation", Status: 400}
    ErrForbidden     = &AppError{Code: "forbidden", Status: 403}
    ErrConflict      = &AppError{Code: "conflict", Status: 409}
    ErrLimitExceeded = &AppError{Code: "limit_exceeded", Status: 429}
    ErrUnavailable   = &AppError{Code: "unavailable", Status: 503}
)
```

### 5.4 Domain Services (Not Passthroughs)

Unlike the POC, services own business logic:

```go
// internal/domain/application/service.go
func (s *Service) StartApplication(ctx context.Context, userID, jobID string) (*Application, error) {
    // 1. Check daily limit
    count, _ := s.store.CountTodaySubmissions(ctx, userID)
    limit := s.store.GetUserPlanLimit(ctx, userID)
    if count >= limit {
        return nil, errs.ErrLimitExceeded.Wrap("daily application limit reached")
    }

    // 2. Check duplicate
    exists, _ := s.store.ApplicationExists(ctx, userID, jobID)
    if exists {
        return nil, errs.ErrConflict.Wrap("already applied to this job")
    }

    // 3. Get user's primary resume
    resume, _ := s.store.GetPrimaryResume(ctx, userID)

    // 4. Create draft application
    app := &Application{
        ID:       generateID(),
        UserID:   userID,
        JobID:    jobID,
        ResumeID: resume.ID,
        Status:   StatusDraft,
    }

    // 5. Generate cover letter via AI (async-friendly)
    job, _ := s.store.GetJob(ctx, jobID)
    user, _ := s.store.GetUser(ctx, userID)
    coverLetter, _ := s.ai.GenerateCoverLetter(ctx, ai.CoverLetterInput{
        Job: job, User: user, Resume: resume,
    })
    app.CoverLetter = coverLetter

    // 6. Persist + audit event
    s.store.CreateApplication(ctx, app)
    s.store.CreateAuditEvent(ctx, AuditEvent{
        ApplicationID: app.ID, Type: "created",
        Metadata: map[string]string{"source": "web"},
    })

    return app, nil
}
```

### 5.5 Application State Machine

Enforce valid status transitions:

```
                    ┌──────────┐
                    │  draft   │
                    └────┬─────┘
                         │ user approves
                         ▼
                    ┌──────────┐
             ┌──────│submitted │──────┐
             │      └──────────┘      │
             │           │            │
             ▼           ▼            ▼
      ┌──────────┐ ┌──────────┐ ┌──────────┐
      │ rejected │ │interview-│ │ withdrawn│
      └──────────┘ │   ing    │ └──────────┘
                   └────┬─────┘
                        │
                   ┌────┴────┐
                   ▼         ▼
             ┌──────────┐ ┌──────────┐
             │ rejected │ │  offer   │
             └──────────┘ └────┬─────┘
                               │
                          ┌────┴────┐
                          ▼         ▼
                    ┌──────────┐ ┌──────────┐
                    │ accepted │ │ declined │
                    └──────────┘ └──────────┘
```

Valid transitions defined as a map in code:

```go
var validTransitions = map[Status][]Status{
    StatusDraft:        {StatusSubmitted, StatusWithdrawn},
    StatusSubmitted:    {StatusInterviewing, StatusRejected, StatusWithdrawn},
    StatusInterviewing: {StatusOffer, StatusRejected, StatusWithdrawn},
    StatusOffer:        {StatusAccepted, StatusDeclined},
}
```

---

## 6. Frontend Architecture (Next.js)

### 6.1 Tech Stack

| Layer | Choice | Rationale |
|-------|--------|-----------|
| Framework | Next.js 14+ (App Router) | SSR for SEO on public pages, client components for interactive UI |
| UI components | shadcn/ui | Copy-paste components, fully customizable, Tailwind-native |
| Styling | Tailwind CSS | Consistent with shadcn/ui, utility-first |
| State/data fetching | TanStack Query (React Query) | Cache management, optimistic updates, background refetch |
| Auth | NextAuth.js v5 | Email magic links + OAuth, session management |
| Forms | React Hook Form + Zod | Type-safe validation |
| Icons | Lucide React | Consistent with shadcn/ui |

### 6.2 Page Map

```
/                           → Landing page (unauthenticated) or redirect to /dashboard
/auth/signin                → Email input for magic link + OAuth buttons
/auth/verify                → "Check your email" page
/onboarding                 → Step-by-step wizard (roles, skills, location, resume upload)
/dashboard                  → Overview: stats, today's top matches, recent activity
/dashboard/jobs             → Job feed: filterable list with relevance scores
/dashboard/jobs/[id]        → Job detail: description, match score + reasons, "Start Application" CTA
/dashboard/applications     → Application tracker: list/board view with status filters
/dashboard/applications/[id]→ Application workspace: cover letter editor, form answers, approve/withdraw
/dashboard/resumes          → Resume manager: upload, label, set primary
/dashboard/profile          → Edit profile: preferred roles, skills, location, remote preference
/dashboard/settings         → Account: notification prefs, data export, delete account
```

### 6.3 Key UI Flows

**Job Feed → Apply Flow:**
```
Job Feed (list with scores)
  → Click job card
  → Job Detail page
    - Full description
    - Match score (e.g., "87% match") with breakdown:
      "✓ Title matches your preferences"
      "✓ 4/5 required skills match your profile"
      "✗ Requires 7+ years, you listed 5"
      "✓ Remote-friendly matches your preference"
    - [Start Application] button
  → Application Workspace
    - AI-generated cover letter (plain textarea, editable)
    - Pre-filled form answers (if common questions detected)
    - Selected resume (primary by default)
    - [Submit Application] button (final approval)
  → Confirmation → Tracker updated
```

**Onboarding Flow (hybrid: questionnaire + resume + AI follow-up):**
```
Step 1: Basic Info (name, region, seniority)
Step 2: Role preferences (multi-select from common titles + freeform)
Step 3: Skills + work preferences (tag input, remote pref, employment type)
Step 4: Resume upload (drag & drop, PDF/DOCX → text extraction → R2 storage)
Step 5: AI Profile Review (optional, skippable)
  - AI analyzes resume vs questionnaire answers
  - Suggests missing skills ("resume mentions Go but you didn't list it")
  - Flags mismatches ("15 years experience but selected Senior, update to Staff?")
  - Recommends additional target roles based on resume content
  - User confirms/rejects each suggestion via clickable chips
→ Complete → trigger match computation → redirect to dashboard
```

The hybrid approach captures both *intent* (what the user wants) and *capability* (what the resume shows). The AI follow-up step bridges gaps between the two, improving match quality from day 1. This step is always skippable and can evolve toward a more conversational AI interview later.

### 6.4 API Client Pattern

```typescript
// frontend/src/lib/api.ts
const API_BASE = process.env.NEXT_PUBLIC_API_URL;

class ApiClient {
  private async request<T>(path: string, options?: RequestInit): Promise<T> {
    const session = await getSession();
    const res = await fetch(`${API_BASE}${path}`, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${session?.accessToken}`,
        ...options?.headers,
      },
    });
    if (!res.ok) {
      const error = await res.json();
      throw new ApiError(error.code, error.message, res.status);
    }
    return res.json();
  }

  // Domain methods
  getJobs(params: JobFilterParams) { return this.request<JobListResponse>(`/v1/jobs?${qs(params)}`); }
  getJob(id: string) { return this.request<Job>(`/v1/jobs/${id}`); }
  getMatchScore(jobId: string) { return this.request<MatchResult>(`/v1/jobs/${jobId}/match`); }
  startApplication(jobId: string) { return this.request<Application>(`/v1/applications`, { method: 'POST', body: JSON.stringify({ job_id: jobId }) }); }
  updateApplication(id: string, data: Partial<Application>) { return this.request<Application>(`/v1/applications/${id}`, { method: 'PATCH', body: JSON.stringify(data) }); }
  submitApplication(id: string) { return this.request<Application>(`/v1/applications/${id}/submit`, { method: 'POST' }); }
  generateCoverLetter(appId: string) { return this.request<{ cover_letter: string }>(`/v1/applications/${appId}/generate-cover-letter`, { method: 'POST' }); }
  // ...etc
}

export const api = new ApiClient();
```

---

## 7. Database Design

### 7.1 Migration Strategy

Replace POC's inline `CREATE TABLE IF NOT EXISTS` with versioned migrations using `golang-migrate`.

Migrations live in `backend/internal/store/postgres/migrations/` as numbered SQL files.

### 7.2 Schema (Production)

```sql
-- 001_initial.up.sql

-- Users
CREATE TABLE users (
    id            TEXT PRIMARY KEY,              -- ULID or nanoid
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL DEFAULT '',
    plan_tier     TEXT NOT NULL DEFAULT 'free',  -- 'free' | 'paid'
    region        TEXT NOT NULL DEFAULT '',
    preferred_roles JSONB NOT NULL DEFAULT '[]', -- ["Senior Software Engineer", "Staff Engineer"]
    skills        JSONB NOT NULL DEFAULT '[]',   -- ["Go", "PostgreSQL", "React"]
    seniority     TEXT NOT NULL DEFAULT '',       -- 'junior' | 'mid' | 'senior' | 'staff' | 'principal'
    remote_pref   TEXT NOT NULL DEFAULT 'any',   -- 'remote_only' | 'hybrid' | 'onsite' | 'any'
    employment_pref TEXT NOT NULL DEFAULT 'any', -- 'full_time' | 'contract' | 'any'
    onboarded     BOOLEAN NOT NULL DEFAULT FALSE,
    notification_prefs JSONB NOT NULL DEFAULT '{"daily_digest": true, "new_matches": true}',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Resumes
CREATE TABLE resumes (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label         TEXT NOT NULL DEFAULT '',       -- "Backend Engineer CV", "General"
    focus_role    TEXT NOT NULL DEFAULT '',       -- target role for this resume
    file_key      TEXT NOT NULL,                  -- R2 object key
    file_name     TEXT NOT NULL,                  -- original filename
    file_hash     TEXT NOT NULL DEFAULT '',       -- SHA-256 for dedup
    file_size     INTEGER NOT NULL DEFAULT 0,
    content_text  TEXT NOT NULL DEFAULT '',       -- extracted plain text for matching
    is_primary    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_resumes_user_id ON resumes(user_id);

-- Jobs
CREATE TABLE jobs (
    id              TEXT PRIMARY KEY,
    source          TEXT NOT NULL,               -- 'greenhouse', 'lever', 'ashby', 'remoteok'
    source_job_id   TEXT NOT NULL,               -- external ID from the source
    url             TEXT NOT NULL DEFAULT '',
    apply_url       TEXT NOT NULL DEFAULT '',
    title           TEXT NOT NULL DEFAULT '',
    company         TEXT NOT NULL DEFAULT '',
    location        TEXT NOT NULL DEFAULT '',
    remote_type     TEXT NOT NULL DEFAULT '',     -- 'remote', 'hybrid', 'onsite', ''
    seniority       TEXT NOT NULL DEFAULT '',
    employment_type TEXT NOT NULL DEFAULT '',     -- 'full_time', 'contract', 'part_time'
    description     TEXT NOT NULL DEFAULT '',
    requirements    JSONB NOT NULL DEFAULT '[]',
    tags            JSONB NOT NULL DEFAULT '[]',
    required_phrases JSONB NOT NULL DEFAULT '[]',
    salary_min      INTEGER,                     -- nullable, in cents or annual
    salary_max      INTEGER,
    salary_currency TEXT NOT NULL DEFAULT '',
    posted_at       TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ,
    ingested_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,

    UNIQUE(source, source_job_id)
);
CREATE INDEX idx_jobs_source ON jobs(source);
CREATE INDEX idx_jobs_active ON jobs(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_jobs_posted_at ON jobs(posted_at DESC);

-- Match Scores (precomputed per user-job pair)
CREATE TABLE match_scores (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id        TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    score         REAL NOT NULL,                 -- 0.0 to 1.0
    reasons       JSONB NOT NULL DEFAULT '[]',   -- [{"rule": "title_match", "score": 0.9, "detail": "..."}]
    computed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, job_id)
);
CREATE INDEX idx_match_scores_user_score ON match_scores(user_id, score DESC);

-- Applications
CREATE TABLE applications (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id        TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    resume_id     TEXT REFERENCES resumes(id) ON DELETE SET NULL,
    status        TEXT NOT NULL DEFAULT 'draft',
    cover_letter  TEXT NOT NULL DEFAULT '',
    form_answers  JSONB NOT NULL DEFAULT '{}',
    notes         TEXT NOT NULL DEFAULT '',       -- user's private notes
    submitted_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, job_id)                      -- prevent duplicate applications
);
CREATE INDEX idx_applications_user_id ON applications(user_id);
CREATE INDEX idx_applications_status ON applications(user_id, status);
CREATE INDEX idx_applications_submitted ON applications(user_id, submitted_at)
    WHERE submitted_at IS NOT NULL;

-- Application Events (append-only audit trail)
CREATE TABLE application_events (
    id              TEXT PRIMARY KEY,
    application_id  TEXT NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    event_type      TEXT NOT NULL,               -- 'created', 'cover_letter_generated', 'submitted', 'status_changed', etc.
    old_status      TEXT,
    new_status      TEXT,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_app_events_app_id ON application_events(application_id);

-- Audit Log (system-wide compliance trail)
CREATE TABLE audit_log (
    id            TEXT PRIMARY KEY,
    user_id       TEXT,                          -- nullable for system actions
    action        TEXT NOT NULL,                 -- 'source_fetch', 'job_upsert', 'application_submit', etc.
    entity_type   TEXT NOT NULL DEFAULT '',      -- 'job', 'application', 'user', 'source'
    entity_id     TEXT NOT NULL DEFAULT '',
    metadata      JSONB NOT NULL DEFAULT '{}',
    ip_address    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_log_user ON audit_log(user_id);
CREATE INDEX idx_audit_log_action ON audit_log(action, created_at DESC);
```

### 7.3 Key Schema Improvements Over POC

| Change | Rationale |
|--------|-----------|
| `UNIQUE(user_id, job_id)` on applications | Prevent duplicate applications to same job |
| `match_scores` table | Precomputed scores for fast feed rendering; recomputed on ingest |
| `audit_log` table (system-wide) | Separate from application_events; covers source fetches, user actions, compliance |
| `content_text` on resumes | Extracted plaintext enables matching without re-downloading files |
| `is_active` on jobs | Soft-delete for expired jobs without losing data |
| `salary_*` fields on jobs | Enable salary filtering and display |
| `notification_prefs` on users | Control email preferences |
| `seniority`, `skills`, `employment_pref` on users | Power the structured matching engine |
| `notes` on applications | User's private notes per application |
| Versioned migrations | Replace inline CREATE TABLE IF NOT EXISTS |

---

## 8. API Design

### 8.1 Endpoint Summary

All endpoints prefixed with `/v1/`. Authentication required unless marked public.

#### Health (public)
```
GET   /healthz                          → { "ok": true, "version": "..." }
```

#### Auth (public)
```
POST  /v1/auth/session                  → Exchange NextAuth session for API token
```

#### Users
```
GET   /v1/users/me                      → Current user profile
PUT   /v1/users/me                      → Update profile (preferences, skills, etc.)
DELETE /v1/users/me                     → Delete account + all data (GDPR)
POST  /v1/users/me/onboarding          → Complete onboarding
GET   /v1/users/me/stats               → Dashboard stats (apps today, total, matches)
POST  /v1/users/me/export              → Request data export (GDPR)
```

#### Resumes
```
GET   /v1/resumes                       → List my resumes
POST  /v1/resumes                       → Upload resume (multipart/form-data)
GET   /v1/resumes/{id}                  → Get resume metadata
PUT   /v1/resumes/{id}                  → Update label/focus_role/primary
DELETE /v1/resumes/{id}                 → Delete resume
GET   /v1/resumes/{id}/download         → Download resume file (signed R2 URL)
```

#### Jobs
```
GET   /v1/jobs                          → Job feed (paginated, filtered, sorted by match score)
       ?page=1&per_page=20
       &q=search+text
       &remote_type=remote
       &seniority=senior
       &source=greenhouse
       &min_score=0.5
GET   /v1/jobs/{id}                     → Job detail
GET   /v1/jobs/{id}/match               → Match score + reasons for current user
```

#### Applications
```
GET   /v1/applications                  → List my applications (?status=draft&page=1)
POST  /v1/applications                  → Start application (creates draft, triggers AI generation)
       body: { "job_id": "..." }
GET   /v1/applications/{id}             → Get application detail
PATCH /v1/applications/{id}             → Update cover letter, form answers, notes
POST  /v1/applications/{id}/submit      → Submit application (status: draft → submitted)
POST  /v1/applications/{id}/status      → Change status (interviewing, rejected, offer, etc.)
       body: { "status": "interviewing" }
DELETE /v1/applications/{id}            → Withdraw/delete application
GET   /v1/applications/{id}/events      → Event history for this application
```

#### AI Generation
```
POST  /v1/applications/{id}/generate-cover-letter  → Regenerate cover letter
POST  /v1/applications/{id}/generate-form-answers   → Generate/regenerate form answers
POST  /v1/jobs/{id}/insights                        → Get AI-extracted job insights
```

#### Notifications
```
GET   /v1/notifications/preferences     → Get notification preferences
PUT   /v1/notifications/preferences     → Update preferences
```

### 8.2 Pagination

Cursor-based pagination for all list endpoints:

```json
// Request
GET /v1/jobs?per_page=20&cursor=eyJzY29yZSI6MC44NSw...

// Response
{
  "data": [...],
  "pagination": {
    "per_page": 20,
    "next_cursor": "eyJzY29yZSI6MC43Miw...",
    "has_more": true
  }
}
```

### 8.3 Error Response Format

```json
{
  "error": {
    "code": "validation",
    "message": "Resume file must be PDF or DOCX",
    "details": [
      { "field": "file", "message": "unsupported file type: .txt" }
    ]
  }
}
```

---

## 9. Authentication & Authorization

### 9.1 Flow

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   Browser    │     │   Next.js    │     │  Go Backend  │
│              │     │  (NextAuth)  │     │              │
│ 1. Enter     │────▶│ 2. Send      │     │              │
│    email     │     │    magic link│     │              │
│              │     │    via Resend│     │              │
│ 3. Click     │────▶│ 4. Verify    │     │              │
│    link      │     │    + create  │     │              │
│              │     │    session   │     │              │
│              │     │              │     │              │
│ 5. API call  │────▶│ 6. Get JWT   │────▶│ 7. Validate  │
│    from UI   │     │    from      │     │    JWT,      │
│              │     │    session   │     │    extract   │
│              │     │              │     │    user_id   │
└──────────────┘     └──────────────┘     └──────────────┘
```

### 9.2 NextAuth Configuration

- **Provider**: Email (magic link via Resend)
- **Optional OAuth**: Google, GitHub (useful for developer audience)
- **Session strategy**: JWT (stateless, Go backend validates)
- **JWT contains**: `{ sub: user_id, email: "...", iat: ..., exp: ... }`

### 9.3 Go Backend Auth Middleware

- Extracts `Authorization: Bearer <jwt>` header
- Validates signature using shared secret (symmetric HS256) or NextAuth's public key
- Injects `user_id` into request context
- First-time users auto-created in `users` table on first API call (just-in-time provisioning)

---

## 10. AI / LLM Integration

### 10.1 Provider Abstraction

```go
// internal/ai/provider.go
type Provider interface {
    GenerateText(ctx context.Context, req GenerateRequest) (string, error)
    Name() string
}

type GenerateRequest struct {
    SystemPrompt string
    UserPrompt   string
    MaxTokens    int
    Temperature  float64
}

// Task-specific methods built on top
type Service struct {
    provider Provider
    prompts  *PromptStore  // embedded templates
}

func (s *Service) GenerateCoverLetter(ctx context.Context, input CoverLetterInput) (string, error)
func (s *Service) GenerateFormAnswers(ctx context.Context, input FormAnswerInput) (map[string]string, error)
func (s *Service) ExtractJobInsights(ctx context.Context, jobDescription string) (*JobInsights, error)
func (s *Service) ExtractRequiredPhrases(ctx context.Context, jobDescription string) ([]string, error)
```

### 10.2 Provider Routing

Default routing by task (configurable):

| Task | Default Provider | Rationale |
|------|-----------------|-----------|
| Cover letter generation | Claude (Sonnet) | Strong at nuanced, professional writing |
| Form answer generation | Claude (Haiku) | Fast, cost-effective for shorter answers |
| Job insight extraction | GPT-4o-mini | Good at structured extraction, cheap |
| Required phrase extraction | GPT-4o-mini | Pattern matching task, speed matters |
| Match explanation generation | Claude (Haiku) | Natural language summaries |

Users can override the provider in settings (future). System falls back to the other provider if one fails.

### 10.3 Prompt Templates

Stored as Go `embed.FS` templates:

```
// prompts/cover_letter.tmpl
You are a professional career advisor helping write a cover letter.

## Job Details
Title: {{.Job.Title}}
Company: {{.Job.Company}}
Description: {{.Job.Description}}

## Candidate Profile
Name: {{.User.Name}}
Skills: {{join .User.Skills ", "}}
Experience Level: {{.User.Seniority}}

## Resume Summary
{{.Resume.ContentText}}

## Instructions
Write a concise, professional cover letter (250-350 words) that:
1. Opens with genuine interest in the specific role and company
2. Connects 2-3 of the candidate's strongest relevant skills to the job requirements
3. Provides a brief, specific example of relevant accomplishment
4. Closes with enthusiasm and a call to action
5. Avoids generic filler phrases and corporate buzzwords
6. Sounds human and authentic, not AI-generated

Output only the cover letter text. No subject line, no placeholder brackets.
```

### 10.4 Cost Management

- Cache AI responses in Redis (key: hash of input) — cover letter regeneration costs money
- Track token usage per user per day in Redis counters
- Set max_tokens conservatively (cover letters: 800, form answers: 400, insights: 600)
- Log all LLM calls to audit_log for cost analysis

---

## 11. Job Ingestion Pipeline

### 11.1 Architecture (Improved from POC)

```
┌────────────────────────────────────────────────────────────────┐
│                    Ingestion Worker                             │
│                  (runs 4x/day via cron)                         │
│                                                                │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────────┐ │
│  │  Compliance   │    │  Worker Pool │    │   Enricher       │ │
│  │  Gate         │    │  (max 4      │    │                  │ │
│  │              │    │  concurrent) │    │  1. AI phrase    │ │
│  │  Allowlist   │───▶│              │───▶│     extraction   │ │
│  │  check       │    │  Source.     │    │  2. Salary parse │ │
│  │  before any  │    │  Fetch()     │    │  3. Remote infer │ │
│  │  HTTP call   │    │  per source  │    │  4. Dedup check  │ │
│  └──────────────┘    └──────────────┘    └────────┬─────────┘ │
│                                                    │           │
│                                          ┌─────────▼─────────┐ │
│                                          │  Upsert to        │ │
│                                          │  Postgres          │ │
│                                          │  (batch, 100/tx)  │ │
│                                          └─────────┬─────────┘ │
│                                                    │           │
│                                          ┌─────────▼─────────┐ │
│                                          │  Trigger match    │ │
│                                          │  recomputation    │ │
│                                          │  for all users    │ │
│                                          └───────────────────┘ │
└────────────────────────────────────────────────────────────────┘
```

### 11.2 Improvements Over POC

| Area | POC | Production |
|------|-----|------------|
| Concurrency | Unbounded goroutines | Worker pool (max 4 concurrent) |
| Error handling | First error only | Multi-error aggregation, per-source error tracking |
| Retry | None | Exponential backoff, 3 retries per source |
| Rate limiting | None | Per-source rate limits (respect API terms) |
| Enrichment | Regex only | AI phrase extraction + regex fallback |
| Batch insert | One-by-one upsert | Batch upsert (100 jobs per transaction) |
| Dedup | Upsert only | Fingerprint-based dedup across sources |
| Audit | Logging only | Full audit trail in audit_log table |
| Scheduling | One-shot manual | Cron-based (4x daily), configurable |

---

## 12. Matching Engine

### 12.1 Structured Rules (v1)

The matching engine computes a score between 0.0 and 1.0 for each user-job pair. Each rule contributes a weighted score.

```go
type Rule struct {
    Name    string
    Weight  float64
    Eval    func(user *User, job *Job) RuleResult
}

type RuleResult struct {
    Score  float64  // 0.0 to 1.0
    Detail string   // human-readable explanation
}
```

### 12.2 Rule Set

| Rule | Weight | Logic | Example Explanation |
|------|--------|-------|---------------------|
| **Title match** | 0.25 | Fuzzy match preferred_roles against job title | "✓ Title matches: Senior Software Engineer" |
| **Skills overlap** | 0.25 | Count matched skills / total required skills | "✓ 4 of 5 required skills match your profile" |
| **Seniority match** | 0.15 | Exact or adjacent level match | "✓ Seniority level matches" or "⚠ Requires Staff, you're Senior" |
| **Remote preference** | 0.15 | User's remote pref vs job's remote_type | "✓ Remote position matches your preference" |
| **Location match** | 0.10 | Region overlap (if not remote) | "✓ Location: Berlin matches your region" |
| **Employment type** | 0.05 | Full-time/contract match | "✓ Full-time matches your preference" |
| **Recency boost** | 0.05 | Jobs posted in last 7 days get full score, decay after | "✓ Posted 2 days ago" |

### 12.3 Score Computation

```
final_score = Σ(rule.weight × rule.score) for all rules
```

Score is stored in `match_scores` table and recomputed:
- On new job ingestion (batch: all users × new jobs)
- On user profile update (batch: updated user × all active jobs)
- Incrementally, not full recomputation

### 12.4 Match Explanation Format

```json
{
  "score": 0.87,
  "reasons": [
    { "rule": "title_match", "score": 1.0, "icon": "✓", "detail": "Title matches: Senior Software Engineer" },
    { "rule": "skills_overlap", "score": 0.8, "icon": "✓", "detail": "4 of 5 required skills match" },
    { "rule": "seniority_match", "score": 0.7, "icon": "⚠", "detail": "Job asks for Staff level; you're Senior" },
    { "rule": "remote_pref", "score": 1.0, "icon": "✓", "detail": "Remote position matches your preference" },
    { "rule": "location_match", "score": 1.0, "icon": "✓", "detail": "Berlin matches your region" },
    { "rule": "employment_type", "score": 1.0, "icon": "✓", "detail": "Full-time matches" },
    { "rule": "recency", "score": 0.9, "icon": "✓", "detail": "Posted 3 days ago" }
  ]
}
```

---

## 13. Application Pipeline

End-to-end flow from "Start Application" to tracking:

```
User clicks "Start Application" on job detail page
    │
    ▼
POST /v1/applications { job_id }
    │
    ├─ Check daily limit (2/day free tier)
    ├─ Check duplicate (UNIQUE user_id + job_id)
    ├─ Get user profile + primary resume
    ├─ Create application (status: draft)
    ├─ Async: Generate cover letter via AI
    ├─ Async: Generate form answers if common questions detected
    ├─ Create audit event: "created"
    │
    ▼
Application Workspace (frontend)
    │
    ├─ Display AI-generated cover letter in textarea
    ├─ Display form answers (editable)
    ├─ User edits as needed
    ├─ PATCH /v1/applications/{id} to save edits
    │
    ▼
User clicks "Submit Application"
    │
    ▼
POST /v1/applications/{id}/submit
    │
    ├─ Validate: status must be "draft"
    ├─ Transition: draft → submitted
    ├─ Set submitted_at timestamp
    ├─ Create audit event: "submitted"
    │
    ▼
Application appears in Tracker as "Submitted"
    │
    ├─ User manually updates status as they progress
    ├─ POST /v1/applications/{id}/status { status: "interviewing" }
    ├─ State machine validates transition
    ├─ Each change creates an audit event
    │
    ▼
Terminal state: accepted / rejected / declined / withdrawn
```

**Note on v1 vs v1.1:** In v1, "Submit" means the user marks the application as submitted — they actually submit it on the ATS site manually (copy-paste cover letter, upload resume). In v1.1, the browser extension automates the ATS form filling.

---

## 14. File Storage

### 14.1 Cloudflare R2

Chosen for: S3-compatible API, zero egress fees, generous free tier (10GB storage, 10M requests/month).

### 14.2 Storage Layout

```
bucket: apply-files
├── resumes/
│   └── {user_id}/{resume_id}/{filename}
├── exports/
│   └── {user_id}/{export_id}.json
└── generated/
    └── {user_id}/{application_id}/
        ├── cover_letter.txt
        └── form_answers.json
```

### 14.3 Interface

```go
type FileStorage interface {
    Upload(ctx context.Context, key string, reader io.Reader, contentType string) error
    Download(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    SignedURL(ctx context.Context, key string, expiry time.Duration) (string, error)
}
```

### 14.4 Resume Upload Flow

```
Frontend (multipart upload)
    │
    ▼
POST /v1/resumes (multipart/form-data)
    │
    ├─ Validate: PDF or DOCX, max 5MB
    ├─ Compute SHA-256 hash (dedup check)
    ├─ Upload to R2: resumes/{user_id}/{resume_id}/{filename}
    ├─ Extract plain text from PDF/DOCX (for matching)
    ├─ Store metadata in Postgres (file_key, file_name, file_hash, content_text)
    ├─ If first resume, set as primary
    │
    ▼
Resume available in profile
```

---

## 15. Email Notifications

### 15.1 Provider: Resend

Simple API, generous free tier (3,000 emails/month), supports custom domains.

### 15.2 Email Types

| Email | Trigger | Content |
|-------|---------|---------|
| **Welcome** | After onboarding complete | Welcome message, quick tips |
| **New matches** | After ingestion, if user has matches ≥ 0.7 score | Top 5 new matches with scores |
| **Daily digest** | Daily at 8am UTC | Summary: new matches, pending drafts, status updates |
| **Magic link** | Auth sign-in | Login link (handled by NextAuth + Resend) |

### 15.3 Implementation

```go
type EmailService interface {
    SendWelcome(ctx context.Context, user *User) error
    SendNewMatches(ctx context.Context, user *User, matches []MatchResult) error
    SendDailyDigest(ctx context.Context, user *User, digest DigestData) error
}
```

Templates are embedded Go HTML templates. Digest worker runs daily, queries each user's new matches and pending applications, and sends batched via Resend.

---

## 16. Deployment & Infrastructure

### 16.1 Why Fly.io (Free Tier Start)

For a 50-200 user community tool starting cost-conscious, Fly.io offers:
- **Free tier**: 3 shared VMs, 1 shared Postgres (256MB), Upstash Redis free
- Simple deployment (`fly deploy`)
- European regions (Frankfurt — close to Berlin)
- Zero DevOps overhead
- Predictable scaling path: start at $0, grow to ~$9/mo if you outgrow free tier
- Easy to migrate away later (standard Docker + Postgres)

### 16.2 Architecture on Fly.io

```
┌──────────────────────────────────────────────────────┐
│                    Fly.io (Frankfurt)                 │
│                                                      │
│  ┌─────────────────────┐  ┌───────────────────────┐ │
│  │  Go Backend          │  │  Next.js Frontend     │ │
│  │  (free shared VM,    │  │  (free shared VM,     │ │
│  │   256MB)             │  │   256MB)              │ │
│  │                      │  │                       │ │
│  │  API + Workers       │  │  App Router + SSR     │ │
│  └──────────┬───────────┘  └───────────┬───────────┘ │
│             │                          │             │
│  ┌──────────▼───────────┐              │             │
│  │  Fly Postgres        │              │             │
│  │  (free: 256MB RAM,   │              │             │
│  │   1GB disk)          │              │             │
│  └──────────────────────┘              │             │
│  ┌──────────────────────┐              │             │
│  │  Upstash Redis       │──────────────┘             │
│  │  (free: 10K          │                            │
│  │   commands/day)      │                            │
│  └──────────────────────┘                            │
└──────────────────────────────────────────────────────┘

External:
  ┌──────────────────────┐
  │  Cloudflare R2       │  Resume files + generated docs
  └──────────────────────┘
  ┌──────────────────────┐
  │  Resend              │  Transactional email
  └──────────────────────┘
  ┌──────────────────────┐
  │  Anthropic / OpenAI  │  LLM APIs
  └──────────────────────┘
```

### 16.3 Estimated Monthly Cost (Free Tier Start)

| Service | Tier | Est. Cost |
|---------|------|-----------|
| Fly.io Go backend | Free shared VM (256MB) | $0 |
| Fly.io Next.js | Free shared VM (256MB) | $0 |
| Fly Postgres | Free (256MB, 1GB disk) | $0 |
| Upstash Redis | Free (10K commands/day) | $0 |
| Cloudflare R2 | Free (10GB, zero egress) | $0 |
| Resend | Free (3K emails/mo) | $0 |
| Anthropic API | ~50 active users × 2 apps/day × ~$0.01/app | ~$30 |
| OpenAI API | Insights + extraction | ~$10 |
| **Total** | | **~$40/mo** |

LLM API cost is the only real expense. Infrastructure is $0 on free tiers. If usage grows beyond free limits, expect ~$9/mo for Fly.io upgrades and ~$5/mo for Redis.

**Cost reduction levers:**
- Cache AI responses in Redis (avoid regenerating same cover letter)
- Use cheaper models (Haiku, GPT-4o-mini) for extraction tasks
- Batch ingestion enrichment to reduce per-job AI calls
- Self-host via Ollama on your homelab for non-latency-sensitive tasks (phrase extraction, insights)

### 16.4 CI/CD

GitHub Actions:
1. **CI** (`ci.yml`): On PR — lint (golangci-lint + ESLint), test (Go + Jest), build both binaries
2. **Deploy** (`deploy.yml`): On merge to main — build Docker images, deploy to Fly.io

---

## 17. Observability

### 17.1 Logging

Structured JSON logging (Go `slog`):

```json
{
  "time": "2026-02-22T10:00:00Z",
  "level": "INFO",
  "msg": "request completed",
  "method": "GET",
  "path": "/v1/jobs",
  "status": 200,
  "duration_ms": 42,
  "user_id": "user_abc",
  "request_id": "req_xyz"
}
```

### 17.2 Metrics

For v1, Fly.io's built-in metrics (CPU, memory, request count) are sufficient. Add Prometheus-style metrics later if needed.

### 17.3 Error Tracking

Use Fly.io log shipping + a free Sentry tier for error tracking in both frontend and backend.

---

## 18. Security & GDPR

### 18.1 Security

| Concern | Approach |
|---------|----------|
| Transport encryption | TLS everywhere (Fly.io handles SSL termination) |
| PII at rest | Postgres column-level encryption for email; R2 server-side encryption |
| SQL injection | Parameterized queries via pgx (no string interpolation) |
| XSS | Next.js default escaping + CSP headers |
| CSRF | SameSite cookies + CORS |
| Rate limiting | Redis-backed per-user + per-IP limits |
| API auth | JWT validation on every request |
| File upload | Type validation (PDF/DOCX only), size limit (5MB), virus scan (future) |

### 18.2 GDPR (Light Touch)

| Requirement | Implementation |
|-------------|---------------|
| Consent | Terms acceptance during onboarding, stored in `users` table |
| Data access | `GET /v1/users/me/export` → generates JSON with all user data |
| Data deletion | `DELETE /v1/users/me` → cascades through all tables + deletes R2 files |
| Data minimization | Only collect what's needed for matching and applications |
| Encryption | PII encrypted at rest, TLS in transit |
| Retention | Expired jobs marked inactive after 90 days, deleted after 180 days |

---

## 19. Phased Delivery Plan

### Phase 1: Foundation (Weeks 1-3)
**Goal: Authenticated user can see their profile and browse ingested jobs.**

- [ ] Repository setup: monorepo, Go + Next.js, CI pipeline
- [ ] Database: Postgres with versioned migrations (users, jobs tables)
- [ ] Auth: NextAuth.js email magic link → JWT → Go middleware
- [ ] Go API: health, user profile CRUD, middleware stack (logging, CORS, auth, recovery)
- [ ] Job ingestion: port 4 connectors from POC + worker pool + cron scheduler
- [ ] Frontend: auth flow, onboarding wizard, basic job list page
- [ ] Deployment: Fly.io for both services + Postgres + Redis

**Deliverable:** User can sign up, complete onboarding, and see a paginated list of ingested jobs.

### Phase 2: Matching + Job Feed (Weeks 4-5)
**Goal: Jobs are ranked and explained for each user.**

- [ ] Database: match_scores table, resumes table
- [ ] Matching engine: 7 structured rules + score computation
- [ ] Job feed API: paginated, filtered, sorted by match score
- [ ] Match explanation endpoint
- [ ] Resume upload: R2 storage, text extraction, primary resume
- [ ] Frontend: job feed with filters + score badges, job detail with match explanation, resume manager
- [ ] Recomputation: trigger on ingest + profile update

**Deliverable:** User sees personalized job feed with relevance scores and explanations.

### Phase 3: Applications + AI (Weeks 6-8)
**Goal: User can start an application, get AI-generated cover letter, and track it.**

- [ ] Database: applications, application_events tables
- [ ] AI layer: provider abstraction, Anthropic + OpenAI implementations
- [ ] Prompt templates: cover letter, form answers, job insights
- [ ] Application pipeline: create draft → AI generate → edit → submit → track
- [ ] State machine: enforce valid transitions
- [ ] Daily limit enforcement
- [ ] Frontend: application workspace (cover letter editor, form answers), tracker page
- [ ] Audit logging

**Deliverable:** Full application flow — from browsing to AI-assisted application preparation to tracking.

### Phase 4: Notifications + Polish (Weeks 9-10)
**Goal: Email notifications, data export, production hardening.**

- [ ] Email: Resend integration, welcome + new matches + daily digest
- [ ] GDPR: data export endpoint, account deletion cascade (including R2 files)
- [ ] Compliance: full audit trail for source fetches and user actions
- [ ] Rate limiting: Redis-backed, per-user + per-IP
- [ ] Error handling: comprehensive error responses, Sentry integration
- [ ] Frontend polish: empty states, loading states, error states, mobile responsive
- [ ] Performance: add caching where needed, optimize slow queries

**Deliverable:** Production-ready v1 with notifications, compliance, and polish.

### Phase 5: Browser Extension (v1.1 — Weeks 11-14)
**Goal: Autofill ATS forms from within the browser.**

- [ ] Chrome MV3 extension: detect ATS pages (Greenhouse, Lever, Ashby)
- [ ] Field mapping: intelligent detection of form fields
- [ ] Autofill: populate fields from application data + upload resume
- [ ] Review panel: overlay showing what will be filled, require approval
- [ ] Backend: extension auth, submission status callback
- [ ] User-submitted URLs: paste job URL → parse → create job entry

**Deliverable:** End-to-end automated application flow with human approval.

---

## 20. Extension Architecture (v1.1)

Documented here for completeness; not implemented in v1.

### 20.1 Chrome MV3 Extension

```
┌─────────────────────────────────────────────┐
│              Browser Extension               │
│                                              │
│  ┌────────────────────┐                      │
│  │  Content Script     │  Runs on ATS pages  │
│  │                    │                      │
│  │  - Detect ATS type │                      │
│  │  - Map form fields │                      │
│  │  - Autofill values │                      │
│  │  - Upload resume   │                      │
│  └────────┬───────────┘                      │
│           │                                  │
│  ┌────────▼───────────┐                      │
│  │  Review Panel       │  Sidebar overlay    │
│  │                    │                      │
│  │  - Show mapped     │                      │
│  │    fields          │                      │
│  │  - Preview values  │                      │
│  │  - [Approve] btn   │                      │
│  │  - [Cancel] btn    │                      │
│  └────────┬───────────┘                      │
│           │                                  │
│  ┌────────▼───────────┐                      │
│  │  Background Worker  │  Service worker     │
│  │                    │                      │
│  │  - Auth with       │                      │
│  │    backend API     │                      │
│  │  - Fetch app data  │                      │
│  │  - Report status   │                      │
│  └────────────────────┘                      │
└─────────────────────────────────────────────┘
```

### 20.2 ATS Detection Patterns

| ATS | Detection | Field Mapping |
|-----|-----------|---------------|
| Greenhouse | URL pattern: `boards.greenhouse.io/*` | Standard form IDs |
| Lever | URL pattern: `jobs.lever.co/*` | Standard form IDs |
| Ashby | URL pattern: `jobs.ashbyhq.com/*` | Standard form IDs |
| Generic | Form detection heuristics | AI-assisted field mapping |

---

## Appendix: Key Dependencies

### Go Backend
| Package | Purpose |
|---------|---------|
| `pgx/v5` | Postgres driver |
| `golang-migrate` | Database migrations |
| `go-chi/chi` v5 | HTTP router (middleware chaining, route groups, subrouters) |
| `rs/cors` | CORS middleware |
| `golang-jwt/jwt` | JWT validation |
| `aws/aws-sdk-go-v2` | S3/R2 client |
| `resend/resend-go` | Email |
| `anthropics/anthropic-sdk-go` | Claude API |
| `sashabaranov/go-openai` | OpenAI API |
| `robfig/cron` | Cron scheduler |
| `slog` (stdlib) | Structured logging |
| `testcontainers-go` | Test infrastructure |

### Next.js Frontend
| Package | Purpose |
|---------|---------|
| `next-auth` v5 | Authentication |
| `@tanstack/react-query` | Data fetching + caching |
| `react-hook-form` | Form management |
| `zod` | Schema validation |
| `shadcn/ui` | UI components |
| `tailwindcss` | Styling |
| `lucide-react` | Icons |

---

*This document is the source of truth for the Apply system architecture. All implementation should reference this document. Update it as decisions change.*
