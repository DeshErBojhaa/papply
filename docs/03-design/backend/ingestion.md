# Job Ingestion Pipeline Architecture

**Status**: draft
**Date**: 2026-02-22
**Source**: [architecture-v2.md](../../01-discovery/architecture-v2.md) section 11, repo structure (lines 246-260), principles (lines 170-192)

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | `fingerprint` column not in data-model.md schema — dedup section references it but DB doesn't store it | Clarified: fingerprint is computed at runtime, not stored. Cross-source dedup uses it for matching only. |
| 2 | Source-absent expiry tracking needs `last_seen_at` column — referenced here but missing in schema | Added `last_seen_at` to jobs table in data-model.md, referenced here |
| 3 | AI enrichment concurrency (10 LLM calls) vs worker pool (4 concurrent fetches) — overlap unclear | Clarified: worker pool is for HTTP fetches, AI concurrency is a separate limiter within enrichment |
| 4 | Admin endpoint `POST /v1/admin/ingestion/trigger` auth undefined | Added: admin auth via role check in JWT claims or dedicated admin API key |
| 5 | Cross-source merge strategy "first seen wins" is oversimplified — may lose richer data | Added merge strategy note: keep richer data (longer description, more fields populated) |

---

## 1. Overview

The ingestion pipeline is a **cron-driven background worker** that fetches job listings from 4 ATS platforms (Greenhouse, Lever, Ashby, RemoteOK) four times per day. It is the primary data supply for the entire application -- without it, there are no jobs to match, save, or apply to.

Design principles:

- **Compliance-first**: every source passes an allowlist check before any HTTP call. All fetch attempts are audit-logged.
- **Idempotent**: upsert semantics. Running twice with the same data produces no duplicates and no side effects.
- **Fault-isolated**: one source failing does not stop the others. Errors are collected per-source.
- **AI-enriched**: 6-stage enrichment pipeline extracts structured metadata before storage.
- **Trigger-based**: new jobs trigger incremental match recomputation, then high-score notifications.

---

## 2. Pipeline Architecture

```mermaid
flowchart TD
    A[Cron Trigger - 4x/day] --> B[Load Source Configs]
    B --> C{For Each Source}
    C --> D[Compliance Gate]
    D -->|Blocked| E[Log Rejection & Skip]
    D -->|Allowed| F[Worker Pool - max 4 concurrent]
    F --> G["Source.Fetch(ctx)"]
    G --> H[Raw Job Data Collected]
    H --> I[Enrichment Pipeline - 6 stages]
    I --> J[Dedup - Fingerprint Check]
    J -->|Duplicate| K[Skip or Update Metadata]
    J -->|New| L[Batch Upsert - 100/tx]
    K --> L
    L --> M[Mark Expired Jobs Inactive]
    M --> N[Trigger Match Recomputation]
    N --> O{Score >= 85%?}
    O -->|Yes| P[Queue New-Match Alert]
    O -->|No| Q[Done]
    P --> Q
```

---

## 3. Source Connectors

### 3.1 Source Interface

```go
type Source interface {
    Name() string
    Fetch(ctx context.Context) ([]RawJob, error)
}
```

The POC returns `[]models.Job`. Production introduces `RawJob` as a pre-enrichment intermediate, converted to `Job` after enrichment.

### 3.2 Connector Details

| Source | API Type | Base URL | Auth | Rate Limit | Config |
|--------|----------|----------|------|------------|--------|
| Greenhouse | REST (Boards API) | `boards-api.greenhouse.io/v1/boards` | None (public) | 1 req/s | Board tokens + company names |
| Lever | REST (Postings API) | `api.lever.co/v0/postings` | None (public) | 1 req/s | Site slugs + company names |
| Ashby | REST (Job Board API) | `api.ashbyhq.com/posting-api/job-board` | None (public) | 1 req/s | Board names + company names |
| RemoteOK | REST (Public JSON) | `remoteok.com/api` | None | 1 req/2s | Single global endpoint |

### 3.3 Field Mappings

Each connector maps source-specific API fields to the internal `Job` model. Unmapped fields are filled during enrichment. Key mapping patterns:

| Job Field | Greenhouse | Lever | Ashby | RemoteOK |
|-----------|------------|-------|-------|----------|
| `source_job_id` | `id` (int->str) | `id` | `jobUrl` (URL as ID) | `id` (int->str) |
| `title` | `title` | `text` | `title` | `position` |
| `company` | Board config | Site config | Board config | `company` |
| `location` | `location.name` / `offices[]` | `categories.location` | `location` | `location` |
| `url` | `absolute_url` | `hostedUrl` | `jobUrl` | `url` |
| `apply_url` | `absolute_url` | `applyUrl` | `applyUrl` | `apply_url` / `url` |
| `description` | `content` (HTML) | `descriptionPlain` / `description` | `descriptionPlain` / `description` | `description` |
| `posted_at` | `updated_at` (RFC3339) | `createdAt` (epoch ms) | `publishedAt` (RFC3339) | `epoch` (unix) |
| `employment_type` | -- | `categories.commitment` | `employmentType` | -- |
| `seniority` | -- | `categories.level` | -- | -- |
| `remote_type` | -- | -- | `isRemote` (bool) | hardcoded "remote" |
| `tags` | -- | `tags` | -- | `tags` |

**RemoteOK filtering**: items with `id == 0`, empty `position`, empty `company`, or non-empty `legal` field (metadata rows) are skipped.

### 3.4 Adding New Sources

1. **Implement `Source` interface** in `internal/ingest/sources/<name>/<name>.go`
2. **Add to compliance allowlist** in `internal/compliance`
3. **Register in runner** during startup
4. **Add field mapping** to the internal `Job` model
5. **Write tests** -- mock HTTP (success, error, invalid JSON, empty). Add `_live_test.go` with `t.Skip`.
6. **Add config** -- env vars for board tokens, site slugs, or API keys

---

## 4. Compliance Gate

No HTTP call is made until the source passes the compliance gate. No bypass.

```mermaid
flowchart TD
    A[Source Requested] --> B{In Allowlist?}
    B -->|No| C[Log Rejection]
    C --> D[Return Error, Skip Source]
    B -->|Yes| E{robots.txt Check?}
    E -->|Disabled| G[Proceed to Fetch]
    E -->|Enabled| F{Allowed?}
    F -->|Blocked| H[Log Block]
    H --> D
    F -->|Allowed| G
    G --> I["Log audit_log: source, timestamp, outcome"]
    D --> I
```

### 4.1 Allowlist Structure

```go
type AllowedSource struct {
    Name          string  // Canonical source name (lowercase)
    BaseURL       string  // Expected base URL for validation
    Enabled       bool    // Can be disabled without removing
    RespectRobots bool    // Check robots.txt before fetch?
}
```

Extends the POC's `map[string]struct{}` with per-source config. `Enabled` allows disabling without code changes. `RespectRobots` is `true` for web-scraped sources, `false` for official APIs.

| Source | Enabled | RespectRobots | Rationale |
|--------|---------|---------------|-----------|
| greenhouse | true | false | Official public Boards API |
| lever | true | false | Official public Postings API |
| ashby | true | false | Official public Job Board API |
| remoteok | true | true | Public JSON, no official API docs |

Every compliance decision writes to `audit_log` with metadata: `{"source": "...", "outcome": "allowed|blocked", "reason": "..."}`.

---

## 5. Enrichment Pipeline

```mermaid
flowchart LR
    A[Raw Job] --> B["1. AI Phrase\nExtraction"]
    B --> C["2. Requirements\nSplit"]
    C --> D["3. Salary\nParsing"]
    D --> E["4. Remote Type\nInference"]
    E --> F["5. Seniority\nInference"]
    F --> G["6. Dedup\nFingerprint"]
    G --> H[Enriched Job]
```

| Stage | Input | Output | Method | Fallback |
|-------|-------|--------|--------|----------|
| 1. AI Phrase Extraction | Description text | `required_phrases[]` | LLM (GPT-4o-mini) | Empty array |
| 2. Requirements Split | Description text | `requirements[]` + `nice_to_haves[]` | LLM (GPT-4o-mini) | All in `requirements` |
| 3. Salary Parsing | Description text | `salary_min`, `salary_max`, `salary_currency` | Regex + heuristics | Leave null |
| 4. Remote Type Inference | Title + description + location | `remote_type` | Keyword matching | "onsite" |
| 5. Seniority Inference | Title + description | `seniority` | Title pattern matching | Empty string |
| 6. Dedup Fingerprint | Title + company + location | SHA-256 hash | Deterministic | Always succeeds |

**AI stages (1-2)**: GPT-4o-mini, 10s timeout per job, max 10 concurrent LLM calls (`ENRICHMENT_AI_CONCURRENCY`). This is a **separate concurrency limiter** from the worker pool (Section 11, `INGEST_WORKER_POOL_SIZE=4`). The worker pool controls HTTP fetch parallelism; the AI concurrency semaphore controls LLM call parallelism during enrichment. Both run within the same goroutine-based pipeline but are independently limited. If AI fails, the job is saved with empty AI fields -- never dropped. Every LLM call logged to `audit_log`.

**Rule-based stages (3-5)**:
- Salary: regex for `$120k-$150k`, `120,000-150,000 USD`, European `60.000-80.000 EUR`, hourly rates
- Remote type: "remote" in location/title -> `remote`, "hybrid" -> `hybrid`, else `onsite`
- Seniority: "Senior/Sr./Lead/Principal/Staff" -> `senior`, "Junior/Jr." -> `junior`, "Director/VP" -> `leadership`

---

## 6. Deduplication Strategy

**Fingerprint**: `SHA-256(normalize(title) + "|" + normalize(company) + "|" + normalize(location))` where `normalize()` lowercases, trims, and removes company suffixes (Inc., Ltd., GmbH).

**Cross-source**: same job on Greenhouse AND Lever -> same fingerprint. The fingerprint is computed at runtime during enrichment (not stored as a column). When a cross-source duplicate is detected, the merge strategy is:
1. Keep the existing `id` and `ingested_at` (first-seen wins for identity)
2. Compare field completeness: keep the richer description (longer text), prefer non-empty fields over empty ones
3. Update `source` to the most authoritative (official API > scraped) and set `updated_at = NOW()`
4. Preserve both `source_job_id` entries via the `UNIQUE(source, source_job_id)` constraint — each source retains its own row, but the job detail page deduplicates by fingerprint at query time

> **Note**: Perfect cross-source dedup is hard. Accept some false duplicates (e.g., "San Francisco" vs "SF") rather than false-merge different jobs at different companies with similar titles. Revisit with fuzzy matching in v2.

**Within-source**: `UNIQUE(source, source_job_id)` constraint. On conflict, upsert updates mutable fields (see section 7).

**Edge cases**: company name variations normalized before fingerprinting. Location variations ("SF" vs "San Francisco") are imperfect -- accept some duplicates rather than false-merge different jobs.

---

## 7. Batch Upsert

| Parameter | Value | Rationale |
|-----------|-------|-----------|
| Batch size | 100 jobs/tx | Balance transaction overhead vs lock duration |
| Concurrency | Sequential | Single writer avoids deadlocks |
| Conflict target | `(source, source_job_id)` | Within-source uniqueness |

```sql
INSERT INTO jobs (id, source, source_job_id, url, apply_url, title, company,
    location, remote_type, seniority, employment_type, description,
    requirements, nice_to_haves, tags, required_phrases,
    salary_min, salary_max, salary_currency,
    posted_at, ingested_at, updated_at, is_active)
VALUES ($1, $2, $3, ...)
ON CONFLICT (source, source_job_id) DO UPDATE SET
    title = EXCLUDED.title, description = EXCLUDED.description,
    requirements = EXCLUDED.requirements, nice_to_haves = EXCLUDED.nice_to_haves,
    tags = EXCLUDED.tags, required_phrases = EXCLUDED.required_phrases,
    salary_min = EXCLUDED.salary_min, salary_max = EXCLUDED.salary_max,
    salary_currency = EXCLUDED.salary_currency, url = EXCLUDED.url,
    apply_url = EXCLUDED.apply_url, posted_at = EXCLUDED.posted_at,
    updated_at = NOW(), is_active = TRUE;
```

**Updated on conflict**: title, description, requirements, nice_to_haves, tags, required_phrases, salary fields, url, apply_url, posted_at, updated_at, is_active (reset to TRUE).
**Preserved**: id, source, source_job_id, ingested_at.

---

## 8. Job Expiry and Cleanup

> **GAP**: Source doc states "inactive after 90 days, deleted after 180" without detailing the mechanism.

**Expiry detection** (two mechanisms):
1. **Source-absent**: Each ingestion run updates `jobs.last_seen_at` for every job returned by its source. A separate cleanup step marks jobs as `is_active = false` if `last_seen_at < NOW() - INTERVAL '18 hours'` (approximately 3 missed runs). The `last_seen_at` column was added to the jobs schema in [data-model.md](data-model.md) for this purpose.
2. **Age-based fallback**: jobs with `updated_at` older than 90 days (`INGEST_EXPIRY_DAYS`) force-marked inactive regardless of source-absent status

**Hard deletion**: jobs inactive for 180+ days permanently deleted. Runs after main ingestion.

| Related Entity | On Expiry | On Hard Deletion |
|---------------|-----------|-----------------|
| `saved_jobs` | Preserved (UI shows "Expired" badge) | Cascade-deleted |
| `applications` | Preserved (historical record) | Cascade-deleted |
| `match_scores` | Proactively deleted (stale) | Cascade-deleted |
| `application_events` | Preserved (audit trail) | Cascade-deleted |

---

## 9. Match Recomputation Trigger

```mermaid
sequenceDiagram
    participant Ingestion as Ingestion Worker
    participant DB as Postgres
    participant Matcher as Match Engine
    participant Queue as Notification Queue

    Ingestion->>DB: Batch upsert (RETURNING id for new/updated)
    DB-->>Ingestion: newJobIDs[]
    loop For each active user
        Ingestion->>Matcher: ComputeScores(userID, newJobIDs)
        Matcher->>DB: Batch upsert match_scores
    end
    Ingestion->>DB: SELECT matches WHERE score >= 0.85
    DB-->>Ingestion: highMatches[]
    loop For each high match
        Ingestion->>Queue: Queue new-match email
    end
```

**Incremental**: scores computed only for new/updated jobs (not full recomputation). Upsert returns changed IDs via `RETURNING`.

**Notification guards**: user has `notification_prefs.new_matches = true`, not previously notified for this job, max 5 new-match emails per user per day.

---

## 10. Reliability and Error Handling

| Failure Mode | Behavior | Recovery |
|-------------|----------|----------|
| Source HTTP error (4xx/5xx) | Log, skip source | Retry with backoff (3 attempts) |
| Source timeout (>5 min) | Cancel context, log | Next scheduled run |
| Invalid JSON response | Log parse error, skip | Next scheduled run |
| Empty response | Log warning, skip upsert | No action (legitimate) |
| AI enrichment timeout/error | Skip AI stages, save with empty fields | Background job later |
| DB upsert failure | Rollback batch, log | Retry once, then skip |
| Match computation failure | Log, skip user | Next ingestion run |

**Error isolation**: each source runs in its own goroutine. Multi-error aggregation via `errors.Join()`. If all sources fail, the run is logged as failed. If any source succeeds, the pipeline continues.

**Retry**: exponential backoff 1s -> 2s -> 4s, +/- 500ms jitter, max 3 retries per source.

**Circuit breaker** (per-source): 3 consecutive failures across runs opens circuit for 1 hour. Half-open allows 1 test request. State is in-memory (resets on restart).

**Alerting** (GAP filled):
- Warning: single source fails -> WARN log
- Error: all sources fail -> ERROR log
- Alert: 3+ consecutive runs with zero jobs -> email admin

---

## 11. Worker Pool

`errgroup` pattern with bounded parallelism:

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(r.WorkerPoolSize) // default: 4

for _, src := range r.Sources {
    source := src
    g.Go(func() error {
        ctx, cancel := context.WithTimeout(ctx, r.FetchTimeout) // 5min
        defer cancel()
        jobs, err := source.Fetch(ctx)
        resultsChan <- fetchResult{source: source.Name(), jobs: jobs, err: err}
        return nil // errors via channel, not errgroup
    })
}
g.Wait()
close(resultsChan)
```

| Parameter | Default | Env Var |
|-----------|---------|---------|
| Pool size | 4 | `INGEST_WORKER_POOL_SIZE` |
| Fetch timeout | 5 min | `INGEST_FETCH_TIMEOUT` |
| Run timeout | 30 min | `INGEST_RUN_TIMEOUT` |

With 4 sources, pool size equals source count. As sources grow, the cap prevents overloading the 256MB Fly.io VM.

---

## 12. Monitoring and Metrics

**Per-run structured log**:

```json
{
    "event": "ingestion_run_complete",
    "duration_ms": 45200,
    "sources": {
        "greenhouse": {"jobs_fetched": 142, "status": "ok"},
        "lever": {"jobs_fetched": 87, "status": "ok"},
        "ashby": {"jobs_fetched": 63, "status": "ok"},
        "remoteok": {"jobs_fetched": 310, "status": "ok"}
    },
    "total_fetched": 602, "new_jobs": 34, "updated_jobs": 18,
    "duplicates_skipped": 550, "enrichment_errors": 2,
    "matches_computed": 340, "notifications_queued": 7
}
```

**Audit log entries**: `ingestion_run_started`, `source_compliance_check`, `source_fetch_complete`, `enrichment_ai_call`, `ingestion_run_complete`.

| Alert Condition | Severity | Action |
|----------------|----------|--------|
| Zero jobs across all sources | Error | Email admin |
| Single source zero jobs | Warning | Log only |
| Error rate >50% | Error | Email admin |
| 3+ consecutive full failures | Critical | Email admin + disable cron |
| Run exceeds 30 min | Warning | Kill run, log timeout |

---

## 13. Scheduling

| Parameter | Value |
|-----------|-------|
| Library | `robfig/cron` |
| Default schedule | `0 */6 * * *` (every 6 hours = 4x daily) |
| First run | Immediate on startup |
| Timezone | UTC |
| Env var | `INGEST_SCHEDULE` |

4x daily balances freshness vs API courtesy. Most ATS platforms update a few times daily. Immediate-on-startup ensures fresh deployments have jobs without waiting 6 hours.

**Manual trigger**: `POST /v1/admin/ingestion/trigger` (admin-only) returns `202 Accepted` with run ID. Admin auth is enforced via `adminOnlyMiddleware` which checks for `role: "admin"` in the JWT claims. For v1 with a small user base, admin users are configured via an `ADMIN_USER_IDS` env var (comma-separated user IDs). No self-service admin role assignment.

---

## 14. Data Flow Diagram

```mermaid
flowchart LR
    subgraph ATS["ATS Platforms"]
        GH[Greenhouse] --> CG
        LV[Lever] --> CG
        AB[Ashby] --> CG
        RO[RemoteOK] --> CG
    end

    subgraph Pipeline["Ingestion Pipeline"]
        CG[Compliance Gate] --> WP[Worker Pool]
        WP --> EN[Enrichment]
        EN --> DD[Dedup]
        DD --> BU[Batch Upsert]
    end

    BU --> PG[(Postgres)]
    PG --> ME[Match Engine]
    ME --> PG
    ME --> NQ[Notification Queue]
    NQ --> EM[Email Alerts]
    PG --> RD[(Redis Cache)]
    RD --> API[HTTP API]
    API --> FE[Frontend]
```

---

## 15. Configuration

### 15.1 Pipeline

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `INGEST_SCHEDULE` | string | `0 */6 * * *` | Cron expression |
| `INGEST_WORKER_POOL_SIZE` | int | `4` | Max concurrent fetches |
| `INGEST_BATCH_SIZE` | int | `100` | Jobs per upsert transaction |
| `INGEST_FETCH_TIMEOUT` | duration | `5m` | Per-source timeout |
| `INGEST_RUN_TIMEOUT` | duration | `30m` | Total pipeline timeout |
| `INGEST_RETRY_MAX` | int | `3` | Retries per source |
| `INGEST_EXPIRY_DAYS` | int | `90` | Days before inactive marking |
| `INGEST_DELETION_DAYS` | int | `180` | Days before hard deletion |

### 15.2 Sources

| Variable | Description |
|----------|-------------|
| `GREENHOUSE_BOARDS` | Comma-separated board tokens (e.g., `stripe,figma,notion`) |
| `GREENHOUSE_COMPANIES` | Matching company names |
| `LEVER_SITES` | Comma-separated site slugs |
| `LEVER_COMPANIES` | Matching company names |
| `ASHBY_BOARDS` | Comma-separated board names |
| `ASHBY_COMPANIES` | Matching company names |
| `REMOTEOK_ENABLED` | Enable/disable (default: `true`) |

### 15.3 AI Enrichment

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `ENRICHMENT_AI_ENABLED` | bool | `true` | Enable AI stages |
| `ENRICHMENT_AI_MODEL` | string | `gpt-4o-mini` | LLM model |
| `ENRICHMENT_AI_TIMEOUT` | duration | `10s` | Per-job timeout |
| `ENRICHMENT_AI_CONCURRENCY` | int | `10` | Max concurrent LLM calls |

---

## 16. Testing Strategy

| Layer | Area | Approach |
|-------|------|----------|
| **Unit** | Source connectors (success, 4xx/5xx, invalid JSON, empty) | `httptest.Server` with fixture JSON |
| **Unit** | Field mapping correctness | Assert each `Job` field against known fixtures |
| **Unit** | Compliance allowlist enforcement + normalization | Direct function calls |
| **Unit** | Salary parsing, remote type, seniority inference | Table-driven tests with varied formats |
| **Unit** | Fingerprint generation + normalization edge cases | Deterministic hash verification |
| **Integration** | Full enrichment pipeline (6 stages) | Sample job data, mock LLM |
| **Integration** | Batch upsert (insert + conflict update) | Postgres via testcontainers |
| **Integration** | Cross-source dedup | Two sources producing same fingerprint |
| **Integration** | Expiry marking + deletion | Time-based tests with testcontainers |
| **E2E** | Full pipeline run | Mock HTTP servers for all sources + testcontainers Postgres |

E2E verifies: correct job count, enrichment populated, dedup handled, second run updates (not duplicates), `updated_at` changed but `ingested_at` preserved.

**Test fixtures** in `testdata/` per source (5-10 jobs each, varied field completeness).

---

## 17. Open Questions

| # | Question | Impact | Status |
|---|----------|--------|--------|
| 1 | Cross-source dedup: merge fields (richer data wins) or skip? | Data quality vs complexity | Open |
| 2 | AI enrichment: synchronous in pipeline or separate background job? | Latency vs completeness | Open |
| 3 | Notification dedup for updated jobs re-triggering match computation? | UX (avoid spam) | Open |
| 4 | Store raw API responses for debugging/replay? | Storage cost vs debuggability | Open |
| 5 | Circuit breaker state in-memory vs Redis (survive restarts)? | Ops complexity vs correctness | Open |
