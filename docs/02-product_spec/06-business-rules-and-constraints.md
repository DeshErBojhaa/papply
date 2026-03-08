# 06 — Business Rules & Constraints

**Status**: Draft  
**Last Updated**: 2026-02-23

> This document aggregates ALL business rules, limits, validations, and constraints from across the product specification into a single reference. Rules use RFC 2119 language: MUST, SHOULD, MAY.

---

## 1. Authentication & Session Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| AUTH-01 | Magic link MUST expire after 10 minutes | Hard limit |
| AUTH-02 | First-time users MUST be redirected to onboarding | Redirect |
| AUTH-03 | Returning users MUST be redirected to dashboard | Redirect |
| AUTH-04 | Non-onboarded users MUST be restricted to onboarding endpoints only | Access control |
| AUTH-05 | No password storage — auth via magic link or OAuth only | Security |
| AUTH-06 | Session managed by Go backend JWT in `apply_session` HttpOnly cookie | Implementation |
| AUTH-07 | OAuth providers: Google, GitHub | Configuration |

## 2. Onboarding Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| ONB-01 | Step 1: Name, region, experience level — ALL required | Validation |
| ONB-02 | Step 2: At least 1 target role required | Validation |
| ONB-03 | Step 3: At least 1 skill required | Validation |
| ONB-04 | Step 4: Resume upload — PDF/DOCX only, 5MB max | Validation |
| ONB-05 | Step 5 (AI review): Entirely skippable | UX |
| ONB-06 | Experience levels: Junior, Mid, Senior, Staff, Principal | Enum |
| ONB-07 | Common roles: Software Engineer, Backend Engineer, Frontend Engineer, Full Stack Engineer, Platform Engineer, DevOps Engineer, SRE, Data Engineer, Engineering Manager, Staff Engineer | Enum |
| ONB-08 | Remote preferences: Remote only, Hybrid, On-site, No preference | Enum |
| ONB-09 | Employment types: full_time, contract, part_time, freelance, any | Enum |
| ONB-10 | Progress indicator: 5 dots | UX |
| ONB-11 | Back navigation on all steps except Step 1 | UX |

## 3. Credit & Monetization Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| CRD-01 | New users receive 5 credits on signup | Business |
| CRD-02 | Each cover letter generation costs 1 credit | Business |
| CRD-03 | Credit CHECK and DEDUCTION both happen at "Generate Coverletter" time — users with 0 credits cannot create a draft or generate a cover letter, but can browse jobs. Submitting (marking as submitted) does not cost a credit. | Business |
| CRD-04 | Credit check + deduction MUST be atomic (transaction) | Technical |
| CRD-05 | 0 credits → 402 response with "insufficient_credits" code | API |
| CRD-06 | Credit balance shown on: dashboard, job detail | UX |
| CRD-07 | Warning toast at 1 credit remaining | UX |
| CRD-08 | Out-of-credits screen shows: purchase CTA, browse other jobs, alternatives | UX |

## 4. Job Ingestion Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| ING-01 | Sources: Greenhouse, Lever, Ashby, RemoteOK | Configuration |
| ING-02 | Ingestion frequency: 4 times per day (cron) | Schedule |
| ING-03 | Source compliance check MUST precede every fetch | Compliance |
| ING-04 | robots.txt MUST be respected for every source | Compliance |
| ING-05 | Every fetch MUST be logged to audit trail | Compliance |
| ING-06 | Upsert logic: unique on (source, external_id) | Deduplication |
| ING-07 | Expired jobs marked inactive after 90 days | Retention |
| ING-08 | Inactive jobs deleted after 180 days | Retention |
| ING-09 | Match recompute triggered after ingestion completes | Dependency |
| ING-10 | Idempotent: re-running produces same result | Technical |

## 5. Matching Engine Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| MAT-01 | Score range: 0.000 to 1.000 (displayed as percentage) | Format |
| MAT-02 | 7 weighted signals, weights sum to 1.0 | Formula |
| MAT-03 | Title Match weight: 0.25 | Weight |
| MAT-04 | Skills Overlap weight: 0.25 | Weight |
| MAT-05 | Seniority Match weight: 0.15 | Weight |
| MAT-06 | Remote Preference weight: 0.15 | Weight |
| MAT-07 | Location Match weight: 0.10 | Weight |
| MAT-08 | Employment Type weight: 0.05 | Weight |
| MAT-09 | Recency Boost weight: 0.05 | Weight |
| MAT-10 | Score ≥80%: High (green) | Threshold |
| MAT-11 | Score 60-79%: Medium (orange) | Threshold |
| MAT-12 | Score <60%: Low (red) | Threshold |
| MAT-13 | Every score MUST include structured reasons array | API |
| MAT-14 | Recompute on: new job ingestion, profile update | Trigger |
| MAT-15 | Performance target: ~50μs per pair | Performance |
| MAT-16 | Feed cached in Redis, 15-minute TTL | Cache |
| MAT-17 | Cache invalidated on profile update or new ingestion | Cache |
| MAT-18 | Incremental: only affected pairs recalculated | Optimization |
| MAT-19 | Future (v2): Vector similarity via pgvector (70% structured + 30% vector) | Roadmap |

## 6. Application Pipeline Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| APP-01 | No duplicate applications: unique (user_id, job_id) | Constraint |
| APP-02 | Cover letter MUST be present before submission | Validation |
| APP-03 | Only draft → submitted transition is allowed | State machine |
| APP-04 | 1 credit deducted on cover letter generation (not on submit) | Business |
| APP-05 | Only two statuses: draft and submitted. No post-submission tracking. | State machine |
| APP-09 | Draft → submitted transition logged to audit_log | Audit |

## 7. AI / LLM Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| AI-01 | Cover letter: 250-350 words, Anthropic Sonnet 4.6, max 800 tokens | Specification |
| AI-02 | Resume parsing: Anthropic Haiku 4.5, max 500 tokens | Specification |
| AI-03 | Job insights: OpenAI GPT-4o-mini, max 600 tokens | Specification |
| AI-04 | Fallback: if primary fails → try other provider → if both fail → degrade gracefully | Reliability |
| AI-05 | Circuit breaker: 5 consecutive failures → open 30s → half-open → close on 2 successes | Reliability |
| AI-06 | Retry: 3 retries, exponential backoff (1s → 2s → 4s) ±500ms jitter | Reliability |
| AI-07 | Retry on: 429, 500, 503, timeout; Do NOT retry on: 400, 401, 403 | Policy |
| AI-08 | Response cache: Redis, 24-72h TTL by input hash | Performance |
| AI-09 | Daily cost alert threshold: $5/day (expected ~$2/day) | Cost |
| AI-10 | Monthly cost estimate: ~$25-50 at 50-200 users | Cost |
| AI-11 | Every AI call logged to audit_log with cost estimate | Audit |
| AI-12 | Graceful degradation per feature (see F17 in feature specs) | UX |
| AI-13 | Generation is async: frontend polls at 2s intervals, exponential backoff after 30s | Technical |
| AI-14 | Regeneration endpoint MUST validate workflow state: application exists, belongs to requesting user, status=draft, prior generation completed. Rejects raw jobID or freeform text to prevent LLM proxy abuse. Rejected attempts logged to audit_log. | Security |

## 8. Resume Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| RES-01 | Accepted formats: PDF, DOCX only | Validation |
| RES-02 | Max file size: 5MB | Validation |
| RES-02b | Max 3 resumes per user | Limit |
| RES-03 | Storage: Cloudflare R2 (S3-compatible) | Infrastructure |
| RES-04 | File integrity: SHA-256 hash on upload | Security |
| RES-05 | Exactly one primary resume at a time | Constraint |
| RES-06 | Primary resume auto-selected for new applications | UX |
| RES-07 | Changeable per application | UX |
| RES-08 | Delete cascades to R2 storage | Data |
| RES-09 | At least one resume MUST remain if active applications exist | Constraint |
| RES-10 | Usage tracking: "Used in N applications" shown | UX |

## 9. Notification Rules

> **Deferred to v2.** Email notifications are not in v1 scope. These rules document the planned v2 design.

| ID | Rule | Type |
| -- | ---- | ---- |
| NOT-01 | Daily digest: sent at 8am UTC, includes matches ≥70% | Schedule |
| NOT-02 | Weekly recap: sent Monday 8am UTC | Schedule |
| NOT-03 | High-match alerts: triggered when new job ≥85% match | Threshold |
| NOT-04 | Welcome email: sent after onboarding complete | Trigger |
| NOT-05 | Default preferences: daily_digest=ON, high_match_alerts=ON, weekly_recap=OFF | Defaults |
| NOT-06 | Every email MUST include unsubscribe link | Compliance |
| NOT-07 | Unsubscribe updates user preferences | Behavior |
| NOT-08 | User preferences MUST be checked before sending | Behavior |
| NOT-09 | Email provider: Resend | Implementation |

## 10. Toast Notification Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| TST-01 | Position: bottom-right (desktop), bottom-center (mobile) | UX |
| TST-02 | Auto-dismiss: 4 seconds | Timing |
| TST-03 | Manual close: ✕ button on all toasts | UX |
| TST-04 | Undo action window: 4 seconds (matches auto-dismiss) | UX |
| TST-05 | Error toasts: include retry action | UX |
| TST-06 | Variants: Success (green), Info (blue), Warning (orange), Error (red), Undo (gray) | UX |
| TST-07 | Library: sonner | Implementation |

## 11. Rate Limiting Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| RTE-01 | Authenticated users: 100 req/min (sliding window, Redis-backed) | Limit |
| RTE-02 | Unauthenticated users: 30 req/min (per IP) | Limit |
| RTE-03 | AI endpoints: 10 req/min | Limit |
| RTE-04 | Response: 429 Too Many Requests | API |
| RTE-05 | On Redis failure: rate limiting falls back to in-memory sliding window | Reliability |

## 12. File Upload Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| FIL-01 | Resume: PDF/DOCX, 5MB max | Limit |
| FIL-02 | JSON endpoints: 1MB max body size | Limit |
| FIL-03 | File hash: SHA-256 for integrity | Security |
| FIL-04 | Storage: Cloudflare R2 | Infrastructure |

## 13. GDPR & Compliance Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| GDP-01 | Data export: POST /v1/users/me/export → complete JSON of all user data | Right |
| GDP-02 | Account deletion: DELETE /v1/users/me with type-to-confirm ("DELETE") | Right |
| GDP-03 | Deletion cascade order: R2 files → Redis keys → Postgres cascade → user row → audit log (anonymized) | Technical |
| GDP-04 | PII encrypted at rest | Security |
| GDP-05 | TLS in transit (all connections) | Security |
| GDP-06 | Source allowlisting enforced before every fetch | Compliance |
| GDP-07 | robots.txt respected before every source fetch | Compliance |
| GDP-08 | Full audit trail: every source fetch, user action, AI call logged | Compliance |
| GDP-09 | Expired jobs: inactive after 90 days, deleted after 180 days | Retention |
| GDP-10 | Explicit user consent required at every submission step | Compliance |

## 14. UI State Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| UIS-01 | Every screen MUST have three states: loading, empty, error | UX |
| UIS-02 | Loading: Skeleton shimmer animation | UX |
| UIS-03 | Empty: Helpful guidance + clear CTA | UX |
| UIS-04 | Error: Recovery actions (retry, navigate) | UX |
| UIS-05 | 404: Friendly page with Dashboard + Browse Jobs CTAs | UX |
| UIS-06 | No dead ends in the UI | UX |
| UIS-07 | Long-running operations show progress + allow user to continue elsewhere | UX |

## 15. ID Format Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| IDF-01 | All entity IDs: 32-character random hex | Format |
| IDF-02 | Consistent across all tables | Convention |

## 16. Pagination Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| PAG-01 | Cursor-based pagination (NOT offset) | Implementation |
| PAG-02 | Cursor format: base64-encoded JSON { sort_key, id } | Format |
| PAG-03 | Default page size: 20 | Default |
| PAG-04 | Max page size: 50 | Limit |

## 17. Saved Jobs Rules

> **Deferred to v2.** Saved Jobs is not in v1 scope. These rules document the planned v2 design.

| ID | Rule | Type |
| -- | ---- | ---- |
| SAV-01 | Unique constraint: (user_id, job_id) | Constraint |
| SAV-02 | Idempotent: saving already-saved is a no-op | Behavior |
| SAV-03 | Saved jobs persist even if job goes inactive | Retention |
| SAV-04 | Optimistic UI updates with TanStack Query | UX |
| SAV-05 | Unsave shows undo toast (4s window) | UX |

## 18. Dismissed Jobs Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| DIS-01 | Unique constraint: (user_id, job_id) — no duplicate dismissals | Constraint |
| DIS-02 | Idempotent: dismissing an already-dismissed job is a no-op | Behavior |
| DIS-03 | Dismissed jobs excluded from all feed queries and search results | Filter |
| DIS-04 | Undo via DELETE endpoint restores job to feed | Behavior |
| DIS-05 | Optimistic UI: job hidden immediately, API call follows | UX |
| DIS-06 | Undo toast: 4-second window before dismiss is confirmed | UX |

## 19. Deployment & Infrastructure Rules

| ID | Rule | Type |
| -- | ---- | ---- |
| DEP-01 | Backend hosting: Fly.io (free tier, Frankfurt) | Infrastructure |
| DEP-01b | Frontend hosting: Vercel (free tier, edge CDN) | Infrastructure |
| DEP-02 | Database: PostgreSQL (Neon, Frankfurt, managed PITR) | Infrastructure |
| DEP-03 | Cache: Redis (Upstash, serverless) | Infrastructure |
| DEP-04 | File storage: Cloudflare R2 (10GB free) | Infrastructure |
| DEP-05 | Email: Resend (free tier) | Infrastructure |
| DEP-06 | Total cost target: ~$45/mo (LLM only) | Cost |
| DEP-07 | Go API + workers: single binary, goroutine-based workers | Architecture |
| DEP-08 | Next.js: separate process | Architecture |
| DEP-09 | Monorepo: Go backend + Next.js frontend | Structure |
