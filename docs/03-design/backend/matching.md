# Matching Engine Architecture

**Status**: draft
**Date**: 2026-02-22
**Source**: [architecture-v2.md](../../01-discovery/architecture-v2.md) section 12, schema section 7

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | Title match token overlap "clamped to 0.5-0.8 range" contradicts scoring table which shows 0.0, 0.3, 0.6, 0.8, 1.0 | Removed clamp language; the scoring table is authoritative |
| 2 | Seniority scoring is symmetric (over/underqualified penalized equally) — may want asymmetry (overqualified is less penalizing) | Added design rationale for symmetry and noted asymmetry as future option |
| 3 | Storage row size estimate (~100 bytes) too low — reasons JSONB alone can be 300-500 bytes | Updated to ~500 bytes with corrected storage totals |
| 4 | No salary signal in v1 — salary data is ingested but not used in scoring | Added acknowledgment and noted as v1.1 candidate signal |
| 5 | Cache invalidation race: profile update deletes scores then recomputes, but reads during this window see empty scores | Added atomic swap strategy |
| 6 | Profile update atomicity gap — what if recomputation fails mid-way? | Added transaction boundary note |
| 7 | Location mapping fragile for compound strings like "Berlin, Germany or Remote" | Added parsing note for compound locations |
| 8 | `reasons` column naming is ambiguous — stores both reasons and skills_match | Added clarifying note |
| 9 | Performance numbers inconsistent with overview.md | Reconciled — overview now references this doc |
| 10 | Worked example penalty wording unclear — "costs 0.05" doesn't show the formula | Reworded with explicit formula |
| 11 | Concurrent profile update + ingestion race condition undocumented | Added eventual consistency note |

---

## 1. Overview

The matching engine computes a compatibility score between each user and each job. Version 1 uses **structured rules** — no ML models, no embeddings, no external API calls. Pure deterministic computation on data already in the database.

**Core properties:**

- Score range: **0.0 to 1.0**, displayed as a percentage (e.g., 0.92 = "92% Match")
- **7 weighted signals**, each producing a sub-score from 0.0 to 1.0
- Scores are **pre-computed** and stored in the `match_scores` table
- Recomputation is **incremental** — only new jobs or changed profiles trigger recalculation
- Every score carries a **reasons array** explaining each signal's contribution
- Future (v2): add vector similarity via pgvector for semantic matching

The engine is a pure function: `(user_profile, job_data) -> (score, reasons, skills_match)`. No side effects during computation — storage happens after.

---

## 2. Architecture Diagram

```mermaid
flowchart LR
    subgraph Inputs
        UP[User Profile<br/>skills, preferred_roles,<br/>seniority, remote_pref,<br/>region, employment_pref]
        JD[Job Data<br/>title, requirements,<br/>seniority, remote_type,<br/>location, employment_type,<br/>posted_at]
    end

    subgraph Engine["Matching Engine (7 Rules)"]
        direction TB
        R1[Title Match<br/>w=0.25]
        R2[Skills Overlap<br/>w=0.25]
        R3[Seniority Match<br/>w=0.15]
        R4[Remote Preference<br/>w=0.15]
        R5[Location Match<br/>w=0.10]
        R6[Employment Type<br/>w=0.05]
        R7[Recency Boost<br/>w=0.05]
    end

    subgraph Output
        SC[Score 0.0-1.0]
        RS[Reasons Array]
        SM[Skills Match Array]
    end

    subgraph Storage
        DB[(match_scores<br/>table)]
    end

    UP --> Engine
    JD --> Engine
    R1 & R2 & R3 & R4 & R5 & R6 & R7 --> SC
    SC --> RS
    SC --> SM
    SC --> DB
    RS --> DB
    SM --> DB
```

---

## 3. Data Inputs

### 3.1 User Profile (from `users` table)

| Field | Type | Example |
|-------|------|---------|
| `preferred_roles` | JSONB array | `["Senior Backend Engineer", "Staff Go Developer"]` |
| `skills` | JSONB array | `["Go", "PostgreSQL", "Docker", "REST APIs", "gRPC"]` |
| `seniority` | TEXT | `"senior"` |
| `remote_pref` | TEXT | `"remote_only"` |
| `region` | TEXT | `"EU"` |
| `employment_pref` | TEXT | `"full_time"` |

### 3.2 Job Data (from `jobs` table)

| Field | Type | Example |
|-------|------|---------|
| `title` | TEXT | `"Senior Backend Engineer"` |
| `requirements` | JSONB array | `["Go", "PostgreSQL", "Docker", "Kubernetes", "REST APIs"]` |
| `seniority` | TEXT | `"senior"` |
| `remote_type` | TEXT | `"remote"` |
| `location` | TEXT | `"Berlin, Germany"` |
| `employment_type` | TEXT | `"full_time"` |
| `posted_at` | TIMESTAMPTZ | `"2026-02-21T10:00:00Z"` |

---

## 4. Rule Set (7 Signals)

### 4.1 Title Match (weight: 0.25)

The highest-weighted signal alongside skills. Determines whether the job title aligns with what the user is looking for.

**Inputs:** `user.preferred_roles` (JSONB array) vs `job.title` (TEXT)

**Algorithm:**

1. Normalize both sides: lowercase, trim whitespace, strip common noise words ("the", "a", "an")
2. For each preferred role, compute similarity against the job title:
   - **Exact match** (after normalization): score = 1.0
   - **Token overlap**: split into words, compute `matched_tokens / max(role_tokens, title_tokens)`. Score mapped to discrete buckets (see scoring table below).
   - **Fuzzy match**: Levenshtein distance on each token pair. If edit distance <= 2 for any token pair, count as partial match.
3. Take the **highest score** across all preferred roles (user may have multiple).

**Scoring:**

| Condition | Score | Example |
|-----------|-------|---------|
| Exact match | 1.0 | Role: "Senior Backend Engineer", Title: "Senior Backend Engineer" |
| High token overlap (>= 75%) | 0.8 | Role: "Backend Engineer", Title: "Senior Backend Engineer" |
| Moderate token overlap (50-74%) | 0.6 | Role: "Backend Developer", Title: "Senior Backend Engineer" |
| Low token overlap (< 50%) | 0.3 | Role: "Data Engineer", Title: "Senior Backend Engineer" |
| No meaningful overlap | 0.0 | Role: "Product Manager", Title: "Senior Backend Engineer" |

**UI display:** `"Title matches: Senior Backend Engineer"` or `"Title partial match: Backend Engineer"`

**Edge cases:**
- Multiple preferred roles: take the highest scoring match
- Empty `preferred_roles`: score = 0.5 (neutral, don't penalize incomplete profiles)
- Empty `job.title`: score = 0.0

---

### 4.2 Skills Overlap (weight: 0.25)

Measures how many of the job's required skills the user possesses, with awareness of technology synonyms and related tools.

**Inputs:** `user.skills` (JSONB array) vs `job.requirements` (JSONB array)

**Algorithm:**

1. Normalize all skill names: lowercase, trim
2. For each required skill, check against user skills using three tiers:
   - **Direct match**: exact string match after normalization -> `matched`
   - **Synonym match**: lookup in related tech map -> `matched`
   - **Partial match**: substring containment or edit distance <= 2 -> `partial`
   - **No match**: -> `missing`
3. Compute score: `(full_matches + 0.5 * partial_matches) / total_required`

**Related Technology Map:**

```json
{
  "Go":          ["Golang"],
  "JavaScript":  ["JS", "ECMAScript"],
  "TypeScript":  ["TS"],
  "Node.js":     ["NodeJS", "Node"],
  "PostgreSQL":  ["Postgres", "PG"],
  "SQL":         ["MySQL", "PostgreSQL", "SQLite"],
  "React":       ["React.js", "ReactJS"],
  "Vue":         ["Vue.js", "VueJS"],
  "AWS":         ["Amazon Web Services"],
  "GCP":         ["Google Cloud", "Google Cloud Platform"],
  "Docker":      ["Containers", "Containerization"],
  "Kubernetes":  ["K8s"],
  "CI/CD":       ["GitHub Actions", "Jenkins", "CircleCI"],
  "REST":        ["REST APIs", "RESTful"],
  "gRPC":        ["Protocol Buffers", "Protobuf"]
}
```

This map is bidirectional — if user has "Golang" and job requires "Go", that is a full match.

**Scoring:**

| Condition | Score |
|-----------|-------|
| All skills match | 1.0 |
| 4 of 5 match (0 partial) | 0.8 |
| 3 of 5 match + 1 partial | 0.7 |
| 0 of 5 match | 0.0 |

**UI display:** `"4 of 5 required skills match"` with per-skill breakdown (see section 7).

**Edge cases:**
- Job has no requirements (`[]`): score = 1.0 (benefit of doubt)
- User has no skills: score = 0.0
- Both empty: score = 1.0

---

### 4.3 Seniority Match (weight: 0.15)

Compares the user's self-reported seniority level against the job's seniority level. Penalizes large gaps but tolerates adjacent levels (a senior can stretch to staff, a mid can reach for senior).

**Inputs:** `user.seniority` vs `job.seniority`

**Level mapping:**

| Level | Numeric |
|-------|---------|
| `junior` | 1 |
| `mid` | 2 |
| `senior` | 3 |
| `staff` | 4 |
| `principal` | 5 |

**Scoring:**

| Gap | Score | Example |
|-----|-------|---------|
| 0 (exact match) | 1.0 | User: senior, Job: senior |
| 1 (adjacent) | 0.7 | User: senior, Job: staff |
| 2 levels | 0.3 | User: mid, Job: staff |
| 3+ levels | 0.0 | User: junior, Job: staff |

The gap is absolute — it doesn't matter if the user is overqualified or underqualified. A staff applying for a mid role gets 0.3 just like a mid applying for a staff role.

**Design rationale**: Symmetric scoring is simpler to reason about and test. In practice, overqualified candidates may actually be a better fit than the score suggests (a staff engineer can do senior work), while underqualified is genuinely risky. **Future option**: introduce asymmetric scoring where overqualified gets a softer penalty (e.g., gap=1 overqualified → 0.85 instead of 0.7). This would require tracking direction in the reasons array. Deferred to post-v1 when we have user feedback on match quality.

**UI display:**
- Exact: `"Seniority level matches"`
- Adjacent: `"Requires Staff, you're Senior (close match)"`
- Large gap: `"Requires Principal, you're Mid"`

**Edge cases:**
- Either seniority is empty or unrecognized: score = 0.5 (neutral)
- Job seniority is `"any"` or empty: score = 1.0

---

### 4.4 Remote Preference (weight: 0.15)

Checks alignment between the user's work-location preference and the job's remote policy.

**Inputs:** `user.remote_pref` vs `job.remote_type`

**Scoring matrix:**

| User \ Job | `remote` | `hybrid` | `onsite` |
|-----------|----------|----------|----------|
| `remote_only` | 1.0 | 0.3 | 0.0 |
| `hybrid` | 0.7 | 1.0 | 0.5 |
| `onsite` | 0.3 | 0.7 | 1.0 |
| `any` | 1.0 | 1.0 | 1.0 |

**UI display:** `"Remote matches your preference"` or `"Job is onsite, you prefer remote"`

**Edge cases:**
- Job's `remote_type` is empty: score = 0.5 (unknown, don't penalize)
- User's `remote_pref` is empty or unset: treated as `any`

---

### 4.5 Location Match (weight: 0.10)

Region-based matching. Version 1 uses broad regions, not city-level geocoding.

**Inputs:** `user.region` vs `job.location` (parsed to region)

**Regions:** `EU`, `US`, `UK`, `APAC`, `LATAM`, `MENA`, `AF`, `GLOBAL`

**Scoring:**

| Condition | Score |
|-----------|-------|
| Same region | 1.0 |
| Adjacent region (e.g., EU-UK) | 0.5 |
| Different region | 0.0 |
| Job is remote | 1.0 (always) |
| User region is `GLOBAL` or empty | 1.0 (always) |

**Adjacent region pairs:** EU-UK, US-LATAM, APAC-MENA

**Job location to region mapping** is a simple keyword lookup:
- Contains "Germany", "France", "Netherlands", "Berlin", etc. -> `EU`
- Contains "USA", "United States", "New York", "San Francisco", etc. -> `US`
- Contains "London", "UK", "United Kingdom" -> `UK`
- And so on for other regions

This mapping is intentionally coarse for v1. V2 may use geocoding APIs.

**Compound location strings**: Job locations like "Berlin, Germany or Remote" or "New York / London" are parsed by splitting on `or`, `/`, `|` and evaluating each part independently. If any part matches the user's region or indicates "remote", the highest score is used. This handles the most common ATS location patterns without requiring a geocoding API.

**UI display:** `"EU region matches"` or `"Job is in US, you're in EU"`

**Edge cases:**
- Job location is empty and not remote: score = 0.5 (unknown)
- Unrecognized location string: score = 0.5

---

### 4.6 Employment Type (weight: 0.05)

Simple categorical match.

**Inputs:** `user.employment_pref` vs `job.employment_type`

**Valid types:** `full_time`, `contract`, `part_time`, `freelance`, `any`

**Scoring:**

| Condition | Score |
|-----------|-------|
| Exact match | 1.0 |
| Either side is `any` | 1.0 |
| Mismatch | 0.0 |

**UI display:** `"Full-time matches"` or `"Job is contract, you prefer full-time"`

**Edge cases:**
- Either field empty: treated as `any` (score = 1.0)

---

### 4.7 Excluded Signals (v1)

**Salary match** is not included in v1 scoring despite salary data being ingested (`salary_min`, `salary_max`, `salary_currency` on the jobs table). Reasons:
- Salary data is sparse — many job postings don't include salary ranges
- User salary expectations are not collected during onboarding (adding this is a UX scope expansion)
- Scoring a signal that's missing on >50% of jobs would produce noisy results

**v1.1 candidate**: Add salary match as an 8th signal (weight ~0.10, redistributed from title/skills). Requires: (1) add `salary_expectation_min/max` + `salary_currency` to user profile, (2) collect during onboarding step 3, (3) scoring: full match if job range overlaps user range, partial if within 20%, zero if no overlap.

### 4.8 Recency Boost (weight: 0.05)

Newer jobs score higher. Decay function based on how long ago the job was posted.

**Input:** `job.posted_at` vs current time

**Scoring:**

| Age | Score |
|-----|-------|
| Within 24 hours | 1.0 |
| 1-3 days | 0.9 |
| 3-7 days | 0.7 |
| 7-14 days | 0.4 |
| 14-30 days | 0.2 |
| 30+ days | 0.0 |
| `posted_at` is NULL | 0.5 (neutral) |

**UI display:** `"Posted 2 hours ago"` or `"Posted 12 days ago"`

**Edge cases:**
- `posted_at` in the future (bad data): treated as "within 24 hours" (score = 1.0)
- Very old jobs that are still `is_active = true`: they score 0.0 on recency but may still rank well on other signals

---

## 5. Score Computation

### 5.1 Formula

```
final_score = Σ(rule_weight × rule_score) for all 7 rules
```

Weights sum to 1.0:

| Rule | Weight |
|------|--------|
| Title Match | 0.25 |
| Skills Overlap | 0.25 |
| Seniority Match | 0.15 |
| Remote Preference | 0.15 |
| Location Match | 0.10 |
| Employment Type | 0.05 |
| Recency Boost | 0.05 |
| **Total** | **1.00** |

### 5.2 Worked Example

**User profile:**
- preferred_roles: `["Senior Backend Engineer"]`
- skills: `["Go", "PostgreSQL", "Docker", "REST APIs"]`
- seniority: `"senior"`
- remote_pref: `"remote_only"`
- region: `"EU"`
- employment_pref: `"full_time"`

**Job:**
- title: `"Senior Backend Engineer"`
- requirements: `["Go", "PostgreSQL", "Docker", "Kubernetes", "REST APIs"]`
- seniority: `"senior"`
- remote_type: `"remote"`
- location: `"Berlin, Germany"`
- employment_type: `"full_time"`
- posted_at: `2 hours ago`

**Computation:**

| Rule | Weight | Raw Score | Reasoning | Weighted |
|------|--------|-----------|-----------|----------|
| Title Match | 0.25 | 1.0 | Exact match: "Senior Backend Engineer" | 0.250 |
| Skills Overlap | 0.25 | 0.8 | 4 of 5 match (missing Kubernetes) | 0.200 |
| Seniority Match | 0.15 | 1.0 | Exact: senior = senior | 0.150 |
| Remote Preference | 0.15 | 1.0 | remote_only + remote job | 0.150 |
| Location Match | 0.10 | 1.0 | Both EU (and remote) | 0.100 |
| Employment Type | 0.05 | 1.0 | full_time = full_time | 0.050 |
| Recency Boost | 0.05 | 1.0 | Posted 2 hours ago | 0.050 |
| **Total** | **1.00** | | | **0.950** |

**Final score: 0.95** -- displayed as **"95% Match"**

The only deduction: missing Kubernetes from skills. The skills signal scored 0.8 (4/5 match), so the penalty is `0.25 × (1.0 - 0.8) = 0.05` on the total score.

---

## 6. Match Explanation Format

The API response for `GET /v1/jobs/{id}/match` returns a structured explanation:

```json
{
  "job_id": "job_8f3a2b1c",
  "score": 0.92,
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

**Reason icon mapping:**

| Score Range | Icon | Meaning |
|------------|------|---------|
| >= 0.7 | `check` | Strong match on this signal |
| 0.3 - 0.69 | `warning` | Partial match, worth noting |
| < 0.3 | `x` | Weak or no match |

---

## 7. Skills Match Display

The job detail page renders a per-skill breakdown separate from the 7-signal summary. This gives users actionable insight into exactly which skills they have and which they are missing.

| Indicator | Status | Color | Meaning |
|-----------|--------|-------|---------|
| Check mark | `matched` | Green | User skill directly matches or is a synonym |
| Warning | `partial` | Amber | Related technology (e.g., user has Go, job wants Java -- related but not the same) |
| X mark | `missing` | Gray | Required skill not found in user profile |

**Example rendering for a job requiring `[Go, PostgreSQL, Docker, Kubernetes, Java]`:**

```
Your skills vs. requirements:
  Go .............. matched  (green)
  PostgreSQL ...... matched  (green)
  Docker .......... matched  (green)
  Kubernetes ...... missing  (gray)
  Java ............ partial  (amber, user has Go -- same paradigm, different language)
```

The `skills_match` array is computed during score calculation and stored alongside the score in `match_scores.reasons` JSONB column. No separate computation step needed.

---

## 8. Storage Schema

```sql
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
```

The `reasons` JSONB column stores the full explanation payload (reasons array + skills_match array) as shown in section 6. This avoids recomputing explanations when displaying the job feed. Despite the column name `reasons`, it contains both the 7-signal reasons array and the per-skill match breakdown — effectively the complete match explanation payload. Renaming to `explanation` was considered but `reasons` matches the API response field name for consistency.

**ID generation:** 32-char random hex, consistent with other tables.

**ON DELETE CASCADE:** if a user or job is deleted, their match scores are automatically cleaned up.

---

## 9. Computation Triggers and Strategy

### 9.1 On Job Ingestion

When the ingestion worker imports new jobs:

1. Identify newly inserted job IDs from the batch
2. For each new job, compute scores against **all active users**
3. Bulk insert into `match_scores`
4. Do **not** recompute existing scores for previously ingested jobs

This is the most common trigger. Ingestion runs on a schedule (e.g., every 6 hours), importing batches of new jobs.

### 9.2 On Profile Update

When a user updates any matching-relevant field (`skills`, `preferred_roles`, `seniority`, `remote_pref`, `region`, `employment_pref`):

1. Compute new scores for (this user x all active jobs) into a temporary batch
2. Within a single transaction: delete existing `match_scores` for user, then bulk insert new scores
3. Invalidate feed cache for user

**Atomic swap**: The delete + insert happens within one Postgres transaction, so concurrent reads either see the old scores or the new scores — never an empty state. If recomputation fails mid-way (e.g., DB error during insert), the transaction rolls back and old scores are preserved. The user sees stale-but-valid scores until the next successful recomputation.

**Eventual consistency during concurrent operations**: If a profile update and a job ingestion trigger simultaneously for the same user, both will compute scores independently. The last transaction to commit wins. This is acceptable — both sets of scores are valid computations on recent data. The worst case is a brief window where scores reflect the old profile against new jobs, which self-corrects on the next profile-triggered recomputation. No locking is needed at this scale.

Profile updates are infrequent (a user might update their profile a few times total), so full recomputation per user is acceptable.

### 9.3 Computation is Async

Score computation never blocks an API response. The flow:

```mermaid
sequenceDiagram
    participant API as API Handler
    participant Q as Task Queue
    participant W as Background Worker
    participant DB as Postgres

    Note over API: Job ingestion completes
    API->>Q: Enqueue: recompute_matches(job_ids=[...])
    API-->>API: Return 200 to caller

    Q->>W: Dequeue task
    W->>DB: Fetch user profiles (all active)
    W->>DB: Fetch job data (new jobs)
    W->>W: Compute scores (N users x M jobs)
    W->>DB: Bulk INSERT match_scores
    W->>Q: Mark task complete

    Note over API: Profile update
    API->>Q: Enqueue: recompute_user_matches(user_id)
    API-->>API: Return 200 to caller

    Q->>W: Dequeue task
    W->>DB: DELETE match_scores WHERE user_id = $1
    W->>DB: Fetch all active jobs
    W->>W: Compute scores (1 user x M jobs)
    W->>DB: Bulk INSERT match_scores
```

The frontend can show a transient notification: `"Recomputing matches..."` until the task completes. Alternatively, it can serve stale scores while recomputation runs — match scores are advisory, not transactional.

---

## 10. Performance Analysis

### 10.1 Scale Parameters

| Parameter | Value | Notes |
|-----------|-------|-------|
| Active users (N) | 200 | Free-tier target for launch |
| Active jobs (M) | 10,000 | Across all sources |
| Rules per pair | 7 | Fixed |
| Time per pair | ~50us | 7 comparisons, no I/O |
| Score row size | ~500 bytes | ID (32B) + user_id (32B) + job_id (32B) + score (4B) + reasons JSONB (~350-400B for 7 rules + skills_match array) + computed_at (8B) + row overhead |

### 10.2 Computation Costs

| Scenario | Pairs | Time (serial) | Time (batched) |
|----------|-------|---------------|----------------|
| Full recompute (cold start) | 2,000,000 | ~100s | ~12s (8 goroutines) |
| Daily ingestion (50 new jobs) | 10,000 | ~0.5s | Negligible |
| Profile update (1 user) | 10,000 | ~0.5s | Negligible |
| Large ingestion batch (500 jobs) | 100,000 | ~5s | ~0.7s |

Full recompute is only needed once (initial deployment or recovery). Normal operation is incremental.

### 10.3 Storage Costs

| Metric | Value |
|--------|-------|
| Total rows at scale | 2,000,000 |
| Row size (avg) | ~500 bytes |
| Total storage | ~1 GB |
| Index overhead | ~250 MB |

Well within Postgres capabilities. No partitioning needed at this scale.

### 10.4 Batched Recomputation Flow

```mermaid
flowchart TD
    T[Trigger: New Jobs or Profile Update] --> F[Fetch Required Data]
    F --> C{Chunk jobs into<br/>batches of 1000}
    C --> G1[Goroutine 1<br/>Jobs 0-999]
    C --> G2[Goroutine 2<br/>Jobs 1000-1999]
    C --> G3[Goroutine 3<br/>Jobs 2000-2999]
    C --> GN[Goroutine N<br/>...]
    G1 --> A[Aggregate Results]
    G2 --> A
    G3 --> A
    GN --> A
    A --> B[Bulk INSERT<br/>match_scores]
    B --> I[Invalidate Feed Cache]
```

**Concurrency limit:** cap at 8 goroutines to avoid overwhelming Postgres connection pool. Each goroutine processes its chunk serially, writing results to a shared channel. A single writer goroutine batches INSERTs in groups of 500 rows.

---

## 11. Caching Strategy

### 11.1 Persistent Storage (Postgres)

Match scores live in Postgres as the source of truth. This makes them:
- Queryable (sort by score, filter by min score)
- Joinable (join with jobs table for the feed query)
- Durable (survive restarts)

### 11.2 Feed Cache (Redis)

The scored job feed response is cached in Redis to avoid running the join query on every page load.

**Cache key:** `feed_cache:{user_id}:{filter_hash}`

The `filter_hash` is a deterministic hash of the query parameters (min_score, page, page_size, sort_order, employment_type filter, remote filter, etc.).

**TTL:** 15 minutes

**Invalidation events:**
- New job ingestion completes -> invalidate all `feed_cache:*` keys (new jobs affect all users)
- User profile update -> invalidate `feed_cache:{user_id}:*` (only that user's feeds)
- User bookmarks a job -> invalidate `feed_cache:{user_id}:*` (bookmark status may be in feed response)

**Cache miss flow:**
1. Check Redis for `feed_cache:{user_id}:{filter_hash}`
2. Miss -> query Postgres (see section 12)
3. Serialize response, write to Redis with 15min TTL
4. Return response

**Redis failure mode:** If Redis is unreachable, serve directly from Postgres. Slower (adds ~20-50ms) but correct. Log the Redis error, don't fail the request. Match scores are read-heavy, low-write — Postgres can handle the load at our scale.

---

## 12. Feed Query Optimization

The primary query powering the job feed:

```sql
-- Cursor-based pagination (see api.md section 5 for cursor encoding)
SELECT j.*, ms.score, ms.reasons
FROM jobs j
JOIN match_scores ms ON ms.job_id = j.id
WHERE ms.user_id = $1
  AND j.is_active = true
  AND ms.score >= $2        -- min_score filter (e.g., 0.8 for ">= 80% Match" tab)
  AND (ms.score, j.id) < ($3, $4)  -- cursor: (last_score, last_id)
ORDER BY ms.score DESC, j.id DESC
LIMIT $5
```

**Index coverage:**

```sql
-- Primary index: covers the WHERE + ORDER BY on match_scores
CREATE INDEX idx_match_scores_user_score ON match_scores(user_id, score DESC);

-- Existing index: covers the is_active filter on jobs
CREATE INDEX idx_jobs_active ON jobs(is_active) WHERE is_active = TRUE;
```

The `idx_match_scores_user_score` composite index is the key. Postgres can:
1. Seek to `user_id = $1` in the index
2. Scan backwards from the highest score
3. Skip rows where `score < $2`
4. Join each row to `jobs` via primary key lookup
5. Stop after `LIMIT` rows

This is an index-range scan + nested loop join. For 10,000 scores per user, returning 20 results, it touches ~20 index entries and 20 jobs rows. Sub-millisecond.

**Additional filter queries** (by remote_type, employment_type, etc.) filter on the `jobs` table columns. At our scale, the join is small enough that these don't need additional indexes. Re-evaluate if feed query latency exceeds 50ms at p99.

---

## 13. Future: Vector Similarity (v2)

Version 2 will add semantic matching using vector embeddings.

**Concept:**
1. Embed user profiles (skills + experience + preferred roles) as a vector using an embedding model (e.g., `text-embedding-3-small`)
2. Embed job descriptions as vectors
3. Store vectors in `pgvector` extension columns
4. Compute cosine similarity between user vector and job vector
5. Combine: `final_score = 0.70 * structured_score + 0.30 * vector_similarity`

**Why hybrid, not pure vector:**
- Structured rules are interpretable (users see *why* they matched)
- Vectors capture semantic nuance (a "distributed systems" job matching a user with "microservices" experience)
- Pure vector search can't explain its reasoning to users
- Structured rules handle categorical matches perfectly (remote pref, employment type) — vectors add noise for these

**pgvector integration:**
```sql
ALTER TABLE users ADD COLUMN profile_embedding vector(1536);
ALTER TABLE jobs ADD COLUMN description_embedding vector(1536);
CREATE INDEX idx_jobs_embedding ON jobs USING ivfflat (description_embedding vector_cosine_ops);
```

**Not in v1 scope.** This is documented here for future reference and to ensure the v1 architecture doesn't preclude this enhancement.

---

## 14. Testing Strategy

### 14.1 Unit Tests

Each rule evaluator is a pure function. Test exhaustively:

```go
func TestTitleMatch(t *testing.T) {
    tests := []struct {
        name           string
        preferredRoles []string
        jobTitle       string
        wantScore      float64
    }{
        {"exact match", []string{"Senior Backend Engineer"}, "Senior Backend Engineer", 1.0},
        {"partial overlap", []string{"Backend Engineer"}, "Senior Backend Engineer", 0.8},
        {"no match", []string{"Product Manager"}, "Senior Backend Engineer", 0.0},
        {"multiple roles takes best", []string{"Data Engineer", "Backend Engineer"}, "Senior Backend Engineer", 0.8},
        {"empty preferred roles", []string{}, "Senior Backend Engineer", 0.5},
        {"empty job title", []string{"Backend Engineer"}, "", 0.0},
    }
    // ...
}
```

Every rule gets a similar table-driven test covering:
- Exact match
- Partial match
- No match
- Empty/nil inputs on both sides
- Boundary values (e.g., seniority gap of exactly 1, exactly 2, exactly 3)

### 14.2 Edge Case Tests

- User with completely empty profile -> all rules return neutral scores
- Job with no requirements, no seniority, no location -> skills=1.0, seniority=1.0, location=0.5
- `posted_at` in the future -> recency = 1.0
- `posted_at` is NULL -> recency = 0.5
- Skills with mixed casing: `"go"` should match `"Go"`
- Synonym chains: user has `"Golang"`, job requires `"Go"` -> matched

### 14.3 Integration Tests

Full pipeline tests using testcontainers (Postgres):

1. Insert test user and test jobs
2. Run matching engine
3. Verify `match_scores` rows exist with expected scores (within tolerance of 0.01)
4. Verify `reasons` JSONB contains all 7 rules
5. Verify `skills_match` array is correct

### 14.4 Performance Benchmarks

```go
func BenchmarkComputeScore(b *testing.B) {
    user := testUserProfile()
    job := testJobData()
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        ComputeScore(user, job)
    }
    // Target: < 100μs per pair
}

func BenchmarkBatchCompute(b *testing.B) {
    users := generateUsers(200)
    jobs := generateJobs(1000)
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        BatchComputeScores(users, jobs)
    }
    // Target: < 5s for 200k pairs
}
```

### 14.5 Explanation Tests

Verify the reasons array is correctly generated:
- Each reason has the expected rule name, weight, and icon
- Detail strings are human-readable and accurate
- Skills match array lists all required skills with correct status

### 14.6 Regression / Golden File Tests

Maintain a set of known (user, job) pairs with expected output:

```
testdata/
  golden_match_001.json  # High match (95%+)
  golden_match_002.json  # Moderate match (60-80%)
  golden_match_003.json  # Low match (<30%)
  golden_match_004.json  # Edge case: empty profile
  golden_match_005.json  # Edge case: perfect match
```

Each file contains input (user + job) and expected output (score + reasons + skills_match). Tests load these files and assert outputs match. When matching logic intentionally changes, golden files are regenerated and the diff is reviewed.

---

## 15. Data Flow Diagram

End-to-end flow from raw data to user-facing display:

```mermaid
flowchart LR
    subgraph Data Sources
        UP[(User Profile<br/>users table)]
        JD[(Job Data<br/>jobs table)]
    end

    subgraph Matching Engine
        direction TB
        ME[Score Computer]
        R1[Title Match]
        R2[Skills Overlap]
        R3[Seniority Match]
        R4[Remote Pref]
        R5[Location Match]
        R6[Employment Type]
        R7[Recency Boost]
        ME --> R1 & R2 & R3 & R4 & R5 & R6 & R7
        R1 & R2 & R3 & R4 & R5 & R6 & R7 --> WS[Weighted Sum]
    end

    subgraph Output
        SC[Score 0.0-1.0]
        RS[Reasons Array]
        SM[Skills Match]
    end

    subgraph Storage
        MS[(match_scores<br/>table)]
        RC[(Redis Cache<br/>feed responses)]
    end

    subgraph API Layer
        FE[GET /v1/jobs<br/>Job Feed]
        ME2[GET /v1/jobs/:id/match<br/>Match Detail]
    end

    subgraph Frontend
        JL[Job List<br/>Score badges]
        JDP[Job Detail<br/>7-signal breakdown<br/>+ skill indicators]
    end

    UP --> ME
    JD --> ME
    WS --> SC & RS & SM
    SC --> MS
    RS --> MS
    SM --> MS
    MS --> FE
    MS --> ME2
    FE --> RC
    RC --> JL
    ME2 --> JDP
```

---

## Open Questions

1. **Synonym map maintenance**: Should the related tech map (section 4.2) be hardcoded or stored in a config table? Hardcoded is simpler but requires a deploy to update. Config table adds complexity but enables runtime updates.

2. **Weight tuning**: The current weights are assumptions. Should we instrument score distributions and allow per-user weight adjustments in a future version?

3. **Stale score cleanup**: When a job becomes `is_active = false`, its match scores are still in the table. Add a periodic cleanup job, or just filter on `j.is_active = true` in queries (current approach)?

4. **Partial profile penalty vs. neutral scoring**: Currently, missing profile fields get neutral scores (0.5). Should we instead nudge users to complete their profile by showing "Complete your profile for better matches" instead of giving them middle-ground scores?
