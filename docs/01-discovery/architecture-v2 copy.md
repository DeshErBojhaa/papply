# Apply — System Architecture Document

**Version**: 2.0
**Date**: 2026-02-22
**Status**: Design Complete. Infra design in progress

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
| Deployment | Fly.io free tier (Go API + Postgres + Redis), migrate if costs grow |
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



## 7. Database Design

### 7.1 Migration Strategy

Versioned migrations using `golang-migrate`. Migrations live in `backend/internal/store/postgres/migrations/` as numbered SQL files. Every schema change requires a corresponding up + down migration.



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
---

## 20. Deployment & Infrastructure

### 20.1 Why Fly.io (Free Tier Start)

For a 50-200 user community tool, Fly.io offers free tier VMs, managed Postgres, European regions (Frankfurt), and zero DevOps overhead. Easy migration path via standard Docker + Postgres.

### 20.2 Architecture on Fly.io

```
┌──────────────────────────────────────────────────────┐
│                    Fly.io (Frankfurt)                 │
│                                                      │
│  ┌─────────────────────┐  ┌───────────────────────┐ │
│  │  Go Backend          │  │  Next.js Frontend     │ │
│  │  (free shared VM)    │  │  (free shared VM)     │ │
│  │  API + Workers       │  │  App Router + SSR     │ │
│  └──────────┬───────────┘  └───────────┬───────────┘ │
│             │                          │             │
│  ┌──────────▼───────────┐              │             │
│  │  Fly Postgres        │              │             │
│  │  (free tier)         │              │             │
│  └──────────────────────┘              │             │
│  ┌──────────────────────┐              │             │
│  │  Upstash Redis       │──────────────┘             │
│  │  (free tier)         │                            │
│  └──────────────────────┘                            │
└──────────────────────────────────────────────────────┘

External:
  Cloudflare R2  ·  Resend  ·  Anthropic API  ·  OpenAI API
```

### 20.3 Estimated Monthly Cost

| Service | Tier | Est. Cost |
|---------|------|-----------|
| Fly.io Go backend | Free shared VM (256MB) | $0 |
| Fly.io Next.js | Free shared VM (256MB) | $0 |
| Fly Postgres | Free (256MB, 1GB disk) | $0 |
| Upstash Redis | Free (10K commands/day) | $0 |
| Cloudflare R2 | Free (10GB, zero egress) | $0 |
| Resend | Free (3K emails/mo) | $0 |
| Anthropic API | ~50 users × 2 apps/day × ~$0.01/app + resume parsing | ~$35 |
| OpenAI API | Insights + extraction | ~$10 |
| **Total** | | **~$45/mo** |

### 20.4 CI/CD

GitHub Actions:
1. **CI** (`ci.yml`): On PR — lint (golangci-lint + ESLint), test (Go + Jest), build both binaries
2. **Deploy** (`deploy.yml`): On merge to main — build Docker images, deploy to Fly.io

---

## 21. Observability

### 21.1 Logging

Structured JSON logging (Go `slog`). Every request logged with method, path, status, duration, user_id, request_id.

### 21.2 Metrics

For v1, Fly.io's built-in metrics (CPU, memory, request count) are sufficient. Add Prometheus-style metrics later if needed. Key business metrics tracked in Postgres:
- Daily application count per user
- Daily AI generation count
- Job ingestion success/failure rates
- Match computation duration

### 21.3 Error Tracking

Sentry (free tier) for both frontend and backend error tracking. Frontend Sentry captures unhandled exceptions and component errors. Backend Sentry captures panics and critical service errors.

---