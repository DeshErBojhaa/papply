# Apply — System Architecture Document

**Version**: 2.0
**Date**: 2026-02-22
**Status**: Design Complete — Ready for Implementation
**Changelog**: Updated to align with UI Blueprints v5 (22-screen user journey). Added saved jobs, resume AI parsing, toast system, enhanced application detail, weekly recap notifications, expanded employment types, application notes timeline, and comprehensive phased delivery plan.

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
14. [Saved Jobs System](#14-saved-jobs-system)
15. [File Storage](#15-file-storage)
16. [Resume AI Parsing Pipeline](#16-resume-ai-parsing-pipeline)
17. [Email Notifications](#17-email-notifications)
18. [Toast Notification System](#18-toast-notification-system)
19. [UI State Management](#19-ui-state-management)
20. [Deployment & Infrastructure](#20-deployment--infrastructure)
21. [Observability](#21-observability)
22. [Security & GDPR](#22-security--gdpr)
23. [Phased Delivery Plan](#23-phased-delivery-plan)
24. [Extension Architecture (v1.1)](#24-extension-architecture-v11)

---

## 1. Decision Summary

All product and technical decisions made during discovery, for quick reference.

| Decision | Choice |
| ---------- | -------- |
| Target audience | Small community (50–2000 users) |
| MVP scope | Web app only; browser extension in v1.1 |
| Timeline | No hard deadline, quality over speed |
| LLM provider | Multi-provider (Anthropic + OpenAI), abstracted behind interface |
| Matching strategy | TODO: Revisit. Structured rules for v1; add vector similarity later |
| Frontend | Next.js 14+ (App Router) + shadcn/ui + Tailwind |
| Deployment | Fly.io (Go API, Frankfurt), Vercel (frontend), Neon (Postgres), Upstash (Redis) |
| GDPR | Light touch: encrypt PII, support data deletion |
| Auth | NextAuth.js (email magic link + optional Google/GitHub OAuth) |
| File storage | Cloudflare R2 (S3-compatible, zero egress fees) |
| Cost strategy | All infrastructure on free tiers; only LLM API costs (~$40/mo) |
| User-submitted URLs | Design interface now, implement in v1.1 |
| Notifications | Email (new matches + daily digest + weekly recap) + in-app toasts. Not necessary for MVP. |
| Matching explainability | Show relevance score + match reasons with 7 weighted signals |
| Resume model | Single primary resume per application, changeable per application |
| Resume parsing | AI-powered multi-stage: upload → text extract → skill extraction → profile suggestions |
| Cover letter editing | Light edit (plain textarea) with regenerate + copy actions |
| Onboarding approach | Hybrid: questionnaire (4 steps) + resume upload with AI parsing + AI follow-up (skippable) + completion celebration screen |
| HTTP router | go-chi/chi v5 (middleware chaining, route groups) |
| Application statuses | applied/not interested |
| Saved jobs | Bookmark system with dedicated filter tab on job feed. Not necessary for MVP. |
| Data stores | Postgres (primary) + Redis (cache, queues, rate limits) |
| Repo structure | Monorepo (Go backend + Next.js frontend) |
| Architecture boundary | Go API (separate process) + Next.js frontend (separate process) |
| Employment types | full_time, contract, part_time, freelance, any |
| Credit balance UX | Out-of-credits screen with purchase CTA and alternatives |
| Error pages | Friendly 404 with navigation recovery |
| Delete account | Type-to-confirm destructive action pattern |
| Toast notifications | Bottom-right desktop, bottom-center mobile, 4s auto-dismiss, optional undo |
| Monetization | Credit system: users buy credits and spend them per application. New users get 5 credits on signup. |

---

## 2. System Overview

```md
┌─────────────────────────────────────────────────────────────────────┐
│                           USERS                                     │
│                     (Browser / Mobile)                               │
└──────────────┬──────────────────────────────────────┬───────────────┘
               │                                      │
               ▼                                      ▼
┌──────────────────────────────┐       ┌──────────────────────────────┐
│   Next.js Frontend            │       │   Browser Extension (v1.1)   │
│   (App Router + SSR)          │       │   Chrome MV3                 │
│                               │       │                              │
│   22 screens:                 │       │   - ATS field detection      │
│   - Landing + Auth (3)        │       │   - Autofill + resume upload │
│   - Onboarding (6 incl.      │       │   - Review panel             │
│     complete screen)          │       │   - Submit with approval     │
│   - Dashboard                 │       └──────────────┬───────────────┘
│   - Job feed + saved + detail │                      │
│   - Application workspace     │                      │
│     (generating + review)     │                      │
│   - Submitted confirmation    │                      │
│   - Application detail        │                      │
│   - Tracker (board + list)    │                      │
│   - Resumes                   │                      │
│   - Profile                   │                      │
│   - Settings + delete confirm │                      │
│   - Empty states + skeletons  │                      │
│   - Rate limit + 404 + toasts │                      │
└──────────────┬────────────────┘                      │
               │ HTTPS                                 │ HTTPS
               ▼                                       ▼
┌──────────────────────────────────────────────────────────────────┐
│                        Go Backend API                            │
│                     (REST/JSON, single binary)                   │
│                                                                  │
│  ┌────────────┐ ┌────────────┐ ┌──────────────┐ ┌────────────┐ │
│  │   Auth     │ │  Profile   │ │  Application │ │  AI/LLM    │ │
│  │  Middleware│ │  + Resume  │ │  Pipeline    │ │  Service   │ │
│  └────────────┘ └────────────┘ └──────────────┘ └────────────┘ │
│  ┌────────────┐ ┌────────────┐ ┌──────────────┐ ┌────────────┐ │
│  │   Jobs     │ │  Matching  │ │  Saved Jobs  │ │ Notification│ │
│  │   Feed     │ │  Engine    │ │  Service     │ │  Service   │ │
│  └────────────┘ └────────────┘ └──────────────┘ └────────────┘ │
│  ┌────────────┐ ┌────────────┐                                  │
│  │ Compliance │ │  Resume    │                                  │
│  │ + Audit    │ │  Parser    │                                  │
│  └────────────┘ └────────────┘                                  │
│                    Router: go-chi/chi v5                         │
└───────────┬──────────────┬──────────────┬───────────────────────┘
            │              │              │
            ▼              ▼              ▼
┌────────────────┐ ┌──────────────┐ ┌────────────────┐
│   PostgreSQL   │ │    Redis     │ │  Cloudflare R2 │
│                │ │              │ │                │
│  Core entities │ │  Job queues  │ │  Resume files  │
│  Saved jobs    │ │  Rate limits │ │  Cover letters │
│  App notes     │ │  Cache       │ │  Generated docs│
│  Audit trail   │ │  Credits     │ │  Data exports  │
│  Matching data │ │  AI cache    │ │                │
└────────────────┘ └──────────────┘ └────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│                    Background Workers                             │
│                  (same binary, goroutine-based)                   │
│                                                                  │
│  ┌──────────────────┐  ┌──────────────┐  ┌────────────────────┐ │
│  │  Job Ingestion   │  │  Match       │  │  Email Workers     │ │
│  │  (cron: 4x/day)  │  │  Recompute   │  │                    │ │
│  │                  │  │  (on ingest)  │  │  Daily digest      │ │
│  │  Sources:        │  │              │  │  (cron: daily 8am) │ │
│  │  - Greenhouse    │  │  Structured  │  │                    │ │
│  │  - Lever         │  │  scoring per │  │  Weekly recap      │ │
│  │  - Ashby         │  │  user        │  │  (cron: Mon 8am)   │ │
│  │  - RemoteOK      │  │              │  │                    │ │
│  │                  │  │              │  │  New match alerts   │ │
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

5. **Offline-safe AI.** AI features (cover letters, matching explanations, resume parsing) degrade gracefully — if the LLM is down, the user can still browse jobs, save them, and apply manually.

6. **Idempotent operations.** Job ingestion uses upsert. Workers are stateless and re-runnable. No side effects from retries.

7. **Progressive enhancement.** Start with structured matching rules, plain text editing, email notifications. Layer on vector search, rich editing, real-time updates later.

8. **Graceful degradation.** Every screen has three states: loading (skeleton shimmer), empty (helpful guidance), and error (recovery actions). No dead ends.

9. **Non-blocking UX.** Long-running operations (AI generation, resume parsing, match computation) show progress states and let users continue interacting with other parts of the app.

---

## 4. Repository Structure

Monorepo with clear separation between Go backend and Next.js frontend.

```md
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
│   │   │   ├── saved_jobs.go         # Bookmark/unbookmark, list saved
│   │   │   ├── resumes.go
│   │   │   ├── applications.go
│   │   │   ├── notes.go              # Application notes CRUD
│   │   │   └── health.go
│   │   │
│   │   ├── domain/                   # Domain models and business logic
│   │   │   ├── user/                 # User entity, validation, service
│   │   │   ├── job/                  # Job entity, validation, service
│   │   │   ├── savedjob/             # Saved/bookmarked jobs service
│   │   │   ├── resume/               # Resume entity, validation, service
│   │   │   ├── application/          # Application entity, state machine, service
│   │   │   ├── note/                 # Application notes (timestamped)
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
│   │   │   ├── resumeparser.go       # Resume AI parsing (skill extraction, experience detection)
│   │   │   ├── prompts/              # Prompt templates (embedded)
│   │   │   │   ├── cover_letter.tmpl
│   │   │   │   ├── form_answer.tmpl
│   │   │   │   ├── job_insight.tmpl
│   │   │   │   ├── phrase_extract.tmpl
│   │   │   │   └── resume_parse.tmpl # Resume skill/experience extraction prompt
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
│   │   │   │   ├── saved_jobs.go
│   │   │   │   ├── resumes.go
│   │   │   │   ├── applications.go
│   │   │   │   ├── notes.go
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
│   │   │       ├── weekly_recap.html # Weekly recap template
│   │   │       ├── new_matches.html
│   │   │       └── welcome.html
│   │   │
│   │   ├── worker/                   # Background worker orchestration
│   │   │   ├── scheduler.go          # Cron-like scheduler
│   │   │   ├── ingest_job.go         # Job ingestion worker
│   │   │   ├── match_job.go          # Match recomputation worker
│   │   │   ├── digest_job.go         # Daily digest worker
│   │   │   └── recap_job.go          # Weekly recap worker
│   │   │
│   │   └── errs/                     # Typed domain errors
│   │       └── errors.go
│   │
│   ├── go.mod
│   ├── go.sum
│   └── Makefile
│
├── frontend/                         # Next.js frontend
│   ├── src/
│   │   ├── app/                      # App Router pages
│   │   │   ├── layout.tsx            # Root layout with auth provider + toast provider
│   │   │   ├── page.tsx              # Landing page (unauthenticated)
│   │   │   ├── not-found.tsx         # 404 error page
│   │   │   ├── auth/
│   │   │   │   ├── signin/page.tsx
│   │   │   │   └── verify/page.tsx   # Magic link verification ("Check your email")
│   │   │   ├── onboarding/
│   │   │   │   ├── page.tsx          # Multi-step wizard (steps 1-5)
│   │   │   │   └── complete/page.tsx # Onboarding complete celebration screen
│   │   │   ├── dashboard/
│   │   │   │   ├── page.tsx          # Dashboard: stats, top matches, quick actions
│   │   │   │   ├── jobs/
│   │   │   │   │   ├── page.tsx      # Job feed with filters + saved tab + sort options
│   │   │   │   │   └── [id]/page.tsx # Job detail + match breakdown + skills match + credits
│   │   │   │   ├── applications/
│   │   │   │   │   ├── page.tsx      # Application tracker (kanban board + list view toggle)
│   │   │   │   │   └── [id]/page.tsx # Application detail: cover letter, notes timeline, status actions
│   │   │   │   ├── resumes/
│   │   │   │   │   └── page.tsx      # Resume manager with extracted skills display
│   │   │   │   ├── profile/
│   │   │   │   │   └── page.tsx      # Edit profile, skills, preferences
│   │   │   │   └── settings/
│   │   │   │       └── page.tsx      # Account settings, notifications, GDPR, delete confirm
│   │   │   └── api/
│   │   │       └── auth/
│   │   │           └── [...nextauth]/route.ts
│   │   │
│   │   ├── components/
│   │   │   ├── ui/                   # shadcn/ui components (auto-generated)
│   │   │   ├── layout/
│   │   │   │   ├── sidebar.tsx       # Navigation sidebar with icon + label
│   │   │   │   ├── header.tsx
│   │   │   │   └── mobile-nav.tsx
│   │   │   ├── landing/
│   │   │   │   ├── hero.tsx          # Hero section: headline, CTA, feature callouts
│   │   │   │   └── features.tsx      # Feature cards: discovery, AI letters, control
│   │   │   ├── jobs/
│   │   │   │   ├── job-card.tsx      # Job listing card with score badge + save bookmark
│   │   │   │   ├── job-filters.tsx   # Filter tabs: All, ≥80%, Remote, Berlin, <7d, Saved
│   │   │   │   ├── job-sort.tsx      # Sort dropdown: Relevance, Newest, Highest match
│   │   │   │   ├── match-reasons.tsx # 7-signal match breakdown display
│   │   │   │   ├── skills-match.tsx  # Skills with ✓ matched / ⚠ partial indicators
│   │   │   │   ├── job-detail.tsx
│   │   │   │   └── out-of-credits.tsx # Credit depleted screen with purchase CTA
│   │   │   ├── applications/
│   │   │   │   ├── application-card.tsx
│   │   │   │   ├── workspace-generating.tsx  # AI generation loading state
│   │   │   │   ├── workspace-review.tsx      # Editable cover letter + submit
│   │   │   │   ├── submitted-confirmation.tsx # Post-submit celebration + next steps
│   │   │   │   ├── application-detail.tsx     # Post-submit detail with timeline
│   │   │   │   ├── notes-timeline.tsx         # Timestamped notes with add form
│   │   │   │   ├── status-actions.tsx         # Phone Screen, On-site, Offer, Rejected, Withdraw
│   │   │   │   ├── status-badge.tsx
│   │   │   │   └── tracker-board.tsx          # Kanban board + list view toggle
│   │   │   ├── resumes/
│   │   │   │   ├── resume-upload.tsx           # Drop zone + uploading + parsing states
│   │   │   │   ├── resume-card.tsx             # Card with extracted skills tags + usage count
│   │   │   │   └── resume-upload-progress.tsx  # 3-state progress: upload → parse → done
│   │   │   ├── onboarding/
│   │   │   │   ├── step-basic-info.tsx
│   │   │   │   ├── step-roles.tsx
│   │   │   │   ├── step-skills.tsx
│   │   │   │   ├── step-resume.tsx
│   │   │   │   ├── step-ai-review.tsx
│   │   │   │   └── onboarding-complete.tsx
│   │   │   └── shared/
│   │   │       ├── loading-skeleton.tsx  # Shimmer skeletons matching real layouts
│   │   │       ├── empty-state.tsx       # Configurable empty state with icon + CTA
│   │   │       ├── confirm-dialog.tsx    # Generic confirmation modal
│   │   │       ├── delete-confirm.tsx    # Type-to-confirm destructive action
│   │   │       ├── toast-provider.tsx    # Toast container + positioning
│   │   │       └── credits-balance.tsx   # Credits remaining badge/banner
│   │   │
│   │   ├── lib/
│   │   │   ├── api.ts               # API client (fetch wrapper with auth headers)
│   │   │   ├── auth.ts              # NextAuth config
│   │   │   └── utils.ts             # Shared utilities
│   │   │
│   │   ├── hooks/
│   │   │   ├── use-jobs.ts          # Job feed with TanStack Query
│   │   │   ├── use-saved-jobs.ts    # Saved jobs with optimistic toggle
│   │   │   ├── use-applications.ts
│   │   │   ├── use-notes.ts         # Application notes CRUD
│   │   │   ├── use-profile.ts
│   │   │   ├── use-resumes.ts
│   │   │   ├── use-credits.ts       # Track credit balance + refresh
│   │   │   └── use-toast.ts         # Toast notification hook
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
├── docs/
│   ├── architecture.md
│   ├── api-spec.md
│   ├── decisions/
│   └── runbooks/
│
├── deploy/
│   ├── fly.toml                 # Go backend deployment
│   ├── vercel.json              # Next.js frontend deployment
│   └── docker/
│       ├── Dockerfile.backend
│       └── Dockerfile.frontend
│
├── .github/
│   └── workflows/
│       ├── ci.yml
│       └── deploy.yml
│
└── CLAUDE.md
```

---

## 5. Backend Architecture (Go)

### 5.1 Single Binary, Multiple Modes

The backend runs as a single binary that starts both the HTTP server and background workers. This avoids deployment complexity while maintaining logical separation. All domain services are initialized at startup and injected into handlers and workers via dependency injection.

The binary's startup sequence:
1. Load environment config (database URLs, API keys, feature flags)
2. Open database connections (Postgres pool, Redis client)
3. Initialize external service clients (R2 storage, Resend email, LLM providers)
4. Construct domain services (each receives only the dependencies it needs)
5. Configure HTTP router with middleware stack and route groups
6. Register background workers with cron scheduler
7. Start HTTP server and scheduler concurrently
8. Listen for shutdown signals, gracefully drain connections and workers

### 5.2 Middleware Stack

Ordered from outermost to innermost:

| Order | Middleware | Purpose |
|-------|-----------|---------|
| 1 | Recovery | Catch panics, return 500, log stack trace |
| 2 | Request ID | Generate unique ID, add to context + response header |
| 3 | Logger | Structured JSON logging (method, path, status, duration) |
| 4 | CORS | Allow frontend origin, credentials, standard headers |
| 5 | Rate Limit | Redis-backed, per-user (100 req/min) + per-IP (30 req/min unauthenticated) |
| 6 | Auth | Validate JWT from NextAuth, extract user ID into context. Skip for public routes (/healthz, /auth/*, landing page data) |

### 5.3 Typed Domain Errors

A centralized error type system that maps domain errors to HTTP status codes. Every service returns typed errors; the handler layer translates them to HTTP responses with consistent JSON structure.

| Error | Code | HTTP Status | When Used |
|-------|------|-------------|-----------|
| ErrNotFound | `not_found` | 404 | Job, application, resume doesn't exist |
| ErrValidation | `validation` | 400 | Invalid input, wrong file type, missing fields |
| ErrForbidden | `forbidden` | 403 | Accessing another user's resource |
| ErrConflict | `conflict` | 409 | Duplicate application to same job, duplicate saved job |
| ErrInsufficientCredits | `insufficient_credits` | 402 | Not enough credits to start an application |
| ErrUnavailable | `unavailable` | 503 | LLM provider down, external service failure |

### 5.4 Domain Services

Each service encapsulates business logic for its domain. Services never call each other's stores directly — they communicate through well-defined method calls.

| Service | Responsibilities | Dependencies |
|---------|-----------------|--------------|
| `user.Service` | Profile CRUD, onboarding completion, preference updates, GDPR export/deletion | UserStore |
| `job.Service` | Job CRUD, feed queries with filter/sort/pagination, credit balance checks | JobStore, Redis (cache) |
| `savedjob.Service` | Bookmark toggle (idempotent), list saved jobs, count saved | SavedJobStore |
| `resume.Service` | Upload (R2 + text extract), delete (cascade R2), set primary, list with skills | ResumeStore, FileStorage, AI (parser) |
| `application.Service` | Create draft, AI generation trigger, edit, submit (state machine), status transitions | ApplicationStore, AI, MatchingEngine, UserStore (credits) |
| `note.Service` | Create timestamped note on application, list notes for application | NoteStore |
| `matching.Engine` | Compute score for user×job pair, batch recompute, generate explanations | MatchStore, UserStore, JobStore |
| `notification.Service` | Dispatch welcome, new-match, digest, weekly recap emails | EmailService, UserStore, MatchStore |
| `compliance.Gate` | Source allowlist check, audit log writes, robots.txt respect | AuditStore |

### 5.5 Application State Machine

Enforce valid status transitions. The state machine validates every transition and logs it as an audit event.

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

**Interviewing sub-statuses**: The `interviewing` status supports optional sub-statuses for more granular tracking visible in the UI: `phone_screen`, `on_site`, `technical`, `final_round`. These are stored in the application's metadata and displayed on tracker cards and detail views, but do not affect state machine transitions — `interviewing` remains the canonical status.

Valid transitions:

| From | Valid To |
|------|----------|
| draft | submitted, withdrawn |
| submitted | interviewing, rejected, withdrawn |
| interviewing | offer, rejected, withdrawn |
| offer | accepted, declined |

Terminal states (no further transitions): `accepted`, `declined`, `rejected`, `withdrawn`.

---

## 6. Frontend Architecture (Next.js)

### 6.1 Tech Stack

| Layer | Choice | Rationale |
|-------|--------|-----------|
| Framework | Next.js 14+ (App Router) | SSR for landing page SEO, client components for interactive UI |
| UI components | shadcn/ui | Copy-paste components, fully customizable, Tailwind-native |
| Styling | Tailwind CSS | Consistent with shadcn/ui, utility-first |
| State/data fetching | TanStack Query (React Query) | Cache management, optimistic updates, background refetch |
| Auth | NextAuth.js v5 | Email magic links + OAuth, session management |
| Forms | React Hook Form + Zod | Type-safe validation |
| Icons | Lucide React | Consistent with shadcn/ui |
| Toasts | sonner (or custom) | Lightweight, accessible, supports undo actions |

### 6.2 Complete Screen Map (22 Screens)

The blueprint defines 22 unique screens, each with loading, empty, and error states as applicable.

```
/                                → Landing page (unauthenticated): hero, features, CTA
/auth/signin                     → Email input for magic link + Google/GitHub OAuth
/auth/verify                     → "Check your email" confirmation page
/onboarding                      → Multi-step wizard:
                                    Step 1: Basic info (name, region, seniority)
                                    Step 2: Target roles (multi-select + freeform)
                                    Step 3: Skills & preferences (tags, remote, employment)
                                    Step 4: Resume upload (drop zone → upload → AI parse)
                                    Step 5: AI profile review (optional, skippable)
/onboarding/complete             → Celebration screen + "scanning jobs" progress
/dashboard                       → Stats cards, top matches, quick actions
/dashboard/jobs                  → Job feed: filter tabs, sort dropdown, job cards with save
/dashboard/jobs?filter=saved     → Saved jobs filter (same page, filtered view)
/dashboard/jobs/[id]             → Job detail: description, 7-signal match, skills match, apply CTA
/dashboard/jobs/[id]             → Out of credits state (conditional, same route)
/dashboard/applications          → Tracker: kanban board + list view toggle
/dashboard/applications/[id]     → Application workspace (draft): generating → review states
/dashboard/applications/[id]     → Submitted confirmation (post-submit, one-time)
/dashboard/applications/[id]     → Application detail (post-submit): letter, notes, timeline, status
/dashboard/resumes               → Resume manager: upload, skills display, primary toggle, usage count
/dashboard/profile               → Edit: roles, skills, seniority, remote pref, region
/dashboard/settings              → Notifications, account, GDPR export, plan, delete
```

**Supplementary UI (not standalone routes):**
- Empty states (dashboard, tracker, job feed)
- Loading skeletons (dashboard, job feed) — shimmer matching real layout
- Delete account confirmation modal (type "DELETE" to confirm)
- Toast notifications (success, save, warning, error, undo)
- 404 error page

### 6.3 Navigation Sidebar

Present on all authenticated pages. Consistent icon + label pattern:

| Icon | Label | Route |
|------|-------|-------|
| 🏠 | Dashboard | /dashboard |
| 💼 | Jobs | /dashboard/jobs |
| 📝 | Applications | /dashboard/applications |
| 📄 | Resumes | /dashboard/resumes |
| 👤 | Profile | /dashboard/profile |
| ⚙️ | Settings | /dashboard/settings |

The sidebar collapses to icons only on smaller viewports. The ⚡ Apply logo in the sidebar header links to the dashboard.

### 6.4 Key UI Flows

**Job Feed → Apply Flow:**
```
Job Feed (list with score badges + bookmark toggles)
  → Filter tabs: All Jobs | ≥ 80% Match | Remote | Berlin | Posted < 7d | 🔖 Saved
  → Sort: Relevance | Newest | Highest match (| Date saved when on Saved tab)
  → Click job card
  → Job Detail page
    - Full description with requirements + nice-to-haves
    - Match score (e.g., "92%") with 7-signal breakdown:
      "✓ Title matches: Senior Backend Engineer"
      "✓ 4 of 5 required skills match"
      "✓ Seniority level matches"
      "✓ Remote matches your preference"
      "✓ EU region matches"
      "✓ Full-time matches"
      "✓ Posted 2 hours ago"
    - Skills Match section:
      "Go ✓" "PostgreSQL ✓" "REST APIs ✓" "Docker ✓" "Java ⚠"
    - [Start Application →] button with "5 credits remaining"
    - OR: Out of credits state with purchase CTA + alternative actions
  → Application Workspace (generating state)
    - AI generating cover letter with progress indicator
    - Resume card showing selected resume + match summary
  → Application Workspace (review state)
    - Editable cover letter textarea with [⟳ Regenerate] [📋 Copy] actions
    - Resume card with [Change resume] option
    - Match summary sidebar
    - Tip: "After submitting, you'll copy this cover letter to..."
    - [Save Draft] and [Submit Application ✓] buttons
  → Submitted Confirmation
    - 🎉 celebration moment
    - Next steps: copy cover letter, download resume, go to tracker
    - "1 credit used, 4 remaining"
  → Tracker updated with new "Submitted" card
```

**Onboarding Flow:**
```
Step 1: Basic Info → name, region, seniority selector (5 levels)
Step 2: Target Roles → common role chips + freeform input + multi-select
Step 3: Skills & Preferences → tag input, remote preference (4 options), employment type (4 options)
Step 4: Resume Upload →
  State 1: Drop zone (drag-and-drop or browse, PDF/DOCX, 5MB max)
  State 2: Uploading (progress bar with percentage + time remaining)
  State 3: AI Parsing (progressive checklist):
    ✓ Name, email, location
    ✓ 15 years experience detected
    ✓ 8 skills extracted
    ⟳ Analyzing work history...
Step 5: AI Profile Review (optional, skippable) →
  AI cards with suggestions:
    "Resume mentions Elasticsearch, Grafana, Laravel — add as skills?"
    "15 years experience but selected Senior — update to Staff?"
    "Customer service infrastructure experience — add Infrastructure Engineer to target roles?"
  Each card: [✓ Accept] [Reject] options
→ Complete Setup
→ Onboarding Complete screen:
  🎉 "You're all set!"
  Progress checklist: profile ready, scanning jobs, matching, daily digest
  [Go to Dashboard →]
```

**Application Detail (Post-Submit):**
```
Header: Job title, company, location, time since applied, status badge
Status Update Actions: Phone Screen | On-site | Offer | Rejected | Withdraw
Submitted Cover Letter: Full read-only text
Notes Section:
  - Timestamped notes (e.g., "Recruiter said they'll get back within 5 days" · 1d ago)
  - [Add] button for new note
Timeline:
  - Submitted · Feb 21, 2026 · 10:34 AM
  - Draft created · Feb 21, 2026 · 10:12 AM
  - Job discovered · Feb 20, 2026
Job Details sidebar: Match score, source, location, type
```

### 6.5 API Client Pattern

The frontend API client wraps fetch with automatic auth token injection, error parsing, and type safety. All hooks use TanStack Query for caching, deduplication, and background refetching.

Key API client methods:

| Method | Endpoint | Purpose |
|--------|----------|---------|
| `getJobs(params)` | `GET /v1/jobs` | Job feed with filters/sort/pagination |
| `getJob(id)` | `GET /v1/jobs/{id}` | Job detail |
| `getMatchScore(jobId)` | `GET /v1/jobs/{id}/match` | Match breakdown for current user |
| `saveJob(jobId)` | `POST /v1/saved-jobs` | Bookmark a job |
| `unsaveJob(jobId)` | `DELETE /v1/saved-jobs/{jobId}` | Remove bookmark |
| `getSavedJobs(params)` | `GET /v1/saved-jobs` | List bookmarked jobs |
| `startApplication(jobId)` | `POST /v1/applications` | Create draft + trigger AI |
| `updateApplication(id, data)` | `PATCH /v1/applications/{id}` | Save edits |
| `submitApplication(id)` | `POST /v1/applications/{id}/submit` | Submit with state validation |
| `updateStatus(id, status, sub)` | `POST /v1/applications/{id}/status` | Transition status |
| `addNote(appId, content)` | `POST /v1/applications/{id}/notes` | Add timestamped note |
| `getNotes(appId)` | `GET /v1/applications/{id}/notes` | List notes |
| `getCreditBalance()` | `GET /v1/users/me/credits` | Current credit balance |
| `uploadResume(file)` | `POST /v1/resumes` | Multipart upload |
| `getResumeParseStatus(id)` | `GET /v1/resumes/{id}/parse-status` | Poll AI parsing progress |

---

## 7. Database Design

### 7.1 Migration Strategy

Versioned migrations using `golang-migrate`. Migrations live in `backend/internal/store/postgres/migrations/` as numbered SQL files. Every schema change requires a corresponding up + down migration.

### 7.2 Schema

```sql
-- 001_initial.up.sql

-- Users
CREATE TABLE users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL DEFAULT '',
    credit_balance INTEGER NOT NULL DEFAULT 5,
    region        TEXT NOT NULL DEFAULT '',
    preferred_roles JSONB NOT NULL DEFAULT '[]',
    skills        JSONB NOT NULL DEFAULT '[]',
    seniority     TEXT NOT NULL DEFAULT '',
    remote_pref   TEXT NOT NULL DEFAULT 'any',
    employment_pref TEXT NOT NULL DEFAULT 'any',
    onboarded     BOOLEAN NOT NULL DEFAULT FALSE,
    notification_prefs JSONB NOT NULL DEFAULT '{"daily_digest": true, "new_matches": true, "weekly_recap": true}',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Resumes
CREATE TABLE resumes (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label         TEXT NOT NULL DEFAULT '',
    focus_role    TEXT NOT NULL DEFAULT '',
    file_key      TEXT NOT NULL,
    file_name     TEXT NOT NULL,
    file_hash     TEXT NOT NULL DEFAULT '',
    file_size     INTEGER NOT NULL DEFAULT 0,
    content_text  TEXT NOT NULL DEFAULT '',
    extracted_skills JSONB NOT NULL DEFAULT '[]',
    extracted_experience_years INTEGER,
    parse_status  TEXT NOT NULL DEFAULT 'pending',
    is_primary    BOOLEAN NOT NULL DEFAULT FALSE,
    usage_count   INTEGER NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_resumes_user_id ON resumes(user_id);

-- Jobs
CREATE TABLE jobs (
    id              TEXT PRIMARY KEY,
    source          TEXT NOT NULL,
    source_job_id   TEXT NOT NULL,
    url             TEXT NOT NULL DEFAULT '',
    apply_url       TEXT NOT NULL DEFAULT '',
    title           TEXT NOT NULL DEFAULT '',
    company         TEXT NOT NULL DEFAULT '',
    location        TEXT NOT NULL DEFAULT '',
    remote_type     TEXT NOT NULL DEFAULT '',
    seniority       TEXT NOT NULL DEFAULT '',
    employment_type TEXT NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    requirements    JSONB NOT NULL DEFAULT '[]',
    nice_to_haves   JSONB NOT NULL DEFAULT '[]',
    tags            JSONB NOT NULL DEFAULT '[]',
    required_phrases JSONB NOT NULL DEFAULT '[]',
    salary_min      INTEGER,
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

-- Saved Jobs (bookmarks)
CREATE TABLE saved_jobs (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id        TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, job_id)
);
CREATE INDEX idx_saved_jobs_user ON saved_jobs(user_id, created_at DESC);

-- Match Scores (precomputed per user-job pair)
CREATE TABLE match_scores (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id        TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    score         REAL NOT NULL,
    reasons       JSONB NOT NULL DEFAULT '[]',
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
    sub_status    TEXT NOT NULL DEFAULT '',
    cover_letter  TEXT NOT NULL DEFAULT '',
    form_answers  JSONB NOT NULL DEFAULT '{}',
    submitted_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, job_id)
);
CREATE INDEX idx_applications_user_id ON applications(user_id);
CREATE INDEX idx_applications_status ON applications(user_id, status);
CREATE INDEX idx_applications_submitted ON applications(user_id, submitted_at)
    WHERE submitted_at IS NOT NULL;

-- Application Notes (timestamped user notes per application)
CREATE TABLE application_notes (
    id              TEXT PRIMARY KEY,
    application_id  TEXT NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    content         TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_app_notes_app_id ON application_notes(application_id, created_at DESC);

-- Application Events (append-only audit trail)
CREATE TABLE application_events (
    id              TEXT PRIMARY KEY,
    application_id  TEXT NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    event_type      TEXT NOT NULL,
    old_status      TEXT,
    new_status      TEXT,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_app_events_app_id ON application_events(application_id);

-- Audit Log (system-wide compliance trail)
CREATE TABLE audit_log (
    id            TEXT PRIMARY KEY,
    user_id       TEXT,
    action        TEXT NOT NULL,
    entity_type   TEXT NOT NULL DEFAULT '',
    entity_id     TEXT NOT NULL DEFAULT '',
    metadata      JSONB NOT NULL DEFAULT '{}',
    ip_address    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_log_user ON audit_log(user_id);
CREATE INDEX idx_audit_log_action ON audit_log(action, created_at DESC);
```

### 7.3 Schema Changes vs Original Architecture

| Change | Rationale |
|--------|-----------|
| `saved_jobs` table | New bookmarking feature per UI blueprints |
| `application_notes` table | Timestamped notes shown in application detail timeline |
| `sub_status` on applications | Interviewing sub-statuses: phone_screen, on_site, etc. |
| `extracted_skills` on resumes | AI-parsed skills displayed on resume cards |
| `extracted_experience_years` on resumes | AI-detected experience level for profile suggestions |
| `parse_status` on resumes | Track multi-stage upload: pending → parsing → complete → failed |
| `usage_count` on resumes | "Used in N applications" display on resume cards |
| `nice_to_haves` on jobs | Separate from requirements per job detail blueprint |
| `notification_prefs` expanded | Added `weekly_recap` preference |
| `employment_pref` expanded | Now supports: full_time, contract, part_time, freelance, any |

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
POST  /v1/users/me/onboarding          → Complete onboarding (triggers match computation)
GET   /v1/users/me/stats               → Dashboard stats (apps today, total, matches, interviewing)
GET   /v1/users/me/credits             → { credit_balance: 5 }
POST  /v1/users/me/export              → Request data export (GDPR)
```

#### Resumes
```
GET   /v1/resumes                       → List my resumes (with extracted_skills, usage_count)
POST  /v1/resumes                       → Upload resume (multipart/form-data) → triggers AI parsing
GET   /v1/resumes/{id}                  → Get resume metadata + parse status
PUT   /v1/resumes/{id}                  → Update label/focus_role/primary
DELETE /v1/resumes/{id}                 → Delete resume (cascade R2 + decrement usage)
GET   /v1/resumes/{id}/download         → Download resume file (signed R2 URL)
GET   /v1/resumes/{id}/parse-status     → AI parsing progress { status, skills, experience_years }
```

#### Jobs
```
GET   /v1/jobs                          → Job feed (paginated, filtered, sorted)
       ?page=1&per_page=20
       &q=search+text
       &remote_type=remote
       &seniority=senior
       &source=greenhouse
       &min_score=0.5
       &posted_within=7d
       &filter=saved
       &sort=relevance|newest|highest_match|date_saved
GET   /v1/jobs/{id}                     → Job detail (includes requirements + nice_to_haves)
GET   /v1/jobs/{id}/match               → Match score + 7-signal reasons + skills match for current user
```

#### Saved Jobs
```
GET   /v1/saved-jobs                    → List saved jobs (paginated, sortable)
POST  /v1/saved-jobs                    → Save/bookmark a job { job_id }
DELETE /v1/saved-jobs/{job_id}          → Unsave/unbookmark a job
```

#### Applications
```
GET   /v1/applications                  → List my applications (?status=draft&page=1)
POST  /v1/applications                  → Start application (creates draft, triggers AI generation)
       body: { "job_id": "...", "resume_id": "..." (optional, uses primary) }
GET   /v1/applications/{id}             → Get application detail (includes notes, events timeline)
PATCH /v1/applications/{id}             → Update cover letter, form answers, resume_id
POST  /v1/applications/{id}/submit      → Submit application (status: draft → submitted)
POST  /v1/applications/{id}/status      → Change status
       body: { "status": "interviewing", "sub_status": "phone_screen" }
DELETE /v1/applications/{id}            → Withdraw/delete application
GET   /v1/applications/{id}/events      → Event/timeline history for this application
```

#### Application Notes
```
GET   /v1/applications/{id}/notes       → List notes (newest first) for application
POST  /v1/applications/{id}/notes       → Add note { content }
DELETE /v1/applications/{id}/notes/{nid}→ Delete a note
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
PUT   /v1/notifications/preferences     → Update preferences (daily_digest, new_matches, weekly_recap)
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
    "has_more": true,
    "total": 47
  }
}
```

The `total` field is included for display ("47 matches found") but may be approximate for performance.

### 8.3 Error Response Format

```json
{
  "error": {
    "code": "insufficient_credits",
    "message": "Not enough credits to start an application",
    "details": {
      "credit_balance": 0
    }
  }
}
```

The frontend uses the `code` field to render context-specific UI (e.g., the out-of-credits screen with a purchase CTA).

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

- **Primary provider**: Email (magic link via Resend). The verify page shows "Check your email" with the user's email, a resend button, and a "Use different email" link. Link expires in 10 minutes.
- **Optional OAuth**: Google, GitHub. Displayed as "or continue with" buttons below the magic link form. Connected providers shown in Settings page.
- **Session strategy**: JWT (stateless, Go backend validates)
- **JWT contains**: `{ sub: user_id, email: "...", iat: ..., exp: ... }`

### 9.3 Go Backend Auth Middleware

- Extracts `Authorization: Bearer <jwt>` header
- Validates signature using shared secret (symmetric HS256) or NextAuth's public key
- Injects `user_id` into request context
- First-time users auto-created in `users` table on first API call (just-in-time provisioning)
- Non-onboarded users are restricted to onboarding endpoints and their own profile

---

## 10. AI / LLM Integration

### 10.1 Provider Abstraction

The AI layer is behind a Go interface so providers can be swapped without touching business logic. The `Service` struct builds task-specific methods on top of the raw provider.

| Capability | Description |
|-----------|-------------|
| `GenerateText` | Raw text generation (system + user prompt) |
| `GenerateCoverLetter` | Job + user + resume → professional cover letter |
| `GenerateFormAnswers` | Common ATS questions + user profile → answers map |
| `ExtractJobInsights` | Job description → structured insights |
| `ExtractRequiredPhrases` | Job description → required skill phrases |
| `ParseResume` | Resume text → extracted skills, experience years, suggestions |
| `GenerateProfileSuggestions` | Resume + questionnaire → gap analysis + recommendations |

### 10.2 Provider Routing

Default routing by task (configurable):

| Task | Default Provider | Rationale |
|------|-----------------|-----------|
| Cover letter generation | Claude (Sonnet) | Strong at nuanced, professional writing |
| Form answer generation | Claude (Haiku) | Fast, cost-effective for shorter answers |
| Job insight extraction | GPT-4o-mini | Good at structured extraction, cheap |
| Required phrase extraction | GPT-4o-mini | Pattern matching task, speed matters |
| Match explanation generation | Claude (Haiku) | Natural language summaries |
| Resume parsing + skill extraction | Claude (Haiku) | Structured extraction from text |
| Profile suggestions (onboarding) | Claude (Haiku) | Compare resume vs questionnaire |

System falls back to the other provider if one fails.

### 10.3 Prompt Templates

Stored as Go `embed.FS` templates. Key templates:

**cover_letter.tmpl**: Takes job details, candidate profile, resume text. Outputs 250-350 word professional cover letter. Instructions emphasize authenticity, no buzzwords, specific examples.

**resume_parse.tmpl**: Takes extracted resume text. Returns structured JSON: skills array, experience years, job titles held, education, location. Used during onboarding Step 4 parsing and for resume card skill display.

**profile_suggestion.tmpl**: Takes resume parse result + onboarding questionnaire answers. Identifies gaps (skills in resume not listed), mismatches (experience level), and additional role suggestions. Returns structured suggestions for the AI review step.

### 10.4 Cost Management

- Cache AI responses in Redis (key: hash of input) — cover letter regeneration costs money
- Track token usage per user per day in Redis counters
- Set max_tokens conservatively (cover letters: 800, form answers: 400, insights: 600, resume parse: 500)
- Log all LLM calls to audit_log for cost analysis
- Resume parsing is a one-time cost per upload (not repeated)

---

## 11. Job Ingestion Pipeline

### 11.1 Architecture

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
│  │  HTTP call   │    │  per source  │    │  4. Seniority    │ │
│  └──────────────┘    └──────────────┘    │     inference    │ │
│                                          │  5. Requirements │ │
│                                          │     vs nice-to-  │ │
│                                          │     haves split  │ │
│                                          │  6. Dedup check  │ │
│                                          └────────┬─────────┘ │
│                                                    │           │
│                                          ┌─────────▼─────────┐ │
│                                          │  Batch Upsert     │ │
│                                          │  (100/transaction) │ │
│                                          └─────────┬─────────┘ │
│                                                    │           │
│                                          ┌─────────▼─────────┐ │
│                                          │  Trigger match    │ │
│                                          │  recomputation    │ │
│                                          │  for all users    │ │
│                                          └───────────────────┘ │
└────────────────────────────────────────────────────────────────┘
```

### 11.2 Source Connectors

| Source | Method | Rate Limit | Notes |
|--------|--------|------------|-------|
| Greenhouse | Boards API (per configured board) | Respect API terms | Standard JSON, well-structured |
| Lever | Postings API (per configured site) | Respect API terms | Standard JSON |
| Ashby | Job Board API (per configured board) | Respect API terms | Standard JSON |
| RemoteOK | Public JSON API (global) | Gentle rate limit | Single endpoint, all jobs |
| LinkedIn | Stub (v1.1, partner API) | N/A | Not implemented in v1 |
| Indeed | Stub (v1.1, partner API) | N/A | Not implemented in v1 |

### 11.3 Enrichment Pipeline

The enrichment step now separates requirements from nice-to-haves (displayed separately in the job detail blueprint):

1. AI phrase extraction (replace regex) — identifies required skills
2. Requirements vs nice-to-haves classification — AI separates "must have" from "nice to have" sections
3. Salary parsing from description text
4. Remote type inference (remote, hybrid, onsite)
5. Seniority inference from title and description
6. Dedup fingerprint check across sources

### 11.4 Reliability

| Aspect | Implementation |
|--------|---------------|
| Concurrency | Worker pool (max 4 concurrent source fetches) |
| Error handling | Multi-error aggregation, per-source error tracking |
| Retry | Exponential backoff, 3 retries per source |
| Rate limiting | Per-source rate limits (respect API terms) |
| Batch insert | Batch upsert (100 jobs per transaction) |
| Dedup | Fingerprint-based dedup across sources |
| Audit | Full audit trail in audit_log table |
| Scheduling | Cron-based (4x daily), configurable interval |
| Expired jobs | Marked `is_active = false` after 90 days, deleted after 180 |

---

## 12. Matching Engine

### 12.1 Structured Rules (v1)

The matching engine computes a score between 0.0 and 1.0 for each user-job pair. Each rule contributes a weighted score. The UI displays this as a percentage (e.g., "92%") with a 7-signal breakdown.

### 12.2 Rule Set

| Rule | Weight | Logic | UI Display |
|------|--------|-------|------------|
| **Title match** | 0.25 | Fuzzy match preferred_roles against job title | "✓ Title matches: Senior Backend Engineer" |
| **Skills overlap** | 0.25 | Count matched skills / total required skills | "✓ 4 of 5 required skills match" |
| **Seniority match** | 0.15 | Exact or adjacent level match | "✓ Seniority level matches" or "⚠ Requires Staff, you're Senior" |
| **Remote preference** | 0.15 | User's remote pref vs job's remote_type | "✓ Remote matches your preference" |
| **Location match** | 0.10 | Region overlap (if not remote) | "✓ EU region matches" |
| **Employment type** | 0.05 | Full-time/contract/part-time/freelance match | "✓ Full-time matches" |
| **Recency boost** | 0.05 | Jobs posted in last 7 days get full score, decay after | "✓ Posted 2 hours ago" |

### 12.3 Skills Match Display

In addition to the 7-signal breakdown, the job detail page shows a per-skill match:

| Indicator | Meaning | Example |
|-----------|---------|---------|
| ✓ (green) | Skill listed in user profile matches required skill | "Go ✓" |
| ⚠ (amber) | Skill partially matches or is related | "Java ⚠" (user has Go, not Java) |
| ✗ (gray) | Required skill not in user profile | "Kubernetes ✗" |

This is computed from the intersection of `jobs.requirements` and `users.skills` with fuzzy matching for related technologies.

### 12.4 Score Computation

```
final_score = Σ(rule.weight × rule.score) for all rules
```

Score is stored in `match_scores` table and recomputed:
- On new job ingestion (batch: all users × new jobs)
- On user profile update (batch: updated user × all active jobs)
- Incrementally, not full recomputation

The job feed supports filtering by minimum score (e.g., `≥ 80% Match` tab) and sorting by score.

### 12.5 Match Explanation Format

```json
{
  "score": 0.92,
  "reasons": [
    { "rule": "title_match", "score": 1.0, "icon": "✓", "detail": "Title matches: Senior Backend Engineer" },
    { "rule": "skills_overlap", "score": 0.8, "icon": "✓", "detail": "4 of 5 required skills match" },
    { "rule": "seniority_match", "score": 1.0, "icon": "✓", "detail": "Seniority level matches" },
    { "rule": "remote_pref", "score": 1.0, "icon": "✓", "detail": "Remote matches your preference" },
    { "rule": "location_match", "score": 1.0, "icon": "✓", "detail": "EU region matches" },
    { "rule": "employment_type", "score": 1.0, "icon": "✓", "detail": "Full-time matches" },
    { "rule": "recency", "score": 1.0, "icon": "✓", "detail": "Posted 2 hours ago" }
  ],
  "skills_match": [
    { "skill": "Go", "status": "matched" },
    { "skill": "PostgreSQL", "status": "matched" },
    { "skill": "REST APIs", "status": "matched" },
    { "skill": "Docker", "status": "matched" },
    { "skill": "Java", "status": "partial" }
  ]
}
```

---

## 13. Application Pipeline

### 13.1 End-to-End Flow

```
User clicks "Start Application →" on job detail page
    │
    ├─ IF insufficient credits:
    │    → Return 402 with credit_balance
    │    → Frontend shows out-of-credits screen
    │      (purchase CTA, save for later, alternative actions)
    │    → STOP
    │
    ▼
POST /v1/applications { job_id, resume_id? }
    │
    ├─ Check credit balance (users table)
    ├─ Check duplicate (UNIQUE user_id + job_id constraint)
    ├─ Get user profile + selected resume (or primary)
    ├─ Create application (status: draft)
    ├─ Create audit event: "created"
    ├─ Return application immediately (cover_letter empty)
    │
    ▼
Application Workspace — Generating State (frontend)
    │
    ├─ Show "Generating cover letter..." with AI indicator
    ├─ Show resume card with match summary sidebar
    ├─ Backend: AI generates cover letter asynchronously
    ├─ Frontend polls or uses callback for completion
    │
    ▼
Application Workspace — Ready for Review (frontend)
    │
    ├─ Display AI-generated cover letter in editable textarea
    ├─ [⟳ Regenerate] button to request new generation
    ├─ [📋 Copy] button for clipboard
    ├─ Resume card with [Change resume] option
    ├─ Tip: "After submitting, you'll copy this to [ATS name] form"
    ├─ User edits as needed
    ├─ [Save Draft] → PATCH /v1/applications/{id}
    │
    ▼
User clicks "Submit Application ✓"
    │
    ▼
POST /v1/applications/{id}/submit
    │
    ├─ Validate: status must be "draft"
    ├─ Transition: draft → submitted
    ├─ Set submitted_at timestamp
    ├─ Decrement user credit balance
    ├─ Increment resume usage_count
    ├─ Create audit event: "submitted"
    │
    ▼
Submitted Confirmation Screen
    │
    ├─ 🎉 "Application Submitted!" celebration
    ├─ Next steps:
    │   - Copy cover letter and apply on [ATS source] ↗
    │   - Download resume to upload
    │   - Track status in application tracker
    │   - Included in daily digest
    ├─ "1 credit used, 4 remaining"
    ├─ [Go to Tracker →] and [Browse More Jobs] buttons
    │
    ▼
Application Detail (Post-Submit)
    │
    ├─ Read-only cover letter
    ├─ Status update buttons: Phone Screen | On-site | Offer | Rejected | Withdraw
    ├─ Notes section with timestamped entries + add form
    ├─ Timeline: submitted, draft created, job discovered
    ├─ Job details sidebar: match score, source, location, type
    │
    ▼
Tracker Board shows card under appropriate column
    │
    ├─ User manually updates status as they progress
    ├─ POST /v1/applications/{id}/status { status, sub_status }
    ├─ State machine validates transition
    ├─ Each change logged as application_event
    │
    ▼
Terminal state: accepted / rejected / declined / withdrawn
```

### 13.2 Credit Balance System

Credits (1 per application) are enforced at multiple levels:

| Layer | Enforcement |
|-------|------------|
| Backend (Postgres) | `users.credit_balance` is decremented on submit |
| Backend (API) | `POST /v1/applications` returns 402 if credits are insufficient |
| Frontend (header) | Dashboard shows "Credits remaining: 5" |
| Frontend (job detail) | CTA shows remaining count: "5 credits remaining" |
| Frontend (out-of-credits screen) | Full-page experience with purchase CTA and alternatives |
| Frontend (toast) | Warning toast: "1 credit remaining" after applying |
| Frontend (submitted) | "1 credit used, 4 remaining" on confirmation screen |

The `GET /v1/users/me/credits` endpoint returns `{ credit_balance }` for the frontend.

---

## 14. Saved Jobs System

### 14.1 Overview

Users can bookmark jobs for later review. This is a lightweight feature that enhances the job discovery experience by letting users curate a shortlist without committing to an application.

### 14.2 Behavior

- **Toggle**: Bookmark icon on each job card in the feed. Click to save, click again to unsave. Idempotent operations.
- **Saved tab**: The job feed has a "🔖 Saved" filter tab that shows only bookmarked jobs.
- **Sort**: When viewing saved jobs, an additional sort option "Date saved" is available.
- **Count**: The saved tab shows count: "3 saved jobs".
- **Undo**: Unsaving shows a toast with an "Undo" action (4s window).
- **Independence**: Saved jobs are independent of applications. Saving a job does not create an application. Starting an application does not save the job.

### 14.3 Data Model

The `saved_jobs` table is a simple join table with a unique constraint on `(user_id, job_id)`. The `created_at` timestamp enables "Date saved" sorting. When a job becomes inactive (expired), saved entries remain but the job card shows an "Expired" indicator.

### 14.4 Optimistic Updates

The frontend uses TanStack Query's optimistic update pattern for bookmark toggling:
1. Immediately update the UI (add/remove bookmark icon fill)
2. Send API request in background
3. If request fails, roll back the UI change and show error toast

---

## 15. File Storage

### 15.1 Cloudflare R2

Chosen for: S3-compatible API, zero egress fees, generous free tier (10GB storage, 10M requests/month).

### 15.2 Storage Layout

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

### 15.3 Interface

The storage interface supports upload, download, delete, and signed URL generation. Resume downloads use short-lived signed URLs (15 minutes) to prevent URL sharing.

### 15.4 Resume Upload Flow

```
Frontend (drag-and-drop or file picker)
    │
    ▼
POST /v1/resumes (multipart/form-data)
    │
    ├─ Validate: PDF or DOCX, max 5MB
    ├─ Compute SHA-256 hash (dedup check)
    ├─ Upload to R2: resumes/{user_id}/{resume_id}/{filename}
    ├─ Extract plain text from PDF/DOCX (for matching)
    ├─ Store metadata in Postgres (file_key, file_name, file_hash, content_text)
    ├─ Set parse_status = 'parsing'
    ├─ If first resume, set as primary
    ├─ Return resume record immediately (parse_status: 'parsing')
    │
    ▼
Background: AI Resume Parsing (async)
    │
    ├─ Send extracted text to AI
    ├─ Extract: skills, experience_years, job titles, education
    ├─ Update resume record: extracted_skills, extracted_experience_years
    ├─ Set parse_status = 'complete'
    │
    ▼
Resume available with full skill display
```

---

## 16. Resume AI Parsing Pipeline

### 16.1 Overview

The resume AI parsing pipeline is a core differentiator. It transforms a passive PDF upload into an active profile-building experience with progressive feedback.

### 16.2 Three-Stage Upload UX

The frontend shows three distinct stages during resume upload:

**Stage 1 — File Upload**: Progress bar with percentage and estimated time remaining. The file is uploading to the backend which streams it to R2.

**Stage 2 — AI Parsing**: After the file is stored, the backend begins AI extraction. The frontend shows a progressive checklist:
- ✓ Name, email, location (extracted from text)
- ✓ N years experience detected
- ✓ N skills extracted
- ⟳ Analyzing work history...

The frontend polls `GET /v1/resumes/{id}/parse-status` every 2 seconds until status is `complete`.

**Stage 3 — Complete**: All checks marked complete. The resume card now displays extracted skill tags and the "Continue" button becomes active.

### 16.3 Parse Status Model

```
pending → parsing → complete
                  → failed
```

| Status | Meaning | Frontend Behavior |
|--------|---------|------------------|
| `pending` | File uploaded, parsing not started | Show upload complete, waiting |
| `parsing` | AI extraction in progress | Show progressive checklist |
| `complete` | Skills and experience extracted | Show full resume card with skills |
| `failed` | AI extraction failed | Show resume card without skills, allow manual use |

### 16.4 AI Profile Suggestions (Onboarding Step 5)

After resume parsing completes during onboarding, the AI compares the parsed resume against the questionnaire answers to generate profile refinement suggestions:

| Suggestion Type | Example |
|----------------|---------|
| Missing skills | "Resume mentions Elasticsearch, Grafana, Laravel but you didn't list them as skills" |
| Experience mismatch | "15 years experience but you selected Senior — update to Staff?" |
| Additional roles | "Customer service infrastructure experience — add Infrastructure Engineer to target roles?" |

Each suggestion is presented as a card with accept/reject actions. This step is always skippable via "Skip this step" link. Accepting suggestions updates the user profile immediately via `PUT /v1/users/me`.

---

## 17. Email Notifications

### 17.1 Provider: Resend

Simple API, generous free tier (3,000 emails/month), supports custom domains.

### 17.2 Email Types

| Email | Trigger | Content | Cron |
|-------|---------|---------|------|
| **Magic link** | Auth sign-in | Login link (handled by NextAuth + Resend) | On demand |
| **Welcome** | After onboarding complete | Welcome message, quick tips, what to expect | On demand |
| **New match alerts** | After ingestion, if user has matches ≥ 85% score | Top new high-score matches | After each ingestion |
| **Daily digest** | Daily at 8am UTC | New matches, pending drafts count, status updates summary | `0 8 * * *` |
| **Weekly recap** | Monday at 8am UTC | Applications submitted, currently interviewing, new matches this week, market insights | `0 8 * * 1` |

### 17.3 Daily Digest Content

Per the UI blueprint, the daily digest email includes:
- **New matches section**: Top 3 new matches with company, title, location, and match percentage
- **Drafts pending**: Count of draft applications awaiting review
- **Weekly summary stats**: Applications submitted, currently interviewing, new matches this week
- **CTA**: "Open Apply →" button linking to dashboard
- **Footer**: Unsubscribe link + manage preferences link

### 17.4 Notification Preferences

Users control three independent toggles in Settings:

| Preference | Default | Description |
|-----------|---------|-------------|
| `daily_digest` | true | Summary of new matches and application updates |
| `new_matches` | true | Email when a job scores ≥ 85% match |
| `weekly_recap` | true | Application stats and market insights |

### 17.5 Implementation

Templates are embedded Go HTML templates. Workers query each user's preferences before sending. New match alerts are triggered after ingestion completes. Digest and recap workers run on cron schedules.

---

## 18. Toast Notification System

### 18.1 Overview

Toast notifications provide transient, non-blocking feedback for user actions. They appear at the bottom-right on desktop and bottom-center on mobile, auto-dismiss after 4 seconds, and optionally support undo actions.

### 18.2 Toast Variants

| Variant | Icon | Example | Action |
|---------|------|---------|--------|
| Success (green) | ✓ | "Application submitted — Senior Backend Engineer at Stripe" | Dismiss |
| Save (blue) | 💾 | "Draft saved — Auto-saved 2 seconds ago" | Dismiss |
| Warning (amber) | ⚠ | "1 application remaining today — Limit resets at midnight UTC" | Dismiss |
| Undo (gray) | 🗑 | "Job removed from saved" | Undo + Dismiss |
| Error (red) | ✕ | "Submission failed — Please try again." | Retry + Dismiss |

### 18.3 Frontend Implementation

The toast system is entirely client-side. A `ToastProvider` wraps the app layout and manages a queue of toast messages. The `useToast` hook provides a simple API for triggering toasts from any component.

Toasts are queued (max 3 visible simultaneously) and stack vertically. Each toast has a dismiss button (✕). Undo toasts trigger a callback if clicked within the 4-second window, reversing the last action.

### 18.4 Toast Triggers

| User Action | Toast |
|-------------|-------|
| Application submitted | Success: "Application submitted" |
| Draft auto-saved | Save: "Draft saved — Auto-saved Ns ago" |
| Cover letter regenerated | Success: "Cover letter regenerated" |
| Job saved/bookmarked | Save: "Job saved" |
| Job unsaved | Undo: "Job removed from saved" with Undo action |
| First app of day submitted | Warning: "1 application remaining today" |
| API error on submit | Error: "Submission failed" with Retry action |
| Profile updated | Success: "Profile updated — Recomputing matches" |
| Resume uploaded | Success: "Resume uploaded — Parsing skills" |
| Resume deleted | Undo: "Resume deleted" (no actual undo — just confirmation) |
| Note added | Success: "Note added" |

---

## 19. UI State Management

### 19.1 Loading States (Skeletons)

Every data-dependent page has a shimmer skeleton that mirrors the real layout to prevent layout shift when content loads. The skeleton uses pulsing gray placeholder blocks.

| Page | Skeleton Elements |
|------|------------------|
| Dashboard | Stat cards (4 rectangles), top matches (2 card shapes) |
| Job Feed | Filter tabs bar, 5 job card shapes with score badge placeholders |
| Job Detail | Title block, description block, match breakdown (7 lines) |
| Application Workspace | Cover letter textarea block, resume card block |
| Tracker | Column headers + card placeholders per column |

### 19.2 Empty States

First-time users and fresh accounts see helpful empty states instead of blank pages:

| Page | Empty State |
|------|-------------|
| Dashboard | "Finding your matches..." with explanation that scanning takes a few hours. Stats show 0/0/0 with available count. CTAs: Browse All Jobs, Complete Your Profile |
| Tracker | "No applications yet" with illustration. CTA: "Browse Jobs →" |
| Job Feed | "No matches found" if filters too narrow. CTA: "Clear filters" or "Adjust your profile" |
| Resumes | "No resumes uploaded" with upload CTA |

### 19.3 Error States

| Scenario | Behavior |
|----------|----------|
| API timeout | Retry button in place of content, toast error notification |
| 404 page | Friendly "Page not found" with 🔍 icon. CTAs: "Go to Dashboard", "Browse Jobs" |
| AI generation failure | Cover letter textarea shows "Generation failed" with manual writing option |
| Resume parse failure | Resume card shows without skills, parse_status: failed, resume still usable |
| Network offline | Global banner: "You're offline. Some features may not work." |

### 19.4 Delete Account Confirmation

Destructive actions use a type-to-confirm pattern to prevent accidents:

1. User clicks "Delete Account" in Settings danger zone
2. Modal appears with clear consequences list:
   - Your profile, preferences, and skills
   - All uploaded resumes
   - All applications, cover letters, and form answers
   - Your complete application history
3. User must type "DELETE" in input field
4. Confirm button is disabled until exact match
5. On confirm: `DELETE /v1/users/me` → cascade deletes all data + R2 files → redirect to landing page

---

## 20. Deployment & Infrastructure

### 20.1 Infrastructure Stack

Best-of-breed free tiers, each service chosen for its strengths. See [infrastructure evaluation](infrastructure.md) for full comparison.

| Component | Service | Why |
|-----------|---------|-----|
| Go Backend | Fly.io (Frankfurt) | Always-on free VMs, EU region, fits Go's low memory footprint |
| Frontend | Vercel | Native Next.js hosting, edge CDN, preview deploys, frees a Fly VM slot |
| PostgreSQL | Neon (Frankfurt) | Managed, PITR, connection pooling, scale-to-zero, no ops burden |
| Redis | Upstash | Serverless, pay-per-command, matches bursty usage pattern |
| File Storage | Cloudflare R2 | S3-compatible, zero egress fees |
| Email | Resend | React templates, NextAuth integration, 3K emails/mo free |

### 20.2 Deployment Architecture

```
┌──────────────────────────┐     ┌──────────────────────────┐
│   Vercel                  │     │   Fly.io (Frankfurt)      │
│                           │     │                           │
│  Next.js Frontend         │     │  Go Backend               │
│  (edge CDN, SSR)          │────▶│  (free shared VM, 256MB)  │
│  Preview deploys on PRs   │     │  API + Workers             │
└───────────────────────────┘     └──────────┬────────────────┘
                                             │
                              ┌──────────────┼──────────────┐
                              │              │              │
                   ┌──────────▼──────┐ ┌─────▼──────┐ ┌────▼───────────┐
                   │  Neon Postgres   │ │  Upstash   │ │  Cloudflare R2 │
                   │  (Frankfurt,     │ │  Redis     │ │  (10GB, zero   │
                   │   0.5GB free)    │ │  (10K/day) │ │   egress)      │
                   └─────────────────┘ └────────────┘ └────────────────┘

External:
  Anthropic API  ·  OpenAI API  ·  Resend  ·  Sentry
```

### 20.3 Estimated Monthly Cost

| Service | Tier | Est. Cost |
|---------|------|-----------|
| Fly.io Go backend | Free shared VM (256MB, Frankfurt) | $0* |
| Vercel frontend | Free (Hobby tier, 100GB bandwidth) | $0** |
| Neon Postgres | Free (0.5GB storage, 190 compute hrs) | $0 |
| Upstash Redis | Free (256MB, 10K commands/day) | $0 |
| Cloudflare R2 | Free (10GB, zero egress) | $0 |
| Resend | Free (3K emails/mo, 100/day) | $0 |
| Anthropic API | ~50 users × 2 apps/day × ~$0.01/app + resume parsing | ~$35 |
| OpenAI API | Insights + extraction | ~$10 |
| **Total** | | **~$45/mo** |

\* Fly free tier may be legacy-only for new orgs. Budget ~$5-10/mo if unavailable.
\*\* Vercel Hobby is non-commercial. Credit monetization likely requires Pro ($20/mo).

### 20.4 CI/CD

GitHub Actions:
1. **CI** (`ci.yml`): On PR — lint (golangci-lint + ESLint), test (Go + Jest), build both binaries
2. **Deploy backend** (`deploy.yml`): On merge to main — build Docker image, deploy to Fly.io
3. **Deploy frontend**: Vercel GitHub integration — auto-deploy on push to main, preview deploys on PRs

---

## 21. Observability

### 21.1 Logging

Structured JSON logging (Go `slog`). Every request logged with method, path, status, duration, user_id, request_id.

### 21.2 Metrics

For v1, Fly.io built-in metrics (CPU, memory, request count) cover the backend, and Vercel Analytics covers frontend performance. Add Prometheus-style metrics later if needed. Key business metrics tracked in Postgres:
- Daily application count per user
- Daily AI generation count
- Job ingestion success/failure rates
- Match computation duration

### 21.3 Error Tracking

Sentry (free tier) for both frontend and backend error tracking. Frontend Sentry captures unhandled exceptions and component errors. Backend Sentry captures panics and critical service errors.

---

## 22. Security & GDPR

### 22.1 Security

| Concern | Approach |
|---------|----------|
| Transport encryption | TLS everywhere (Fly.io for API, Vercel for frontend, Neon for DB connections) |
| PII at rest | Postgres column-level encryption for email; R2 server-side encryption |
| SQL injection | Parameterized queries via pgx (no string interpolation) |
| XSS | Next.js default escaping + CSP headers |
| CSRF | SameSite cookies + CORS |
| Rate limiting | Redis-backed per-user + per-IP limits |
| API auth | JWT validation on every request |
| File upload | Type validation (PDF/DOCX only), size limit (5MB), SHA-256 hash for integrity |

### 22.2 GDPR (Light Touch)

| Requirement | Implementation |
|-------------|---------------|
| Consent | Terms acceptance during sign-in, stored in users table |
| Data access | `POST /v1/users/me/export` → generates JSON with all user data |
| Data deletion | `DELETE /v1/users/me` → type-to-confirm dialog → cascades through all tables + deletes R2 files + clears Redis keys |
| Data minimization | Only collect what's needed for matching and applications |
| Encryption | PII encrypted at rest, TLS in transit |
| Retention | Expired jobs marked inactive after 90 days, deleted after 180 days |

### 22.3 Account Deletion Cascade

When `DELETE /v1/users/me` is executed, the following cascade occurs:
1. Delete all R2 files: `resumes/{user_id}/**`, `generated/{user_id}/**`, `exports/{user_id}/**`
2. Delete Redis keys: `daily_limit:{user_id}:*`, `feed_cache:{user_id}`, `ai_cache:{user_id}:*`
3. Database cascade: `ON DELETE CASCADE` handles all foreign key references (resumes, applications, notes, events, saved_jobs, match_scores)
4. Delete user row
5. Log to audit_log (anonymized): action "account_deleted", no user_id retained
6. Send confirmation email, then delete email record

---

## 23. Phased Delivery Plan

The implementation is broken into 10 focused phases, each with a clear scope boundary and deliverable. Phases are ordered by dependency — each builds on the previous. Each phase is small enough to be implemented and tested independently.

---

### Phase 1: Project Scaffolding & Infrastructure
**Goal**: Monorepo structure, build pipeline, deployment infrastructure, and database with migrations running.

**Scope**:
- Initialize monorepo: Go backend + Next.js frontend in single repo
- Go backend: `cmd/server/main.go` entry point, config loading from environment variables, health endpoint (`GET /healthz`)
- Database: Neon Postgres connection pool setup with pgx, golang-migrate integration, first migration (`001_initial.up.sql`) with `users` table only
- Redis: Upstash connection setup with go-redis, basic ping/health check
- Next.js frontend: App Router scaffolding, root layout, Tailwind + shadcn/ui setup, basic landing page placeholder
- Deployment: Dockerfile for Go backend + `fly.toml`, `vercel.json` for frontend, GitHub Actions CI (lint + test + build), Fly.io backend deploy + Vercel frontend auto-deploy
- CLAUDE.md: AI assistant instructions for the repo

**Key Technical Decisions**:
- Go module path and package naming convention
- Environment variable naming convention (e.g., `APPLY_DATABASE_URL`)
- Migration numbering scheme
- Docker multi-stage build pattern

**Deliverable**: Backend deploys to Fly.io, frontend deploys to Vercel. Health endpoint returns 200. Neon database migrations run on startup. CI pipeline passes on every PR.

---

### Phase 2: Authentication & User Management
**Goal**: Users can sign up via magic link, see the landing page, and have their account created in the database.

**Scope**:
- NextAuth.js v5 configuration: email provider (magic link via Resend), optional Google + GitHub OAuth
- Auth pages:
  - Landing page (`/`) with hero, feature highlights, "Start Free →" CTA (screen 1)
  - Sign-in page (`/auth/signin`) with email input + OAuth buttons (screen 2)
  - Verify page (`/auth/verify`) with "Check your email" confirmation, resend button, "Use different email" link (screen 3)
- JWT flow: NextAuth creates session → JWT with `{ sub, email, iat, exp }` → sent as Bearer token to Go backend
- Go auth middleware: validate JWT, extract user_id, inject into context, skip for public routes
- Just-in-time user creation: first API call with unknown JWT subject → create user row with defaults
- User endpoints: `GET /v1/users/me`, `PUT /v1/users/me`
- Go middleware stack: Recovery, Request ID, Logger, CORS, Auth (rate limiting deferred)
- Typed domain errors: `ErrNotFound`, `ErrValidation`, `ErrForbidden`, etc.
- API client (`lib/api.ts`): fetch wrapper with automatic Bearer token injection, typed error handling

**Key Technical Decisions**:
- JWT signing: symmetric HS256 with shared secret between NextAuth and Go
- Session strategy: JWT (stateless)
- Auto-creation: users created with `onboarded: false`

**Deliverable**: User can visit landing page, click "Start Free", enter email, receive magic link, click to verify, and be redirected into the app (empty dashboard placeholder). Go backend validates JWT and creates user record.

---

### Phase 3: Onboarding Wizard (Steps 1–4)
**Goal**: New users complete a 4-step onboarding questionnaire and upload their resume.

**Scope**:
- Onboarding page (`/onboarding`) with multi-step wizard component
- Step 1 — Basic Info (screen 4): Name input, region dropdown, seniority selector (Junior/Mid/Senior/Staff/Principal)
- Step 2 — Target Roles (screen 5): Common role chips (10 presets) + freeform text input, multi-select with chip display
- Step 3 — Skills & Preferences (screen 6): Tag-based skill input (autocomplete optional), remote preference (4 options: Remote only/Hybrid/On-site/No preference), employment type (4 options: Full-time/Contract/Part-time/Freelance)
- Step 4 — Resume Upload (screen 7): Drag-and-drop zone, file picker fallback, PDF/DOCX validation, 5MB limit
- Resume upload three-stage UX (screen 7B):
  - Stage 1: Uploading with progress bar (percentage + time remaining)
  - Stage 2: "Extracting your experience..." placeholder (AI parsing deferred to Phase 4)
  - Stage 3: Upload complete confirmation
- Backend:
  - `PUT /v1/users/me` for saving each step's data
  - `POST /v1/resumes` (multipart) for resume upload
  - R2 file storage: upload resume to `resumes/{user_id}/{resume_id}/{filename}`
  - Text extraction from PDF (use Go PDF library) and DOCX (unzip + parse XML)
  - Store `content_text` on resume record for matching
  - `resumes` table with all fields
- Form validation: React Hook Form + Zod schemas for each step
- Step navigation: back/continue buttons, progress indicator, step state persistence

**Key Technical Decisions**:
- Text extraction library: `pdfcpu` or `unidoc` for PDF, standard zip for DOCX
- File upload: multipart/form-data, streamed to R2
- Step data: persisted to backend after each step (not just at end)

**Deliverable**: New user completes 4-step wizard, each step saves to backend. Resume uploaded to R2, text extracted, stored in database. User redirected to Step 5 placeholder or completion.

---

### Phase 4: Resume AI Parsing & Onboarding Steps 5–6
**Goal**: AI parses uploaded resumes, suggests profile improvements, and onboarding completion triggers match computation.

**Scope**:
- Resume AI parsing pipeline:
  - After text extraction, send `content_text` to AI (Claude Haiku) for structured extraction
  - Extract: skills array, experience_years, job titles, education
  - Update resume: `extracted_skills`, `extracted_experience_years`, `parse_status`
  - Parse status progression: `pending → parsing → complete / failed`
  - `GET /v1/resumes/{id}/parse-status` endpoint for frontend polling (2s interval)
- Onboarding Step 4 updated:
  - Resume upload now shows full 3-stage UX including AI parsing progress checklist:
    - ✓ Name, email, location
    - ✓ N years experience detected
    - ✓ N skills extracted
    - ⟳ Analyzing work history...
- Step 5 — AI Profile Review (screen 8):
  - `POST /v1/users/me/onboarding/suggestions` → AI compares resume parse vs questionnaire answers
  - Returns structured suggestions: missing skills, experience mismatch, additional roles
  - Frontend: suggestion cards with accept/reject actions per card
  - "Skip this step" link always visible
  - Accepting suggestions → `PUT /v1/users/me` to update profile
- Onboarding Complete (screen 9):
  - `POST /v1/users/me/onboarding` → sets `onboarded: true`
  - Celebration screen: 🎉 "You're all set!"
  - Progress checklist: profile ready, scanning jobs, matching, daily digest
  - "Go to Dashboard →" CTA
- AI provider abstraction:
  - `Provider` interface with `GenerateText` method
  - Anthropic implementation (Claude Sonnet + Haiku)
  - OpenAI implementation (GPT-4o-mini)
  - Router: task → provider mapping
- Prompt templates: `resume_parse.tmpl`, `profile_suggestion.tmpl`

**Key Technical Decisions**:
- AI parsing is async: resume record created immediately, parsing runs in background
- Frontend polls for parse status rather than WebSocket (simpler, sufficient for this use case)
- Failed parsing is non-blocking: resume remains usable without extracted skills

**Deliverable**: Resume upload shows progressive AI parsing. AI suggests profile improvements. Onboarding completes with celebration screen. AI provider layer operational.

---

### Phase 5: Job Ingestion & Basic Job Feed
**Goal**: Jobs are ingested from 4 ATS platforms and displayed in a paginated, filterable feed.

**Scope**:
- Job ingestion pipeline:
  - Source interface with Fetch() method
  - 4 connectors: Greenhouse, Lever, Ashby, RemoteOK
  - Compliance gate: allowlist check before any HTTP call, audit log
  - Worker pool: max 4 concurrent source fetches
  - Enrichment: AI phrase extraction, salary parsing, remote type inference, seniority inference, requirements vs nice-to-haves separation
  - Dedup: fingerprint-based across sources
  - Batch upsert: 100 jobs per transaction, `ON CONFLICT DO UPDATE`
  - Retry: 3x with exponential backoff
  - Cron scheduler: `robfig/cron`, 4x daily
- `jobs` table with all fields including `nice_to_haves`
- Job feed API:
  - `GET /v1/jobs` with pagination (cursor-based), filtering (remote_type, seniority, source, q search), sorting (newest, title)
  - `GET /v1/jobs/{id}` with full description, requirements, nice-to-haves
- Frontend:
  - Job feed page (screen 11): job cards with company initial avatar, title, company, location, tags, posted time
  - Basic filter tabs: All Jobs
  - Sort dropdown: Newest (match-based sort deferred to Phase 6)
  - Job detail page (screen 13): full description, requirements list, nice-to-haves list
  - Loading skeletons for job feed and job detail
  - Empty state: "No jobs found" with filter suggestions

**Key Technical Decisions**:
- Job cards show company initial as avatar (colored circle with first letter)
- Ingestion runs on startup for first-time setup + 4x daily cron
- Posted time shown as relative ("2h ago", "1d ago")

**Deliverable**: Jobs ingested from 4 sources on schedule. User browses paginated job feed, applies filters, views full job details. Skeletons load while data fetches.

---

### Phase 6: Matching Engine & Scored Job Feed
**Goal**: Jobs are ranked by match score with 7-signal explainable breakdown. Scores displayed throughout the UI.

**Scope**:
- Matching engine:
  - 7 structured rules with weights (title: 0.25, skills: 0.25, seniority: 0.15, remote: 0.15, location: 0.10, employment: 0.05, recency: 0.05)
  - Score computation: weighted sum → 0.0 to 1.0
  - `match_scores` table: precomputed per user×job pair
  - Batch computation: on job ingestion (new jobs × all users) + on profile update (user × all active jobs)
  - Incremental: only compute for new/changed pairs
- Match API:
  - `GET /v1/jobs/{id}/match` → 7-signal breakdown + skills match array
  - Job feed sorted by match score as default sort option
- Job feed enhancements:
  - Score badge on each job card (percentage, e.g., "92%")
  - Filter tabs: All Jobs | ≥ 80% Match | Remote | Berlin | Posted < 7d
  - Sort options: Relevance (default, by score) | Newest | Highest match
  - `?min_score=0.8` filter parameter
- Job detail enhancements:
  - Large match score display ("92%")
  - 7-signal match breakdown with ✓/⚠/✗ indicators
  - Skills match section: each skill tagged as matched (✓), partial (⚠), or missing
- Redis feed cache: per-user cached job feed, invalidated on profile update or new ingestion
- Profile update → match recomputation trigger:
  - `PUT /v1/users/me` → if skills/roles/preferences changed → queue match recompute
  - Frontend: "Saving changes will recompute your job matches (may take a few minutes)"

**Key Technical Decisions**:
- Skills matching uses normalized lowercase comparison + optional fuzzy matching for related techs
- Feed cache key: `feed_cache:{user_id}:{filter_hash}`, TTL 15 minutes
- Match recomputation is async (queued), not blocking the API response

**Deliverable**: Job feed shows match scores. Users can filter by ≥80% match, sort by relevance. Job detail shows 7-signal breakdown and per-skill match. Profile updates trigger recomputation.

---

### Phase 7: Application Pipeline & AI Cover Letters
**Goal**: Users can start applications, get AI-generated cover letters, edit, and submit with full human-in-the-loop control.

**Scope**:
- Application service:
  - `POST /v1/applications { job_id }` → create draft, check credit balance, check duplicate
  - State machine: draft → submitted → interviewing → rejected/offer → accepted/declined/withdrawn
  - `PATCH /v1/applications/{id}` → update cover letter, form answers, resume_id
  - `POST /v1/applications/{id}/submit` → validate draft status, transition, set submitted_at, decrement credits
  - `POST /v1/applications/{id}/status { status, sub_status }` → validated transition
  - `DELETE /v1/applications/{id}` → withdraw
- `applications` table with sub_status field
- `application_events` table (append-only audit trail)
- AI cover letter generation:
  - Prompt template: job + user profile + resume → 250-350 word cover letter
  - `POST /v1/applications/{id}/generate-cover-letter` → regenerate
  - Cache in Redis (key: hash of job+user+resume input)
- Credit enforcement:
  - `users.credit_balance` decremented on submit (1 credit per application)
  - `GET /v1/users/me/credits` → credit_balance
  - 402 response with `insufficient_credits` when balance is 0
- Frontend:
  - "Start Application →" button on job detail with remaining count display
  - Application workspace — generating state (screen 14): AI progress indicator, resume card, match summary
  - Application workspace — review state (screen 15): editable textarea, ⟳ Regenerate, 📋 Copy, Change resume, Save Draft, Submit Application ✓
  - Submitted confirmation (screen 16): 🎉 celebration, next steps (copy cover letter, download resume, go to tracker), credits remaining
  - Out of credits screen (screen supplementary): purchase CTA, save for later CTA, alternative actions
  - Toast: warning after first submission ("1 credit remaining")
  - Toast: success on submit ("Application submitted")
  - Toast: error on failed submit with retry

**Key Technical Decisions**:
- Cover letter generation is synchronous for v1 (user waits on generating screen, ~3-5s)
- Resume selection: defaults to primary, changeable via dropdown in workspace
- Copy button uses clipboard API
- "Regenerate" makes a new AI call (costs money, tracked)

**Deliverable**: Full application lifecycle from start to submit. AI-generated cover letters with edit capability. Credits enforced with purchase CTA when depleted. Submitted confirmation with clear next steps.

---

### Phase 8: Saved Jobs, Application Detail & Tracker
**Goal**: Users can bookmark jobs, view full application details with notes and timeline, and manage all applications via kanban tracker.

**Scope**:
- Saved jobs system:
  - `saved_jobs` table
  - `POST /v1/saved-jobs { job_id }`, `DELETE /v1/saved-jobs/{job_id}`, `GET /v1/saved-jobs`
  - Bookmark toggle on job cards (fill/outline icon)
  - "🔖 Saved" filter tab on job feed, sort by "Date saved"
  - Optimistic UI updates with TanStack Query
  - Toast on unsave with "Undo" action
- Application detail page (screen 17):
  - Header: job title, company, location, time since applied, status badge
  - Status update action buttons: Phone Screen, On-site, Offer, Rejected, Withdraw
  - Read-only submitted cover letter (full text, scrollable)
  - Notes section:
    - `application_notes` table
    - `POST /v1/applications/{id}/notes { content }`, `GET /v1/applications/{id}/notes`
    - Timestamped display ("Recruiter said they'll get back within 5 days" · 1d ago)
    - "Add" input at bottom
  - Timeline: ordered list of application events (submitted, draft created, job discovered)
  - Job details sidebar: match score, source, location, type
- Application tracker (screen 18):
  - Kanban board view with columns: Draft | Submitted | Interviewing | Offer | Rejected
  - Each column shows count badge
  - Cards show: company initial, title, company, location, sub_status, time
  - Board/List view toggle
  - List view: table format with status, title, company, date
- Status sub-statuses for interviewing:
  - phone_screen, on_site, technical, final_round
  - Displayed on tracker cards ("Phone Screen", "On-site")

**Key Technical Decisions**:
- Saved jobs and applications are independent — saving doesn't create an application
- Notes are append-only in UI (delete available but not surfaced prominently)
- Tracker uses CSS grid for kanban layout, not drag-and-drop (v1 simplicity)
- Board view as default, list view as toggle option

**Deliverable**: Users bookmark jobs, view rich application details with notes and timeline, manage all applications on kanban tracker board with status updates.

---

### Phase 9: Profile, Settings, Resumes & Polish
**Goal**: Users can edit their profile, manage resumes with skill display, configure settings, and the app handles all edge cases gracefully.

**Scope**:
- Profile page (screen 20):
  - Edit name, region, seniority, target roles (chips + freeform), skills (tags), remote preference, employment type
  - "Saving changes will recompute your job matches" notice
  - Save triggers profile update + match recompute queue
- Resume manager (screen 19):
  - List resumes with: filename, PRIMARY badge, file size, upload date, usage count ("Used in 6 applications")
  - Extracted skills tags displayed on each resume card
  - Actions: Download, Replace, Set Primary, Delete
  - Upload new resume with full 3-stage progress UX
- Settings page (screen 21):
  - Notifications section: 3 toggles (daily digest, new high-match alerts, weekly recap)
  - Account section: email display + change, connected OAuth providers (Google/GitHub) + manage
  - Export data: "Download all your data (GDPR)" → `POST /v1/users/me/export`
  - Plan display: "Free Plan — 2 applications per day"
  - Danger zone: "Delete Account" button
- Delete account confirmation (supplementary screen):
  - Modal with consequences list
  - Type "DELETE" to confirm pattern
  - `DELETE /v1/users/me` → cascade all data
- Empty states: dashboard (screen supplementary), tracker (screen supplementary)
- Loading skeletons: dashboard, job feed
- 404 page (supplementary screen): friendly error with navigation recovery
- Toast system: integrate all toast triggers from Phase 7-8
- Mobile responsive: sidebar collapses, cards stack, toasts bottom-center
- Frontend polish: consistent spacing, hover states, focus management, keyboard navigation

**Key Technical Decisions**:
- Profile edits debounced (save on explicit "Save Changes" click, not auto-save)
- Resume replacement = delete old + upload new (separate operations)
- Data export is async: generates JSON, stores in R2, sends download link via email

**Deliverable**: Full profile editing with match recompute trigger. Resume manager with skills display. Settings with notifications, GDPR, deletion. All edge cases handled (empty, loading, error, 404).

---

### Phase 10: Notifications, Observability & Production Hardening
**Goal**: Email notifications live, rate limiting enforced, error tracking operational, production-ready.

**Scope**:
- Email notifications:
  - Resend integration: `email.go` interface + `resend.go` implementation
  - Welcome email: sent after onboarding complete
  - New match alerts: sent after ingestion if user has matches ≥ 85%
  - Daily digest: cron worker at 8am UTC — new matches, pending drafts, status summary
  - Weekly recap: cron worker at Mon 8am UTC — apps submitted, interviewing, new matches
  - HTML email templates (embedded Go templates)
  - Notification preferences: respect user toggles before sending
  - Unsubscribe link in every email → updates user preferences
- Rate limiting:
  - Redis-backed middleware: per-user (100 req/min) + per-IP (30 req/min for unauthenticated)
  - Daily application limit already in place (Phase 7), ensure Redis TTL correctness
- Observability:
  - Sentry integration: frontend + backend error tracking
  - Structured logging: ensure all endpoints log request_id, user_id, duration
  - Business metrics: daily active users, applications per day, AI generation count, ingestion success rate
- Security hardening:
  - CSP headers on Next.js
  - Input sanitization audit
  - File upload validation audit
  - SQL injection audit (should be clean with pgx, but verify)
- Compliance:
  - Full audit trail: every source fetch, user action, AI call logged
  - GDPR data export: `POST /v1/users/me/export` generates complete user data JSON
  - GDPR deletion cascade: verified end-to-end (Postgres + R2 + Redis)
- Performance:
  - Redis caching for job feed (per-user, 15min TTL)
  - AI response caching (by input hash)
  - Database query optimization: explain analyze slow queries, add indices if needed
  - Connection pooling: verify pgx pool settings for concurrent load

**Deliverable**: Production-ready v1. Email notifications operational. Rate limiting enforced. Error tracking live. GDPR compliance verified. Performance optimized for 50-200 users.

---

### Phase 11 (v1.1): Browser Extension
**Goal**: Autofill ATS forms from within the browser.

**Scope**:
- Chrome MV3 extension: detect ATS pages (Greenhouse, Lever, Ashby)
- Content script: intelligent form field detection and mapping
- Autofill: populate fields from application data + upload resume file
- Review panel: sidebar overlay showing what will be filled, require approval
- Background worker: auth with backend API, fetch application data, report submission status
- Backend: extension auth endpoint, submission status callback
- User-submitted URLs: paste job URL → parse → create job entry

**Deliverable**: End-to-end automated application flow with human approval on ATS sites.

---

## 24. Extension Architecture (v1.1)

Documented here for completeness; not implemented in v1.

### 24.1 Chrome MV3 Extension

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

### 24.2 ATS Detection Patterns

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
| `go-chi/chi` v5 | HTTP router |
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
| `sonner` | Toast notifications |

---

*This document is the source of truth for the Apply system architecture. All implementation should reference this document. Update it as decisions change.*
