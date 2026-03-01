# 01 — Product Overview

**Status**: Draft  
**Last Updated**: 2026-02-23

---

## 1. Product Vision

Apply is an AI-powered job application assistant with a human-in-the-loop workflow. The system discovers relevant jobs from ATS platforms, matches them against user profiles, generates tailored cover letters, and tracks application status — with the user in full control of every submission.

**Core Principle**: AI prepares, the human decides. No automated submissions ever.

## 2. Target Audience

- **Primary**: Job seekers looking for a streamlined application process
- **Community Size**: Small community — 50 to 2,000 users
- **Geography**: Initially focused on Engineering roles in Europe and the US
- **Persona**: "Ahmed" — Senior/Staff engineer, looking for remote or local roles, wants efficiency without losing control

## 3. Product Goals

1. **Reduce application friction** — From job discovery to submission in under 5 minutes
2. **Improve match quality** — Surface the most relevant jobs using 7 weighted signals
3. **Generate tailored content** — AI cover letters personalized to job + user + resume
4. **Maintain user control** — Every submission requires explicit human approval
5. **Respect privacy** — GDPR-compliant, encryption, data portability, deletion

## 4. What Apply Does (Feature Summary)

| Feature | Description | Version |
| ------- | ----------- | ------- |
| Job Ingestion | Ingest from Greenhouse, Lever, Ashby, RemoteOK (4x/day cron) | v1 |
| Profile & Preferences | Name, region, seniority, target roles, skills, remote pref, employment type | v1 |
| Resume Management | Upload PDF/DOCX (5MB max), AI skill extraction, primary resume designation | v1 |
| Smart Matching | 7-signal weighted scoring (title, skills, seniority, remote, location, employment, recency) | v1 |
| Match Explainability | Score breakdown showing contribution of each signal | v1 |
| AI Cover Letters | Generated from job + profile + resume, editable, regenerate + copy | v1 |
| Credit System | 5 credits on signup, 1 credit per application | v1 |
| Validate Jobs | Job persistence and validation | v1 |
| Toast Notifications | In-app transient messages: success, info, warning, error, undo | v1 |
| Profile Editing | Update all preferences, triggers match recomputation | v1 |
| Settings | Notification toggles, OAuth management, GDPR export, delete account | v1 |
| Browser Extension | Chrome MV3: ATS detection, autofill, review panel, submit with approval | v1.1 |
| User-Submitted URLs | Paste job URL → parse → create job entry | v1.1 |
| Saved Jobs | Bookmark jobs, dedicated filter tab, sort by date saved | v2 |
| Email Notifications | Daily digest (8am UTC), weekly recap (Mon 8am), high-match alerts (≥85%) | v2 |

## 5. What Apply Does NOT Do

- **Does NOT auto-submit applications** — Every submission requires user approval
- **Does NOT scrape illegally** — Source allowlisting, robots.txt respect, compliance audit trail
- **Does NOT store credentials** — Auth via magic link + OAuth, no password storage
- **Does NOT replace the ATS** — User still applies on the actual ATS site; Apply prepares materials
- **Does NOT provide job alerts from arbitrary sources** — Only from curated ATS platforms
- **Does NOT keep track of application status** — Application status is tracked by the ATS. On our platform, we only track two states: submitted (application sent) and not interested (job dismissed).
- **Does NOT allow cover letter API misuse** — Regeneration endpoint validates full workflow context (active match, user ownership, prior generation exists); raw `jobID` or arbitrary text payloads are rejected
- **Does NOT offer real-time chat or support** — Email notifications only (v2)

## 6. Key Decisions

All product and technical decisions made during discovery, for quick reference.

| Decision | Choice |
| -------- | ------ |
| Target audience | Small community (50–2,000 users) |
| MVP scope | Web app only; browser extension in v1.1 |
| Timeline | No hard deadline, quality over speed |
| LLM provider | Multi-provider (Anthropic + OpenAI), abstracted behind interface |
| Matching strategy | Structured rules for v1; add vector similarity later |
| Frontend | Next.js 14+ (App Router) + shadcn/ui + Tailwind |
| Deployment | Fly.io (Go API, Frankfurt), Vercel (frontend), Neon (Postgres), Upstash (Redis) |
| GDPR | Light touch: encrypt PII, support data deletion |
| Auth | NextAuth.js (email magic link + optional Google/GitHub OAuth) |
| File storage | Cloudflare R2 (S3-compatible, zero egress fees) |
| Cost strategy | All infrastructure on free tiers; only LLM API costs (~$45/mo) |
| User-submitted URLs | Design interface now, implement in v1.1 |
| Matching explainability | Show relevance score + match reasons with 7 weighted signals |
| Resume model | Single primary resume per application, changeable per application. Max 3 resumes per user |
| Resume parsing | AI-powered multi-stage: upload → text extract → skill extraction → profile suggestions. Max 3 resumes per user. |
| Cover letter editing | Light edit (plain textarea) with regenerate (making long/short/formal/informal) + copy actions |
| Cover letter abuse prevention | Regeneration API requires valid workflow state (active match + user ownership + prior generation); rejects raw jobID or freeform text to prevent use as a general-purpose LLM proxy |
| Onboarding approach | Hybrid: questionnaire (4 steps) + resume upload with AI parsing + AI follow-up (skippable) + completion celebration screen |
| HTTP router | go-chi/chi v5 (middleware chaining, route groups) |
| Application statuses | submitted / not interested |
| Saved jobs | Bookmark system with dedicated filter tab on job feed. Not necessary for v1 |
| Data stores | Postgres (primary) + Redis (cache, queues, rate limits) |
| Repo structure | Monorepo (Go backend + Next.js frontend) |
| Architecture boundary | Go API (separate process) + Next.js frontend (separate process) |
| Employment types | full_time, contract, part_time, freelance, any |
| Credit balance UX | Out-of-credits screen with purchase CTA and alternatives |
| Error pages | Friendly 404 with navigation recovery |
| Delete account | Type-to-confirm destructive action pattern |
| Toast notifications | Bottom-right desktop, bottom-center mobile, 4s auto-dismiss, optional undo |
| Monetization | Credit system: users buy credits and spend them per application. New users get 5 credits on signup. |
| Notifications | Email (new matches + daily digest + weekly recap) + in-app toasts. Only for v2 |

## 7. Architecture Summary

```mermaid
graph TB
    subgraph Users
        Browser[Browser / Mobile]
    end

    subgraph "Vercel"
        NextJS[Next.js 14+ App Router<br/>21 screens, edge CDN]
    end

    subgraph "Fly.io (Frankfurt)"
        GoAPI[Go Backend API<br/>chi v5 router]
        Workers[Background Workers<br/>goroutine-based]
    end

    subgraph Storage
        Postgres[(Neon Postgres<br/>Frankfurt)]
        Redis[(Upstash Redis)]
        R2[Cloudflare R2]
    end

    subgraph External
        Anthropic[Anthropic API]
        OpenAI[OpenAI API]
        Resend[Resend Email]
    end

    Browser --> NextJS
    NextJS -->|HTTPS/JSON| GoAPI
    GoAPI --> Postgres
    GoAPI --> Redis
    GoAPI --> R2
    GoAPI --> Anthropic
    GoAPI --> OpenAI
    Workers --> Postgres
    Workers --> Redis
    Workers --> Resend
```

## 8. Tech Stack Summary

| Layer | Technology | Purpose |
| ----- | ---------- | ------- |
| Frontend | Next.js 14+ (App Router) | SSR, routing, UI |
| UI Library | shadcn/ui + Tailwind CSS | Components + styling |
| State Management | TanStack Query (React Query) | Data fetching + caching |
| Forms | react-hook-form + zod | Form management + validation |
| Icons | lucide-react | Consistent iconography |
| Toasts | sonner | Toast notification library |
| Backend | Go (single binary) | API server + workers |
| Router | go-chi/chi v5 | HTTP routing + middleware |
| Database | PostgreSQL | Primary data store |
| Cache | Redis | Queues, rate limits, cache |
| File Storage | Cloudflare R2 | Resume files, exports |
| Auth | NextAuth.js v5 | Magic link + OAuth |
| LLM | Anthropic (Claude Sonnet, Haiku) + OpenAI (GPT-4o-mini) | AI generation |
| Email | Resend | Transactional email |
| Backend Deployment | Fly.io | Hosting (free tier, Frankfurt) |
| Frontend Deployment | Vercel | Hosting (free tier, edge CDN) |

## 9. Cost Model

| Resource | Provider | Estimated Cost |
| -------- | -------- | -------------- |
| Go API hosting | Fly.io (Frankfurt, 256MB) | Free tier* |
| Next.js hosting | Vercel (edge CDN, 100GB bandwidth) | Free tier** |
| PostgreSQL | Neon (Frankfurt, 0.5GB, PITR) | Free tier |
| Redis | Upstash (256MB, 10K commands/day) | Free tier |
| File storage | Cloudflare R2 (10GB, zero egress) | Free tier |
| Email | Resend (3K emails/mo) | Free tier |
| Anthropic API | ~50 users × 2 apps/day + resume parsing | ~$35/mo |
| OpenAI API | Insights + extraction | ~$10/mo |
| **Total** | | **~$45/mo** |

\* Fly free tier may be legacy-only. Budget ~$5-10/mo if unavailable.
\*\* Vercel Hobby is non-commercial. Credit monetization likely requires Pro ($20/mo).

## 10. Success Metrics

| Metric | Target | Measurement |
| ------ | ------ | ----------- |
| Onboarding completion | >80% of signups | Users reaching dashboard |
| Daily active users | 50–200 | Unique logins/day |
| Applications per user/day | 3–5 average | Credit usage |
| Match quality (user feedback) | >70% useful | Implicit: apply rate on high-score jobs |
| AI generation satisfaction | >80% used as-is or lightly edited | Edit rate tracking |
| Job feed freshness | <6hr lag | Time from source post to feed appearance |
