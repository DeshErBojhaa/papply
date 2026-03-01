# Data Layer Architecture

**Status**: draft
**Date**: 2026-02-22

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | Missing indexes: `application_events(application_id, created_at)` composite, `match_scores(job_id)` for cascade deletes, `applications(job_id)` for feed joins, `audit_log(entity_type, entity_id)` | Added to indexing strategy and future candidates |
| 2 | Missing `terms_accepted_at` column on users for GDPR consent tracking | Added column to users schema |
| 3 | Missing `match_notifications_sent` tracking table — needed to prevent duplicate match alert emails | Added table for notification dedup |
| 4 | Missing CHECK constraints on enum-like TEXT columns | Added CHECK constraints for status, plan_tier, seniority, remote_pref |
| 5 | Email encryption strategy undocumented — column-level encryption mentioned in overview but not detailed here | Added encryption note in Section 2.1 |
| 6 | `last_seen_at` column missing on jobs for source-absent expiry tracking | Added column to jobs schema |
| 7 | REAL vs NUMERIC for match scores undocumented — REAL has floating-point precision issues | Added note explaining REAL choice |
| 8 | `application_events` index is single-column but timeline queries need composite | Updated to composite index |
| 9 | Missing `parse_status` CHECK constraint on resumes | Added CHECK constraint |
| 10 | `SetPrimary` atomicity — unset old + set new must be in single transaction | Added atomicity note on interface method |
| 11 | `MaxConnLifetimeJitter` missing — connections may recycle simultaneously causing thundering herd | Added jitter to pool config |
| 12 | IP address stored as raw text in audit_log but hashed in application_events — inconsistent GDPR treatment | Added hashing note for consistency |
| 13 | 32-char hex IDs vs ULIDs — sortable IDs improve B-tree performance | Added as open question |

---

## 1. Overview

The data layer is built on three stores, each serving a distinct purpose:

| Store | Role | Tech | Why |
|-------|------|------|-----|
| **PostgreSQL** | Core relational data — users, jobs, applications, resumes, match scores, audit trail | Neon (pgx driver, Frankfurt) | Managed PITR, built-in connection pooling, scale-to-zero, ACID guarantees, relational integrity, cascade deletes for GDPR |
| **Redis** | Cache, rate limits, daily counters, parse status | Upstash Redis | Sub-millisecond reads, TTL-based expiry, atomic counters |
| **Cloudflare R2** | File storage — resumes, exports, generated documents | S3-compatible API | Zero egress fees, generous free tier (10GB / 10M requests) |

Each store is behind a Go interface for testability and swappability. Services never access raw connections directly — they call store methods that encapsulate query logic.

---

## 2. PostgreSQL

### 2.1 Schema Design

Full schema from initial migration. Every column has an explicit default; every foreign key has a cascade rule.

```sql
-- 001_initial.up.sql

-- Users
CREATE TABLE users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL DEFAULT '',
    plan_tier     TEXT NOT NULL DEFAULT 'free',
    region        TEXT NOT NULL DEFAULT '',
    preferred_roles JSONB NOT NULL DEFAULT '[]',
    skills        JSONB NOT NULL DEFAULT '[]',
    seniority     TEXT NOT NULL DEFAULT '',
    remote_pref   TEXT NOT NULL DEFAULT 'any',
    employment_pref TEXT NOT NULL DEFAULT 'any',
    onboarded     BOOLEAN NOT NULL DEFAULT FALSE,
    terms_accepted_at TIMESTAMPTZ,
    notification_prefs JSONB NOT NULL DEFAULT '{"daily_digest": true, "new_matches": true, "weekly_recap": true}',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_users_plan_tier CHECK (plan_tier IN ('free', 'paid')),
    CONSTRAINT chk_users_seniority CHECK (seniority IN ('', 'junior', 'mid', 'senior', 'staff', 'principal')),
    CONSTRAINT chk_users_remote_pref CHECK (remote_pref IN ('any', 'remote_only', 'hybrid', 'onsite'))
);

-- Note: email column uses application-level encryption (AES-256-GCM) before storage.
-- The encryption key is derived from a per-environment secret (EMAIL_ENCRYPTION_KEY env var).
-- Encrypted emails are stored as base64-encoded ciphertext. Lookup by email uses a
-- deterministic HMAC-SHA256 index column (email_hash) for WHERE clauses.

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

    CONSTRAINT chk_resumes_parse_status CHECK (parse_status IN ('pending', 'parsing', 'complete', 'failed')),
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
    last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,

    CONSTRAINT chk_jobs_remote_type CHECK (remote_type IN ('', 'remote', 'hybrid', 'onsite')),
    CONSTRAINT chk_jobs_employment_type CHECK (employment_type IN ('', 'full_time', 'contract', 'part_time', 'freelance')),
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

    CONSTRAINT chk_applications_status CHECK (status IN ('draft', 'submitted', 'interviewing', 'offer', 'accepted', 'declined', 'rejected', 'withdrawn')),
    UNIQUE(user_id, job_id)
);
CREATE INDEX idx_applications_user_id ON applications(user_id);
CREATE INDEX idx_applications_status ON applications(user_id, status);
CREATE INDEX idx_applications_job_id ON applications(job_id);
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
CREATE INDEX idx_app_events_app_id ON application_events(application_id, created_at DESC);

-- Audit Log (system-wide compliance trail)
CREATE TABLE audit_log (
    id            TEXT PRIMARY KEY,
    user_id       TEXT,
    action        TEXT NOT NULL,
    entity_type   TEXT NOT NULL DEFAULT '',
    entity_id     TEXT NOT NULL DEFAULT '',
    metadata      JSONB NOT NULL DEFAULT '{}',
    ip_address    TEXT NOT NULL DEFAULT '',  -- Store as hashed (SHA-256) for GDPR; see note below
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- Note: ip_address stores SHA-256 hashed IPs for GDPR compliance. Both audit_log
-- and application_events.metadata should use the same hashing approach for consistency.
-- Raw IPs are never persisted. Hash is one-way — sufficient for detecting abuse patterns
-- without storing PII.
CREATE INDEX idx_audit_log_user ON audit_log(user_id);
CREATE INDEX idx_audit_log_action ON audit_log(action, created_at DESC);
CREATE INDEX idx_audit_log_entity ON audit_log(entity_type, entity_id);

-- Match Score additional index for cascade delete performance
CREATE INDEX idx_match_scores_job_id ON match_scores(job_id);

-- Match Notification Dedup (prevents duplicate match alert emails)
CREATE TABLE match_notifications_sent (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id        TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    sent_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, job_id)
);
CREATE INDEX idx_match_notif_user ON match_notifications_sent(user_id, sent_at DESC);
```

> **REAL vs NUMERIC for match scores**: `match_scores.score` uses `REAL` (4-byte float) rather than `NUMERIC`. At our precision needs (scores displayed as percentages like "92%"), REAL's ~7 decimal digits of precision is more than sufficient. REAL is faster for arithmetic comparisons in index scans and uses half the storage of `NUMERIC(5,4)`. If sub-percentage precision becomes important (e.g., for tiebreaking), migrate to `NUMERIC` in a future migration.

### 2.2 Entity Relationship Diagram

```mermaid
erDiagram
    users {
        TEXT id PK
        TEXT email UK
        TEXT name
        TEXT plan_tier
        TEXT region
        JSONB preferred_roles
        JSONB skills
        TEXT seniority
        TEXT remote_pref
        TEXT employment_pref
        BOOLEAN onboarded
        TIMESTAMPTZ terms_accepted_at
        JSONB notification_prefs
        TIMESTAMPTZ created_at
        TIMESTAMPTZ updated_at
    }

    resumes {
        TEXT id PK
        TEXT user_id FK
        TEXT label
        TEXT focus_role
        TEXT file_key
        TEXT file_name
        TEXT file_hash
        INTEGER file_size
        TEXT content_text
        JSONB extracted_skills
        INTEGER extracted_experience_years
        TEXT parse_status
        BOOLEAN is_primary
        INTEGER usage_count
        TIMESTAMPTZ created_at
        TIMESTAMPTZ updated_at
    }

    jobs {
        TEXT id PK
        TEXT source
        TEXT source_job_id
        TEXT url
        TEXT apply_url
        TEXT title
        TEXT company
        TEXT location
        TEXT remote_type
        TEXT seniority
        TEXT employment_type
        TEXT description
        JSONB requirements
        JSONB nice_to_haves
        JSONB tags
        JSONB required_phrases
        INTEGER salary_min
        INTEGER salary_max
        TEXT salary_currency
        TIMESTAMPTZ posted_at
        TIMESTAMPTZ expires_at
        TIMESTAMPTZ ingested_at
        TIMESTAMPTZ last_seen_at
        TIMESTAMPTZ updated_at
        BOOLEAN is_active
    }

    saved_jobs {
        TEXT id PK
        TEXT user_id FK
        TEXT job_id FK
        TIMESTAMPTZ created_at
    }

    match_scores {
        TEXT id PK
        TEXT user_id FK
        TEXT job_id FK
        REAL score
        JSONB reasons
        TIMESTAMPTZ computed_at
    }

    applications {
        TEXT id PK
        TEXT user_id FK
        TEXT job_id FK
        TEXT resume_id FK
        TEXT status
        TEXT sub_status
        TEXT cover_letter
        JSONB form_answers
        TIMESTAMPTZ submitted_at
        TIMESTAMPTZ created_at
        TIMESTAMPTZ updated_at
    }

    application_notes {
        TEXT id PK
        TEXT application_id FK
        TEXT content
        TIMESTAMPTZ created_at
    }

    application_events {
        TEXT id PK
        TEXT application_id FK
        TEXT event_type
        TEXT old_status
        TEXT new_status
        JSONB metadata
        TIMESTAMPTZ created_at
    }

    audit_log {
        TEXT id PK
        TEXT user_id
        TEXT action
        TEXT entity_type
        TEXT entity_id
        JSONB metadata
        TEXT ip_address
        TIMESTAMPTZ created_at
    }

    users ||--o{ resumes : "uploads"
    users ||--o{ saved_jobs : "bookmarks"
    users ||--o{ match_scores : "has scores"
    users ||--o{ applications : "submits"
    jobs ||--o{ saved_jobs : "bookmarked by"
    jobs ||--o{ match_scores : "scored for"
    jobs ||--o{ applications : "receives"
    applications ||--o{ application_notes : "has notes"
    applications ||--o{ application_events : "has events"
    users ||--o{ audit_log : "generates (optional FK)"
```

### 2.3 Migration Strategy

Versioned migrations using `golang-migrate`. Files live in `backend/internal/store/postgres/migrations/`.

**File naming**: `NNN_description.up.sql` / `NNN_description.down.sql`

```
migrations/
├── 001_initial.up.sql
├── 001_initial.down.sql
├── 002_add_weekly_recap_pref.up.sql
├── 002_add_weekly_recap_pref.down.sql
└── ...
```

**Execution**: Migrations run automatically on application startup. The `golang-migrate` library tracks applied versions in a `schema_migrations` table.

**Idempotency**: Each migration should be written so that running it twice causes no harm (use `IF NOT EXISTS`, `IF EXISTS` where appropriate). This aligns with the architecture principle: "Workers are stateless and re-runnable. No side effects from retries."

**Best Practices**:

| Rule | Rationale |
|------|-----------|
| Never modify an existing migration | Other environments may have already applied it. A modified checksum causes migration failures. |
| One migration per schema change | Keep changes atomic and rollback-safe. |
| Always write a matching down migration | Enables rollback in staging and development. Production rollbacks should be tested first. |
| Test both up and down in CI | Run `migrate up` then `migrate down` then `migrate up` again to verify idempotency. |
| Avoid `ALTER TABLE ... ADD COLUMN ... NOT NULL` without defaults | Blocks writes on large tables. Add column as nullable first, backfill, then add constraint in a subsequent migration. |
| Use `CREATE INDEX CONCURRENTLY` for production indexes | Non-concurrent index creation locks the table. Note: `CONCURRENTLY` cannot run inside a transaction, so the migration must be marked as non-transactional. |
| Keep migrations fast | Target < 1 second per migration. Split large data backfills into separate migrations with batched updates. |

### 2.4 Connection Pooling

pgx pool configuration tuned for a 50-200 user community tool on Neon free tier:

```go
poolConfig, _ := pgxpool.ParseConfig(databaseURL)

poolConfig.MaxConns = 10                              // Neon free tier supports reasonable limits; leave headroom
poolConfig.MinConns = 2                               // Keep 2 warm connections to reduce Neon scale-to-zero wake latency
poolConfig.MaxConnLifetime = 1 * time.Hour            // Recycle connections to pick up DNS/config changes
poolConfig.MaxConnLifetimeJitter = 5 * time.Minute    // Jitter prevents thundering herd when connections recycle simultaneously
poolConfig.MaxConnIdleTime = 30 * time.Minute         // Release idle connections back to pool
poolConfig.HealthCheckPeriod = 1 * time.Minute        // Detect stale connections before use
poolConfig.ConnConfig.ConnectTimeout = 5 * time.Second // Fail fast on connection issues
```

**Why these values**: Neon free tier has built-in connection pooling (via its pooler endpoint), but we use direct connections from the backend for full pgx feature support. 10 max connections leaves room for admin queries and migration tools. The 2 min connections keep Neon compute warm and avoid the ~100ms scale-to-zero wake penalty on the first requests after idle periods.

**Neon pooler option**: For connection-heavy scenarios, use Neon's built-in connection pooler endpoint (`-pooler` suffix in the connection string) instead of adding PgBouncer. This is transparent to pgx and requires no additional infrastructure.

### 2.5 Indexing Strategy

**Existing indexes from schema**:

| Index | Table | Columns | Type |
|-------|-------|---------|------|
| `idx_resumes_user_id` | resumes | `user_id` | B-tree |
| `idx_jobs_source` | jobs | `source` | B-tree |
| `idx_jobs_active` | jobs | `is_active` | Partial (WHERE is_active = TRUE) |
| `idx_jobs_posted_at` | jobs | `posted_at DESC` | B-tree |
| `idx_saved_jobs_user` | saved_jobs | `user_id, created_at DESC` | Composite B-tree |
| `idx_match_scores_user_score` | match_scores | `user_id, score DESC` | Composite B-tree |
| `idx_applications_user_id` | applications | `user_id` | B-tree |
| `idx_applications_status` | applications | `user_id, status` | Composite B-tree |
| `idx_applications_submitted` | applications | `user_id, submitted_at` | Partial (WHERE submitted_at IS NOT NULL) |
| `idx_app_notes_app_id` | application_notes | `application_id, created_at DESC` | Composite B-tree |
| `idx_app_events_app_id` | application_events | `application_id, created_at DESC` | Composite B-tree |
| `idx_applications_job_id` | applications | `job_id` | B-tree |
| `idx_match_scores_job_id` | match_scores | `job_id` | B-tree |
| `idx_audit_log_user` | audit_log | `user_id` | B-tree |
| `idx_audit_log_action` | audit_log | `action, created_at DESC` | Composite B-tree |
| `idx_audit_log_entity` | audit_log | `entity_type, entity_id` | Composite B-tree |
| `idx_match_notif_user` | match_notifications_sent | `user_id, sent_at DESC` | Composite B-tree |
| Unique constraints | users | `email` | Unique B-tree (implicit) |
| Unique constraints | jobs | `source, source_job_id` | Unique B-tree (implicit) |
| Unique constraints | saved_jobs | `user_id, job_id` | Unique B-tree (implicit) |
| Unique constraints | match_scores | `user_id, job_id` | Unique B-tree (implicit) |
| Unique constraints | applications | `user_id, job_id` | Unique B-tree (implicit) |

**Query pattern coverage analysis**:

| Query Pattern | Used By | Index Coverage | Notes |
|---------------|---------|----------------|-------|
| Job feed: active jobs sorted by posted_at | `job.Service` feed | `idx_jobs_active` + `idx_jobs_posted_at` | Two separate indexes; Postgres may combine or pick one. Consider composite if slow. |
| Job feed: active jobs sorted by match score | `job.Service` feed | `idx_match_scores_user_score` + join | Score sort via match_scores table join. Index covers the sort. |
| User's saved jobs by date | `savedjob.Service` list | `idx_saved_jobs_user` | Composite covers both filter and sort. |
| User's applications by status | `application.Service` list | `idx_applications_status` | Composite covers filter by user + status. |
| User's match scores sorted by score | `matching.Engine` top matches | `idx_match_scores_user_score` | Composite covers filter + sort. |
| Application notes by app | `note.Service` list | `idx_app_notes_app_id` | Composite covers filter + sort. |
| Resume dedup by file_hash | `resume.Service` upload | None | Low volume; sequential scan acceptable at 50-200 users. Add index if upload volume grows. |

**Future index candidates** (add when EXPLAIN ANALYZE shows need):

```sql
-- Composite for job feed: active jobs sorted by posted_at in one index scan
CREATE INDEX idx_jobs_active_posted ON jobs(posted_at DESC) WHERE is_active = TRUE;

-- GIN index on job tags for tag-based filtering
CREATE INDEX idx_jobs_tags ON jobs USING GIN(tags);

-- Resume dedup if upload volume grows
CREATE INDEX idx_resumes_file_hash ON resumes(file_hash);
```

### 2.6 Backup & Recovery

| Mechanism | Detail |
|-----------|--------|
| **Neon automated PITR** | Built-in point-in-time recovery. 7-day retention on free tier. RPO: seconds. No manual configuration needed. |
| **Weekly pg_dump to R2** | Cron worker runs `pg_dump` weekly, streams output to R2 bucket `apply-files/backups/{date}.sql.gz`. Retains last 4 weekly dumps. Defense-in-depth beyond Neon's built-in backups. |
| **Recovery from PITR** | Neon console → restore to any point within 7-day window. Creates a new branch from the recovery point. |
| **Recovery from pg_dump** | Download from R2, `psql < dump.sql`. Useful for migration testing or disaster recovery beyond PITR window. |
| **Production growth path** | Neon scales automatically. Upgrade compute tier for higher throughput. Paid tiers extend PITR retention to 30 days. |

### 2.7 Store Interface Pattern

Each domain defines its own store interface. The service layer depends on the interface; the Postgres implementation satisfies it. This enables unit testing with mock stores and potential future store swaps.

```go
// internal/user/store.go
type UserStore interface {
    Create(ctx context.Context, user *User) error
    GetByID(ctx context.Context, id string) (*User, error)
    GetByEmail(ctx context.Context, email string) (*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id string) error
}

// internal/job/store.go
type JobStore interface {
    Upsert(ctx context.Context, job *Job) error
    GetByID(ctx context.Context, id string) (*Job, error)
    List(ctx context.Context, filter JobFilter) ([]Job, int, error)
    MarkInactive(ctx context.Context, olderThan time.Time) (int, error)
    DeleteExpired(ctx context.Context, olderThan time.Time) (int, error)
}

// internal/resume/store.go
type ResumeStore interface {
    Create(ctx context.Context, resume *Resume) error
    GetByID(ctx context.Context, id string) (*Resume, error)
    ListByUser(ctx context.Context, userID string) ([]Resume, error)
    Update(ctx context.Context, resume *Resume) error
    Delete(ctx context.Context, id string) error
    SetPrimary(ctx context.Context, userID string, resumeID string) error  // Must be atomic: unset old primary + set new primary in single transaction
    IncrementUsageCount(ctx context.Context, id string) error
}

// internal/application/store.go
type ApplicationStore interface {
    Create(ctx context.Context, app *Application) error
    GetByID(ctx context.Context, id string) (*Application, error)
    ListByUser(ctx context.Context, userID string, filter ApplicationFilter) ([]Application, error)
    Update(ctx context.Context, app *Application) error
    Delete(ctx context.Context, id string) error
    CountByUserAndDate(ctx context.Context, userID string, date time.Time) (int, error)
}

// internal/matching/store.go
type MatchStore interface {
    Upsert(ctx context.Context, score *MatchScore) error
    GetByUserAndJob(ctx context.Context, userID, jobID string) (*MatchScore, error)
    ListByUser(ctx context.Context, userID string, minScore float32) ([]MatchScore, error)
    DeleteByJob(ctx context.Context, jobID string) error
}

// internal/note/store.go
type NoteStore interface {
    Create(ctx context.Context, note *ApplicationNote) error
    ListByApplication(ctx context.Context, applicationID string) ([]ApplicationNote, error)
}

// internal/savedjob/store.go
type SavedJobStore interface {
    Create(ctx context.Context, savedJob *SavedJob) error
    Delete(ctx context.Context, userID, jobID string) error
    ListByUser(ctx context.Context, userID string) ([]SavedJob, error)
    Exists(ctx context.Context, userID, jobID string) (bool, error)
}

// internal/compliance/store.go
type AuditStore interface {
    Log(ctx context.Context, entry *AuditEntry) error
    ListByUser(ctx context.Context, userID string) ([]AuditEntry, error)
    ListByAction(ctx context.Context, action string, limit int) ([]AuditEntry, error)
}
```

All Postgres implementations live in `backend/internal/store/postgres/` with one file per domain: `users.go`, `jobs.go`, `resumes.go`, `applications.go`, `notes.go`, `match_scores.go`, `saved_jobs.go`, `audit_log.go`.

---

## 3. Redis

### 3.1 Data Structures

| Key Pattern | Type | TTL | Purpose |
|-------------|------|-----|---------|
| `daily_limit:{user_id}:{YYYY-MM-DD}` | String (counter) | 24h | Daily application count. Incremented on submit, checked before application creation. |
| `feed_cache:{user_id}:{filter_hash}` | String (JSON) | 15min | Cached job feed response. Filter hash is SHA-256 of sort + filter params. |
| `ai_cache:{input_hash}` | String (JSON) | 24h | Cached AI responses (cover letters, match explanations). Input hash is content-addressed. |
| `rate_limit:{user_id}:{window}` | Sorted Set | 2min | Sliding window rate limit. Members are request timestamps, score is timestamp. |
| `rate_limit:ip:{ip}:{window}` | Sorted Set | 2min | IP-based rate limit for unauthenticated endpoints. |
| `parse_status:{resume_id}` | Hash | 1h | Resume parse progress: `{status, progress, error}`. Polled by frontend. |

### 3.2 Failure Handling

Redis is a cache/acceleration layer, not the source of truth. When Redis is unavailable, every operation has a degraded path:

| Feature | Redis Down Behavior | Impact |
|---------|---------------------|--------|
| **Daily limits** | Fall back to `ApplicationStore.CountByUserAndDate()` — a Postgres count query on `applications` where `submitted_at` is today. | Slower (~5ms vs ~1ms) but correct. |
| **Feed cache** | Serve directly from Postgres via `JobStore.List()`. | Higher database load, ~150ms vs ~5ms response. Acceptable at 50-200 users. |
| **AI cache** | Make fresh AI call. | More expensive ($), higher latency. Log warning for monitoring. |
| **Rate limiting** | Log warning, allow requests through (fail open). | Availability over strict rate enforcement. Acceptable risk at low scale. |
| **Parse status** | Fall back to `resumes.parse_status` column in Postgres. Frontend polls slightly slower. | No functional impact. |

The Redis client wrapper logs every connection failure as a structured warning and increments a `redis_errors_total` counter for observability. Services check `err != nil` from Redis calls and transparently fall back.

### 3.3 Cache Invalidation

| Cache | Invalidation Trigger | Mechanism |
|-------|----------------------|-----------|
| `feed_cache:{user_id}:*` | Profile update (skills, roles, preferences changed) | Service deletes all keys matching `feed_cache:{user_id}:*` after profile save. |
| `feed_cache:*` (all users) | New job ingestion batch completes | Ingestion worker deletes all feed cache keys. At low scale, this is fine. |
| `feed_cache:{user_id}:*` | Bookmark change (save/unsave) | Service deletes user's feed cache since saved status affects feed display. |
| `ai_cache:{input_hash}` | Never invalidated | Content-addressed: same input always produces the same key. New inputs get new keys. Stale entries expire via 24h TTL. |
| `daily_limit:{user_id}:{date}` | Self-expiring | TTL-based. New day, new key. No manual invalidation needed. |
| `parse_status:{resume_id}` | Self-expiring | 1h TTL. Cleared naturally after parsing completes and frontend has polled. |

### 3.4 Connection Configuration

```go
redisClient := redis.NewClient(&redis.Options{
    Addr:         redisURL,
    PoolSize:     5,                    // Sufficient for single-binary workload
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
    MaxRetries:   3,
    MinRetryBackoff: 100 * time.Millisecond,
    MaxRetryBackoff: 2 * time.Second,  // Exponential backoff: 100ms → 200ms → 400ms (capped at 2s)
})
```

**Upstash free tier constraint**: 10K commands/day. At 50-200 users this is comfortable, but monitor usage. Feed cache TTL (15min) and rate limit window (2min) are calibrated to stay within limits.

---

## 4. Cloudflare R2 (File Storage)

### 4.1 Storage Layout

```
bucket: apply-files
├── resumes/
│   └── {user_id}/{resume_id}/{filename}       # Original uploaded resume (PDF/DOCX)
├── exports/
│   └── {user_id}/{export_id}.json             # GDPR data export files
├── generated/
│   └── {user_id}/{application_id}/
│       ├── cover_letter.txt                    # AI-generated cover letter
│       └── form_answers.json                   # AI-generated form answers
└── backups/
    └── {date}.sql.gz                           # Weekly pg_dump backups
```

### 4.2 Interface

```go
// internal/storage/storage.go
type FileStorage interface {
    Upload(ctx context.Context, key string, data io.Reader, contentType string) error
    Download(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    SignedURL(ctx context.Context, key string, expiry time.Duration) (string, error)
    DeletePrefix(ctx context.Context, prefix string) error // For GDPR cascade deletion
}
```

Implementation lives in `backend/internal/storage/r2.go`, using the AWS SDK v2 with R2-compatible endpoint configuration.

### 4.3 Resume Upload Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant API as Backend API
    participant R2 as Cloudflare R2
    participant PG as PostgreSQL
    participant Worker as Background Worker
    participant AI as AI Provider

    FE->>API: POST /v1/resumes (multipart/form-data)
    API->>API: Validate file type (PDF/DOCX) and size (max 5MB)
    API->>API: Compute SHA-256 hash (dedup check)
    API->>R2: Stream upload to resumes/{user_id}/{resume_id}/{filename}
    R2-->>API: Upload confirmed
    API->>API: Extract plain text from PDF/DOCX
    API->>PG: INSERT resume record (file_key, file_name, file_hash, content_text, parse_status='parsing')
    API->>PG: If first resume, SET is_primary=TRUE
    API-->>FE: Return resume record (parse_status: 'parsing')

    Note over Worker,AI: Async AI parsing begins
    Worker->>PG: Read resume content_text
    Worker->>AI: Send text for skill/experience extraction
    AI-->>Worker: Return extracted_skills, experience_years
    Worker->>PG: UPDATE resume (extracted_skills, extracted_experience_years, parse_status='complete')
    Note over FE: Frontend polls parse_status until 'complete'
```

### 4.4 Security

| Concern | Approach |
|---------|----------|
| **Access control** | No public bucket access. All reads go through backend API. |
| **Download URLs** | Signed URLs with 15-minute expiry. Prevents URL sharing and unauthorized access. |
| **Encryption** | Server-side encryption enabled on R2 bucket. |
| **Upload validation** | Content-type whitelist: `application/pdf`, `application/vnd.openxmlformats-officedocument.wordprocessingml.document`. Max size: 5MB. |
| **Integrity** | SHA-256 hash computed on upload, stored in `resumes.file_hash`. Used for dedup detection. |

---

## 5. Data Flow Diagram

```mermaid
flowchart TB
    subgraph Client
        FE[Frontend / Extension]
    end

    subgraph Backend["Backend (Single Binary)"]
        API[HTTP API Layer]
        SVC[Domain Services]
        WRK[Background Workers]
    end

    subgraph DataStores["Data Stores"]
        PG[(PostgreSQL)]
        RD[(Redis)]
        R2[(Cloudflare R2)]
    end

    subgraph External
        AI[AI Providers]
        SRC[Job Sources]
    end

    %% Write paths
    FE -->|"HTTP requests"| API
    API --> SVC
    SVC -->|"CRUD, transactions"| PG
    SVC -->|"cache set, counter incr"| RD
    SVC -->|"file upload/delete"| R2

    %% Read paths
    SVC -->|"cache check"| RD
    RD -.->|"cache miss"| PG
    SVC -->|"signed URL"| R2

    %% Background paths
    WRK -->|"fetch jobs"| SRC
    WRK -->|"upsert jobs, write scores"| PG
    WRK -->|"invalidate feed cache"| RD
    WRK -->|"generate content"| AI
    AI -.->|"results"| WRK
```

**Write paths**: API requests flow through domain services to Postgres (source of truth), with Redis updated as a side effect (cache, counters). File uploads stream directly to R2.

**Read paths**: Services check Redis first for cached data. On cache miss, query Postgres and populate cache for subsequent reads. File downloads return signed R2 URLs.

**Background paths**: Workers read jobs from external sources, write to Postgres, compute match scores via AI, and invalidate Redis caches when new data arrives.

---

## 6. GDPR Data Lifecycle

```mermaid
flowchart TD
    subgraph Creation["Account Creation"]
        A[User signs in via NextAuth] --> B[Accept terms + consent stored]
        B --> C[User record created in Postgres]
    end

    subgraph Accumulation["Data Accumulation"]
        C --> D[Upload resumes → R2 + Postgres metadata]
        C --> E[Save jobs, create applications → Postgres]
        C --> F[AI generates content → R2 + Postgres]
        C --> G[Actions logged → audit_log]
    end

    subgraph Export["Data Export Request"]
        H[POST /v1/users/me/export] --> I[Generate JSON with all user data]
        I --> J[Upload to R2: exports/{user_id}/{export_id}.json]
        J --> K[Email user with signed download link]
        K --> L[Link expires in 24h, file deleted after 7 days]
    end

    subgraph Deletion["Account Deletion"]
        M["DELETE /v1/users/me (type-to-confirm)"] --> N["1. Delete R2 files:<br/>resumes/{user_id}/**<br/>generated/{user_id}/**<br/>exports/{user_id}/**"]
        N --> O["2. Delete Redis keys:<br/>daily_limit:{user_id}:*<br/>feed_cache:{user_id}:*<br/>rate_limit:{user_id}:*<br/>(AI cache: TTL-based, no per-user prefix)"]
        O --> P["3. Database cascade:<br/>ON DELETE CASCADE handles<br/>resumes, applications, notes,<br/>events, saved_jobs, match_scores"]
        P --> Q[4. Delete user row]
        Q --> R["5. Log to audit_log (anonymized):<br/>action='account_deleted',<br/>no user_id retained"]
        R --> S[6. Send confirmation email, then delete email record]
    end

    Accumulation --> Export
    Accumulation --> Deletion
```

**Retention rules**:
- Expired jobs: marked `is_active=FALSE` after 90 days, hard-deleted after 180 days.
- Export files: deleted from R2 after 7 days.
- Audit log: anonymized entries retained indefinitely for compliance; no PII after account deletion.

---

## 7. Schema Changes Log

Changes from the original architecture document (v1) to the current schema:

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

## 8. Testing Strategy

| Layer | Tool | What It Tests |
|-------|------|---------------|
| **Unit tests** | Mock store interfaces (generated via `mockgen` or hand-written) | Service logic: validation, state transitions, error handling, business rules. No database needed. |
| **Postgres integration** | `testcontainers-go` (spins up real Postgres in Docker) | Real SQL queries, migration correctness, constraint enforcement, index usage. |
| **Migration tests** | `golang-migrate` test harness | Run all up migrations, then all down migrations, then up again. Verify schema matches expected state. |
| **Redis unit tests** | `miniredis` (in-memory Redis implementation for Go) | Cache operations, counter logic, TTL behavior, rate limit algorithms. No external Redis needed. |
| **R2 unit tests** | Mock `FileStorage` interface | Upload/download/delete logic, signed URL generation, error handling. |
| **R2 integration** | MinIO (local S3-compatible server) | Full upload/download flow with real S3 API calls. Run in CI with Docker. |

**Testing principles**:
- Every store method has at least one integration test with real Postgres.
- Service tests use mock stores to verify business logic in isolation.
- Migration tests run in CI to catch schema drift.
- Redis tests use `miniredis` — never depend on external Redis in unit tests.

---

## 9. Performance Considerations

| Operation | Target Latency | Strategy |
|-----------|---------------|----------|
| **Job feed (cached)** | < 50ms | Redis feed cache hit. JSON deserialization only. |
| **Job feed (uncached)** | < 200ms | Postgres query with indexed filters + sort. Populate Redis cache on response. |
| **Match score lookup** | < 10ms | Precomputed in Postgres, indexed by `(user_id, score DESC)`. Single index scan. |
| **Application list** | < 50ms | Indexed by `(user_id, status)`. Small result set per user. |
| **Resume upload** | < 3s | Stream to R2 (network bound). Text extraction runs synchronously; AI parsing is async. |
| **Daily limit check** | < 5ms | Redis INCR + GET. Falls back to Postgres count query (~10ms) if Redis unavailable. |

**Monitoring**:
- Log query duration for all Postgres calls > 100ms.
- Use `EXPLAIN ANALYZE` on slow queries in development to verify index usage.
- Track Redis cache hit/miss ratio via structured logs.
- Add indexes reactively based on actual query patterns, not speculation.

---

## 10. Open Questions

- **Full-text search**: Should we add `tsvector` columns on `jobs.title`/`jobs.description` for keyword search, or rely on application-level filtering at this scale?
- **Soft deletes**: Current schema uses hard deletes with `ON DELETE CASCADE`. Should any entities support soft delete (`deleted_at` column) for recoverability?
- **Connection pooling**: Neon includes built-in connection pooling via its pooler endpoint. Evaluate if direct connections suffice at current scale or if switching to the pooler endpoint is needed beyond ~500 concurrent users.
- **Redis key namespace**: Should we add a global prefix (e.g., `apply:`) to all Redis keys to avoid collisions if the Upstash instance is shared?
- **ULIDs vs 32-char hex IDs**: Current schema uses 32-character random hex IDs. ULIDs (Universally Unique Lexicographically Sortable Identifiers) offer sortability (natural time ordering) and better B-tree index performance for recent-row queries. Migration cost is low (same TEXT column, just change the generation function). Evaluate for v1.1 if ID generation becomes a measurable concern.
