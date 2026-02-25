# 05 — Data Models & API

**Status**: Draft  
**Last Updated**: 2026-02-23  
**Source Documents**: [Architecture v2](../01-discovery/architecture-v2.md) · [Product Overview](01-product-overview.md) · [Feature Specifications](04-feature-specifications.md)

---

## Table of Contents

| # | Section |
| -- | ------ |
| 1 | [Entity Relationship Diagram](#1-entity-relationship-diagram) |
| 2 | [Table Definitions](#2-table-definitions) |
| 3 | [Enum Values](#3-enum-values) |
| 4 | [API Reference](#4-api-reference) |
| 5 | [Pagination Contract](#5-pagination-contract) |
| 6 | [Error Contract](#6-error-contract) |
| 7 | [Rate Limiting](#7-rate-limiting) |
| 8 | [Authentication](#8-authentication) |
| 9 | [Cross-References](#9-cross-references) |

---

## 1. Entity Relationship Diagram

```mermaid
erDiagram
    users ||--o{ resumes : "uploads"
    users ||--o{ applications : "creates"
    users ||--o{ match_scores : "has"
    users ||--o{ saved_jobs : "bookmarks"
    users ||--o{ dismissed_jobs : "dismisses"
    users ||--o{ audit_log : "generates"

    jobs ||--o{ applications : "receives"
    jobs ||--o{ match_scores : "scored_for"
    jobs ||--o{ saved_jobs : "bookmarked_as"
    jobs ||--o{ dismissed_jobs : "dismissed_as"

    resumes ||--o{ applications : "attached_to"

    users {
        text id PK "32-char hex"
        text email UK "unique, not null"
        text name "not null"
        text region
        text seniority "enum"
        text_arr target_roles
        text_arr skills
        text remote_preference "enum"
        text_arr employment_types
        boolean onboarding_completed "default false"
        integer credit_balance "default 5"
        jsonb notification_preferences
        timestamptz created_at
        timestamptz updated_at
    }

    jobs {
        text id PK "32-char hex"
        text external_id "not null"
        text source "not null, enum"
        text title "not null"
        text company "not null"
        text description
        text_arr requirements
        text_arr nice_to_have
        text location
        text remote_type "enum"
        text seniority
        text employment_type "enum"
        text url
        timestamptz posted_at
        timestamptz expires_at
        boolean is_active "default true"
        jsonb raw_data
        timestamptz created_at
        timestamptz updated_at
    }

    resumes {
        text id PK "32-char hex"
        text user_id FK "references users"
        text filename "not null"
        integer file_size
        text content_type "enum"
        text storage_path "not null, R2 key"
        text file_hash "SHA-256"
        boolean is_primary "default false"
        text extracted_text
        text_arr extracted_skills
        integer extracted_experience_years
        text parse_status "enum, default pending"
        timestamptz created_at
        timestamptz updated_at
    }

    applications {
        text id PK "32-char hex"
        text user_id FK "references users"
        text job_id FK "references jobs"
        text resume_id FK "references resumes"
        text status "enum: draft, submitted"
        text cover_letter
        jsonb form_answers
        text generation_status "enum, default pending"
        timestamptz submitted_at
        timestamptz created_at
        timestamptz updated_at
    }

    match_scores {
        text id PK "32-char hex"
        text user_id FK "references users"
        text job_id FK "references jobs"
        numeric score "4,3 — 0.000 to 1.000"
        jsonb reasons "not null"
        timestamptz computed_at
    }

    %% saved_jobs is deferred to v2
    saved_jobs {
        text id PK "32-char hex"
        text user_id FK "references users"
        text job_id FK "references jobs"
        timestamptz created_at
    }

    dismissed_jobs {
        text id PK "32-char hex"
        text user_id FK "references users"
        text job_id FK "references jobs"
        timestamptz created_at
    }

    audit_log {
        text id PK "32-char hex"
        text user_id
        text action "not null"
        text resource_type
        text resource_id
        jsonb details
        text ip_address
        timestamptz created_at
    }
```

---

## 2. Table Definitions

All primary keys are 32-character random hex strings. All timestamps are `TIMESTAMPTZ` defaulting to `NOW()`.

### 2.1 `users`

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `email` | TEXT | UNIQUE NOT NULL | — | Login identifier |
| `name` | TEXT | NOT NULL | — | Display name |
| `region` | TEXT | | — | Geographic region (e.g. "Berlin, Germany") |
| `seniority` | TEXT | | — | One of: `junior`, `mid`, `senior`, `staff`, `principal` |
| `target_roles` | TEXT[] | | — | Desired role titles |
| `skills` | TEXT[] | | — | Technical/professional skills |
| `remote_preference` | TEXT | | — | One of: `remote_only`, `hybrid`, `on_site`, `no_preference` |
| `employment_types` | TEXT[] | | — | Array of: `full_time`, `contract`, `part_time`, `freelance`, `any` |
| `onboarding_completed` | BOOLEAN | | `FALSE` | Whether user finished the onboarding wizard |
| `credit_balance` | INTEGER | | `5` | Remaining application credits |
| `notification_preferences` | JSONB | | `{"daily_digest":true,"high_match_alerts":true,"weekly_recap":false}` | Email notification toggles |
| `created_at` | TIMESTAMPTZ | | `NOW()` | Account creation time |
| `updated_at` | TIMESTAMPTZ | | `NOW()` | Last profile update |

**Indexes**: Primary key on `id`. Unique on `email`.

---

### 2.2 `jobs`

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `external_id` | TEXT | NOT NULL | — | ID from the source ATS |
| `source` | TEXT | NOT NULL | — | One of: `greenhouse`, `lever`, `ashby`, `remoteok` |
| `title` | TEXT | NOT NULL | — | Job title |
| `company` | TEXT | NOT NULL | — | Employer name |
| `description` | TEXT | | — | Full job description |
| `requirements` | TEXT[] | | — | Required qualifications |
| `nice_to_have` | TEXT[] | | — | Preferred qualifications |
| `location` | TEXT | | — | Office/region location |
| `remote_type` | TEXT | | — | One of: `remote`, `hybrid`, `on_site` |
| `seniority` | TEXT | | — | Seniority level |
| `employment_type` | TEXT | | — | One of: `full_time`, `contract`, `part_time`, `freelance` |
| `url` | TEXT | | — | Link to original posting |
| `posted_at` | TIMESTAMPTZ | | — | When the job was originally posted |
| `expires_at` | TIMESTAMPTZ | | — | When the posting expires |
| `is_active` | BOOLEAN | | `TRUE` | Whether the job is still accepting applications |
| `raw_data` | JSONB | | — | Full payload from source for debugging/reprocessing |
| `created_at` | TIMESTAMPTZ | | `NOW()` | Ingestion time |
| `updated_at` | TIMESTAMPTZ | | `NOW()` | Last update |

**Indexes**: Primary key on `id`. Unique composite on `(source, external_id)`.

---

### 2.3 `resumes`

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `user_id` | TEXT | REFERENCES `users(id)` ON DELETE CASCADE | — | Owner |
| `filename` | TEXT | NOT NULL | — | Original filename |
| `file_size` | INTEGER | | — | Size in bytes |
| `content_type` | TEXT | | — | MIME type: `application/pdf` or `application/vnd.openxmlformats-officedocument.wordprocessingml.document` |
| `storage_path` | TEXT | NOT NULL | — | Cloudflare R2 object key |
| `file_hash` | TEXT | | — | SHA-256 of file contents for deduplication |
| `is_primary` | BOOLEAN | | `FALSE` | Whether this is the user's default resume |
| `extracted_text` | TEXT | | — | Full text extracted from the file |
| `extracted_skills` | TEXT[] | | — | Skills identified by AI parsing |
| `extracted_experience_years` | INTEGER | | — | Years of experience detected |
| `parse_status` | TEXT | | `'pending'` | One of: `pending`, `processing`, `completed`, `failed` |
| `created_at` | TIMESTAMPTZ | | `NOW()` | Upload time |
| `updated_at` | TIMESTAMPTZ | | `NOW()` | Last update |

**Indexes**: Primary key on `id`. Foreign key on `user_id` with cascade delete.

---

### 2.4 `applications`

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `user_id` | TEXT | REFERENCES `users(id)` ON DELETE CASCADE | — | Applicant |
| `job_id` | TEXT | REFERENCES `jobs(id)` | — | Target job |
| `resume_id` | TEXT | REFERENCES `resumes(id)` | — | Attached resume (nullable) |
| `status` | TEXT | | `'draft'` | One of: draft, submitted |
| `cover_letter` | TEXT | | — | Generated/edited cover letter text |
| `form_answers` | JSONB | | — | Structured answers for ATS form fields |
| `generation_status` | TEXT | | `'pending'` | One of: `pending`, `generating`, `completed`, `failed` |
| `submitted_at` | TIMESTAMPTZ | | — | When the user submitted the application |
| `created_at` | TIMESTAMPTZ | | `NOW()` | Draft creation time |
| `updated_at` | TIMESTAMPTZ | | `NOW()` | Last update |

**Indexes**: Primary key on `id`. Unique composite on `(user_id, job_id)` — one application per user per job.

---

### 2.5 `match_scores`

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `user_id` | TEXT | REFERENCES `users(id)` ON DELETE CASCADE | — | Scored user |
| `job_id` | TEXT | REFERENCES `jobs(id)` ON DELETE CASCADE | — | Scored job |
| `score` | NUMERIC(4,3) | NOT NULL | — | Match score from `0.000` to `1.000` |
| `reasons` | JSONB | NOT NULL | — | Breakdown of why the score was assigned |
| `computed_at` | TIMESTAMPTZ | | `NOW()` | When the score was calculated |

**Indexes**: Primary key on `id`. Unique composite on `(user_id, job_id)`. Composite index `idx_match_scores_user_score` on `(user_id, score DESC)` for sorted retrieval of top matches.

---

### 2.6 `saved_jobs`

> **Deferred to v2.** The `saved_jobs` table is not used in v1 but is documented for future reference.

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `user_id` | TEXT | REFERENCES `users(id)` ON DELETE CASCADE | — | User who saved |
| `job_id` | TEXT | REFERENCES `jobs(id)` ON DELETE CASCADE | — | Saved job |
| `created_at` | TIMESTAMPTZ | | `NOW()` | When saved |

**Indexes**: Primary key on `id`. Unique composite on `(user_id, job_id)` — no duplicate bookmarks.

---

### 2.7 `dismissed_jobs`

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `user_id` | TEXT | REFERENCES `users(id)` ON DELETE CASCADE | — | User who dismissed |
| `job_id` | TEXT | REFERENCES `jobs(id)` ON DELETE CASCADE | — | Dismissed job |
| `created_at` | TIMESTAMPTZ | | `NOW()` | When dismissed |

**Indexes**: Primary key on `id`. Unique composite on `(user_id, job_id)` — no duplicate dismissals.

---

### 2.8 `audit_log`

| Column | Type | Constraints | Default | Description |
| ------ | ---- | ----------- | ------- | ----------- |
| `id` | TEXT | PRIMARY KEY | — | 32-char hex |
| `user_id` | TEXT | | — | Acting user (nullable for system actions) |
| `action` | TEXT | NOT NULL | — | What happened (e.g. `user.deleted`, `resume.uploaded`) |
| `resource_type` | TEXT | | — | Entity type affected (e.g. `user`, `resume`, `application`) |
| `resource_id` | TEXT | | — | Entity ID affected |
| `details` | JSONB | | — | Additional context |
| `ip_address` | TEXT | | — | Client IP |
| `created_at` | TIMESTAMPTZ | | `NOW()` | Event time |

**Indexes**: Primary key on `id`. Composite index `idx_audit_log_user` on `(user_id, created_at DESC)` for per-user audit queries.

---

## 3. Enum Values

All enums are stored as TEXT columns with application-level validation.

| Domain | Column(s) | Values |
| ------ | --------- | ------ |
| Seniority | `users.seniority`, `jobs.seniority` | `junior`, `mid`, `senior`, `staff`, `principal` |
| Remote Preference | `users.remote_preference` | `remote_only`, `hybrid`, `on_site`, `no_preference` |
| Remote Type (Job) | `jobs.remote_type` | `remote`, `hybrid`, `on_site` |
| Employment Type | `users.employment_types[]`, `jobs.employment_type` | `full_time`, `contract`, `part_time`, `freelance`, `any` |
| Job Source | `jobs.source` | `greenhouse`, `lever`, `ashby`, `remoteok` |
| Resume Content Type | `resumes.content_type` | `application/pdf`, `application/vnd.openxmlformats-officedocument.wordprocessingml.document` |
| Parse Status | `resumes.parse_status` | `pending`, `processing`, `completed`, `failed` |
| Application Status | `applications.status` | `draft`, `submitted` |
| Generation Status | `applications.generation_status` | `pending`, `generating`, `completed`, `failed` |

---

## 4. API Reference

Base URL: `/v1` (authenticated endpoints require a valid session).

### 4.1 Health & Readiness (Public)

#### `GET /healthz`

Shallow health check for load balancers.

| | |
| -- | -- |
| **Auth** | None |
| **Response** | `200` — `"ok"` (plain text) |

#### `GET /readyz`

Deep readiness check verifying all dependencies.

| | |
| -- | -- |
| **Auth** | None |
| **Response** | `200` |

```json
{
  "status": "ok",
  "checks": {
    "database": "ok",
    "redis": "ok",
    "r2": "ok"
  }
}
```

---

### 4.2 Auth (Public)

#### `POST /v1/auth/magic-link`

Send a magic link email for passwordless authentication.

| | |
| -- | -- |
| **Auth** | None |
| **Request Body** | `{ "email": "user@example.com" }` |
| **Response** | `200` — `{ "message": "Magic link sent" }` |
| **Errors** | `400` `validation_error` — missing or invalid email |

#### `GET /v1/auth/verify`

Verify a magic link token and establish a session.

| | |
| -- | -- |
| **Auth** | None |
| **Query Params** | `token` (required) |
| **Response** | `302` — Redirect to dashboard (existing user) or onboarding (new user) |
| **Errors** | `400` `invalid_request` — missing or expired token |

#### `POST /v1/auth/oauth/{provider}`

Initiate OAuth flow for the specified provider.

| | |
| -- | -- |
| **Auth** | None |
| **Path Params** | `provider` — `google` or `github` |
| **Response** | `302` — Redirect to provider authorization URL |

#### `DELETE /v1/auth/session`

Log out the current user and invalidate the session.

| | |
| -- | -- |
| **Auth** | Required |
| **Response** | `200` — `{ "message": "Session deleted" }` |

---

### 4.3 Users (Authenticated)

#### `GET /v1/users/me`

Return the authenticated user's full profile.

| | |
| -- | -- |
| **Auth** | Required |
| **Response** | `200` — User object |

```json
{
  "id": "a1b2c3d4e5f6...",
  "email": "user@example.com",
  "name": "Ahmed",
  "region": "Berlin, Germany",
  "seniority": "senior",
  "target_roles": ["Backend Engineer", "Platform Engineer"],
  "skills": ["Go", "PostgreSQL", "Kubernetes"],
  "remote_preference": "hybrid",
  "employment_types": ["full_time", "contract"],
  "onboarding_completed": true,
  "credit_balance": 3,
  "notification_preferences": {
    "daily_digest": true,
    "high_match_alerts": true,
    "weekly_recap": false
  },
  "created_at": "2026-01-15T10:30:00Z",
  "updated_at": "2026-02-20T14:00:00Z"
}
```

#### `PATCH /v1/users/me`

Update the authenticated user's profile. Partial updates — only include fields to change.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | Any subset of: `name`, `region`, `seniority`, `target_roles`, `skills`, `remote_preference`, `employment_types` |
| **Response** | `200` — Updated user object |
| **Errors** | `400` `validation_error` — invalid field values |

```json
{
  "seniority": "staff",
  "target_roles": ["Staff Engineer", "Principal Engineer"],
  "skills": ["Go", "PostgreSQL", "Kubernetes", "Terraform"]
}
```

#### `GET /v1/users/me/stats`

Dashboard statistics for the current user.

| | |
| -- | -- |
| **Auth** | Required |
| **Response** | `200` |

```json
{
  "total_applications": 12,
  "drafts": 2,
  "submitted": 10,
  "new_matches": 8,
  "credits_remaining": 3
}
```

#### `GET /v1/users/me/credits`

Current credit balance.

| | |
| -- | -- |
| **Auth** | Required |
| **Response** | `200` |

```json
{
  "credit_balance": 3
}
```

#### `POST /v1/users/me/onboarding`

Submit a step in the onboarding wizard. The server returns the next step and optional AI suggestions.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | `{ "step": "profile", "data": { ... } }` |
| **Response** | `200` |
| **Errors** | `400` `validation_error` — invalid step or data |

```json
{
  "next_step": "resume_upload",
  "suggestions": ["Go", "Kubernetes", "Distributed Systems"]
}
```

#### `POST /v1/users/me/export`

Request a GDPR data export. The export is generated asynchronously.

| | |
| -- | -- |
| **Auth** | Required |
| **Response** | `202` |

```json
{
  "export_id": "exp_abc123...",
  "estimated_time": "5 minutes"
}
```

#### `DELETE /v1/users/me`

Permanently delete the user's account and all associated data.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | `{ "confirmation": "DELETE" }` |
| **Response** | `200` — `{ "message": "Account deleted" }` |
| **Errors** | `400` `validation_error` — missing or incorrect confirmation string |

---

### 4.4 Resumes (Authenticated)

#### `GET /v1/resumes`

List all resumes for the authenticated user.

| | |
| -- | -- |
| **Auth** | Required |
| **Response** | `200` — `{ "resumes": [...] }` |

#### `POST /v1/resumes`

Upload a new resume file.

| | |
| -- | -- |
| **Auth** | Required |
| **Content-Type** | `multipart/form-data` |
| **Form Field** | `file` — PDF or DOCX, max 5MB |
| **Response** | `201` — Created resume object |
| **Errors** | `400` `validation_error` — invalid file type or size · `422` `resume_limit_reached` — maximum 3 resumes per user |

```json
{
  "id": "r1e2s3u4m5e6...",
  "user_id": "a1b2c3d4e5f6...",
  "filename": "ahmed-resume-2026.pdf",
  "file_size": 245760,
  "content_type": "application/pdf",
  "storage_path": "resumes/a1b2c3d4/r1e2s3u4.pdf",
  "is_primary": false,
  "parse_status": "pending",
  "created_at": "2026-02-23T12:00:00Z",
  "updated_at": "2026-02-23T12:00:00Z"
}
```

#### `GET /v1/resumes/{id}`

Get a single resume's metadata.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Resume ID |
| **Response** | `200` — Resume object |
| **Errors** | `404` `not_found` |

#### `PATCH /v1/resumes/{id}`

Update resume metadata (currently only primary designation).

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Resume ID |
| **Request Body** | `{ "is_primary": true }` |
| **Response** | `200` — Updated resume object |
| **Errors** | `404` `not_found` |

#### `DELETE /v1/resumes/{id}`

Delete a resume and its stored file.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Resume ID |
| **Response** | `200` — `{ "message": "Resume deleted" }` |
| **Errors** | `404` `not_found` |

#### `GET /v1/resumes/{id}/parse-status`

Check the AI parsing progress of a resume.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Resume ID |
| **Response** | `200` |

```json
{
  "status": "completed",
  "extracted_skills": ["Go", "PostgreSQL", "Docker", "Kubernetes"],
  "extracted_experience_years": 8
}
```

---

### 4.5 Jobs (Authenticated)

#### `GET /v1/jobs`

Search and filter the job feed with cursor-based pagination.

| | |
| -- | -- |
| **Auth** | Required |
| **Query Params** | See table below |
| **Response** | `200` |
| **Errors** | `403` `onboarding_required` — user hasn't completed onboarding |

| Param | Type | Default | Description |
| ------ | ---- | ------- | ----------- |
| `per_page` | integer | `20` | Results per page (max 50) |
| `cursor` | string | — | Pagination cursor from previous response |
| `q` | string | — | Full-text search on title, company, description |
| `remote_type` | string | — | Filter: `remote`, `hybrid`, `on_site` |
| `seniority` | string | — | Filter by seniority level |
| `source` | string | — | Filter by ATS source |
| `min_score` | number | — | Minimum match score (0.0–1.0) |
| `posted_within` | string | — | Recency filter (e.g. `7d`, `30d`) |
| `filter` | string | — | Preset filter (e.g. `saved`) |
| `sort` | string | `score` | Sort order: `score`, `posted_at`, `company` |

```json
{
  "jobs": [
    {
      "id": "j1o2b3i4d5...",
      "title": "Senior Backend Engineer",
      "company": "Acme Corp",
      "source": "greenhouse",
      "location": "Berlin, Germany",
      "remote_type": "hybrid",
      "seniority": "senior",
      "employment_type": "full_time",
      "url": "https://boards.greenhouse.io/acme/jobs/123",
      "posted_at": "2026-02-20T08:00:00Z",
      "is_active": true,
      "match_score": 0.872
    }
  ],
  "next_cursor": "eyJzb3J0X2tleSI6MC44NzIsImlkIjoiajFvMmIzaTRkNSJ9",
  "total_count": 143
}
```

#### `GET /v1/jobs/{id}`

Get full details for a single job, including the user's match score.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Job ID |
| **Response** | `200` |
| **Errors** | `404` `not_found` |

```json
{
  "job": {
    "id": "j1o2b3i4d5...",
    "external_id": "gh_12345",
    "source": "greenhouse",
    "title": "Senior Backend Engineer",
    "company": "Acme Corp",
    "description": "We are looking for...",
    "requirements": ["5+ years Go", "PostgreSQL experience"],
    "nice_to_have": ["Kubernetes", "gRPC"],
    "location": "Berlin, Germany",
    "remote_type": "hybrid",
    "seniority": "senior",
    "employment_type": "full_time",
    "url": "https://boards.greenhouse.io/acme/jobs/123",
    "posted_at": "2026-02-20T08:00:00Z",
    "expires_at": "2026-03-20T08:00:00Z",
    "is_active": true
  },
  "match_score": 0.872,
  "match_breakdown": {
    "score": 0.872,
    "signals": [
      { "name": "title_match", "weight": 0.25, "value": 0.9 },
      { "name": "skills_match", "weight": 0.25, "value": 0.85 },
      { "name": "seniority_match", "weight": 0.15, "value": 1.0 },
      { "name": "remote_match", "weight": 0.15, "value": 0.8 },
      { "name": "location_match", "weight": 0.10, "value": 0.7 },
      { "name": "employment_match", "weight": 0.05, "value": 1.0 },
      { "name": "recency", "weight": 0.05, "value": 0.9 }
    ],
    "skills_match": [
      { "skill": "Go", "matched": true },
      { "skill": "PostgreSQL", "matched": true },
      { "skill": "Kubernetes", "matched": true },
      { "skill": "gRPC", "matched": false }
    ]
  }
}
```

#### `GET /v1/jobs/{id}/match-breakdown`

Dedicated endpoint for match explainability.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Job ID |
| **Response** | `200` |
| **Errors** | `404` `not_found` |

```json
{
  "score": 0.872,
  "signals": [
    { "name": "title_match", "weight": 0.25, "value": 0.9 },
    { "name": "skills_match", "weight": 0.25, "value": 0.85 }
  ],
  "skills_match": [
    { "skill": "Go", "matched": true },
    { "skill": "PostgreSQL", "matched": true }
  ]
}
```

---

### 4.6 Saved Jobs (Authenticated)

> **Deferred to v2.** Saved Jobs API is not in v1 scope.

#### `GET /v1/saved-jobs`

List the user's bookmarked jobs.

| | |
| -- | -- |
| **Auth** | Required |
| **Query Params** | `sort` (default: `created_at`), `per_page` (default: `20`, max: `50`), `cursor` |
| **Response** | `200` |

```json
{
  "saved_jobs": [
    {
      "id": "s1a2v3e4d5...",
      "job_id": "j1o2b3i4d5...",
      "job": { "title": "Senior Backend Engineer", "company": "Acme Corp" },
      "created_at": "2026-02-22T10:00:00Z"
    }
  ],
  "next_cursor": "eyJzb3J0X2tleSI6...",
  "total_count": 3
}
```

#### `POST /v1/saved-jobs`

Bookmark a job.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | `{ "job_id": "j1o2b3i4d5..." }` |
| **Response** | `201` — Saved job object |
| **Errors** | `404` `not_found` — job doesn't exist · `409` `duplicate_saved_job` — already saved |

#### `DELETE /v1/saved-jobs/{job_id}`

Remove a bookmark.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `job_id` — Job ID |
| **Response** | `200` — `{ "message": "Saved job removed" }` |
| **Errors** | `404` `not_found` |

---

### 4.7 Applications (Authenticated)

#### `GET /v1/applications`

List the user's applications with filters and pagination.

| | |
| -- | -- |
| **Auth** | Required |
| **Query Params** | `status`, `sort` (default: `created_at`), `per_page` (default: `20`, max: `50`), `cursor` |
| **Response** | `200` |

```json
{
  "applications": [
    {
      "id": "app1234...",
      "job_id": "j1o2b3i4d5...",
      "job": { "title": "Senior Backend Engineer", "company": "Acme Corp" },
      "status": "submitted",
      "submitted_at": "2026-02-21T15:00:00Z",
      "created_at": "2026-02-21T14:30:00Z"
    }
  ],
  "next_cursor": "eyJzb3J0X2tleSI6...",
  "total_count": 5
}
```

#### `POST /v1/applications`

Create a new draft application for a job.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | `{ "job_id": "j1o2b3i4d5...", "resume_id": "r1e2s3u4..." }` (`resume_id` optional) |
| **Response** | `201` — Application object (status: `draft`) |
| **Errors** | `404` `not_found` — job doesn't exist · `409` `duplicate_application` — application already exists for this job |

#### `GET /v1/applications/{id}`

Get full application details including the job.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Application ID |
| **Response** | `200` |
| **Errors** | `404` `not_found` |

```json
{
  "application": {
    "id": "app1234...",
    "user_id": "a1b2c3d4...",
    "job_id": "j1o2b3i4d5...",
    "resume_id": "r1e2s3u4...",
    "status": "submitted",
    "cover_letter": "Dear hiring manager...",
    "form_answers": null,
    "generation_status": "completed",
    "submitted_at": "2026-02-21T15:00:00Z",
    "created_at": "2026-02-21T14:30:00Z",
    "updated_at": "2026-02-21T15:00:00Z"
  },
  "job": { "title": "Senior Backend Engineer", "company": "Acme Corp" }
}
```

#### `PATCH /v1/applications/{id}`

Update an application's cover letter.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Application ID |
| **Request Body** | Any subset of: `cover_letter` |
| **Response** | `200` — Updated application object |
| **Errors** | `400` `validation_error` · `404` `not_found` |

#### `POST /v1/applications/{id}/submit`

Submit an application. Transitions status from draft to submitted. Credit was already deducted at cover letter generation time.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Application ID |
| **Response** | `200` |
| **Errors** | `404` `not_found` · `409` `invalid_transition` — not in draft status |

```json
{
  "application": {
    "id": "app1234...",
    "status": "submitted",
    "submitted_at": "2026-02-23T12:00:00Z"
  },
  "credits_remaining": 2
}
```

#### `POST /v1/applications/{id}/generate-cover-letter`

Trigger AI cover letter generation (or regeneration) for an application. Runs asynchronously.

**Abuse prevention**: The endpoint validates full workflow state before triggering any AI call. It does NOT accept arbitrary jobIDs or freeform text — the generation input is always derived server-side from the application's linked job, user profile, and resume.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Application ID |
| **Preconditions** | Application must: exist, belong to the authenticated user, have status=`draft`. For regeneration: `generation_status` must be `completed` (a prior generation exists). |
| **Response** | `202` |
| **Errors** | `404` `not_found` — application doesn't exist or doesn't belong to user · `403` `forbidden` — application not in valid state for generation (wrong status or no prior generation for regen) · `429` `rate_limited` — AI endpoint rate limit exceeded |

```json
{
  "generation_id": "gen_abc123...",
  "status": "generating"
}
```

#### `GET /v1/applications/{id}/generation-status`

Poll the cover letter generation progress.

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Application ID |
| **Response** | `200` |

```json
{
  "status": "completed",
  "cover_letter": "Dear hiring manager, I am writing to express..."
}
```

---

### 4.8 Dismissed Jobs (Authenticated)

#### `GET /v1/dismissed-jobs`

List the user's dismissed jobs.

| | |
| -- | -- |
| **Auth** | Required |
| **Query Params** | `per_page` (default: `20`, max: `50`), `cursor` |
| **Response** | `200` |

```json
{
  "dismissed_jobs": [
    {
      "id": "d1i2s3m4...",
      "job_id": "j1o2b3i4d5...",
      "created_at": "2026-02-22T10:00:00Z"
    }
  ],
  "next_cursor": "eyJzb3J0X2tleSI6...",
  "total_count": 12
}
```

#### `POST /v1/dismissed-jobs`

Dismiss a job from the feed.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | `{ "job_id": "j1o2b3i4d5..." }` |
| **Response** | `201` — Dismissed job object |
| **Errors** | `404` `not_found` — job doesn't exist · `409` `duplicate_dismissed_job` — already dismissed |

#### `DELETE /v1/dismissed-jobs/{job_id}`

Undo a dismissal (restore a job to the feed).

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `job_id` — Job ID |
| **Response** | `200` — `{ "message": "Job restored to feed" }` |
| **Errors** | `404` `not_found` |

---

### 4.9 AI (Authenticated)

#### `GET /v1/jobs/{id}/insights`

Get AI-generated insights about a job (company research, role analysis, interview tips).

| | |
| -- | -- |
| **Auth** | Required |
| **Path Params** | `id` — Job ID |
| **Response** | `200` — `{ "insights": { ... } }` |
| **Errors** | `404` `not_found` |

#### `POST /v1/ai/parse-resume`

Trigger AI parsing of an already-uploaded resume.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | `{ "resume_id": "r1e2s3u4..." }` |
| **Response** | `202` |
| **Errors** | `404` `not_found` — resume doesn't exist |

```json
{
  "parse_id": "parse_xyz789...",
  "status": "processing"
}
```

---

### 4.10 Notifications (Authenticated)

> **Deferred to v2.** Notification preferences API is not in v1 scope but the endpoints are documented for future reference.

#### `GET /v1/notifications/preferences`

Get the user's email notification preferences.

| | |
| -- | -- |
| **Auth** | Required |
| **Response** | `200` |

```json
{
  "daily_digest": true,
  "high_match_alerts": true,
  "weekly_recap": false
}
```

#### `PATCH /v1/notifications/preferences`

Update notification preferences. Partial updates — only include fields to change.

| | |
| -- | -- |
| **Auth** | Required |
| **Request Body** | Any subset of: `daily_digest`, `high_match_alerts`, `weekly_recap` (all booleans) |
| **Response** | `200` — Updated preferences object |
| **Errors** | `400` `validation_error` — non-boolean values |

---

## 5. Pagination Contract

All list endpoints use **cursor-based pagination** (not offset-based) for stable, performant paging through results.

### Request Parameters

| Param | Type | Default | Max | Description |
| ------ | ---- | ------- | --- | ----------- |
| `per_page` | integer | `20` | `50` | Number of items per page |
| `cursor` | string | — | — | Opaque cursor from a previous response's `next_cursor` |

### Response Shape

```json
{
  "<resource>": [ ... ],
  "next_cursor": "eyJzb3J0X2tleSI6MC44NzIsImlkIjoiajFvMmIzaTRkNSJ9",
  "total_count": 143
}
```

### Cursor Format

The cursor is a **base64-encoded JSON object** containing the sort key and the last item's ID:

```json
{
  "sort_key": 0.872,
  "id": "j1o2b3i4d5..."
}
```

- When `next_cursor` is `null` or absent, there are no more pages.
- Cursors are opaque to clients — they MUST NOT construct or modify cursors manually.
- Cursors are invalidated if the underlying sort order or data changes.

---

## 6. Error Contract

All error responses follow a consistent JSON envelope.

### Error Response Format

```json
{
  "error": {
    "code": "validation_error",
    "message": "Human-readable description of what went wrong",
    "details": [
      { "field": "email", "message": "required" },
      { "field": "seniority", "message": "must be one of: junior, mid, senior, staff, principal" }
    ],
    "request_id": "req_abc123def456"
  }
}
```

| Field | Type | Required | Description |
| ------ | ---- | -------- | ----------- |
| `code` | string | Yes | Machine-readable error code |
| `message` | string | Yes | Human-readable description |
| `details` | array | No | Field-level validation errors |
| `details[].field` | string | Yes | Field name that failed validation |
| `details[].message` | string | Yes | Why the field failed |
| `request_id` | string | Yes | Unique request identifier for debugging |

### Error Codes by HTTP Status

| HTTP Status | Code | When |
| ----------- | ---- | ---- |
| `400` | `validation_error` | Request body fails schema validation |
| `400` | `invalid_request` | Malformed request (bad JSON, missing params) |
| `401` | `unauthorized` | No session cookie or invalid JWT |
| `401` | `session_expired` | JWT has expired |
| `402` | `insufficient_credits` | User has no credits remaining (on cover letter generation) |
| `403` | `forbidden` | User lacks permission for this resource |
| `403` | `onboarding_required` | User hasn't completed onboarding |
| `404` | `not_found` | Resource does not exist or doesn't belong to user |
| `409` | `duplicate_application` | User already has an application for this job |
| `409` | `duplicate_saved_job` | User already saved this job (v2) |
| `409` | `duplicate_dismissed_job` | User already dismissed this job |
| `429` | `rate_limited` | Too many requests — retry after the indicated period |
| `500` | `internal_error` | Unexpected server error |

---

## 7. Rate Limiting

Rate limits are enforced per-user (authenticated) or per-IP (unauthenticated) using Redis-backed sliding window counters.

| Tier | Limit | Window | Scope |
| ---- | ----- | ------ | ----- |
| Authenticated | 100 requests | 1 minute | Per user |
| Unauthenticated | 30 requests | 1 minute | Per IP |
| AI endpoints | 10 requests | 1 minute | Per user |

**AI endpoints** include:

- `POST /v1/applications/{id}/generate-cover-letter`
- `GET /v1/jobs/{id}/insights`
- `POST /v1/ai/parse-resume`

### Rate Limit Headers

All responses include rate limit headers:

| Header | Description |
| ------ | ----------- |
| `X-RateLimit-Limit` | Maximum requests allowed in the window |
| `X-RateLimit-Remaining` | Requests remaining in the current window |
| `X-RateLimit-Reset` | Unix timestamp when the window resets |
| `Retry-After` | Seconds to wait (only on `429` responses) |

---

## 8. Authentication

Authentication uses **NextAuth.js v5** on the frontend with **JWT strategy**. The Go backend validates JWTs on every authenticated request.

### Auth Flow

```mermaid
sequenceDiagram
    participant Browser
    participant NextJS as Next.js (NextAuth)
    participant GoAPI as Go Backend

    Browser->>NextJS: POST /v1/auth/magic-link {email}
    NextJS->>Browser: Magic link sent via email
    Browser->>NextJS: GET /v1/auth/verify?token=xyz
    NextJS->>NextJS: Validate token, create JWT
    NextJS->>Browser: Set session cookie (httpOnly, secure, sameSite)
    Browser->>NextJS: Subsequent requests with cookie
    NextJS->>GoAPI: Proxy API calls with Authorization header
    GoAPI->>GoAPI: Validate JWT, extract user_id
    GoAPI->>NextJS: JSON response
    NextJS->>Browser: Rendered page / JSON
```

### How Auth Is Passed

| Hop | Mechanism | Details |
| --- | --------- | ------- |
| Browser → Next.js | Session cookie | `httpOnly`, `secure`, `sameSite=lax` |
| Next.js → Go API | `Authorization` header | `Bearer <jwt>` |

### JWT Payload

The JWT contains the minimum claims needed for authorization:

```json
{
  "sub": "a1b2c3d4e5f6...",
  "email": "user@example.com",
  "iat": 1708700000,
  "exp": 1708786400
}
```

- `sub` — User ID (32-char hex), injected as `user_id` into Go request context
- The Go backend does NOT call the database on every request — user identity comes from the JWT

---

## 9. Cross-References

| Document | Path | Relationship |
| -------- | ---- | ------------ |
| Backend API Design | `/docs/03-design/backend/api.md` | Detailed endpoint implementation: middleware stack, handler patterns, request validation |
| Backend Data Model | `/docs/03-design/backend/data-model.md` | Schema migrations, query patterns, indexing strategy, connection pooling |
| Architecture v2 | `/docs/01-discovery/architecture-v2.md` | Source of truth: sections 7 (data model) and 8 (API design) |
| Feature Specifications | `04-feature-specifications.md` | Business rules and acceptance criteria that each endpoint implements |
| Product Overview | `01-product-overview.md` | Key decisions that inform the data model and API shape |
| User Journeys | `02-user-journeys.md` | End-to-end flows that exercise these APIs |
