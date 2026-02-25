# 04 — Feature Specifications

**Status**: Draft  
**Last Updated**: 2026-02-23  
**Source Documents**: [Architecture v2](../01-discovery/architecture-v2.md) · [Product Overview](01-product-overview.md) · [User Journeys](02-user-journeys.md)

---

## Table of Contents

| ID | Feature | Version |
| -- | ------- | ------- |
| F01 | [Authentication](#f01-authentication) | v1 |
| F02 | [Onboarding](#f02-onboarding) | v1 |
| F03 | [Job Ingestion Pipeline](#f03-job-ingestion-pipeline) | v1 |
| F04 | [Smart Matching Engine](#f04-smart-matching-engine) | v1 |
| F05 | [Job Feed & Search](#f05-job-feed--search) | v1 |
| F05b | [Job Dismissal ("Not Interested")](#f05b-job-dismissal-not-interested) | v1 |
| F06 | [Saved Jobs](#f06-saved-jobs) | v2 |
| F07 | [AI Cover Letter Generation](#f07-ai-cover-letter-generation) | v1 |
| F08 | [Application Pipeline](#f08-application-pipeline) | v1 |
| F09 | [Credit System](#f09-credit-system) | v1 |
| F10 | [Resume Management](#f10-resume-management) | v1 |
| F11 | [My Applications List](#f11-my-applications-list) | v1 |
| F13 | [Profile Editing](#f13-profile-editing) | v1 |
| F14 | [Email Notifications](#f14-email-notifications) | v2 |
| F15 | [Toast Notification System](#f15-toast-notification-system) | v1 |
| F16 | [Settings & Account Management](#f16-settings--account-management) | v1 |
| F17 | [Graceful Degradation & Error Handling](#f17-graceful-degradation--error-handling) | v1 |
| F18 | [Browser Extension (v1.1)](#f18-browser-extension-v11) | v1.1 |

---

### F01: Authentication

#### F01: Description

Email magic link authentication as primary method, with optional Google and GitHub OAuth. No passwords are stored. Session management via NextAuth.js v5 with JWT strategy — the Go backend validates JWTs on every request and injects `user_id` into the request context.

#### F01: User Stories

- As a new user, I want to sign up with my email so I can start using Apply without creating a password.
- As a returning user, I want to sign in quickly via magic link or OAuth.
- As a user who mistyped my email, I want to go back and enter a different address.

#### F01: Acceptance Criteria

- [ ] User enters email → receives magic link within 30 seconds
- [ ] Magic link expires after 10 minutes
- [ ] "Resend Email" action sends a new link and invalidates the previous one
- [ ] "Use Different Email" returns to sign-in form
- [ ] Google OAuth creates account on first use
- [ ] GitHub OAuth creates account on first use
- [ ] First-time users (no profile) redirected to onboarding
- [ ] Returning users (profile exists) redirected to dashboard
- [ ] Session persists across browser refreshes (NextAuth.js JWT session)
- [ ] Non-onboarded users restricted to onboarding endpoints only
- [ ] First-time users auto-created in `users` table on first API call (just-in-time provisioning)

#### F01: Given/When/Then

##### Scenario: New user magic link sign-up

```text
Given a user who has never used Apply
When they enter their email and click "Get Started"
Then they receive a magic link email within 30 seconds
  And they see a "Check your email" screen with their email displayed
  And clicking the magic link creates their account
  And they are redirected to onboarding Step 1
```

##### Scenario: Magic link expiration

```text
Given a user who received a magic link
When they click the link after 10 minutes
Then the link is invalid
  And they see an error message with a "Resend" action
```

##### Scenario: Returning user OAuth

```text
Given a returning user with a completed profile
When they click "Continue with Google"
  And they authorize with Google
Then they are redirected to the dashboard
```

#### F01: Business Rules

| Rule | Detail |
| ------ | -------- |
| Magic link expiry | 10 minutes from send |
| Resend | Invalidates previous link |
| OAuth providers | Google, GitHub |
| Session strategy | JWT (stateless, Go backend validates HS256) |
| JWT payload | `{ sub: user_id, email, iat, exp }` |
| Password storage | None — magic link + OAuth only |
| New user detection | User exists but has no profile → onboarding |
| Returning user routing | User with completed profile → dashboard |
| API auth | `Authorization: Bearer <jwt>` header on every request |

#### F01: Dependencies

- NextAuth.js v5 (frontend)
- Resend (email delivery)
- Go auth middleware (backend JWT validation)

#### F01: Authentication Flow

```mermaid
sequenceDiagram
    actor User
    participant SI as Sign In
    participant NA as NextAuth.js
    participant Email as Resend
    participant BE as Go Backend

    User->>SI: Enter email
    SI->>NA: POST /v1/auth/magic-link
    NA->>Email: Send magic link
    SI->>SI: Show "Check your email"
    Email-->>User: Magic link email

    alt Click within 10 min
        User->>NA: GET /v1/auth/verify?token=xxx
        NA->>NA: Validate token, create JWT session
        NA-->>User: Set session cookie

        alt New user (no profile)
            NA->>SI: Redirect → Onboarding
        else Returning user
            NA->>SI: Redirect → Dashboard
        end
    else Link expired
        User->>SI: Click "Resend Email"
        SI->>NA: POST /v1/auth/magic-link (new link)
    end
```

#### F01: Edge Cases

- User enters email with typos → "Use Different Email" returns to form
- User clicks expired magic link → clear error with "Resend" CTA
- User clicks magic link on different device → session created on that device
- OAuth provider down → fall back to magic link (magic link is always available)
- Multiple rapid "Resend" clicks → debounce; only latest link is valid

---

### F02: Onboarding

#### F02: Description

Hybrid onboarding: 4-step questionnaire → resume upload with AI parsing → AI profile review (skippable) → completion celebration. The flow collects user preferences needed for the matching engine and extracts skills from the resume via AI.

#### F02: User Stories

- As a new user, I want a guided setup so the system understands my job preferences.
- As a user uploading my resume, I want AI to extract my skills automatically so I don't have to type them all.
- As a user, I want to skip the AI review step if I'm confident in my profile.
- As a user, I want to go back to previous steps if I made a mistake.

#### F02: Acceptance Criteria

- [ ] Step 1: Name, region, experience level (Junior/Mid/Senior/Staff/Principal) — all required
- [ ] Step 2: Target roles (multi-select from 10 common + freeform) — at least 1 required
- [ ] Step 3: Skills (tags) + remote preference (single-select) + employment type (multi-select) — at least 1 skill required
- [ ] Step 4: Resume upload (PDF/DOCX, 5MB max) with 3-stage progress (uploading → AI parsing → complete)
- [ ] Step 5: AI suggests missing skills, seniority corrections, role additions — each suggestion accept/reject — entire step skippable
- [ ] Step 6: Completion celebration, background processing status, CTA to dashboard
- [ ] Back navigation works on all steps (except step 1)
- [ ] Progress indicator shows current step position
- [ ] Non-onboarded users restricted to onboarding endpoints only
- [ ] "Continue" button disabled until step validation passes

#### F02: Given/When/Then

##### Scenario: Complete onboarding with AI review

```text
Given a new user on onboarding Step 1
When they fill in name, region, and select "Senior" experience level
  And click Continue
  And select "Backend Engineer" and "Platform Engineer" as target roles
  And click Continue
  And add "Go", "PostgreSQL", "Kubernetes" as skills
  And select "Remote only" and "Full-time"
  And click Continue
  And upload a PDF resume (under 5MB)
Then the resume progresses through: uploading → AI parsing → complete
  And Step 5 shows AI suggestions (e.g., "Your resume mentions Docker but it's not in your skills")
  And they can accept or reject each suggestion
  And clicking "Complete Setup" applies accepted suggestions and redirects to celebration screen
```

##### Scenario: Skip AI review

```text
Given a user on onboarding Step 5 with AI suggestions displayed
When they click "Skip this step"
Then no suggestions are applied
  And they proceed directly to the completion screen
```

##### Scenario: Resume too large

```text
Given a user on Step 4
When they attempt to upload a 6MB PDF
Then the upload is rejected with a "Max file size: 5MB" error
  And they remain on Step 4
```

#### F02: Business Rules

| Rule | Detail |
| ------ | -------- |
| Experience levels | Junior, Mid, Senior, Staff, Principal |
| Common roles | Software Engineer, Backend Engineer, Frontend Engineer, Full Stack Engineer, Platform Engineer, DevOps Engineer, SRE, Data Engineer, Engineering Manager, Staff Engineer |
| Remote preferences | Remote only, Hybrid, On-site, No preference |
| Employment types | full_time, contract, part_time, freelance, any |
| Resume formats | PDF, DOCX only |
| Resume max size | 5MB |
| AI parsing extracts | Name, email, location, experience years, skills, work history |
| AI resume parser | Claude (Haiku), max 500 tokens |
| AI profile suggestions | Claude (Haiku) — compares resume parse vs questionnaire answers |
| Step 5 suggestions | Missing skills, seniority corrections, additional role suggestions |

#### F02: Onboarding Flow

```mermaid
flowchart LR
    S1["Step 1<br/>Basic Info"] --> S2["Step 2<br/>Target Roles"]
    S2 --> S3["Step 3<br/>Skills & Prefs"]
    S3 --> S4["Step 4<br/>Resume Upload"]
    S4 --> S5["Step 5<br/>AI Review"]
    S5 --> S6["✅ Complete"]
    S5 -.->|Skip| S6
    S6 --> Dashboard

    S2 -->|Back| S1
    S3 -->|Back| S2
    S4 -->|Back| S3
```

#### F02: Resume Upload State Machine

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Uploading: User drops/selects file
    Uploading --> Parsing: Upload to R2 complete
    Parsing --> Extracted: AI parsing done
    Extracted --> [*]

    state Uploading {
        [*] --> ProgressBar
    }
    state Parsing {
        [*] --> ExtractingFields
    }
    state Extracted {
        [*] --> FileCard
    }
```

#### F02: Edge Cases

- User navigates away mid-onboarding → state preserved; they resume where they left off
- AI parsing fails → resume still saved; card shows without extracted skills; `parse_status: failed`
- AI suggestions endpoint fails → Step 5 shows "AI unavailable" with option to skip
- User enters only freeform custom roles (no pre-populated selected) → valid if at least 1
- DOCX file with no extractable text → parsing returns empty; user fills skills manually

#### F02: Dependencies

- Cloudflare R2 (resume storage)
- AI provider (Claude Haiku for parsing and suggestions)
- Go backend onboarding endpoints

---

### F03: Job Ingestion Pipeline

#### F03: Description

Automated ingestion from 4 ATS platforms via cron (4x/day). Compliance-first with source allowlisting and robots.txt respect. Every fetch is logged to an audit trail. Expired jobs have a defined retention policy.

#### F03: User Stories

- As a user, I want fresh job listings from multiple sources so my feed stays current.
- As the system operator, I want compliance enforcement so we never fetch from unauthorized sources.

#### F03: Acceptance Criteria

- [ ] Ingests from: Greenhouse, Lever, Ashby, RemoteOK (all REST APIs)
- [ ] Runs 4 times per day (cron via `robfig/cron`)
- [ ] Upsert logic: new jobs inserted, existing jobs updated (idempotent, `ON CONFLICT DO UPDATE`)
- [ ] Source compliance check before every fetch
- [ ] robots.txt respected for every source
- [ ] Every fetch logged to audit trail (source, timestamp, count, errors)
- [ ] Expired jobs marked inactive after 90 days, deleted after 180 days
- [ ] Match recompute triggered after ingestion completes (new/updated jobs × all users)
- [ ] Batch upsert: 100 jobs per transaction
- [ ] Deduplication: fingerprint-based across sources (external source + external ID → unique)
- [ ] Worker pool: max 4 concurrent source fetches

#### F03: Given/When/Then

##### Scenario: Successful ingestion run

```text
Given the cron triggers at a scheduled time
When the worker checks all 4 sources against the compliance allowlist
  And all sources are allowed
Then it fetches jobs from each source concurrently (max 4)
  And upserts them in batches of 100
  And triggers match recomputation for new/updated jobs
  And logs the run to audit_log (source, timestamp, job count, errors)
```

##### Scenario: Source blocked by compliance

```text
Given a source has been removed from the allowlist
When the ingestion worker reaches that source
Then it skips the fetch
  And logs the skip to audit_log with reason "blocked"
```

##### Scenario: Source API error

```text
Given a source API returns a 5xx error
When the worker attempts to fetch
Then it retries up to 3 times with exponential backoff
  And logs the failure to audit_log if all retries fail
  And continues with the remaining sources
```

#### F03: Business Rules

| Rule | Detail |
| ------ | -------- |
| Sources | Greenhouse, Lever, Ashby, RemoteOK |
| Schedule | 4x/day via `robfig/cron` |
| Compliance | Source allowlisting required before fetching |
| Deduplication | External source + external ID → unique constraint |
| Batch size | 100 jobs per transaction |
| Concurrency | Max 4 concurrent source fetches |
| Retry | 3 retries per source, exponential backoff |
| Error handling | Multi-error aggregation, per-source error tracking |
| Retention: inactive | 90 days after last seen active |
| Retention: deletion | 180 days after last seen active |
| Audit | Every fetch logged with source, timestamp, count, errors |

#### F03: Ingestion Pipeline

```mermaid
flowchart TD
    Cron["Cron: 4x/day"] --> Loop["For each source"]
    Loop --> Check["Compliance Check"]
    Check -->|Allowed| Fetch["Fetch from Source<br/>(max 4 concurrent)"]
    Check -->|Blocked| Log["Log & Skip"]
    Fetch --> Parse["Parse Jobs"]
    Parse --> Upsert["Batch Upsert to Postgres<br/>(100/transaction)"]
    Upsert --> Trigger["Trigger Match Recompute<br/>(new jobs × all users)"]
    Trigger --> Notify["Queue Email Notifications<br/>(high-match alerts)"]
```

#### F03: Edge Cases

- Source returns 0 jobs → log run with count 0, no error
- Source returns duplicate of a job from another source → fingerprint dedup catches it
- Partial failure (2 of 4 sources fail) → remaining 2 still processed; failures logged
- Job was active, now missing from source → not immediately marked inactive (waits for 90-day threshold)
- Massive batch (>10K jobs from one source) → processed in 100-job transaction batches

#### F03: Dependencies

- `robfig/cron` (scheduler)
- Compliance service (source allowlist)
- PostgreSQL (job storage)
- Matching engine (post-ingestion recompute)
- Notification service (high-match alerts)

---

### F04: Smart Matching Engine

#### F04: Description

7-signal weighted scoring system that computes match scores for every user-job pair. Each score is a weighted sum from 0.0 to 1.0, displayed as a percentage with a full signal breakdown. Scores are precomputed and cached.

#### F04: User Stories

- As a user, I want to see how well each job matches my profile so I can prioritize applications.
- As a user, I want to understand *why* a job scored the way it did, with a per-signal breakdown.

#### F04: Scoring Formula

```text
final_score = Σ(weight_i × signal_i) for i in 1..7
```

#### F04: Signals and Weights

| # | Signal | Weight | Scoring Logic | UI Display |
| --- | -------- | -------- | --------------- | ------------ |
| 1 | Title Match | 0.25 | Fuzzy match preferred_roles against job title. Exact = 1.0, partial = 0.5, no match = 0.0 | "✓ Title matches: Senior Backend Engineer" |
| 2 | Skills Overlap | 0.25 | matched_skills / required_skills | "✓ 4 of 5 required skills match" |
| 3 | Seniority Match | 0.15 | Exact = 1.0, ±1 level = 0.5, >1 = 0.0 | "✓ Seniority level matches" or "⚠ Requires Staff, you're Senior" |
| 4 | Remote Preference | 0.15 | Match = 1.0, no preference = 0.8, mismatch = 0.0 | "✓ Remote matches your preference" |
| 5 | Location Match | 0.10 | Same city = 1.0, same region = 0.5, different = 0.0 | "✓ EU region matches" |
| 6 | Employment Type | 0.05 | Match = 1.0, "any" = 0.8, mismatch = 0.0 | "✓ Full-time matches" |
| 7 | Recency Boost | 0.05 | <24h = 1.0, <7d = 0.7, <30d = 0.3, >30d = 0.0 | "✓ Posted 2 hours ago" |

#### F04: Score Display Thresholds

| Range | Color | Label |
| ------- | ------- | ------- |
| ≥ 80% | Green | High match |
| 60–79% | Orange | Medium match |
| < 60% | Red | Low match |

#### F04: Skills Match Display

| Indicator | Meaning | Example |
| ----------- | --------- | --------- |
| ✓ (green) | Skill in user profile matches required skill | "Go ✓" |
| ⚠ (amber) | Skill partially matches or is related | "Java ⚠" (user has Go) |
| ✗ (gray) | Required skill not in user profile | "Kubernetes ✗" |

#### F04: Acceptance Criteria

- [ ] Score range: 0.0 to 1.0 (displayed as percentage)
- [ ] Stored in `match_scores` table (`user_id`, `job_id`, `score`, `reasons` JSONB, `computed_at`)
- [ ] Unique constraint on (`user_id`, `job_id`)
- [ ] Recomputed on: new job ingestion (new jobs × all users), user profile update (user × all active jobs)
- [ ] Incremental recomputation: only affected pairs recalculated
- [ ] Feed cached in Redis (15-minute TTL, per-user)
- [ ] Every score includes structured `reasons` array (7 entries, one per signal)
- [ ] Match breakdown shown on job detail: 7 signals with ✓/⚠/✕ icons
- [ ] Skills match shows per-skill status: matched/partial/missing
- [ ] Cache invalidated on profile update or new ingestion

#### F04: Given/When/Then

##### Scenario: Score computation on new job ingestion

```text
Given a new batch of jobs has been ingested
When the match recompute worker runs
Then it computes scores for (all users × new jobs) only
  And stores each score with a 7-element reasons array
  And the job feed reflects updated scores on next load
```

##### Scenario: Score recompute on profile update

```text
Given a user updates their skills from ["Go", "Python"] to ["Go", "Python", "Kubernetes"]
When their profile is saved
Then match scores are recomputed for (this user × all active jobs)
  And the Redis feed cache for this user is invalidated
  And their next feed load shows updated scores
```

#### F04: Business Rules

| Rule | Detail |
| ------ | -------- |
| Weights | Must sum to 1.0 |
| Storage | `match_scores` table (Postgres) |
| Cache | Redis, 15-minute TTL, per-user feed |
| Recompute triggers | New job ingestion, user profile update |
| Recompute scope | Incremental — only affected pairs |
| Future plan | Add vector similarity (pgvector): structured rules at v1, vector later |

#### F04: Match Explanation JSON Format

```json
{
  "score": 0.92,
  "reasons": [
    { "rule": "title_match", "score": 1.0, "icon": "✓", "detail": "Title matches: Senior Backend Engineer" },
    { "rule": "skills_overlap", "score": 0.8, "icon": "⚠", "detail": "4 of 5 required skills match" },
    { "rule": "seniority_match", "score": 1.0, "icon": "✓", "detail": "Seniority level matches" },
    { "rule": "remote_pref", "score": 1.0, "icon": "✓", "detail": "Remote matches your preference" },
    { "rule": "location", "score": 0.5, "icon": "⚠", "detail": "Same region (EU)" },
    { "rule": "employment_type", "score": 1.0, "icon": "✓", "detail": "Full-time matches" },
    { "rule": "recency", "score": 1.0, "icon": "✓", "detail": "Posted 2 hours ago" }
  ]
}
```

#### F04: Edge Cases

- User has no skills set → skills_overlap signal scores 0.0 for all jobs
- Job has no required skills listed → skills_overlap defaults to 0.5 (neutral)
- User selects "No preference" for remote → remote signal scores 0.8 for all jobs
- Job missing location data → location signal scores 0.0
- Stale cache: user loads feed, then updates profile → feed shows old scores until cache expires (max 15 min) or is invalidated

#### F04: Dependencies

- PostgreSQL (`match_scores` table)
- Redis (feed cache)
- Ingestion pipeline (recompute trigger)
- Profile service (recompute trigger)

---

### F05: Job Feed & Search

#### F05: Description

Filterable, searchable, sortable job list with match scores. The primary interface for job discovery. Uses cursor-based pagination for performance and per-user Redis caching.

#### F05: User Stories

- As a user, I want to browse jobs sorted by relevance so the best matches appear first.
- As a user, I want to filter by remote, location, and match score to narrow my search.
- As a user, I want to search by job title, company, or keyword.

#### F05: Acceptance Criteria

- [ ] Default sort: Relevance (match score descending)
- [ ] Sort options: Relevance, Newest, Highest match
- [ ] Search: by title, company, keyword (full-text)
- [ ] Filters: All Jobs, ≥80% Match, Remote, Location, Posted <7d
- [ ] Pagination: Cursor-based (not offset)
- [ ] Default page size: 20 jobs
- [ ] Job cards show: company avatar, title, company · location, skill tags (✓/⚠), score (color-coded), time
- [ ] Match count shown in header: "{N} matches found" (may be approximate for performance)
- [ ] Refresh button to reload feed
- [ ] Feed cached per-user in Redis (15-minute TTL)

#### F05: Given/When/Then

##### Scenario: Default feed load

```text
Given a user navigates to the job feed
When the page loads
Then jobs are displayed sorted by match score descending
  And each card shows the color-coded match percentage
  And skill tags show ✓ for matched and ⚠ for partial
  And the header shows approximate match count
```

##### Scenario: Filter by high match

```text
Given a user is on the job feed
When they select the "≥80% Match" filter
Then only jobs with score ≥ 0.80 are shown
  And the match count updates to reflect the filter
```

##### Scenario: Search by keyword

```text
Given a user types "Kubernetes" in the search bar
When results load
Then jobs with "Kubernetes" in title, description, or requirements are shown
  And results maintain the current sort order
```

#### F05: Business Rules

| Rule | Detail |
| ------ | -------- |
| Pagination | Cursor-based: base64 JSON with sort key + ID |
| Default page size | 20 jobs |
| Cache | Per-user Redis cache, 15-minute TTL |
| Skills on cards | ✓ for matched, ⚠ for partial match |
| Score colors | ≥80% green, 60–79% orange, <60% red |
| Match count | Approximate for performance |

#### F05: Edge Cases

- No jobs match filters → "No matches found" empty state with "adjust filters" guidance
- Feed cache miss → query Postgres, populate cache, return results
- Search with no results → empty state with "try different keywords" suggestion
- User changes filters rapidly → debounce API calls; latest request wins

#### F05: Dependencies

- PostgreSQL (job data, full-text search)
- Redis (feed cache)
- Matching engine (score data)

---

### F05b: Job Dismissal ("Not Interested")

#### F05b: Description

Users can dismiss jobs from the feed by marking them as "not interested." Dismissed jobs are hidden from the job feed. This is the negative counterpart to applying — for any job, the user either applies or dismisses it.

#### F05b: User Stories

- As a user, I want to hide jobs I'm not interested in so my feed stays relevant.
- As a user, I want to undo an accidental dismissal before it's permanent.

#### F05b: Acceptance Criteria

- [ ] "✕" dismiss icon on every job card in the feed
- [ ] Clicking dismiss hides the job immediately (optimistic UI)
- [ ] Toast on dismiss: "Job dismissed" with "Undo" action (4-second window)
- [ ] Dismissed jobs excluded from feed queries
- [ ] Idempotent: dismissing an already-dismissed job is a no-op
- [ ] API: `POST /v1/dismissed-jobs {job_id}`, `DELETE /v1/dismissed-jobs/{job_id}`
- [ ] Dismissed jobs are NOT permanently deleted — they can be undone

#### F05b: Given/When/Then

##### Scenario: Dismiss a job

```text
Given a user is viewing the job feed
When they click the "✕" dismiss icon on a job card
Then the job is hidden immediately (optimistic update)
  And a toast appears: "Job dismissed" with an "Undo" button
  And if they click "Undo" within 4 seconds, the job is restored
  And if 4 seconds pass, the dismissal is confirmed
```

#### F05b: Business Rules

| Rule | Detail |
| ------ | -------- |
| Unique constraint | (`user_id`, `job_id`) — no duplicate dismissals |
| Undo window | 4 seconds |
| Feed exclusion | Dismissed jobs are excluded from all feed queries |
| Persistence | Dismissed jobs persist — feed queries filter them out |

#### F05b: Edge Cases

- User dismisses a job then searches for it → dismissed jobs excluded from search results too
- Rapid toggle (dismiss/undo/dismiss) → debounce; final state wins
- Network failure on dismiss → optimistic update rolled back; error toast shown

#### F05b: Dependencies

- TanStack Query (optimistic updates)
- sonner (toast with undo)
- PostgreSQL (`dismissed_jobs` table)

---

### F06: Saved Jobs

> **Deferred to v2.** This feature is not in v1 scope.

#### F06: Description

Bookmark system allowing users to save jobs for later. Accessible via a dedicated filter tab on the job feed with optimistic UI updates.

#### F06: User Stories

- As a user, I want to bookmark interesting jobs so I can come back to them later.
- As a user, I want to undo an accidental unsave before it's permanent.

#### F06: Acceptance Criteria

- [ ] Toggle bookmark on job cards (fill/outline icon)
- [ ] Dedicated "Saved" filter tab on job feed
- [ ] Sort saved jobs by: Date saved, Relevance, Highest match
- [ ] Optimistic UI updates with TanStack Query
- [ ] Toast on unsave with "Undo" action (4-second window)
- [ ] Idempotent: saving an already-saved job is a no-op
- [ ] API: `POST /v1/saved-jobs {job_id}`, `DELETE /v1/saved-jobs/{job_id}`, `GET /v1/saved-jobs`
- [ ] Saved jobs persist indefinitely (even if job goes inactive)

#### F06: Given/When/Then

##### Scenario: Save a job

```text
Given a user is viewing the job feed
When they click the bookmark icon on a job card
Then the icon fills immediately (optimistic update)
  And a POST request is sent to save the job
  And the job appears in the "Saved" filter tab
```

##### Scenario: Unsave with undo

```text
Given a user has a saved job
When they click the filled bookmark icon to unsave
Then the icon empties immediately (optimistic update)
  And a toast appears: "Job unsaved" with an "Undo" button
  And if they click "Undo" within 4 seconds, the save is restored
  And if 4 seconds pass, the DELETE request is confirmed
```

#### F06: Business Rules

| Rule | Detail |
| ------ | -------- |
| Unique constraint | (`user_id`, `job_id`) — no duplicate saves |
| Persistence | Saved jobs persist indefinitely, even for inactive jobs |
| Idempotency | Saving already-saved job = no-op |
| Undo window | 4 seconds |

#### F06: Edge Cases

- User saves a job that gets deleted during retention cleanup → save record persists, job card shows "Job no longer available"
- Rapid toggle (save/unsave/save) → debounce; final state wins
- Network failure on save → optimistic update rolled back; error toast shown

#### F06: Dependencies

- TanStack Query (optimistic updates)
- sonner (toast with undo)
- PostgreSQL (`saved_jobs` table)

---

### F07: AI Cover Letter Generation

#### F07: Description

AI generates personalized cover letters from job description + user profile + resume. The generation is asynchronous — the frontend polls for completion. Users can edit, regenerate, and copy the result.

#### F07: User Stories

- As a user, I want an AI-generated cover letter tailored to the specific job so I save time.
- As a user, I want to edit the generated cover letter before submitting.
- As a user, I want to regenerate the cover letter if the first draft isn't right.

#### F07: Acceptance Criteria

- [ ] Triggered by "Generate Coverletter →" on job detail page
- [ ] Creates draft application and starts async AI generation
- [ ] Frontend polls for completion (2-second intervals, exponential backoff after 30s)
- [ ] Generated cover letter: 250–350 words
- [ ] Primary provider: Claude (Sonnet) — max 800 tokens
- [ ] Editable in plain textarea after generation
- [ ] "Regenerate" with style options (long/short/formal/informal) creates new version
- [ ] "Copy" copies to clipboard
- [ ] Response cached in Redis (key: hash of input — job + profile + resume)
- [ ] Graceful degradation: AI unavailable → empty textarea with "AI unavailable" banner
- [ ] Regeneration endpoint validates workflow state: application must exist, belong to the requesting user, have status=draft, and have a prior completed generation; rejects raw jobID or freeform text

#### F07: Given/When/Then

##### Scenario: Successful cover letter generation

```text
Given a user clicks "Generate Coverletter" on a job detail page
When a draft application is created
  And the AI generation is queued
Then the workspace shows a generating state (spinner + progress)
  And the frontend polls every 2 seconds
  And when generation completes, the cover letter appears in an editable textarea
  And "Regenerate" and "Copy" actions are available
```

##### Scenario: AI provider failure with fallback

```text
Given the primary AI provider (Claude Sonnet) is unavailable
When cover letter generation is attempted
Then the system falls back to the secondary provider (GPT-4o-mini)
  And the cover letter is still generated
  And the user sees no difference in the experience
```

##### Scenario: All AI providers down

```text
Given both AI providers are unavailable
When cover letter generation is attempted
Then the textarea appears empty
  And a banner reads "AI generation unavailable — you can write your cover letter manually"
  And the user can still type and submit
```

##### Scenario: Direct API call with arbitrary input

```text
Given a caller sends a POST to /v1/applications/{id}/generate-cover-letter
  And the application does not exist, does not belong to the caller, is not in draft status, or has no prior completed generation
When the backend validates the request
Then the request is rejected with 403 or 404
  And no AI generation is triggered
  And the attempt is logged to audit_log
```

#### F07: Business Rules

| Rule | Detail |
| ------ | -------- |
| Cover letter length | 250–350 words |
| Primary provider | Claude (Sonnet), max 800 tokens |
| Fallback provider | GPT-4o-mini |
| Cache | Redis, keyed by hash of (job + profile + resume) input |
| Credit cost | 1 credit on *generation*, not on submit |
| Retry policy | 3 retries, exponential backoff (1s → 2s → 4s) |
| Regenerate styles | Long, Short, Formal, Informal |
| Prompt template | `cover_letter.tmpl` — emphasizes authenticity, no buzzwords, specific examples |
| Regeneration abuse prevention | Endpoint rejects requests unless: application exists, belongs to the user, status=draft, and a prior generation has completed. No arbitrary jobID or freeform text accepted. |

#### F07: Cover Letter Generation Flow

```mermaid
sequenceDiagram
    actor User
    participant UI as App Workspace
    participant BE as Go Backend
    participant Queue as Job Queue
    participant AI as AI Service
    participant DB as PostgreSQL

    User->>UI: Click "Generate Coverletter"
    UI->>BE: POST /v1/applications
    BE->>DB: Create application (status=draft)
    BE->>Queue: Enqueue cover letter generation
    BE-->>UI: 201 Created (application_id)
    UI->>UI: Show generating state

    loop Poll every 2s
        UI->>BE: GET /v1/applications/:id
        BE-->>UI: status: generating / ready
    end

    Queue->>AI: Generate (job + profile + resume)
    AI-->>Queue: Cover letter text
    Queue->>DB: Save cover letter to application

    UI->>UI: Display editor with generated text
    User->>UI: Review / edit
    User->>UI: Click "Save Draft"
    UI->>UI: Redirect to My Applications
```

#### F07: Edge Cases

- Resume has no extractable text → AI generates from profile + job description only (lower quality)
- Cover letter generation takes >60s → UI shows extended wait message; user can navigate away and come back
- Regenerate requested → new generation queued; previous version overwritten
- Cached response available → returned immediately, no AI call
- AI returns content shorter than 250 words → accepted (soft limit, not enforced)
- Direct API call with fabricated jobID or freeform text → rejected (workflow state validation fails)

#### F07: Dependencies

- AI provider abstraction (Anthropic + OpenAI)
- Redis (response cache)
- PostgreSQL (application + cover letter storage)
- Background job queue

---

### F08: Application Pipeline

#### F08: Description

Simple two-state application lifecycle: draft creation and submission with credit enforcement. Users generate cover letters, save drafts, then mark applications as submitted from My Applications after applying externally. Apply does not track post-submission status (interviews, offers, rejections are tracked by the ATS).

#### F08: User Stories

- As a user, I want to start an application, review my cover letter, and submit when ready.
- As a user, I want to see my submitted applications in a list.

#### F08: Acceptance Criteria

- [ ] Draft created when user clicks "Generate Coverletter"
- [ ] Cover letter generated asynchronously (see F07)
- [ ] Save draft redirects user to My Applications
- [ ] "Mark as Submitted" on draft cards: validates cover letter present, transitions to "submitted"
- [ ] No duplicate applications: unique constraint on (`user_id`, `job_id`)
- [ ] Credits enforced atomically (check + decrement in single transaction)

#### F08: Given/When/Then

##### Scenario: Submit application

```text
Given a user has a draft application with a cover letter
When they click "Mark as Submitted" on the draft card in My Applications
Then the application status transitions to "submitted"
  And the status badge updates to "Submitted" in the list
```

##### Scenario: Start application with zero credits

```text
Given a user has 0 credits
When they click "Generate Coverletter" on a job detail page
Then they see the out-of-credits screen
  And the options are: purchase credits, browse other jobs
  And no draft is created and no cover letter is generated
```

##### Scenario: Duplicate application attempt

```text
Given a user already has an application for job X
When they try to start another application for job X
Then they are shown their existing application
  And no duplicate is created
```

#### F08: State Machine

```mermaid
stateDiagram-v2
    [*] --> Draft: User clicks "Generate Coverletter" (costs 1 credit)

    Draft --> Draft: Edit cover letter / Save draft
    Draft --> Submitted: Mark as Submitted

    Submitted --> [*]
```

#### F08: Business Rules

| Rule | Detail |
| ------ | -------- |
| Credit cost | 1 credit on cover letter generation (not on submit) |
| Credit enforcement | Atomic: check + decrement in single Postgres transaction |
| Cover letter required | Cannot submit without a cover letter |
| No duplicates | Unique constraint: (`user_id`, `job_id`) |
| Only statuses | `draft` (in-progress), `submitted` (application sent) |
| No post-submission tracking | Apply does not track interview stages, offers, or rejections |

#### F08: Edge Cases

- Credit deduction fails during generation (DB error) → transaction rolls back; no draft created; error toast shown
- User starts application for an expired/inactive job → allowed (job was valid when they started)
- Concurrent submit attempts (double-click) → unique constraint prevents duplicate; second request returns existing application

#### F08: Dependencies

- Credit system (F09)
- Cover letter generation (F07)
- PostgreSQL (applications table)

---

### F09: Credit System

#### F09: Description

Users receive credits and spend them per cover letter generation. New users get 5 credits on signup. Credits are purchased (monetization) and enforced atomically.

#### F09: User Stories

- As a new user, I want to receive free credits so I can try the service.
- As a user, I want to see my credit balance before submitting an application.
- As a user running low on credits, I want a warning so I can plan accordingly.

#### F09: Acceptance Criteria

- [ ] 5 credits granted on account creation
- [ ] 1 credit deducted per cover letter generation (at "Generate Coverletter" time)
- [ ] Credit balance shown: dashboard, job detail, submission confirmation
- [ ] Credit gating: users with 0 credits cannot start applications (no draft, no cover letter generation) but can browse jobs
- [ ] Out-of-credits screen: purchase CTA + browse other jobs
- [ ] Warning toast at 1 credit remaining
- [ ] Credit check + deduction atomic (Postgres transaction)
- [ ] `GET /v1/users/me/credits` returns current balance
- [ ] 402 response with `insufficient_credits` error code when balance is 0

#### F09: Given/When/Then

##### Scenario: Signup credit grant

```text
Given a new user completes account creation
When their user record is created
Then 5 credits are added to their balance
```

##### Scenario: Successful cover letter generation

```text
Given a user has 3 credits
When they click "Generate Coverletter" on a job detail page
Then 1 credit is deducted atomically
  And their balance becomes 2
  And a draft application is created with AI cover letter generation
```

##### Scenario: Last credit warning

```text
Given a user has 1 credit remaining
When they click "Generate Coverletter" on a job detail page
Then 1 credit is deducted and cover letter generation begins
  And a warning toast appears: "You have 0 credits remaining"
  And the out-of-credits prompt appears on next generation attempt
```

##### Scenario: Zero credits

```text
Given a user has 0 credits
When they click "Generate Coverletter" on a job detail page
Then the API returns 402 with error code "insufficient_credits"
  And the frontend shows the out-of-credits screen
  And no draft is created and no cover letter is generated
```

#### F09: Business Rules

| Rule | Detail |
| ------ | -------- |
| Signup bonus | 5 credits |
| Cost per application | 1 credit (on cover letter generation, not on submit) |
| Credit reset | Credits do NOT reset — they are purchased/earned |
| Enforcement | Atomic check + decrement in Postgres transaction |
| API response (zero credits) | HTTP 402, error code: `insufficient_credits` |
| Warning threshold | Toast at 1 credit remaining |

#### F09: Error Response Format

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

#### F09: Edge Cases

- Concurrent submissions consuming last credit → only one succeeds (atomic transaction); second gets 402
- Credit balance displayed on dashboard during submission → may be stale by milliseconds (eventual consistency acceptable for display)
- User deletes account with unused credits → credits are forfeited (no refund mechanism in v1)

#### F09: Dependencies

- PostgreSQL (credit balance in users table or separate credits table)
- Application pipeline (F08 — credit deduction on generation)

---

### F10: Resume Management

#### F10: Description

Upload, parse, and manage multiple resumes with AI skill extraction. One resume is designated as primary and auto-selected for new applications. Files stored on Cloudflare R2.

#### F10: User Stories

- As a user, I want to upload multiple resumes for different types of roles.
- As a user, I want AI to extract skills from my resume automatically.
- As a user, I want to designate a primary resume that's auto-selected for applications.

#### F10: Acceptance Criteria

- [ ] Upload: PDF/DOCX only, 5MB max, stored on Cloudflare R2 at `resumes/{user_id}/{resume_id}/{filename}`
- [ ] File integrity: SHA-256 hash computed on upload (dedup check)
- [ ] AI parsing: 3-stage pipeline (upload → text extract → skill extraction)
- [ ] AI parser: Claude (Haiku), max 500 tokens
- [ ] Extracted data: skills, experience years, education, work history
- [ ] Primary resume designation (exactly one at a time, auto-selected for new applications)
- [ ] Usage tracking: "Used in N applications" shown on card
- [ ] Actions: Download, Replace, Set Primary, Delete
- [ ] Delete cascades to R2 storage
- [ ] At least one resume must remain if user has active applications
- [ ] Parse status tracked: `pending` → `processing` → `completed` / `failed`
- [ ] Maximum 3 resumes per user

#### F10: Given/When/Then

##### Scenario: Upload and parse resume

```text
Given a user navigates to the Resume Manager
When they upload a 3MB PDF file
Then the file is validated (PDF, under 5MB)
  And a SHA-256 hash is computed
  And the file is uploaded to Cloudflare R2
  And AI parsing begins asynchronously
  And the card shows progress: uploading → parsing → complete
  And extracted skills appear on the resume card
```

##### Scenario: Set primary resume

```text
Given a user has 2 resumes, with Resume A as primary
When they click "Set Primary" on Resume B
Then Resume B becomes the primary
  And Resume A loses the primary designation
  And new applications auto-select Resume B
```

##### Scenario: Delete last resume with active applications

```text
Given a user has 1 resume and 2 active applications
When they attempt to delete the resume
Then the deletion is blocked
  And they see: "Cannot delete — at least one resume required while you have active applications"
```

#### F10: Business Rules

| Rule | Detail |
| ------ | -------- |
| File types | PDF, DOCX |
| Max size | 5MB |
| Storage | Cloudflare R2, path: `resumes/{user_id}/{resume_id}/{filename}` |
| Integrity | SHA-256 hash on upload |
| AI parser | Claude (Haiku), max 500 tokens |
| Parsing cost | One-time per upload (not repeated) |
| Primary resume | Exactly one at a time |
| Delete guard | At least one resume if active applications exist |
| Delete cascade | Removes file from R2 |
| Max per user | 3 resumes |

#### F10: Resume Lifecycle

```mermaid
flowchart TD
    Upload["Upload Resume"] --> Validate["Validate: PDF/DOCX, ≤5MB"]
    Validate --> Hash["Compute SHA-256"]
    Hash --> Store["Upload to R2"]
    Store --> Extract["Extract Plain Text"]
    Extract --> AI["AI Parsing<br/>(Claude Haiku)"]
    AI --> Skills["Extract: skills, experience,<br/>education, work history"]
    Skills --> Card["Resume Card<br/>(with extracted data)"]

    Card --> SetPrimary["Set as Primary ⭐"]
    Card --> Delete["Delete"]
    Delete --> ActiveCheck{"Active applications<br/>using this resume?"}
    ActiveCheck -->|Yes| Block["❌ Cannot delete"]
    ActiveCheck -->|No| LastCheck{"Last remaining?"}
    LastCheck -->|Yes + active apps| Block2["❌ Must keep at least one"]
    LastCheck -->|No or no active apps| Confirm["✓ Deleted from Postgres + R2"]
```

#### F10: Edge Cases

- AI parsing fails → resume card shows without extracted skills; `parse_status: failed`; resume still usable for applications
- Duplicate file upload (same SHA-256) → allow it (user may want different metadata or name)
- DOCX with images only (no text) → text extraction returns empty; AI parsing skipped; skills empty
- R2 upload fails → transaction rolled back; user sees error toast; file not saved to DB
- User at 3 resumes tries to upload → upload rejected with "Maximum 3 resumes. Delete one to upload a new one."

#### F10: Dependencies

- Cloudflare R2 (file storage)
- AI provider (Claude Haiku for parsing)
- PostgreSQL (resume metadata, extracted data)

---

### F11: My Applications List

#### F11: Description

Simple list of all user applications showing drafts and submitted applications. No Kanban board — Apply does not track post-submission status (interviews, offers, rejections are tracked by the ATS).

#### F11: User Stories

- As a user, I want to see all my applications in one place.
- As a user, I want to filter between drafts and submitted applications.

#### F11: Acceptance Criteria

- [ ] List view showing all applications (drafts + submitted)
- [ ] Filter tabs: All, Drafts, Submitted
- [ ] Each row shows: company avatar, title, company, location, status badge (Draft/Submitted), date
- [ ] Click row → Application Detail page
- [ ] Sorted by date (newest first)
- [ ] Empty state: "No applications yet" with CTA to browse jobs

#### F11: Given/When/Then

##### Scenario: View applications

```text
Given a user has 2 draft and 3 submitted applications
When they navigate to My Applications
Then they see all 5 applications in a list sorted by date
  And each shows a status badge (Draft or Submitted)
  And clicking any row opens the application detail
```

##### Scenario: Filter by status

```text
Given a user is viewing My Applications
When they click the "Drafts" filter tab
Then only draft applications are shown
```

#### F11: Business Rules

| Rule | Detail |
| ------ | -------- |
| Statuses | Draft, Submitted (only two statuses) |
| Sort | Newest first (by created_at or submitted_at) |
| No drag-and-drop | Status changes only via the submit action |

#### F11: Edge Cases

- No applications yet → empty state: "No applications yet" with CTA to browse jobs
- User has 50+ applications → list paginates
- Draft application for an expired job → still shown, job detail link may show "no longer available"

#### F11: Dependencies

- Application pipeline (F08 — state data)
- PostgreSQL (application queries)

---

### F12: Application Detail

#### F12: Description

Read-only view of a submitted application showing the cover letter and job information. No status management, no notes, no timeline — Apply does not track post-submission status.

#### F12: User Stories

- As a user, I want to see the cover letter I submitted for a specific job.
- As a user, I want to navigate to the original job listing from my application.

#### F12: Acceptance Criteria

- [ ] Header: job title, company, location, time since submitted, "Submitted" badge
- [ ] Read-only submitted cover letter (full text, scrollable)
- [ ] Sidebar: match score breakdown, source, location, employment type
- [ ] Resume used shown in sidebar
- [ ] Link to original job detail page

#### F12: Given/When/Then

##### Scenario: View application detail

```text
Given a user is viewing a submitted application
When the page loads
Then they see the job title, company, and "Submitted" badge
  And the submitted cover letter is shown read-only
  And the sidebar shows match breakdown and resume used
```

#### F12: Business Rules

| Rule | Detail |
| ------ | -------- |
| Cover letter | Read-only after submission |
| Status display | "Submitted" badge only — no status updates |
| No notes | Notes feature is not included |
| No timeline | Timeline feature is not included |

#### F12: Edge Cases

- Application for an expired job → detail page still works; job detail link may show "no longer available"

#### F12: Dependencies

- Application pipeline (F08)
- PostgreSQL (application data)

---

### F13: Profile Editing

#### F13: Description

Users can edit all profile fields that were set during onboarding. Saving triggers an asynchronous match recomputation for the user.

#### F13: User Stories

- As a user, I want to update my skills and preferences as my job search evolves.
- As a user, I want to know that changing my profile will update my match scores.

#### F13: Acceptance Criteria

- [ ] Editable fields: Name, region, seniority, target roles, skills, remote preference, employment type
- [ ] "Saving changes will recompute your job matches" notice displayed
- [ ] Save triggers: profile update + async match recompute queue
- [ ] Feed cache invalidated on profile update
- [ ] All validation rules from onboarding apply (at least 1 role, 1 skill, etc.)

#### F13: Given/When/Then

##### Scenario: Update profile

```text
Given a user navigates to the Profile page
When they add "Rust" to their skills and change seniority from "Senior" to "Staff"
  And they click "Save"
Then they see a success toast: "Profile updated"
  And a match recompute job is queued for this user
  And their Redis feed cache is invalidated
  And their next feed load reflects updated scores
```

#### F13: Business Rules

| Rule | Detail |
| ------ | -------- |
| Editable fields | Same as onboarding: name, region, seniority, target roles, skills, remote preference, employment type |
| Match recompute | Async — queued, may take seconds to minutes |
| Cache invalidation | Redis feed cache cleared on save |
| Validation | Same rules as onboarding (at least 1 role, 1 skill, etc.) |

#### F13: Profile Edit → Match Recompute

```mermaid
sequenceDiagram
    actor User
    participant UI as Profile Page
    participant BE as Go Backend
    participant DB as PostgreSQL
    participant Queue as Job Queue
    participant Redis as Redis

    User->>UI: Edit skills / roles / preferences
    User->>UI: Click "Save"
    UI->>BE: PUT /v1/profile
    BE->>DB: Update profile
    BE->>Queue: Enqueue match recompute (user × all active jobs)
    BE->>Redis: Invalidate feed cache for user
    BE-->>UI: 200 OK
    UI->>UI: Success toast: "Profile updated"

    Queue->>DB: Recompute match scores
    Queue->>DB: Update match_scores table
```

#### F13: Edge Cases

- User saves with no actual changes → no-op; no recompute triggered
- Match recompute takes longer than expected → user sees old scores until complete; no error shown
- Concurrent profile saves → last write wins; latest recompute overwrites

#### F13: Dependencies

- Matching engine (F04 — recompute)
- Redis (cache invalidation)
- PostgreSQL (profile storage)

---

### F14: Email Notifications

> **Deferred to v2.** Email notifications are not in v1 scope. This section documents the planned design for v2.

#### F14: Description

Email notifications via Resend: welcome email, daily digest, weekly recap, and high-match alerts. All respect user notification preferences and include one-click unsubscribe.

#### F14: User Stories

- As a user, I want daily emails with my new job matches so I don't miss opportunities.
- As a user, I want to be alerted immediately when a high-match job is found.
- As a user, I want to control which emails I receive.

#### F14: Notification Types

| Type | Trigger | Schedule | Content |
| ------ | --------- | ---------- | --------- |
| Welcome | Onboarding complete | Immediate | Welcome message |
| Daily Digest | Cron | 8am UTC daily | New matches ≥70%, pending drafts, weekly summary |
| Weekly Recap | Cron | Monday 8am UTC | Apps submitted, new matches |
| High-Match Alert | Post-ingestion | When new job ≥85% | Job details + score |

#### F14: Acceptance Criteria

- [ ] Respects user notification preferences (toggles in Settings)
- [ ] Unsubscribe link in every email → one-click update to preferences
- [ ] Daily digest includes: matches ≥70%, pending drafts, weekly summary stats
- [ ] HTML email templates (Go `embed.FS` templates)
- [ ] Sent via Resend API (free tier: 3K emails/month)
- [ ] Welcome email sent on onboarding completion
- [ ] High-match alerts triggered post-ingestion for jobs scoring ≥85%

#### F14: Given/When/Then

##### Scenario: Daily digest

```text
Given a user has daily_digest enabled
  And 5 new jobs matched ≥70% since yesterday
When the 8am UTC cron fires
Then the user receives an email listing the 5 new matches
  And the email includes pending draft count and weekly stats
  And the email has a one-click unsubscribe link
```

##### Scenario: High-match alert

```text
Given a user has high_match_alerts enabled
When a new job is ingested with a 92% match for this user
Then the user receives an email: "New 92% match: Senior Backend Engineer at Acme"
  And the email links directly to the job detail page
```

##### Scenario: Unsubscribe

```text
Given a user receives a daily digest email
When they click the unsubscribe link
Then their daily_digest preference is set to OFF
  And they no longer receive daily digests
  And they see a confirmation page
```

#### F14: Business Rules

| Rule | Detail |
| ------ | -------- |
| Default: Daily digest | ON |
| Default: High-match alerts | ON |
| Default: Weekly recap | OFF |
| High-match threshold | ≥85% score |
| Digest threshold | Matches ≥70% |
| Unsubscribe | One-click via link in every email |
| Provider | Resend (free tier: 3K emails/month) |
| Templates | Go `embed.FS` HTML templates |

#### F14: Notification Pipeline

```mermaid
sequenceDiagram
    participant Cron as Scheduler
    participant BE as Go Backend
    participant DB as PostgreSQL
    participant Email as Resend

    Note over Cron: Daily Digest — 8am UTC
    Cron->>BE: Trigger daily digest
    BE->>DB: Fetch users with daily_digest=ON
    BE->>DB: Get new matches ≥70% since last digest

    loop For each eligible user
        BE->>Email: Send personalized digest
    end

    Note over Cron: Weekly Recap — Monday 8am UTC
    Cron->>BE: Trigger weekly recap
    BE->>DB: Fetch users with weekly_recap=ON

    loop For each eligible user
        BE->>Email: Send weekly summary
    end

    Note over BE: High-Match Alert — Post-ingestion
    BE->>DB: New job with match ≥85%
    BE->>DB: Fetch users with high_match_alerts=ON

    loop For each matching user
        BE->>Email: Send high-match alert
    end
```

#### F14: Edge Cases

- User has all notifications OFF → no emails sent (welcome email is exempt — always sent)
- Resend API rate limit hit → emails queued for retry
- No new matches for daily digest → digest skipped (don't send empty emails)
- User deletes account between digest computation and send → skip sending; no error

#### F14: Dependencies

- Resend (email delivery)
- `robfig/cron` (scheduling)
- PostgreSQL (user preferences, match data)
- Matching engine (score data for thresholds)

---

### F15: Toast Notification System

#### F15: Description

In-app transient notifications for action confirmations using the sonner library. Positioned context-aware for desktop and mobile.

#### F15: User Stories

- As a user, I want immediate visual feedback when I perform actions like saving or submitting.
- As a user, I want the option to undo certain actions before they're final.

#### F15: Specification

| Property | Value |
| ---------- | ------- |
| Position (desktop) | Bottom-right |
| Position (mobile) | Bottom-center |
| Auto-dismiss | 4 seconds |
| Library | sonner |

#### F15: Variants

| Variant | Color | Triggers |
| --------- | ------- | ---------- |
| Success | Green | Application submitted, profile saved, resume uploaded |
| Info | Blue | Draft auto-saved |
| Warning | Orange | 1 credit remaining, approaching rate limit |
| Error | Red | Submission failed (with retry), AI generation failed |
| Undo | Gray | Job unsaved (with undo action, 4-second window) |

#### F15: Acceptance Criteria

- [ ] Toasts appear in bottom-right (desktop) / bottom-center (mobile)
- [ ] Auto-dismiss after 4 seconds
- [ ] Success variant for positive confirmations
- [ ] Error variant includes retry action where applicable
- [ ] Undo variant includes undo button with 4-second window
- [ ] Multiple toasts stack (max 3 visible, older ones dismissed)
- [ ] Toasts are non-blocking (user can interact with the page)

#### F15: Given/When/Then

##### Scenario: Success toast

```text
Given a user submits an application
When the submission succeeds
Then a green success toast appears: "Application submitted"
  And it auto-dismisses after 4 seconds
```

##### Scenario: Undo toast

```text
Given a user unsaves a job
When the bookmark icon is toggled off
Then a gray toast appears: "Job unsaved" with an "Undo" button
  And clicking "Undo" within 4 seconds restores the save
  And after 4 seconds the toast dismisses and the unsave is final
```

#### F15: Edge Cases

- Rapid actions producing multiple toasts → stack up to 3; oldest dismissed first
- User navigates to different page → active toasts dismissed
- Network error during undo → undo fails; error toast replaces undo toast

#### F15: Dependencies

- sonner (React toast library)

---

### F16: Settings & Account Management

#### F16: Description

Notification preferences, OAuth management, GDPR compliance (data export and deletion), plan display, and account deletion with type-to-confirm safeguard.

#### F16: User Stories

- As a user, I want to control my notification preferences.
- As a user, I want to export all my data for GDPR compliance.
- As a user, I want to permanently delete my account and all associated data.

#### F16: Acceptance Criteria

- [ ] Notification toggles: daily digest (default ON), high-match alerts (default ON), weekly recap (default OFF)
- [ ] Email display + change action
- [ ] Connected OAuth providers display + manage (Google, GitHub)
- [ ] GDPR data export: `POST /v1/users/me/export` → generates complete JSON → email with download link
- [ ] Plan display: "Free Plan — Credit-based (5 credits on signup, 1 per application)"
- [ ] Delete account: type "DELETE" to confirm → cascade delete all data
- [ ] Delete confirmation button disabled until exact match typed

#### F16: Given/When/Then

##### Scenario: GDPR data export

```text
Given a user navigates to Settings
When they click "Export My Data"
Then a POST request triggers data collection
  And all profile, applications, resumes metadata, and stored files are packaged
  And the export is uploaded to R2
  And the user receives an email with a download link
  And the UI shows "Export requested — check your email"
```

##### Scenario: Account deletion

```text
Given a user clicks "Delete Account"
When a confirmation dialog appears
  And they type "DELETE" in the input field
  And click Confirm
Then the following cascade executes:
  1. Delete all R2 files (resumes, generated, exports)
  2. Delete Redis keys (feed_cache, ai_cache)
  3. Database cascade (ON DELETE CASCADE: resumes, applications, notes, events, saved_jobs, match_scores)
  4. Delete user row
  5. Log to audit_log (anonymized: action "account_deleted", no user_id retained)
  6. Send confirmation email, then delete email record
  And the user is redirected to the landing page
```

#### F16: Deletion Cascade Order

```mermaid
flowchart TD
    Trigger["User types DELETE + confirms"] --> R2["1. Delete R2 files<br/>resumes, generated, exports"]
    R2 --> Redis["2. Delete Redis keys<br/>feed_cache, ai_cache"]
    Redis --> DB["3. Postgres CASCADE<br/>resumes, applications, notes,<br/>events, saved_jobs, match_scores"]
    DB --> User["4. Delete user row"]
    User --> Audit["5. Audit log (anonymized)<br/>action: account_deleted"]
    Audit --> Email["6. Send confirmation email<br/>then delete email record"]
    Email --> Redirect["Redirect → Landing Page"]
```

#### F16: Business Rules

| Rule | Detail |
| ------ | -------- |
| Notification defaults | Daily digest: ON, High-match: ON, Weekly recap: OFF |
| Data export format | Complete JSON (profile, apps, resumes metadata, files) |
| Delete confirmation | Must type "DELETE" exactly |
| Deletion cascade | R2 → Redis → Postgres cascade → user row → audit (anonymized) |
| Audit after deletion | Anonymized: action logged, no user_id retained |

#### F16: Edge Cases

- User requests export while one is already in progress → return existing export or queue new one
- User deletes account mid-export → export cancelled; deletion takes priority
- OAuth provider disconnected → user can still sign in via magic link
- Delete confirmation input with extra whitespace → trimmed before comparison
- Network failure during deletion cascade → partial deletion; background job retries remaining steps

#### F16: Dependencies

- Cloudflare R2 (export storage, file deletion)
- Redis (key deletion)
- PostgreSQL (cascade delete)
- Resend (export download link email, confirmation email)

---

### F17: Graceful Degradation & Error Handling

#### F17: Description

Every screen has three states: loading, empty, and error. No dead ends — every error state has a recovery action. Rate limiting is handled gracefully with user-facing feedback.

#### F17: User Stories

- As a user, I want clear feedback when things are loading, empty, or broken.
- As a user, I want recovery actions on every error screen so I'm never stuck.

#### F17: Screen States

| Screen | Loading State | Empty State | Error State |
| -------- | --------------- | ------------- | ------------- |
| Dashboard | Skeleton shimmer (title, stats, cards) | "Finding your matches…" + guidance | General error + retry button |
| Job Feed | Skeleton shimmer (header, search, filters, cards) | "No matches found" + adjust filters | General error + retry button |
| Tracker | Skeleton shimmer (columns) | "No applications yet" + browse jobs CTA | General error + retry button |
| Application Workspace | AI generation progress indicator | N/A (always has draft) | "AI unavailable" + manual edit option |

#### F17: 404 Page

- Icon: magnifying glass
- Title: "404"
- Subtitle: "Page not found"
- Body: "This page doesn't exist or the job may have been removed."
- CTAs: "Go to Dashboard", "Browse Jobs"
- No automatic redirect — user decides

#### F17: Rate Limiting

| Tier | Limit | Response |
| ------ | ------- | ---------- |
| Authenticated requests | 100 req/min | HTTP 429 + `Retry-After` header |
| Unauthenticated requests | 30 req/min | HTTP 429 + `Retry-After` header |
| AI endpoints | 10 req/min | HTTP 429 + `Retry-After` header |

#### F17: Acceptance Criteria

- [ ] Every data-fetching screen shows skeleton shimmer during loading
- [ ] Every screen has a meaningful empty state with guidance and CTAs
- [ ] Every error state has at least one recovery action (retry, navigate, contact)
- [ ] 404 page is friendly with navigation recovery
- [ ] Rate-limited requests receive HTTP 429 with `Retry-After` header
- [ ] Frontend shows non-intrusive toast on rate limit: "Too many requests — please wait a moment"
- [ ] Frontend implements graceful retry with backoff on 429
- [ ] AI failure → fallback to manual entry (never blocks the user)
- [ ] Network offline → global banner: "You're offline. Some features may not work."

#### F17: Given/When/Then

##### Scenario: Loading state

```text
Given a user navigates to the job feed
When data is being fetched
Then skeleton shimmer placeholders are shown (header, search bar, filter tabs, job cards)
  And the skeletons match the layout of the actual content
```

##### Scenario: Error with retry

```text
Given the job feed API returns a 500 error
When the error state renders
Then the user sees "Something went wrong" with a "Retry" button
  And clicking "Retry" re-fetches the data
```

##### Scenario: Rate limited

```text
Given a user triggers more than 100 requests in a minute
When the 101st request is made
Then the API returns 429 with a Retry-After header
  And a toast appears: "Too many requests — please wait a moment"
  And the frontend automatically retries after the Retry-After period
```

#### F17: Edge Cases

- Multiple components error simultaneously → each shows its own error state independently
- Skeleton shimmer for very fast loads (<100ms) → no flash of skeleton (debounced)
- Rate limit during critical action (submit) → retry with backoff; don't lose draft data
- Browser extension pages → not covered by this spec (extension has its own error handling)

#### F17: Dependencies

- All frontend components (loading/empty/error states)
- Redis (rate limiting backend)
- sonner (toast notifications)

---

### F18: Browser Extension (v1.1)

#### F18: Description

Chrome MV3 extension for ATS autofill with human-in-the-loop approval. Detects ATS pages, maps form fields, autofills from application data, and requires explicit user approval before submission. **Deferred to v1.1.**

#### F18: User Stories

- As a user, I want the browser extension to detect when I'm on an ATS application page.
- As a user, I want my application data auto-filled into ATS forms so I don't re-type information.
- As a user, I want to review every field before the extension submits anything.

#### F18: Acceptance Criteria

- [ ] Detect ATS pages: Greenhouse (`boards.greenhouse.io/*`), Lever (`jobs.lever.co/*`), Ashby (`jobs.ashbyhq.com/*`)
- [ ] Map form fields from ATS to application data (name, email, resume, cover letter, etc.)
- [ ] Autofill: populate fields + upload resume file
- [ ] Review panel: sidebar overlay showing all mapped fields for review
- [ ] Submit only after user clicks [Approve] in the review panel
- [ ] Report submission status back to backend (success/failure)
- [ ] Extension authenticates via the same session as the web app

#### F18: Given/When/Then

##### Scenario: ATS page detection and autofill

```text
Given a user has the Apply extension installed
  And they navigate to boards.greenhouse.io/company/job/12345
When the extension detects the ATS page
Then it shows a sidebar overlay with the mapped fields
  And each field shows the value that will be filled
  And the user can edit any field in the review panel
  And clicking [Approve] autofills the ATS form and uploads the resume
  And the extension reports the result back to the Apply backend
```

##### Scenario: Non-ATS page

```text
Given a user navigates to a non-ATS URL
When the extension checks the URL
Then no sidebar or overlay appears
  And the extension icon remains inactive
```

#### F18: Business Rules

| Rule | Detail |
| ------ | -------- |
| Platform | Chrome MV3 |
| Detected ATS | Greenhouse, Lever, Ashby |
| Approval | Required before any form submission |
| Resume upload | Included in autofill |
| Status reporting | Success/failure reported to backend |

#### F18: Not in v1 (Deferred to v1.1)

- LinkedIn ATS detection
- Indeed ATS detection
- Custom ATS URL patterns
- Firefox/Safari support
- Auto-detection of unknown ATS platforms
- User-submitted job URL ingestion

#### F18: Edge Cases

- ATS form structure changes → field mapping fails gracefully; unmapped fields shown as "Manual entry required"
- Extension installed but user not logged in → prompt to log in via web app first
- Multiple ATS tabs open → extension operates on the active tab only
- ATS page loads dynamically (SPA) → extension uses MutationObserver to detect form elements

#### F18: Dependencies

- Chrome Web Store (distribution)
- Go backend (submission status API)
- Web app session (authentication)
