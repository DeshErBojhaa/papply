# Backend Architecture (Go)

**Purpose**
Go-based backend that powers job ingestion, matching, document generation, and human-in-the-loop application workflows.

**Runtime Components**
- `cmd/api`: Public REST API for web app and extension.
- `cmd/worker`: Background workers for ingestion, matching, and notifications.
- Postgres: primary data store.
- Redis: queues, rate limits, and caching.
- Object storage: resume and generated document files.

**Core Services (Packages)**
- `internal/auth`: auth, sessions, and access control.
- `internal/users`: account management and preferences.
- `internal/profiles`: skills and profile data.
- `internal/resumes`: resume metadata and file references.
- `internal/jobs`: job catalog and normalization.
- `internal/ingest`: crawling, parsing, and dedupe pipeline.
- `internal/matching`: scoring and ranking.
- `internal/applications`: application lifecycle and status.
- `internal/limits`: daily usage caps (free: 2, paid: 10).
- `internal/compliance`: source allowlist, robots/terms enforcement, and audit.
- `internal/notifications`: alerts and daily digests.
- `internal/audit`: user action and system event logging.
- `internal/storage`: object store abstraction.
- `internal/queue`: worker queues and scheduling.

**High-Level Flow**
1. Ingestion workers pull jobs from approved sources.
2. Jobs are parsed, normalized, and deduplicated.
3. Matching ranks jobs per user based on profile/resumes.
4. User selects a job and requests application assistance.
5. Generator drafts cover letter and form answers.
6. User reviews and approves before any submission.
7. Extension autofills ATS forms and submits with user confirmation.
8. Application status and usage limits update in real time.

**Compliance Guardrails**
- Only approved sources are crawled.
- Rate limits and per-source policies enforced.
- Audit trails for data fetches and submissions.

**Observability**
- Structured logging for all services.
- Metrics for crawl success, match quality, and application outcomes.
