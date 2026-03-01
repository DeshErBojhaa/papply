# 08 — Phased Delivery Plan

**Status**: Draft  
**Last Updated**: 2026-02-23

> Each phase produces a testable, demonstrable deliverable. Phases are ordered by dependency — earlier phases establish foundations that later phases build on.

---

## Phase Overview

```mermaid
gantt
    title Apply — Phased Delivery
    dateFormat  YYYY-MM-DD
    axisFormat  %b
    
    section Foundation
    Phase 1: Repo + CI + DB          :p1, 2026-03-01, 7d
    Phase 2: Auth + Session          :p2, after p1, 7d
    Phase 3: Onboarding              :p3, after p2, 10d
    
    section Core Features
    Phase 4: Job Ingestion           :p4, after p3, 10d
    Phase 5: Matching Engine         :p5, after p4, 10d
    Phase 6: Job Feed + Detail       :p6, after p5, 7d
    
    section Application Flow
    Phase 7: Application Pipeline    :p7, after p6, 14d
    Phase 8: Apps List + Dismiss     :p8, after p7, 10d
    
    section Polish
    Phase 9: Profile + Settings      :p9, after p8, 10d
    Phase 10: Observability + Prod    :p10, after p9, 10d
    
    section Extension
    Phase 11: Browser Extension      :p11, after p10, 14d
```

## Phase Details

### Phase 1: Repository, CI/CD & Database Foundation

**Goal**: Developer can clone, build, test, and deploy empty application.

**Scope**:

- Monorepo setup: Go backend + Next.js frontend
- CI pipeline: lint + test + build (GitHub Actions)
- PostgreSQL setup with migrations (golang-migrate)
- Redis connection setup
- Cloudflare R2 bucket creation
- Health check endpoints: GET /healthz, GET /readyz
- Makefile: build, test, lint, ci targets
- Docker Compose for local development
- Fly.io deployment configuration (backend), Vercel deployment (frontend), Neon database setup

**Deliverable**: Empty application that builds, tests, deploys, and responds to health checks.

### Phase 2: Authentication & Session Management

**Goal**: Users can sign up and sign in.

**Scope**:

- NextAuth.js v5 setup (magic link + Google + GitHub OAuth)
- Landing page (S01)
- Sign-in page (S02)
- Email verification page (S03)
- Auth middleware (Go): JWT validation, user context injection
- Users table migration
- Session management
- Protected route middleware (Next.js)
- First-time vs returning user detection

**Deliverable**: Users can sign up via magic link or OAuth and reach the authenticated shell.

### Phase 3: Onboarding Flow

**Goal**: New users complete profile setup.

**Scope**:

- Onboarding steps 1-4 (S04-S07): Basic info, roles, skills, resume upload
- Resume upload to Cloudflare R2
- AI resume parsing pipeline (upload → text extract → skill extraction)
- AI profile review step (S08) — skippable
- Onboarding completion screen (S09)
- Resumes table migration
- Non-onboarded user redirect enforcement
- Profile storage and retrieval

**Deliverable**: New users complete 5-step onboarding with resume AI parsing.

### Phase 4: Job Ingestion Pipeline

**Goal**: Jobs flow into the database from ATS platforms.

**Scope**:

- Source connectors: Greenhouse, Lever, Ashby, RemoteOK
- Compliance service: source allowlisting, robots.txt check
- Cron scheduler: 4x/day ingestion
- Upsert logic: deduplicate on (source, external_id)
- Jobs table migration
- Audit logging for every fetch
- Job expiry: inactive after 90 days, delete after 180 days
- Error handling and retry for source failures

**Deliverable**: 4 ATS sources ingesting jobs on schedule with compliance and audit trail.

### Phase 5: Matching Engine

**Goal**: Every user gets personalized job match scores.

**Scope**:

- 7-signal scoring implementation: title (0.25), skills (0.25), seniority (0.15), remote (0.15), location (0.10), employment_type (0.05), recency (0.05)
- match_scores table migration with index
- Batch recompute on ingestion
- Incremental recompute on profile update
- Structured reasons array per score
- Redis caching (15-min TTL)
- Performance validation: ~50μs per pair

**Deliverable**: Match scores computed and cached for every user-job pair.

### Phase 6: Job Feed & Job Detail

**Goal**: Users can browse, search, filter, and view job details with match breakdowns.

**Scope**:

- Dashboard page (S10) with stats + top matches
- Job feed page (S11) with search, sort, filters
- Job detail page (S13) with match breakdown sidebar
- Cursor-based pagination
- Feed caching per-user
- Score color coding: ≥80% green, 60-79% orange, <60% red
- Skills match display: matched ✓, partial ⚠, missing ✕
- Loading skeletons (S22)
- Empty states (S21)

**Deliverable**: Users browse personalized job feed with match explanations.

### Phase 7: Application Pipeline & AI Cover Letters

**Goal**: Users can apply to jobs with AI-generated cover letters.

**Scope**:

- Application creation (draft)
- AI cover letter generation (async): Anthropic Sonnet 4.6 primary, OpenAI fallback
- Application workspace (S14a generating, S14b review)
- Cover letter editing: plain textarea, regenerate, copy
- Save draft flow: save → redirect to My Applications
- "Mark as Submitted" on draft cards: transition to submitted (credit deducted at generation time)
- Credit system: 5 on signup, 1 per application, 402 on zero
- Out-of-credits screen (S23) with alternatives
- applications table migration
- AI response caching (Redis, input hash)
- Circuit breaker + retry policy

**Deliverable**: Full application lifecycle. AI cover letters. Credit enforcement.

### Phase 8: Application Detail, My Applications List & Job Dismissal

**Goal**: View application details, manage applications list, dismiss unwanted jobs.

**Scope**:

- Application detail page (S15b): read-only view of submitted cover letter + job info
- My Applications list (S16): simple list with Draft/Submitted filter tabs
- Job dismissal ("Not Interested"): dismiss icon on job cards, undo toast
- dismissed_jobs table migration
- Optimistic UI with TanStack Query for dismissals

**Deliverable**: Application details, applications list, job dismissal.

> **Note**: Saved Jobs (bookmark system) is deferred to v2.

### Phase 9: Profile, Settings, Resumes & Polish

**Goal**: Full profile editing, resume management, settings, edge case handling.

**Scope**:

- Profile page (S18): edit all fields, match recompute notice
- Resume manager (S17): list, upload (max 3), primary designation, skills display, usage count
- Settings page (S19): notification toggles, OAuth, GDPR export, plan display
- Delete account (S20): type "DELETE" confirmation, cascade delete
- Empty states for all screens
- Loading skeletons for all screens
- 404 page (S24)
- Toast system integration
- Mobile responsive: sidebar collapse, card stacking, toast repositioning

**Deliverable**: Profile editing, resume management, settings, all edge cases handled.

### Phase 10: Observability & Production Hardening

**Goal**: Error tracking, rate limiting, production readiness.

> **Note**: Email notifications (daily digest, weekly recap, high-match alerts) are deferred to v2. The notification preference toggles are built in Phase 9 Settings UI, but the email delivery backend is v2 scope.

**Scope**:

- Rate limiting middleware: 100/min authenticated, 30/min unauthenticated, 10/min AI
- Sentry integration (frontend + backend)
- Structured logging: request_id, user_id, duration
- Business metrics collection
- Security hardening: CSP, input sanitization audit, file upload validation
- GDPR verification: export + deletion end-to-end
- Performance optimization: Redis caching, query analysis, connection pooling

**Deliverable**: Production-ready v1. Monitoring, security, compliance verified.

### Phase 11 (v1.1): Browser Extension

**Goal**: Chrome extension for ATS autofill with human approval.

**Scope**:

- Chrome MV3 extension
- ATS detection: Greenhouse (boards.greenhouse.io/*), Lever (jobs.lever.co/*), Ashby (jobs.ashbyhq.com/*)
- Form field detection and mapping
- Autofill from application data + resume upload
- Review panel: sidebar overlay, mapped fields preview, [Approve] / [Cancel]
- Background worker: auth with backend, fetch data, report status
- User-submitted URLs: paste → parse → create job entry

**Deliverable**: Browser-based application autofill with human approval on ATS sites.

---

## Phase Dependencies

```mermaid
graph LR
    P1[Phase 1: Foundation] --> P2[Phase 2: Auth]
    P2 --> P3[Phase 3: Onboarding]
    P3 --> P4[Phase 4: Ingestion]
    P4 --> P5[Phase 5: Matching]
    P5 --> P6[Phase 6: Job Feed]
    P6 -->     P7[Phase 7: Applications]
    P7 --> P8[Phase 8: Apps List + Dismiss]
    P8 --> P9[Phase 9: Profile + Settings]
    P9 --> P10[Phase 10: Observability + Prod]
    P10 --> P11[Phase 11: Extension]
```

## Definition of Done (per phase)

- [ ] All acceptance criteria from feature specs met
- [ ] Tests: unit + integration (no trivial tests)
- [ ] Edge cases: empty states, error states, loading states
- [ ] Mobile responsive (where applicable)
- [ ] No regressions in existing features
- [ ] Documentation updated
- [ ] Deployed to staging (backend: Fly.io, frontend: Vercel)
