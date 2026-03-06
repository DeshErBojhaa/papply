# Crawling & Recommendation System — Integrated Design

**Status**: draft
**Date**: 2026-03-06
**Extends**: [ingestion.md](./ingestion.md), [matching.md](./matching.md)
**Supersedes**: nothing — this is a synthesis + delta document

---

## Problem Statement

Crawl job listings from multiple ATS platforms, normalize into a single model, deduplicate within and across sources, keep the corpus fresh as jobs expire, and recommend jobs to users based on profile fit. The read path (show me my matches) must be fast; the write path (crawl) can be slow and batched.

This document locks in design decisions that were open questions in `ingestion.md` / `matching.md`, and records five deliberate deviations from those specs.

---

## Design Decisions (Locked)

| Decision | Chosen | Rejected | Rationale |
|---|---|---|---|
| LinkedIn / Indeed | **Skip** | Scrape, Partner API | ToS prohibits scraping. Partner API has cost + approval gate. Ship with 4 public-API sources (Greenhouse, Lever, Ashby, RemoteOK); revisit if partner access materializes. |
| Match engine | **Hybrid (rules + embeddings)** | Rules-only, LLM-judged | Rules enforce hard constraints (seniority, remote, location). Embeddings catch semantic matches ("Rails" ↔ "Ruby on Rails") the synonym map misses. One-time embed cost ≈ $0.40 for 20K jobs. LLM-judged is overkill at this scale and budget. |
| Scale ceiling | **1K users × 20K active jobs** | 10K×50K, 100K+ | 20M match_score rows. Fits Postgres without partitioning. Precompute-all-pairs remains viable. No architectural changes needed between launch (200×10K) and this ceiling. |
| Precompute vs on-demand scoring | **Precompute** | Query-time | Feed latency target is p99 < 50ms. Query-time scoring of 20K jobs cannot hit that. Precomputed `match_scores` + index on `(user_id, score DESC)` is a single index scan. |
| Fingerprint storage | **Stored column** | Compute-at-query | ~1MB index at 20K rows. Recomputing SHA256 per dedup query is wasted CPU. Deviation from `ingestion.md` §Deduplication. |

---

## System Shape

Read-heavy, eventually-consistent. Jobs change slowly (4× daily crawl). Users browse orders of magnitude more than they apply. Hot path is "show me my matches" — must be fast. Everything else is batch.

```mermaid
flowchart LR
    subgraph Ingest["Crawl — background, 4×/day"]
        CRON[cron trigger] --> GATE[compliance gate]
        GATE --> POOL[worker pool<br/>max 4 concurrent]
        POOL --> GH[Greenhouse]
        POOL --> LV[Lever]
        POOL --> AS[Ashby]
        POOL --> RO[RemoteOK]
        GH & LV & AS & RO --> NORM[normalize<br/>to canonical Job]
        NORM --> ENRICH[enrich<br/>7 stages]
        ENRICH --> UPSERT[batch upsert<br/>100/tx]
        UPSERT --> EXPIRE[expiry sweep]
    end

    subgraph Match["Score — triggered by ingest"]
        UPSERT -->|new/updated job IDs| SCORE[compute scores<br/>for every user]
        SCORE --> MSTORE[(match_scores)]
        SCORE -->|score ≥ 0.85| NOTIFY[queue email]
    end

    subgraph Read["Serve — hot path"]
        USER[GET /matches] --> CACHE{Redis<br/>feed cache}
        CACHE -->|miss| MSTORE
        CACHE -->|hit| RESP[sorted job list]
        MSTORE --> RESP
    end

    UPSERT --> PG[(Postgres<br/>jobs)]
    PG -.-> SCORE
```

---

## 1. Storage

### 1.1 Database Choice

| Concern | Choice | Why not the alternative |
|---|---|---|
| Primary store | **Postgres 17** | Jobs ↔ users ↔ applications is relational. Need transactions for batch upserts. JSONB handles flexible source metadata. |
| Vector search | **pgvector** | 20K jobs × 1536-dim = ~120MB. HNSW index handles this sub-10ms p99. Dedicated vector DBs (Pinecone, Weaviate) are overhead below ~1M vectors. |
| Full-text | **Postgres `tsvector`** | Elasticsearch is unjustified below ~1M docs. `to_tsvector('english', title \|\| ' ' \|\| description)` + GIN index serves single-digit ms. |
| Feed cache | **Redis** | Per-user sorted set (`ZADD user:{id}:feed score job_id`). Invalidate on profile change or ingestion delta. |

### 1.2 `jobs` Table

Additions relative to [data-model.md](./data-model.md) §2.1 marked ⊕.

```sql
CREATE TABLE jobs (
    id              TEXT PRIMARY KEY,
    source          TEXT NOT NULL,
    source_job_id   TEXT NOT NULL,
    fingerprint     TEXT NOT NULL,              -- ⊕ stored, not computed

    title           TEXT NOT NULL,
    company         TEXT NOT NULL,
    location        TEXT,
    description     TEXT,
    url             TEXT NOT NULL,
    apply_url       TEXT NOT NULL,

    seniority       TEXT,
    remote_type     TEXT,
    employment_type TEXT,
    salary_min      INTEGER,
    salary_max      INTEGER,
    salary_currency TEXT,
    requirements    JSONB DEFAULT '[]',

    embedding       vector(1536),               -- ⊕ text-embedding-3-small
    embedding_model TEXT,                       -- ⊕ enables incremental re-embed on model change

    posted_at       TIMESTAMPTZ,
    ingested_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,

    raw_payload     JSONB,                      -- ⊕ original API response for replay/debug

    UNIQUE(source, source_job_id)
);

CREATE INDEX idx_jobs_fingerprint    ON jobs(fingerprint);
CREATE INDEX idx_jobs_active_posted  ON jobs(posted_at DESC) WHERE is_active;
CREATE INDEX idx_jobs_last_seen      ON jobs(last_seen_at) WHERE is_active;
CREATE INDEX idx_jobs_embedding      ON jobs USING hnsw (embedding vector_cosine_ops) WHERE is_active;
CREATE INDEX idx_jobs_null_embedding ON jobs(id) WHERE is_active AND embedding IS NULL;  -- reconciler scan
```

### 1.3 `ingestion_runs` Table ⊕

Required by the expiry guard (§4.2). Not in current `data-model.md`.

```sql
CREATE TABLE ingestion_runs (
    id           TEXT PRIMARY KEY,
    source       TEXT NOT NULL,
    started_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    status       TEXT NOT NULL,      -- 'running' | 'ok' | 'failed'
    jobs_fetched INTEGER,
    jobs_new     INTEGER,
    jobs_updated INTEGER,
    error        TEXT
);

CREATE INDEX idx_ingestion_runs_source_time ON ingestion_runs(source, completed_at DESC);
```

---

## 2. Uniqueness

Two layers, different guarantees.

### 2.1 Within-Source — Database-Enforced

`UNIQUE(source, source_job_id)` + upsert. The source gives you an ID; trust it.

```sql
INSERT INTO jobs (...) VALUES (...)
ON CONFLICT (source, source_job_id) DO UPDATE SET
    title        = EXCLUDED.title,
    description  = EXCLUDED.description,
    -- ... all mutable fields ...
    last_seen_at = NOW(),
    is_active    = TRUE           -- resurrect if previously expired
    -- DO NOT touch: id, source, source_job_id, ingested_at
RETURNING id, (xmax = 0) AS was_inserted;
```

The `xmax = 0` predicate distinguishes inserts from updates. The set of `id` where `was_inserted OR fields_actually_changed` feeds incremental match recomputation.

### 2.2 Cross-Source — Fingerprint, Display-Layer Only

Same job posted on Greenhouse and Lever. **Do not merge at write time** — false positives destroy data irreversibly.

```
fingerprint = SHA256(
    normalize(title) + "|" + normalize(company) + "|" + normalize(location)
)

normalize(s):
    lowercase
    → strip punctuation
    → collapse whitespace
    → strip company suffixes: "inc", "ltd", "gmbh", "llc", "corp", "co"
    → strip title seniority prefixes: "senior", "sr", "staff", "lead", "principal"
```

**Both rows persist.** Dedup is a display concern:

| Layer | Behavior |
|---|---|
| Storage | Both rows exist, both get `last_seen_at` bumped, both `is_active`. |
| Match scoring | Score against **one representative per fingerprint** (richest description). Copy score to siblings. |
| Feed query | `SELECT DISTINCT ON (fingerprint) ... ORDER BY fingerprint, char_length(description) DESC` |
| Detail page | Show primary; list "Also on: Lever" with alternate `apply_url`. |

If the normalizer has false positives ("SF" vs "San Francisco" misgrouping), no data is lost. Tune the normalizer; display corrects itself without migration.

---

## 3. Recommendation

### 3.1 Scoring Formula (8 signals)

Extends [matching.md](./matching.md) §4 with an embedding signal. Weights rebalanced to make room.

| Signal | Weight | Was | Source |
|---|---|---|---|
| Title match | 0.20 | 0.25 | matching.md §4.1 |
| Skills overlap | 0.20 | 0.25 | matching.md §4.2 |
| Seniority match | 0.15 | 0.15 | matching.md §4.3 |
| Remote preference | 0.15 | 0.15 | matching.md §4.4 |
| **Embedding similarity** ⊕ | **0.10** | — | §3.2 below |
| Location match | 0.10 | 0.10 | matching.md §4.5 |
| Employment type | 0.05 | 0.05 | matching.md §4.6 |
| Recency boost | 0.05 | 0.05 | matching.md §4.8 |

### 3.2 Embedding Similarity ⊕

| Aspect | Value |
|---|---|
| Model | `text-embedding-3-small` (1536 dims, $0.02/1M tokens) |
| Job input | `title + "\n" + requirements.join(", ")` — NOT full description (noisy) |
| User input | Resume plaintext + `skills.join(", ")` |
| Compute | `1 - (job.embedding <=> user.embedding)` — pgvector cosine distance |
| Score mapping | Linear: `cosine 0.70 → 0.0`, `cosine 0.90 → 1.0`, clamp both ends. Below 0.70 is noise. |
| Job embed timing | During enrichment (stage 6) |
| User embed timing | On profile/resume change |
| Cost at scale | 20K jobs × ~100 tokens × $0.02/1M ≈ **$0.04 one-time**. Negligible. |

**Why only 0.10 weight:** embeddings give high similarity between a junior Python role and a senior Python architect — they match on "vibe" but ignore hard constraints. Rules enforce constraints; embeddings fill semantic gaps in the synonym map.

### 3.3 Precompute Triggers

| Event | Recomputed pairs | Count | Time |
|---|---|---|---|
| Ingestion (Δ=50 new jobs) | every user × Δ jobs | 50K | ~3s |
| Profile update | that user × all active jobs | 20K | ~1s |
| Signup | that user × all active jobs | 20K | ~1s |
| Full rebuild (disaster recovery) | all × all | 20M | ~20min |

Stored in `match_scores(user_id, job_id, score, reasons JSONB, computed_at)`. Feed query:

```sql
SELECT j.* FROM match_scores m
JOIN jobs j ON j.id = m.job_id
WHERE m.user_id = $1 AND j.is_active
ORDER BY m.score DESC LIMIT 50;
```

### 3.4 Per-Company Feed Cap ⊕

Greenhouse boards with 200+ open roles would dominate a user's feed. Cap to 3 per company in the feed query:

```sql
WITH ranked AS (
    SELECT j.*, m.score,
           ROW_NUMBER() OVER (PARTITION BY j.company ORDER BY m.score DESC) AS company_rank
    FROM match_scores m JOIN jobs j ON j.id = m.job_id
    WHERE m.user_id = $1 AND j.is_active
)
SELECT * FROM ranked WHERE company_rank <= 3 ORDER BY score DESC LIMIT 50;
```

---

## 4. Expiry

### 4.1 Three Signals, Soft-Delete Always

```mermaid
flowchart TD
    CRAWL[Crawl run completes] --> BUMP[Bump last_seen_at<br/>for every returned job]
    BUMP --> SWEEP[Expiry sweep]

    SWEEP --> C1{explicit expires_at<br/>in past?}
    C1 -->|yes| MARK[is_active = FALSE]
    C1 -->|no| C2{last_seen_at < NOW - 18h<br/>AND source crawled ok recently?}
    C2 -->|yes| MARK
    C2 -->|no| C3{posted_at < NOW - 90d?}
    C3 -->|yes| MARK
    C3 -->|no| KEEP[keep active]

    MARK --> CASCADE[DELETE FROM match_scores WHERE job_id = ...]
    CASCADE --> HARD{inactive > 180d?}
    HARD -->|yes| DELETE[hard delete, CASCADE]
```

| Signal | Threshold | Confidence |
|---|---|---|
| Explicit `expires_at` | past | High — source told us directly |
| Absent from source | `last_seen_at < NOW() - 18h` | High — ~3 missed crawls at 4×/day |
| Stale fallback | `posted_at < NOW() - 90d` | Medium — safety net |

### 4.2 Expiry Guard ⊕

**The 18h threshold is meaningless if the crawler was down.** Only expire from sources that successfully completed a run recently:

```sql
UPDATE jobs SET is_active = FALSE
WHERE is_active
  AND last_seen_at < NOW() - INTERVAL '18 hours'
  AND source IN (
      SELECT DISTINCT source FROM ingestion_runs
      WHERE completed_at > NOW() - INTERVAL '12 hours' AND status = 'ok'
  );
```

Without this guard, a 24h crawler outage mass-expires the entire table. Not in `ingestion.md` — **add this**.

### 4.3 Cascade Rules

| Related entity | On `is_active = FALSE` | On hard delete (180d) |
|---|---|---|
| `saved_jobs` | Keep — show "Expired" badge | CASCADE |
| `applications` | Keep — audit trail | CASCADE |
| `match_scores` | **Delete immediately** — stale scores worse than none | CASCADE |
| `application_events` | Keep | CASCADE |

---

## 5. Crawl Pipeline

### 5.1 Compliance Gate

```go
type AllowedSource struct {
    Name            string
    BaseURL         string   // reject if connector tries a different host
    RespectRobots   bool     // true for RemoteOK; false for official APIs
    RateLimitPerSec float64  // enforced by token bucket per source
}
```

Every decision (allowed, blocked-by-allowlist, blocked-by-robots) logged to `audit_log` with the source name, URL, and outcome.

### 5.2 Worker Pool

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(4)

for _, source := range allowedSources {
    g.Go(func() error {
        sourceCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
        defer cancel()

        jobs, fetchErr := withRetry(3, expBackoff(1*time.Second), func() ([]RawJob, error) {
            return source.Fetch(sourceCtx)
        })

        results <- sourceResult{name: source.Name(), jobs: jobs, err: fetchErr}
        return nil  // source errors are data, not control flow
    })
}
```

**Invariant:** one source failing never cancels siblings. Errors travel via `results`, not via errgroup cancellation.

### 5.3 Enrichment — 7 Stages

| # | Stage | Method | Cost | On failure |
|---|---|---|---|---|
| 1 | HTML → plaintext | `bluemonday` strip | free | never fails |
| 2 | Seniority inference | title regex | free | `""` |
| 3 | Remote type inference | keyword match | free | `"onsite"` |
| 4 | Salary parse | regex | free | `NULL` |
| 5 | Requirements extraction | `gpt-4o-mini` | ~$0.0002/job | `[]`, reconcile later |
| 6 | Embedding | `text-embedding-3-small` | ~$0.00002/job | `NULL`, reconcile later |
| 7 | Fingerprint | SHA256 | free | never fails |

Stages 5–6 behind a semaphore (`max 10 concurrent`) decoupled from the worker pool. AI failure → job saved with nulls. Hourly reconciler sweeps `WHERE is_active AND embedding IS NULL` and retries.

---

## 6. Requirements

### 6.1 Functional

| # | Requirement | Priority |
|---|---|---|
| F1 | Fetch from Greenhouse, Lever, Ashby, RemoteOK on schedule (default 4×/day) | P0 |
| F2 | Normalize heterogeneous source schemas into canonical `Job` | P0 |
| F3 | Within-source dedup via `UNIQUE(source, source_job_id)` upsert | P0 |
| F4 | Cross-source dedup via stored fingerprint, resolved at display | P1 |
| F5 | Enrich: seniority, remote type, salary, requirements, embedding | P0 (rules), P1 (AI) |
| F6 | Mark inactive when absent from source >18h (guarded) | P0 |
| F7 | Hard-delete after 180d inactive | P2 |
| F8 | Compute + store match scores with per-signal explanation | P0 |
| F9 | Incremental recompute on ingest delta and profile change | P0 |
| F10 | Notify on score ≥0.85, max 5/user/day, not previously notified | P1 |
| F11 | Admin manual crawl trigger (`POST /v1/admin/ingestion/trigger`) | P1 |
| F12 | Admin dashboard: run status, per-source counts, error rates | P2 |
| F13 | Store raw API payload for replay | P1 |
| F14 | Per-company cap in feed (max 3) | P1 |
| F15 | Hourly reconciler for failed AI enrichment | P1 |

### 6.2 Non-Functional

| # | Requirement | Target |
|---|---|---|
| N1 | Feed query latency | p99 < 50ms |
| N2 | Crawl run duration | < 10 min for 20K jobs |
| N3 | Source isolation | one source failure ≠ run failure |
| N4 | Idempotency | re-running identical crawl → zero duplicate rows |
| N5 | Rate limit compliance | never exceed source-declared limits |
| N6 | Failure detection | alert on: zero jobs all-sources, 3 consecutive run fails |
| N7 | LLM cost ceiling | < $5/day at 20K jobs × 4 crawls (most are no-op) |
| N8 | No stale matches | `match_scores` deleted in same tx as `is_active = FALSE` |
| N9 | Audit completeness | every compliance decision + AI call logged with request ID |

### 6.3 Operational Traps

- **Source schema drift.** ATS APIs change without notice. Store `raw_payload`. Alert when parse-success rate drops below 95% per source.
- **Timezone chaos.** `posted_at` arrives as UTC, local, epoch-ms, epoch-s depending on source. Normalize to UTC `TIMESTAMPTZ` at the parse boundary, never downstream.
- **Embedding model versioning.** Store `embedding_model` alongside the vector. On model upgrade, re-embed incrementally where `embedding_model != '<new>'`.
- **One company, 500 roles.** Addressed by F14 (per-company feed cap).

---

## 7. Deltas from Existing Design

| # | Area | `ingestion.md` / `matching.md` | This doc | Reason |
|---|---|---|---|---|
| Δ1 | Fingerprint | Compute at query time | Stored column + index | ~1MB at 20K rows. Recomputing SHA256 on every dedup query wastes CPU for zero benefit. |
| Δ2 | Embedding signal | v2 / future | 8th signal, day one | Decision locked (§Design Decisions). Cost is negligible (~$0.04 one-time). |
| Δ3 | Expiry guard | Not specified | `source IN (recently-successful runs)` | Dead crawler otherwise mass-expires the table. |
| Δ4 | Raw payload | Open question | Store it (JSONB) | First schema drift will justify it. Storage cost at 20K rows ≈ 100MB. |
| Δ5 | Per-company feed cap | Not mentioned | `ROW_NUMBER() ... <= 3` | Real UX problem once any board exceeds ~50 roles. |

Each delta should be propagated to its source doc when this reaches `status: accepted`.

---

## Open Questions

- [ ] **Fingerprint normalizer golden set.** Need ~50 known-duplicate job pairs across sources to validate the normalizer before shipping. Where do these come from?
- [ ] **Embedding re-scoring on profile change.** User changes one skill → re-embed → cosine sim changes for all 20K jobs. Do we recompute all 8 signals or just the embedding signal? (Recommend: all 8 — it's 1s and keeps `computed_at` honest.)
- [ ] **`match_scores` cleanup on `is_active = FALSE`.** §4.3 says "same transaction" — but expiry sweep is a bulk UPDATE. Can a single tx delete 10K+ match_score rows without lock contention? May need batching.
- [ ] **Per-company cap threshold.** 3 is a guess. Should it be a user preference?
