# API Design

**Status**: draft
**Last updated**: 2026-02-22

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | Onboarding allowlist missing 3 endpoints: `GET /v1/resumes/{id}/parse-status`, `GET /v1/users/me/onboarding/suggestions`, `PUT /v1/resumes/{id}` | Added to allowlist |
| 2 | JIT provisioning race condition — concurrent first requests can create duplicate users | Added upsert note with ON CONFLICT |
| 3 | Missing route registrations: extension routes (v1.1), admin routes, onboarding suggestions | Added to route groups |
| 4 | Application list missing query params (status, sort) | Added to endpoint table |
| 5 | `total` field contradicts cursor pagination rationale — computing exact count is expensive | Changed to approximate count with note |
| 6 | Missing `Retry-After` header on 429 rate limit responses | Added to response headers |
| 7 | Polling strategy for AI generation underspecified | Added polling guidance note |
| 8 | CORS missing extension origin for v1.1 | Added note about extension origin |
| 9 | Body size limit not documented | Added body size limits |
| 10 | Missing PUT for application notes (edit) | Noted as intentional — notes are append-only |
| 11 | `Retry-After` header not in CORS `ExposedHeaders` — frontend can't read it | Added to ExposedHeaders |
| 12 | Missing `payload_too_large` error code for body size limit | Added to error codes table |
| 13 | Dashboard stats endpoint missing response example | Added response example |
| 14 | No malware scanning note for resume uploads | Added security note with v1.1 plan |
| 15 | WebSocket vs SSE not compared — SSE is lighter for one-way push | Updated open question with SSE recommendation |
| 16 | `total` pagination field could be opt-in to save metadata lookups | Added as open question |

---

## 1. Overview

The Apply backend exposes a REST/JSON API. All endpoints are prefixed with `/v1/` and served by a single Go binary using `go-chi/chi` v5 as the HTTP router. Authentication uses HS256-signed JWTs issued by the Go backend itself, stored in an `apply_session` HttpOnly cookie, and validated by Go middleware on every authenticated request.

Key design choices:
- **REST over GraphQL** -- simpler to cache, debug, and rate-limit for a CRUD-heavy domain
- **Cursor-based pagination** -- stable performance on growing datasets
- **Typed domain errors** -- consistent error codes that the frontend maps to specific UI states
- **Stateless auth** -- JWT validation with no server-side session store on the Go side

---

## 2. Authentication Flow

### 2.1 Full Auth Sequence

```mermaid
sequenceDiagram
    participant U as User (Browser)
    participant N as Next.js
    participant R as Resend (Email)
    participant G as Go Backend

    rect rgb(240, 245, 255)
        Note over U,R: Magic Link Sign-in
        U->>N: Enter email on /auth/signin
        N->>G: POST /v1/auth/magic-link {email}
        G->>R: Send magic link email
        R-->>U: Email with callback link
        U->>G: GET /v1/auth/callback/magic-link?token=xxx
        G->>G: Verify token, find/create user, mint JWT
        G-->>U: Set-Cookie: apply_session=JWT + 302 redirect
        U->>N: GET /onboarding or /dashboard (cookie sent automatically)
    end

    rect rgb(240, 255, 240)
        Note over U,G: Authenticated API call (every request)
        U->>G: GET/POST /v1/... (apply_session cookie sent automatically)
        activate G
        Note right of G: Auth middleware:<br/>1. Read apply_session cookie<br/>2. Validate JWT (HS256)<br/>3. Check expiry<br/>4. Extract user_id from sub<br/>5. Enforce onboarding gate<br/>6. Inject user_id into ctx
        G-->>U: JSON response
        deactivate G
    end
```

### 2.2 JWT Structure

```json
{
  "sub": "a1b2c3d4e5f6...",
  "email": "user@example.com",
  "onboarded": true,
  "iat": 1708905600,
  "exp": 1709078400
}
```

- `sub` -- user ID, primary key in `users` table
- `email` -- plaintext email (encrypted at rest in DB, plaintext in JWT payload)
- `onboarded` -- onboarding status, used by Next.js middleware for redirect decisions
- `iat` -- issued at (Unix timestamp)
- `exp` -- expires at (Unix timestamp), 24 hours after issuance

**Cookie**: stored as `apply_session` — `HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=86400`. In development, `Secure=false` and `Domain=localhost` (shared across ports).

> **Note**: The JWT is minted by Go auth handlers (magic link callback, OAuth callback) using `JWT_SECRET` (HS256). The frontend never touches the token directly — the browser sends the cookie automatically on every request.

### 2.3 Auth Middleware Logic

```
func authMiddleware(next http.Handler) http.Handler:
    cookie = request.Cookie("apply_session")
    if cookie is missing:
        return 401 { code: "unauthorized", message: "Missing authentication token" }

    claims, err = validateJWT(cookie.Value, JWT_SECRET, algorithm=HS256)
    if err is SignatureInvalid:
        return 401 { code: "unauthorized", message: "Invalid token signature" }
    if err is TokenExpired:
        return 401 { code: "unauthorized", message: "Token has expired" }

    userID = claims.Sub

    ctx = context.WithValue(ctx, "user_id", userID)
    next.ServeHTTP(responseWriter, request.WithContext(ctx))
```

**Note**: JIT provisioning no longer happens in auth middleware. Users are created during the auth flow itself (magic link verify or OAuth callback). By the time a request hits the auth middleware, the user already exists in the DB.

**Onboarding gate** is a separate middleware (`OnboardingGate`) applied after `AuthMiddleware` on authenticated routes:

```
func onboardingGate(next http.Handler) http.Handler:
    userID = UserIDFromContext(ctx)

    if request.Path in onboardingAllowlist:
        next.ServeHTTP(responseWriter, request)
        return

    isOnboarded = userStore.IsOnboarded(ctx, userID)
    if !isOnboarded:
        return 403 { code: "forbidden", message: "Complete onboarding first" }

    next.ServeHTTP(responseWriter, request.WithContext(ctx))
```

The onboarding allowlist includes: `GET /v1/users/me`, `PUT /v1/users/me`, `POST /v1/users/me/onboarding`, `GET /v1/users/me/onboarding/suggestions`, `POST /v1/resumes`, `GET /v1/resumes`, `GET /v1/resumes/{id}/parse-status`, `PUT /v1/resumes/{id}`.

### 2.4 Token Lifetime Strategy

- **JWT lifetime**: 24 hours (`Max-Age=86400` on cookie)
- **No refresh tokens**: Single-token design. When the cookie expires, the user's next request gets a 401 and the API client redirects to `/auth/signin`.
- **Frontend behavior**: On 401 from Go, redirect to `/auth/signin`. User re-authenticates via magic link or OAuth, which mints a fresh JWT and sets a new cookie.
- **Why no refresh tokens**: At 50-200 users, daily re-auth friction is minimal. Refresh token flows add complexity (token rotation, revocation, secure storage) that doesn't pay off at this scale.

---

## 3. Endpoint Reference

All endpoints require authentication unless marked **(public)**. Rate limit tiers: `standard` (100 req/min), `unauthenticated` (30 req/min), `ai` (10 req/min).

### 3.1 Health (public)

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/healthz` | Liveness check (process alive) | unauthenticated |
| GET | `/readyz` | Readiness check (Postgres + Redis connectivity) | unauthenticated |

**`/healthz` Response**:
```json
{ "ok": true, "version": "0.1.0" }
```

**`/readyz` Response** (healthy):
```json
{ "status": "ready", "checks": { "postgres": "ok", "redis": "ok" } }
```

See [backend/architecture.md](../backend/architecture.md#9-health-checks) for full health check details.

### 3.2 Auth (public)

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| POST | `/v1/auth/magic-link` | Send magic link email | unauthenticated |
| GET | `/v1/auth/callback/magic-link` | Verify magic link token, set session cookie | unauthenticated |
| GET | `/v1/auth/google` | Start Google OAuth flow | unauthenticated |
| GET | `/v1/auth/callback/google` | Google OAuth callback, set session cookie | unauthenticated |
| GET | `/v1/auth/github` | Start GitHub OAuth flow | unauthenticated |
| GET | `/v1/auth/callback/github` | GitHub OAuth callback, set session cookie | unauthenticated |
| GET | `/v1/auth/session` | Return current auth state (reads cookie) | unauthenticated |
| POST | `/v1/auth/signout` | Clear session cookie | unauthenticated |

**`POST /v1/auth/magic-link` Request**:
```json
{ "email": "user@example.com" }
```

**`POST /v1/auth/magic-link` Response** (200 OK):
```json
{ "ok": true }
```

**`GET /v1/auth/session` Response** (authenticated):
```json
{ "authenticated": true, "user": { "id": "...", "email": "user@example.com" }, "onboarded": true }
```

**`GET /v1/auth/session` Response** (unauthenticated):
```json
{ "authenticated": false }
```

**`GET /v1/auth/callback/magic-link`**: Sets `apply_session` cookie and redirects to `{FRONTEND_URL}/dashboard` (onboarded) or `{FRONTEND_URL}/onboarding` (new user). On invalid/expired token: redirects to `{FRONTEND_URL}/auth/signin?error=invalid_link`.

### 3.3 Users

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/users/me` | Current user profile | standard |
| PUT | `/v1/users/me` | Update profile (preferences, skills, etc.) | standard |
| DELETE | `/v1/users/me` | Delete account + all data (GDPR) | standard |
| POST | `/v1/users/me/onboarding` | Complete onboarding, triggers match computation | standard |
| GET | `/v1/users/me/stats` | Dashboard stats (see example below) | standard |
| GET | `/v1/users/me/daily-limit` | Remaining applications today | standard |
| POST | `/v1/users/me/export` | Request data export (GDPR) | standard |
| GET | `/v1/users/me/onboarding/suggestions` | AI profile suggestions (onboarding step 5) | ai |

**`GET /v1/users/me/stats` Response**:
```json
{
  "applications_submitted": 12,
  "currently_interviewing": 2,
  "offers_received": 1,
  "new_matches_this_week": 34,
  "daily_limit": {
    "remaining": 1,
    "limit": 2,
    "resets_at": "2026-02-23T00:00:00Z"
  }
}
```

### 3.4 Resumes

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/resumes` | List my resumes | standard |
| POST | `/v1/resumes` | Upload resume (multipart/form-data), triggers AI parsing | standard |
| GET | `/v1/resumes/{id}` | Get resume metadata + parse status | standard |
| PUT | `/v1/resumes/{id}` | Update label, focus_role, primary flag | standard |
| DELETE | `/v1/resumes/{id}` | Delete resume (cascade R2 file + decrement usage) | standard |
| GET | `/v1/resumes/{id}/download` | Download resume file (returns signed R2 URL) | standard |
| GET | `/v1/resumes/{id}/parse-status` | AI parsing progress | standard |

### 3.5 Jobs

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/jobs` | Job feed (paginated, filtered, sorted) | standard |
| GET | `/v1/jobs/{id}` | Job detail | standard |
| GET | `/v1/jobs/{id}/match` | Match score + 7-signal breakdown for current user | standard |

**Query parameters for `GET /v1/jobs`**:

| Param | Type | Description |
|-------|------|-------------|
| `per_page` | int | Results per page (default 20, max 50) |
| `cursor` | string | Pagination cursor |
| `q` | string | Full-text search |
| `remote_type` | string | `remote`, `hybrid`, `onsite` |
| `seniority` | string | `junior`, `mid`, `senior`, `lead`, `staff` |
| `source` | string | `greenhouse`, `lever`, `ashby`, `remoteok`, `linkedin`, `indeed` |
| `min_score` | float | Minimum match score (0.0-1.0) |
| `posted_within` | string | `1d`, `3d`, `7d`, `14d`, `30d` |
| `filter` | string | `saved` (only bookmarked jobs) |
| `sort` | string | `relevance`, `newest`, `highest_match`, `date_saved` |

### 3.6 Saved Jobs

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/saved-jobs` | List saved jobs (paginated, sortable) | standard |
| POST | `/v1/saved-jobs` | Bookmark a job | standard |
| DELETE | `/v1/saved-jobs/{job_id}` | Remove bookmark | standard |

### 3.7 Applications

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/applications` | List my applications (filterable by status, sortable) | standard |
| POST | `/v1/applications` | Start application (creates draft, triggers AI) | standard |
| GET | `/v1/applications/{id}` | Application detail with notes + events timeline | standard |
| PATCH | `/v1/applications/{id}` | Update cover letter, form answers, resume_id | standard |
| POST | `/v1/applications/{id}/submit` | Submit application (draft -> submitted) | standard |
| POST | `/v1/applications/{id}/status` | Transition status | standard |
| DELETE | `/v1/applications/{id}` | Withdraw/delete application | standard |
| GET | `/v1/applications/{id}/events` | Event/timeline history | standard |

**Query parameters for `GET /v1/applications`**:

| Param | Type | Description |
|-------|------|-------------|
| `status` | string | Filter by status: `draft`, `submitted`, `interviewing`, `offer`, `accepted`, `declined`, `rejected`, `withdrawn` |
| `sort` | string | `newest` (default), `oldest`, `status` |
| `per_page` | int | Results per page (default 20, max 50) |
| `cursor` | string | Pagination cursor |

### 3.8 Application Notes

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/applications/{id}/notes` | List notes (newest first) | standard |
| POST | `/v1/applications/{id}/notes` | Add note | standard |
| DELETE | `/v1/applications/{id}/notes/{nid}` | Delete a note | standard |

### 3.9 AI Generation

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| POST | `/v1/applications/{id}/generate-cover-letter` | Regenerate cover letter | ai |
| POST | `/v1/applications/{id}/generate-form-answers` | Generate/regenerate form answers | ai |
| POST | `/v1/jobs/{id}/insights` | AI-extracted job insights | ai |

### 3.10 Notifications

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/notifications/preferences` | Get notification preferences | standard |
| PUT | `/v1/notifications/preferences` | Update preferences | standard |

### 3.11 Extension (v1.1)

| Method | Path | Description | Rate Limit |
|--------|------|-------------|------------|
| GET | `/v1/extensions/match?url=` | Match ATS URL to submitted application | standard |
| GET | `/v1/extensions/applications/{id}` | Fetch autofill data (cover letter, answers, resume URL, profile) | standard |
| POST | `/v1/extensions/submissions` | Report ATS form submission | standard |
| POST | `/v1/extensions/autofill-events` | Audit trail for autofill actions | standard |
| POST | `/v1/extensions/parse-url` | Parse user-submitted job URL | standard |

See [frontend/extension.md](../frontend/extension.md) for full extension architecture.

---

## 4. Request/Response Examples

### 4.1 GET /v1/jobs -- Job Feed with Filters

**Request**:
```
GET /v1/jobs?per_page=20&sort=relevance&remote_type=remote&seniority=senior&min_score=0.6
Cookie: apply_session=eyJhbGciOiJIUzI1NiIs...
```

**Response** (200 OK):
```json
{
  "data": [
    {
      "id": "job_8f3a2b1c",
      "title": "Senior Backend Engineer",
      "company": "Acme Corp",
      "source": "greenhouse",
      "remote_type": "remote",
      "seniority": "senior",
      "location": "US Remote",
      "posted_at": "2026-02-20T10:00:00Z",
      "match_score": 0.87,
      "match_summary": "Strong match on Go, distributed systems, and remote preference",
      "saved": true,
      "applied": false,
      "url": "https://boards.greenhouse.io/acme/jobs/123"
    },
    {
      "id": "job_c4d5e6f7",
      "title": "Staff Platform Engineer",
      "company": "StartupCo",
      "source": "lever",
      "remote_type": "remote",
      "seniority": "staff",
      "location": "Anywhere",
      "posted_at": "2026-02-19T14:30:00Z",
      "match_score": 0.72,
      "match_summary": "Good fit for systems design; missing Kubernetes experience",
      "saved": false,
      "applied": false,
      "url": "https://jobs.lever.co/startupco/456"
    }
  ],
  "pagination": {
    "per_page": 20,
    "next_cursor": "eyJzY29yZSI6MC43Miwi aWQiOiJqb2JfYzRkNWU2ZjcifQ==",
    "has_more": true,
    "total": 47
  }
}
```

### 4.2 GET /v1/jobs/{id}/match -- 7-Signal Match Breakdown

**Request**:
```
GET /v1/jobs/job_8f3a2b1c/match
Cookie: apply_session=eyJhbGciOiJIUzI1NiIs...
```

**Response** (200 OK):
```json
{
  "job_id": "job_8f3a2b1c",
  "score": 0.95,
  "reasons": [
    {
      "rule": "title_match",
      "weight": 0.25,
      "score": 1.0,
      "icon": "check",
      "detail": "Title matches: Senior Backend Engineer"
    },
    {
      "rule": "skills_overlap",
      "weight": 0.25,
      "score": 0.8,
      "icon": "check",
      "detail": "4 of 5 required skills match"
    },
    {
      "rule": "seniority_match",
      "weight": 0.15,
      "score": 1.0,
      "icon": "check",
      "detail": "Seniority level matches"
    },
    {
      "rule": "remote_pref",
      "weight": 0.15,
      "score": 1.0,
      "icon": "check",
      "detail": "Remote matches your preference"
    },
    {
      "rule": "location_match",
      "weight": 0.10,
      "score": 1.0,
      "icon": "check",
      "detail": "EU region matches"
    },
    {
      "rule": "employment_type",
      "weight": 0.05,
      "score": 1.0,
      "icon": "check",
      "detail": "Full-time matches"
    },
    {
      "rule": "recency",
      "weight": 0.05,
      "score": 1.0,
      "icon": "check",
      "detail": "Posted 2 hours ago"
    }
  ],
  "skills_match": [
    { "skill": "Go", "status": "matched" },
    { "skill": "PostgreSQL", "status": "matched" },
    { "skill": "Docker", "status": "matched" },
    { "skill": "REST APIs", "status": "matched" },
    { "skill": "Kubernetes", "status": "missing" }
  ],
  "computed_at": "2026-02-22T08:15:00Z"
}
```

### 4.3 POST /v1/applications -- Create Draft Application

**Request**:
```
POST /v1/applications
Cookie: apply_session=eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

{
  "job_id": "job_8f3a2b1c",
  "resume_id": "resume_abc123"
}
```

If `resume_id` is omitted, the user's primary resume is used.

**Response** (201 Created):
```json
{
  "id": "app_9g4h5i6j",
  "job_id": "job_8f3a2b1c",
  "resume_id": "resume_abc123",
  "status": "draft",
  "cover_letter": null,
  "form_answers": null,
  "generation_status": "pending",
  "created_at": "2026-02-22T09:00:00Z",
  "updated_at": "2026-02-22T09:00:00Z"
}
```

The `generation_status` field tracks AI content generation: `pending` -> `generating` -> `complete` | `failed`. This is a **derived field**, not a database column — computed at response time from the application's `cover_letter` value and a Redis `parse_status:{application_id}` key (similar to resume parse tracking). The frontend polls `GET /v1/applications/{id}` until generation completes.

**Polling guidance**: Frontend should poll every 2 seconds with exponential backoff after 30 seconds (2s → 4s → 8s, max 15s). Stop polling after 60 seconds and show a "Generation is taking longer than expected" message with a manual refresh button. The backend sets `generation_status: 'failed'` if AI generation doesn't complete within the timeout (15s for cover letters).

### 4.4 POST /v1/applications/{id}/submit -- Submit Application

**Request**:
```
POST /v1/applications/app_9g4h5i6j/submit
Cookie: apply_session=eyJhbGciOiJIUzI1NiIs...
```

No request body. The server validates: status must be `draft`, cover letter must be present, daily limit not exceeded.

**Response** (200 OK):
```json
{
  "id": "app_9g4h5i6j",
  "status": "submitted",
  "submitted_at": "2026-02-22T09:15:00Z",
  "daily_limit": {
    "remaining": 1,
    "limit": 2,
    "resets_at": "2026-02-23T00:00:00Z"
  }
}
```

**Error** (429 Limit Exceeded):
```json
{
  "error": {
    "code": "limit_exceeded",
    "message": "Daily application limit reached",
    "details": {
      "remaining": 0,
      "limit": 2,
      "resets_at": "2026-02-23T00:00:00Z"
    }
  }
}
```

### 4.5 POST /v1/resumes -- Upload Resume

**Request**:
```
POST /v1/resumes
Cookie: apply_session=eyJhbGciOiJIUzI1NiIs...
Content-Type: multipart/form-data; boundary=----FormBoundary

------FormBoundary
Content-Disposition: form-data; name="file"; filename="senior_backend_2026.pdf"
Content-Type: application/pdf

<binary PDF data>
------FormBoundary
Content-Disposition: form-data; name="label"

Senior Backend Resume
------FormBoundary
Content-Disposition: form-data; name="focus_role"

Backend Engineer
------FormBoundary--
```

Accepted file types: `application/pdf`, `application/vnd.openxmlformats-officedocument.wordprocessingml.document` (.docx). Max file size: 5MB.

**Security note**: Resume uploads are validated for content type and size. Malware scanning is not included in v1 — the risk is low at 50-200 users with authenticated uploads only. Files are stored in R2 (never executed server-side) and served via signed URLs. For v1.1+, consider ClamAV integration or an upload scanning service if the user base grows.

**Response** (201 Created):
```json
{
  "id": "resume_def456",
  "label": "Senior Backend Resume",
  "focus_role": "Backend Engineer",
  "file_name": "senior_backend_2026.pdf",
  "file_size": 245760,
  "primary": false,
  "parse_status": "pending",
  "extracted_skills": [],
  "created_at": "2026-02-22T09:30:00Z"
}
```

After upload, the backend enqueues an AI parsing job. The frontend polls `GET /v1/resumes/{id}/parse-status` until `parse_status` transitions to `complete`.

---

## 5. Pagination

### 5.1 Why Cursor-Based

Offset-based pagination (`OFFSET 200 LIMIT 20`) degrades on large datasets because the database must scan and discard the first 200 rows. Cursor-based pagination uses a `WHERE` clause keyed to the last-seen item, giving consistent O(log n) performance regardless of page depth.

Cursor pagination also avoids the "shifting window" problem: if new items are inserted between page loads, offset-based pagination can show duplicates or skip items. Cursors produce stable, repeatable pages.

### 5.2 Cursor Encoding

The cursor is a base64-encoded JSON object containing the sort key and the item ID:

```json
// Decoded cursor for sort=relevance
{ "score": 0.72, "id": "job_c4d5e6f7" }

// Decoded cursor for sort=newest
{ "posted_at": "2026-02-19T14:30:00Z", "id": "job_c4d5e6f7" }
```

The ID ensures uniqueness when multiple items share the same sort key value.

### 5.3 Response Format

Every list endpoint returns this structure:

```json
{
  "data": [ ... ],
  "pagination": {
    "per_page": 20,
    "next_cursor": "eyJzY29yZSI6MC43Miw...",
    "has_more": true,
    "total": 47
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| `data` | array | Items for the current page |
| `pagination.per_page` | int | Requested page size |
| `pagination.next_cursor` | string\|null | Cursor for the next page; null if no more pages |
| `pagination.has_more` | bool | Whether more pages exist |
| `pagination.total` | int\|null | Approximate total count. Uses `SELECT reltuples FROM pg_class` for large tables (O(1) instead of `COUNT(*)`). Null if unavailable. **Note**: this deliberately contradicts the exact-count semantics that offset pagination would need — cursor pagination doesn't require exact totals, so an approximation is the right tradeoff. |

### 5.4 Example

**First page**:
```
GET /v1/jobs?per_page=20&sort=relevance&min_score=0.5
```

**Next page**:
```
GET /v1/jobs?per_page=20&sort=relevance&min_score=0.5&cursor=eyJzY29yZSI6MC43MiwiIGlkIjoiam9iX2M0ZDVlNmY3In0=
```

The `cursor` parameter replaces `page` entirely. Clients never construct cursors manually -- they use the `next_cursor` value from the previous response.

---

## 6. Error Handling

### 6.1 Error Response Format

All error responses use a consistent JSON envelope:

```json
{
  "error": {
    "code": "error_code_string",
    "message": "Human-readable description",
    "details": { }
  }
}
```

- `code` -- machine-readable string the frontend uses for conditional logic
- `message` -- human-readable, safe to display to the user
- `details` -- optional object with context-specific data (varies by error type)

### 6.2 Error Codes

| Error Type | Code | HTTP Status | When Used |
|------------|------|-------------|-----------|
| Not Found | `not_found` | 404 | Job, application, resume, or note doesn't exist |
| Validation | `validation` | 400 | Invalid input, wrong file type, missing required fields |
| Unauthorized | `unauthorized` | 401 | Missing or invalid JWT |
| Forbidden | `forbidden` | 403 | Accessing another user's resource, or not yet onboarded |
| Conflict | `conflict` | 409 | Duplicate application to same job, duplicate saved job |
| Limit Exceeded | `limit_exceeded` | 429 | Daily application limit reached |
| Rate Limited | `rate_limited` | 429 | Too many requests (traffic control) |
| Payload Too Large | `payload_too_large` | 413 | Request body exceeds size limit (1MB JSON, 5MB multipart) |
| Unavailable | `unavailable` | 503 | LLM provider down, external service failure |

**Example: Validation Error**
```json
{
  "error": {
    "code": "validation",
    "message": "Invalid request body",
    "details": {
      "fields": {
        "email": "must be a valid email address",
        "name": "is required"
      }
    }
  }
}
```

**Example: Not Found**
```json
{
  "error": {
    "code": "not_found",
    "message": "Job not found",
    "details": {
      "resource": "job",
      "id": "job_nonexistent"
    }
  }
}
```

**Example: Conflict**
```json
{
  "error": {
    "code": "conflict",
    "message": "You have already applied to this job",
    "details": {
      "existing_application_id": "app_9g4h5i6j"
    }
  }
}
```

**Example: Unavailable**
```json
{
  "error": {
    "code": "unavailable",
    "message": "AI service is temporarily unavailable",
    "details": {
      "service": "cover_letter_generation",
      "retry_after_seconds": 30
    }
  }
}
```

### 6.3 Frontend Error Handling

The frontend API client maps error codes to specific UI behaviors:

| Error Code | Frontend Behavior |
|------------|-------------------|
| `limit_exceeded` | Show daily limit screen with countdown timer using `resets_at` from details |
| `not_found` | Redirect to 404 page |
| `validation` | Show inline field errors using `details.fields` mapping |
| `conflict` | Display "Already applied to this job" banner with link to existing application |
| `unavailable` | Show "Service temporarily unavailable, please try again" with a retry button |
| `unauthorized` | Redirect to sign-in page |
| `forbidden` | Redirect to onboarding flow (if not onboarded) or show access denied |
| `rate_limited` | Show toast "Too many requests, please wait" with automatic retry after `retry_after` |

---

## 7. Rate Limiting

### 7.1 Algorithm

Sliding window rate limiting backed by Redis sorted sets. Each request adds a timestamped entry to a sorted set keyed by user ID (authenticated) or IP address (unauthenticated). Entries older than the window are pruned on each request. The count of remaining entries determines whether the request is allowed.

### 7.2 Tiers

| Tier | Scope | Limit | Applied To |
|------|-------|-------|------------|
| `standard` | Per user | 100 req/min | All authenticated endpoints |
| `unauthenticated` | Per IP | 30 req/min | Public endpoints (healthz, auth) |
| `ai` | Per user | 10 req/min | AI generation endpoints (cover letter, form answers, insights) |

### 7.3 Response Headers

Every response includes rate limit headers:

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 73
X-RateLimit-Reset: 1708906500
```

| Header | Description |
|--------|-------------|
| `X-RateLimit-Limit` | Maximum requests allowed in the current window |
| `X-RateLimit-Remaining` | Requests remaining in the current window |
| `X-RateLimit-Reset` | Unix timestamp when the window resets |

### 7.4 Rate Limit Exceeded Response

```
HTTP/1.1 429 Too Many Requests
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1708906500
Retry-After: 23
Content-Type: application/json

{
  "error": {
    "code": "rate_limited",
    "message": "Too many requests",
    "details": {
      "retry_after": 23,
      "limit": 100,
      "window": "1m"
    }
  }
}
```

### 7.5 Daily Application Limit vs. Rate Limiting

The daily application limit (free: 2/day, paid: 10/day) is a **business rule**, not traffic control. It uses the `limit_exceeded` error code (not `rate_limited`) and is enforced at the domain service layer, not in middleware. The two systems are independent:

- **Rate limiting**: protects infrastructure, enforced in middleware, resets per minute
- **Daily limit**: enforces product tiers, enforced in application service, resets at midnight UTC

---

## 8. API Versioning Strategy

- **Current version**: `/v1/`
- **Strategy**: URL path versioning -- simplest approach for REST APIs, explicitly visible in every request
- **Breaking changes**: introduce `/v2/` with a deprecation notice on `/v1/`
- **Non-breaking changes**: additive fields, new optional query parameters, new endpoints -- all stay within the same version
- **Deprecation policy**: 3-month notice period. Deprecated versions return a `Sunset` header with the retirement date:
  ```
  Sunset: Sat, 22 May 2026 00:00:00 GMT
  Deprecation: true
  ```
- **Practical note**: with 50-200 users, versioning risk is low. The main goal is avoiding surprise breakage, not supporting multiple versions long-term.

---

## 9. CORS Configuration

```go
cors.Handler(cors.Options{
    AllowedOrigins:   []string{os.Getenv("FRONTEND_URL")}, // e.g., "https://apply.fly.dev"
    AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
    AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Request-ID"},
    ExposedHeaders:   []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset", "Retry-After"},
    AllowCredentials: true,
    MaxAge:           3600, // 1 hour preflight cache
})
```

| Setting | Value | Rationale |
|---------|-------|-----------|
| Allowed origins | `FRONTEND_URL` env var (+ `EXTENSION_ORIGIN` in v1.1) | Single frontend origin; no wildcards in production. Extension origin (`chrome-extension://{id}`) added when extension ships. |
| Allow credentials | `true` | Required for `apply_session` HttpOnly cookie to be sent cross-origin |
| Max age | 3600s | Reduce preflight requests; 1 hour is the practical browser max |
| Exposed headers | Rate limit + Request ID + Retry-After | Frontend needs these for retry logic and debugging |

**Request body limits**: JSON endpoints accept max 1MB (`http.MaxBytesReader`). Resume upload (`POST /v1/resumes`) accepts max 5MB multipart. Exceeding either returns 413 Payload Too Large.

---

## 10. API Client (Frontend)

### 10.1 Fetch Wrapper

The frontend API client (`lib/api.ts`) wraps `fetch` with automatic auth, error parsing, and type safety:

```typescript
class ApiError extends Error {
  constructor(
    public code: string,
    public message: string,
    public status: number,
    public details?: Record<string, unknown>
  ) {
    super(message);
  }
}

async function apiFetch<T>(path: string, options?: RequestInit): Promise<T> {
  const baseUrl = process.env.NEXT_PUBLIC_API_URL;

  const response = await fetch(`${baseUrl}${path}`, {
    ...options,
    credentials: "include",  // Browser sends apply_session cookie automatically
    headers: {
      "Content-Type": "application/json",
      ...options?.headers,
    },
  });

  if (!response.ok) {
    const body = await response.json();
    throw new ApiError(
      body.error.code,
      body.error.message,
      response.status,
      body.error.details
    );
  }

  return response.json();
}
```

### 10.2 TanStack Query Integration

```typescript
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";

// Paginated job feed with filters
function useJobs(params: JobFilterParams) {
  return useQuery({
    queryKey: ["jobs", params],
    queryFn: () => apiFetch<PaginatedResponse<Job>>(`/v1/jobs?${toQueryString(params)}`),
    staleTime: 5 * 60_000, // 5 min before background refetch
  });
}

// Submit application with optimistic cache update
function useSubmitApplication() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (applicationId: string) =>
      apiFetch<Application>(`/v1/applications/${applicationId}/submit`, { method: "POST" }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["applications"] });
      queryClient.invalidateQueries({ queryKey: ["daily-limit"] });
    },
  });
}
```

### 10.3 Error Handling in UI

```typescript
function handleApiError(error: unknown) {
  if (!(error instanceof ApiError)) throw error;

  switch (error.code) {
    case "limit_exceeded":
      router.push(`/limit-reached?resets_at=${error.details?.resets_at}`);
      break;
    case "not_found":
      router.push("/404");
      break;
    case "unauthorized":
      window.location.href = "/auth/signin"; // Redirect to sign-in
      break;
    case "validation":
      return error.details?.fields as Record<string, string>; // For inline form errors
    case "conflict":
      toast.error(error.message);
      break;
    case "unavailable":
      toast.error("Service temporarily unavailable. Please try again.");
      break;
    case "rate_limited":
      toast.warning(`Too many requests. Retrying in ${error.details?.retry_after}s`);
      break;
  }
}
```

---

## 11. Route Groups

The chi router organizes routes by domain, applying middleware at appropriate levels:

```go
func NewRouter(deps Dependencies) chi.Router {
    r := chi.NewRouter()

    // Global middleware (applied to all routes)
    r.Use(middleware.Recoverer)
    r.Use(requestIDMiddleware)
    r.Use(structuredLoggerMiddleware)
    r.Use(corsMiddleware)
    r.Use(rateLimitMiddleware) // unauthenticated tier for public routes

    // Public routes
    r.Get("/healthz", healthHandler)
    r.Get("/readyz", readyzHandler)

    // Auth endpoints (public, no JWT required)
    r.Post("/v1/auth/magic-link", sendMagicLinkHandler)
    r.Get("/v1/auth/callback/magic-link", verifyMagicLinkHandler)
    r.Get("/v1/auth/google", googleRedirectHandler)
    r.Get("/v1/auth/callback/google", googleCallbackHandler)
    r.Get("/v1/auth/github", githubRedirectHandler)
    r.Get("/v1/auth/callback/github", githubCallbackHandler)
    r.Get("/v1/auth/session", getSessionHandler)
    r.Post("/v1/auth/signout", signOutHandler)

    // Authenticated routes
    r.Route("/v1", func(r chi.Router) {
        // Protected routes
        r.Group(func(r chi.Router) {
            r.Use(authMiddleware)     // Read apply_session cookie, validate JWT
            r.Use(onboardingGate)    // Restrict non-onboarded users

            r.Route("/users", func(r chi.Router) {
                r.Get("/me", getUserHandler)
                r.Put("/me", updateUserHandler)
                r.Delete("/me", deleteUserHandler)
                r.Post("/me/onboarding", completeOnboardingHandler)
                r.Get("/me/stats", getUserStatsHandler)
                r.Get("/me/daily-limit", getDailyLimitHandler)
                r.Post("/me/export", requestExportHandler)
                r.With(aiRateLimitMiddleware).Get("/me/onboarding/suggestions", onboardingSuggestionsHandler)
            })

            r.Route("/resumes", func(r chi.Router) {
                r.Get("/", listResumesHandler)
                r.Post("/", uploadResumeHandler)
                r.Route("/{resumeId}", func(r chi.Router) {
                    r.Get("/", getResumeHandler)
                    r.Put("/", updateResumeHandler)
                    r.Delete("/", deleteResumeHandler)
                    r.Get("/download", downloadResumeHandler)
                    r.Get("/parse-status", parseStatusHandler)
                })
            })

            r.Route("/jobs", func(r chi.Router) {
                r.Get("/", listJobsHandler)
                r.Route("/{jobId}", func(r chi.Router) {
                    r.Get("/", getJobHandler)
                    r.Get("/match", getMatchHandler)
                    r.With(aiRateLimitMiddleware).Post("/insights", jobInsightsHandler)
                })
            })

            r.Route("/saved-jobs", func(r chi.Router) {
                r.Get("/", listSavedJobsHandler)
                r.Post("/", saveJobHandler)
                r.Delete("/{jobId}", unsaveJobHandler)
            })

            r.Route("/applications", func(r chi.Router) {
                r.Get("/", listApplicationsHandler)
                r.Post("/", createApplicationHandler)
                r.Route("/{appId}", func(r chi.Router) {
                    r.Get("/", getApplicationHandler)
                    r.Patch("/", updateApplicationHandler)
                    r.Post("/submit", submitApplicationHandler)
                    r.Post("/status", changeStatusHandler)
                    r.Delete("/", deleteApplicationHandler)
                    r.Get("/events", listEventsHandler)
                    r.With(aiRateLimitMiddleware).Post("/generate-cover-letter", generateCoverLetterHandler)
                    r.With(aiRateLimitMiddleware).Post("/generate-form-answers", generateFormAnswersHandler)

                    r.Route("/notes", func(r chi.Router) {
                        r.Get("/", listNotesHandler)
                        r.Post("/", addNoteHandler)
                        r.Delete("/{noteId}", deleteNoteHandler)
                    })
                })
            })

            r.Route("/notifications", func(r chi.Router) {
                r.Get("/preferences", getNotificationPrefsHandler)
                r.Put("/preferences", updateNotificationPrefsHandler)
            })

            // Extension endpoints (v1.1)
            r.Route("/extensions", func(r chi.Router) {
                r.Get("/match", extensionMatchHandler)
                r.Get("/applications/{appId}", extensionAppDataHandler)
                r.Post("/submissions", extensionSubmissionHandler)
                r.Post("/autofill-events", extensionAuditHandler)
                r.Post("/parse-url", extensionParseURLHandler)
            })

            // Admin endpoints (protected by admin role check)
            r.Route("/admin", func(r chi.Router) {
                r.Use(adminOnlyMiddleware)
                r.Post("/ingestion/trigger", triggerIngestionHandler)
            })
        })
    })

    return r
}
```

Note the use of `r.With(aiRateLimitMiddleware)` to apply the stricter AI-tier rate limit to generation endpoints without affecting other routes in the same group.

---

## 12. Testing Strategy

### 12.1 Unit Tests (Handler Layer)

Each handler is tested in isolation using `httptest.NewServer` with mocked service interfaces:

```go
func TestListJobs_WithFilters(t *testing.T) {
    mockJobService := &mocks.JobService{
        ListFunc: func(ctx context.Context, params job.ListParams) (*job.ListResult, error) {
            assert.Equal(t, "remote", params.RemoteType)
            assert.Equal(t, 0.5, params.MinScore)
            return &job.ListResult{Jobs: testJobs, Total: 2}, nil
        },
    }

    handler := NewJobHandler(mockJobService)
    srv := httptest.NewServer(authedRouter(handler))
    defer srv.Close()

    resp, _ := http.Get(srv.URL + "/v1/jobs?remote_type=remote&min_score=0.5")
    assert.Equal(t, 200, resp.StatusCode)
}
```

### 12.2 Auth Tests

- Valid JWT in cookie, correct signature -> 200 + user context injected
- Expired JWT -> 401 `unauthorized`
- Missing `apply_session` cookie -> 401 `unauthorized`
- Wrong signature (tampered token) -> 401 `unauthorized`
- Valid JWT, user not onboarded, accessing restricted endpoint -> 403 `forbidden`

### 12.3 Contract Tests

Validate request/response shapes against the documented schemas in this document. Use a test helper that serializes expected responses and compares field types, required fields, and enum values.

### 12.4 Integration Tests

Full request -> handler -> service -> store -> Postgres round trip using testcontainers:

- Create application -> verify DB row
- Submit application -> verify status transition + daily limit decrement
- Upload resume -> verify R2 upload + parse job enqueued

### 12.5 Rate Limit Tests

- Send 101 requests in 1 minute -> verify 429 on request 101
- Verify `X-RateLimit-Remaining` decrements correctly
- Verify `retry_after` in 429 response body
- AI endpoints hit limit at 10 requests

### 12.6 Pagination Tests

- Empty result set -> `data: []`, `has_more: false`, `next_cursor: null`
- Exactly `per_page` items -> `has_more` may be true (requires peek-ahead)
- Cursor with sort key at boundary (duplicate scores) -> no skipped/duplicate items
- Invalid cursor string -> 400 `validation` error

---

## 13. Integration Points

```mermaid
graph LR
    FE[Next.js Frontend] -->|HTTP/REST| API[Go API]
    EXT[Browser Extension] -->|HTTP/REST| API
    API -->|Validate + Route| MW[Middleware Stack]
    MW -->|Inject Context| H[Handlers]
    H -->|Delegate| SVC[Domain Services]
    SVC -->|Query/Mutate| DB[(Postgres)]
    SVC -->|Cache/Rate Limit| RD[(Redis)]
    SVC -->|File Storage| R2[(Cloudflare R2)]
    SVC -->|Enqueue| Q[Background Workers]
    Q -->|AI Operations| LLM[LLM Providers]
```

- **Frontend and Extension** use the same API endpoints, same auth, same rate limits. The extension authenticates using the same `apply_session` cookie (the browser sends it automatically for same-site requests).
- **AI operations are async**: `POST /v1/applications` triggers cover letter generation but responds immediately with `generation_status: "pending"`. The frontend polls until complete. This keeps response times fast and avoids HTTP timeouts on LLM calls.
- **Domain services own business logic**: handlers parse HTTP requests and call services. Services enforce rules (daily limits, status transitions, ownership checks) and delegate to stores for persistence.
- **Stores are pure data access**: no business logic, just SQL queries and R2 operations.

---

## Open Questions

- **WebSocket vs SSE for generation status?** Polling works for MVP. SSE (Server-Sent Events) is a lighter alternative to WebSocket for one-way server→client push — simpler to implement (standard HTTP, no protocol upgrade), works through all proxies, and sufficient for progress updates. WebSocket adds bidirectional capability we don't need. **Recommendation**: if polling UX is insufficient, try SSE first before WebSocket.
- **Batch operations?** No batch endpoints planned. If users need bulk save/unsave or bulk status changes, add `POST /v1/saved-jobs/batch` later.
- **Public API for integrations?** Not planned. If needed, would require API keys and separate rate limit tiers.
- **`total` as opt-in?** Currently `pagination.total` uses approximate count via `pg_class.reltuples`. An alternative is making it opt-in via `?include_total=true` query parameter, omitting it by default. This would save the metadata lookup on most requests. Evaluate if total count becomes a performance concern.
