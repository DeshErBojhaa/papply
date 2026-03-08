-- 001_initial.up.sql

-- Users
CREATE TABLE users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL,              -- AES-256-GCM encrypted ciphertext
    email_hash    TEXT NOT NULL UNIQUE,       -- HMAC-SHA256 hash for deterministic lookups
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
    CONSTRAINT chk_users_remote_pref CHECK (remote_pref IN ('any', 'remote_only', 'hybrid', 'onsite')),
    CONSTRAINT chk_users_employment_pref CHECK (employment_pref IN ('any', 'full_time', 'contract', 'part_time', 'freelance'))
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
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_resumes_parse_status CHECK (parse_status IN ('pending', 'parsing', 'complete', 'failed'))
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
CREATE INDEX idx_match_scores_job_id ON match_scores(job_id);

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
    ip_address    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_log_user ON audit_log(user_id);
CREATE INDEX idx_audit_log_action ON audit_log(action, created_at DESC);
CREATE INDEX idx_audit_log_entity ON audit_log(entity_type, entity_id);

-- Verification tokens for magic link auth (one-time use, short-lived)
CREATE TABLE verification_tokens (
    token      TEXT PRIMARY KEY,
    email      TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_verification_tokens_email ON verification_tokens(email);
CREATE INDEX idx_verification_tokens_expires ON verification_tokens(expires_at);

-- OAuth provider account links (Google, GitHub → user)
CREATE TABLE oauth_accounts (
    id                  TEXT PRIMARY KEY DEFAULT gen_random_uuid()::TEXT,
    user_id             TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider            TEXT NOT NULL,
    provider_account_id TEXT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(provider, provider_account_id)
);
CREATE INDEX idx_oauth_accounts_user_id ON oauth_accounts(user_id);

-- Match Notification Dedup (prevents duplicate match alert emails)
CREATE TABLE match_notifications_sent (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id        TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    sent_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, job_id)
);
CREATE INDEX idx_match_notif_user ON match_notifications_sent(user_id, sent_at DESC);
