# AI Integration Architecture

**Status**: draft
**Date**: 2026-02-22
**Source**: [architecture-v2.md](../../01-discovery/architecture-v2.md) sections 10, 16, repo structure (lines 232-244)

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | Cost estimate (~$25/mo) significantly low — Sonnet 4.6 pricing for cover letters is higher than estimated | Updated cost table with current Sonnet 4.6 pricing, range now ~$25-50/mo |
| 2 | Provider interface missing `Model` field — callers can't specify which model to use | Added `Model` field to `GenerateRequest` |
| 3 | Cover letter cache key missing attempt count — regeneration docs say to append it but cache section doesn't show it | Added `attempt` to cache key format |
| 4 | Resume parsing has no retry on transient errors — "no automatic retry" is stated but transient LLM errors should retry | Added transient error retry for resume parsing |
| 5 | Missing match explanation prompt template — 6.7 says "inline prompt" but all other tasks have templates | Added template reference |
| 6 | Circuit breaker is per-provider but should note that both providers can be in open state simultaneously | Added dual-open note |
| 7 | Per-user token quota noted as open question but should be answered | Resolved: daily cost alerting sufficient for v1, per-user quota deferred |
| 8 | Circuit breaker is per-provider but per-task granularity could prevent false tripping | Added per-task vs per-provider rationale and v2 note |

---

## 1. Overview

Apply integrates with multiple LLM providers to power 7 distinct AI capabilities — from cover letter generation to resume parsing. The integration layer follows the same interface-driven principle as the rest of the backend: swap providers without touching business logic.

**Core design decisions:**

- **Multi-provider**: Anthropic (Claude Sonnet 4.6, Claude Haiku 4.5) + OpenAI (GPT-4o-mini)
- **Task-based routing**: each AI capability maps to a default provider chosen for quality/cost fit
- **Automatic fallback**: if primary provider fails, route to the other; if both fail, degrade gracefully
- **Cost control**: response caching (Redis), conservative token limits, per-call audit logging
- **Offline-safe AI** (architecture principle #5): if every LLM is down, users can still browse jobs, save them, and apply manually — AI features degrade, they don't block

**The 7 AI capabilities:**

| # | Capability | Purpose |
|---|-----------|---------|
| 1 | `GenerateCoverLetter` | Job + user + resume → professional cover letter |
| 2 | `GenerateFormAnswers` | ATS questions + user profile → answers map |
| 3 | `ExtractJobInsights` | Job description → structured insights |
| 4 | `ExtractRequiredPhrases` | Job description → required skill phrases |
| 5 | `ParseResume` | Resume text → skills, experience, education |
| 6 | `GenerateProfileSuggestions` | Resume + questionnaire → gap analysis |
| 7 | `GenerateMatchExplanation` | Profile + job + score → human-readable explanation |

---

## 2. Architecture Diagram

```mermaid
graph TB
    subgraph "Domain Services"
        APP[Application Service]
        RES[Resume Service]
        MAT[Matching Service]
        ING[Ingestion Enricher]
        ONB[User Service<br/>onboarding flow]
    end

    subgraph "AI Layer — internal/ai/"
        SVC[AI Service<br/>task router]

        subgraph "Providers"
            ANT[Anthropic Client<br/>Claude Sonnet 4.6<br/>Claude Haiku 4.5]
            OAI[OpenAI Client<br/>GPT-4o-mini]
        end

        TPL[Prompt Templates<br/>embed.FS]
        CB[Circuit Breaker<br/>per-provider]
    end

    subgraph "Infrastructure"
        CACHE[Redis<br/>response cache]
        AUDIT[audit_log<br/>Postgres]
    end

    APP --> SVC
    RES --> SVC
    MAT --> SVC
    ING --> SVC
    ONB --> SVC

    SVC --> ANT
    SVC --> OAI
    SVC --> TPL
    SVC --> CB

    SVC --> CACHE
    SVC --> AUDIT

    ANT -.->|HTTPS| ANTAPI[Anthropic API]
    OAI -.->|HTTPS| OAIAPI[OpenAI API]
```

---

## 3. Package Structure

```
internal/ai/
├── provider.go           # Provider interface + shared types
├── anthropic.go          # Claude implementation
├── openai.go             # OpenAI implementation
├── router.go             # Task-based provider routing + fallback
├── service.go            # AI Service: 7 capability methods
├── resumeparser.go       # Resume AI parsing (skill extraction, experience detection)
├── cache.go              # Redis response cache
├── circuit.go            # Per-provider circuit breaker
├── prompts/              # Prompt templates (embedded)
│   ├── cover_letter.tmpl
│   ├── form_answer.tmpl
│   ├── job_insight.tmpl
│   ├── phrase_extract.tmpl
│   ├── resume_parse.tmpl
│   ├── profile_suggestion.tmpl
│   └── match_explanation.tmpl
└── ai_test.go
```

---

## 4. Provider Abstraction

### 4.1 Interface

Every LLM provider implements a single interface. The AI service never calls provider APIs directly — it goes through the router, which selects a provider based on the task.

```go
// Provider is the core abstraction over any LLM API.
// Implementations handle auth, request formatting, response parsing, and error mapping.
type Provider interface {
    GenerateText(ctx context.Context, req GenerateRequest) (*GenerateResponse, error)
}

type GenerateRequest struct {
    Model        string  // e.g., "claude-sonnet-4-6", "gpt-4o-mini" — set by task router
    SystemPrompt string
    UserPrompt   string
    MaxTokens    int
    Temperature  float64
}

type GenerateResponse struct {
    Text       string
    TokensUsed TokenUsage
    Provider   string
    Model      string
    LatencyMs  int64
}

type TokenUsage struct {
    Input  int
    Output int
    Total  int
}
```

### 4.2 Implementations

**`anthropic.go`** — Claude API client

- Models: `claude-sonnet-4-6` (high quality writing), `claude-haiku-4-5` (fast, cheap)
- Auth: `X-API-Key` header from `ANTHROPIC_API_KEY`
- Maps Anthropic-specific errors to internal error types (`ErrRateLimit`, `ErrServerError`, `ErrBadRequest`)
- Handles Anthropic's `messages` API format (system prompt as separate field)

**`openai.go`** — OpenAI API client

- Model: `gpt-4o-mini` (structured extraction, cost-effective)
- Auth: `Authorization: Bearer` from `OPENAI_API_KEY`
- Maps OpenAI errors to the same internal error types
- Handles OpenAI's `chat/completions` API format (system prompt as first message)

Both implementations are stateless — they hold only the API key and HTTP client. No connection pooling or session management.

---

## 5. Task Router

The router maps each AI task to a default provider and model. This table is the central routing configuration, loaded at startup and overridable per-task via environment variables.

| Task | Default Provider | Model | Max Tokens | Temperature | Rationale |
|------|-----------------|-------|------------|-------------|-----------|
| Cover letter generation | Anthropic | Claude Sonnet 4.6 | 800 | 0.7 | Strong nuanced writing, authentic tone |
| Form answer generation | Anthropic | Claude Haiku 4.5 | 400 | 0.5 | Fast, cost-effective for short text |
| Job insight extraction | OpenAI | GPT-4o-mini | 600 | 0.3 | Good structured extraction, cheap |
| Required phrase extraction | OpenAI | GPT-4o-mini | 400 | 0.2 | Pattern matching, speed matters |
| Match explanation | Anthropic | Claude Haiku 4.5 | 300 | 0.5 | Natural language summaries |
| Resume parsing | Anthropic | Claude Haiku 4.5 | 500 | 0.2 | Structured extraction from text |
| Profile suggestions | Anthropic | Claude Haiku 4.5 | 400 | 0.5 | Compare resume vs questionnaire |

**Fallback logic**: if the primary provider returns a retryable error (after exhausting retries), the router sends the same request to the other provider. If both fail, the router returns `ErrUnavailable`.

```go
type TaskConfig struct {
    Task            string
    PrimaryProvider string
    Model           string
    MaxTokens       int
    Temperature     float64
    TimeoutSeconds  int
}

// Route selects a provider for a task.
// Returns primary provider first; caller uses Fallback() on failure.
func (r *Router) Route(task string) (Provider, TaskConfig, error)

// Fallback returns the alternative provider for a task.
func (r *Router) Fallback(task string) (Provider, TaskConfig, error)
```

---

## 6. AI Capabilities

### 6.1 GenerateCoverLetter

| Field | Value |
|-------|-------|
| **Input** | Job (title, company, description, requirements) + User (name, skills, experience) + Resume (content_text) |
| **Output** | 250-350 word professional cover letter (plain text) |
| **Template** | `cover_letter.tmpl` |
| **Called from** | Application service when creating a draft application |
| **Provider** | Anthropic Claude Sonnet 4.6 |
| **Max tokens** | 800 |
| **Caching** | Redis, key: `cl:{SHA-256(job_id + user_id + resume_id + attempt)}`, TTL 24h. First generation uses `attempt=0`. |
| **Regeneration** | `attempt` counter incremented (1, 2, ...), producing a different cache key hash and bypassing existing cache |

This is the highest-value AI feature. Cover letters are the primary reason users choose Apply over manual applications. Quality matters more than speed here — hence Claude Sonnet rather than Haiku.

### 6.2 GenerateFormAnswers

| Field | Value |
|-------|-------|
| **Input** | Common ATS questions (array of question strings) + User profile (skills, experience, preferences) |
| **Output** | `map[string]string` — question text → answer text |
| **Template** | `form_answer.tmpl` |
| **Called from** | Application service (v1.1, when browser extension submits form fields) |
| **Provider** | Anthropic Claude Haiku 4.5 |
| **Max tokens** | 400 |
| **Caching** | Redis, key: `fa:{SHA-256(questions_sorted + user_id)}`, TTL 24h |

Answers are typically 1-3 sentences each. Haiku is sufficient — these are factual responses (years of experience, visa status, availability), not creative writing.

### 6.3 ExtractJobInsights

| Field | Value |
|-------|-------|
| **Input** | Job description text (raw, from scrape) |
| **Output** | Structured insights: culture signals, team size hints, growth indicators, tech stack, remote policy |
| **Template** | `job_insight.tmpl` |
| **Called from** | On-demand via `POST /v1/jobs/{id}/insights` endpoint |
| **Provider** | OpenAI GPT-4o-mini |
| **Max tokens** | 600 |
| **Caching** | Redis, key: `ji:{SHA-256(job_id)}`, TTL 72h |

Runs asynchronously during ingestion. Insights are stored on the job record and displayed in the job detail view.

### 6.4 ExtractRequiredPhrases

| Field | Value |
|-------|-------|
| **Input** | Job description text |
| **Output** | Array of required skill/qualification phrases (e.g., `["5+ years Go", "AWS experience", "distributed systems"]`) |
| **Template** | `phrase_extract.tmpl` |
| **Called from** | Ingestion enricher (stage 1 of the 6-stage enrichment pipeline) |
| **Provider** | OpenAI GPT-4o-mini |
| **Max tokens** | 400 |
| **Caching** | Redis, key: `pe:{SHA-256(job_id)}`, TTL 72h |

Extracted phrases feed into the matching algorithm. They're also displayed as tags on the job card so users can quickly see what's required.

### 6.5 ParseResume

| Field | Value |
|-------|-------|
| **Input** | Resume text (extracted from PDF/DOCX by text extraction layer) |
| **Output** | `ResumeParseResult{Skills []string, ExperienceYears int, JobTitles []string, Education []string, Location string}` |
| **Template** | `resume_parse.tmpl` |
| **Called from** | Resume service after upload (async background task) |
| **Provider** | Anthropic Claude Haiku 4.5 |
| **Max tokens** | 500 |
| **Caching** | None — one-time cost per upload, result stored in Postgres |

This is a one-time operation per resume upload. The parsed result is persisted directly to the `resumes` table (`extracted_skills`, `extracted_experience_years`). No Redis caching needed. See section 8 for the full pipeline.

### 6.6 GenerateProfileSuggestions

| Field | Value |
|-------|-------|
| **Input** | Resume parse result + Onboarding questionnaire answers (target roles, experience level, listed skills) |
| **Output** | Array of `Suggestion{Type string, Description string, RecommendedAction string}` |
| **Template** | `profile_suggestion.tmpl` |
| **Called from** | Onboarding service (step 5: AI review) |
| **Provider** | Anthropic Claude Haiku 4.5 |
| **Max tokens** | 400 |
| **Caching** | Redis, key: `ps:{SHA-256(user_id + resume_id)}`, TTL 24h |

Suggestion types:

| Type | Example |
|------|---------|
| `missing_skill` | "Resume mentions Elasticsearch, Grafana, Laravel but you didn't list them as skills" |
| `experience_mismatch` | "15 years experience but you selected Senior — update to Staff?" |
| `additional_role` | "Customer service infrastructure experience — add Infrastructure Engineer to target roles?" |

Each suggestion is presented as a card with accept/reject actions. Accepting updates the user profile via `PUT /v1/users/me`.

### 6.7 GenerateMatchExplanation

| Field | Value |
|-------|-------|
| **Input** | User profile (skills, experience, preferences) + Job details (title, requirements, description) + Match score (0-100) |
| **Output** | Human-readable explanation text (2-4 sentences) |
| **Template** | `match_explanation.tmpl` (extracted to a file for consistency with other prompts, even though it's short) |
| **Called from** | Match endpoint (`GET /v1/jobs/{id}/match`) or on-demand from job detail |
| **Provider** | Anthropic Claude Haiku 4.5 |
| **Max tokens** | 300 |
| **Caching** | Redis, key: `me:{SHA-256(user_id + job_id + score)}`, TTL 24h |

Optional enhancement — the match list works fine with just the numeric score. This adds a "why" explanation. Generated on-demand (not precomputed) to save cost.

---

## 7. Prompt Templates

Templates are stored as Go `embed.FS` in `internal/ai/prompts/` and rendered at call time with `text/template`. This keeps prompts version-controlled and deployable without external dependencies.

### 7.1 cover_letter.tmpl

```
SYSTEM:
You are a professional cover letter writer. Write authentic, specific cover letters
that connect a candidate's real experience to the role requirements.

Rules:
- 250-350 words, 3-4 paragraphs
- Professional but genuine tone — no corporate buzzwords or clichés
- Reference specific skills and experience from the resume
- Mention the company name ({{.CompanyName}}) and role ({{.JobTitle}}) explicitly
- Connect candidate's background to role requirements naturally
- Close with enthusiasm, not desperation
- Never fabricate experience or skills not present in the resume

USER:
## Job Details
- Company: {{.CompanyName}}
- Role: {{.JobTitle}}
- Description: {{.JobDescription}}
- Requirements: {{.JobRequirements}}

## Candidate
- Name: {{.UserName}}
- Skills: {{.UserSkills}}
- Experience: {{.UserExperience}}

## Resume
{{.ResumeText}}

Write a cover letter for this candidate applying to this role.
```

### 7.2 resume_parse.tmpl

```
SYSTEM:
You are a resume parser. Extract structured data from resume text.
Return valid JSON only — no markdown, no explanation, no preamble.

Rules:
- Extract only what is clearly stated. Do not infer or guess.
- Skills: technology names, tools, frameworks, languages. No soft skills.
- Experience years: calculate from earliest work start date to present. If unclear, estimate conservatively.
- Job titles: list each distinct title held. Normalize casing.
- Education: degree type + field (e.g., "BS Computer Science"). Omit institution.
- Location: most recent city/country. If remote, say "Remote".
- Handle varied resume formats: chronological, functional, combination, academic.

Return format:
{
  "skills": ["Go", "PostgreSQL", "Docker", ...],
  "experience_years": 8,
  "job_titles": ["Senior Software Engineer", "Tech Lead", ...],
  "education": ["BS Computer Science", "MS Data Science"],
  "location": "Berlin, Germany"
}

USER:
Parse this resume and return the JSON structure described above.

## Resume Text
{{.ResumeText}}
```

### 7.3 profile_suggestion.tmpl

```
SYSTEM:
You are analyzing a candidate's profile for completeness. Compare their parsed resume
against their onboarding questionnaire answers and identify meaningful gaps.

Rules:
- Only flag significant gaps, not trivial ones
- Each suggestion must be actionable
- Return valid JSON array only

Return format:
[
  {
    "type": "missing_skill | experience_mismatch | additional_role",
    "description": "Human-readable description of the gap",
    "recommended_action": "What the user should do"
  }
]

USER:
## Parsed Resume
- Skills found: {{.ResumeSkills}}
- Experience years: {{.ExperienceYears}}
- Job titles: {{.JobTitles}}

## Questionnaire Answers
- Listed skills: {{.ListedSkills}}
- Selected experience level: {{.ExperienceLevel}}
- Target roles: {{.TargetRoles}}

Identify gaps between the resume and the questionnaire answers.
```

---

## 8. Resume AI Parsing Pipeline

Resume parsing is the most complex AI workflow. It spans upload, storage, async AI extraction, and progressive frontend updates.

### 8.1 Sequence Diagram

```mermaid
sequenceDiagram
    participant User
    participant Frontend
    participant API as Backend API
    participant R2 as Cloudflare R2
    participant DB as Postgres
    participant AI as AI Service (Haiku)

    User->>Frontend: Upload resume (PDF/DOCX)
    Frontend->>API: POST /v1/resumes (multipart)
    API->>R2: Store file
    API->>API: Extract text (PDF/DOCX → plain text)
    API->>DB: INSERT resume (content_text, parse_status='pending')
    API-->>Frontend: 201 Created {id, parse_status: "pending"}

    Note over API: Async goroutine starts

    API->>DB: UPDATE parse_status = 'parsing'
    API->>AI: ParseResume(content_text)
    AI->>AI: Claude Haiku processes resume_parse.tmpl
    AI-->>API: {skills, experience_years, job_titles, education, location}
    API->>DB: UPDATE extracted_skills, extracted_experience_years, parse_status = 'complete'

    loop Every 2 seconds until complete
        Frontend->>API: GET /v1/resumes/{id}/parse-status
        API->>DB: SELECT parse_status, extracted_skills, extracted_experience_years
        API-->>Frontend: {parse_status, partial results}
    end

    Frontend->>User: Show full resume card with skill tags
```

### 8.2 Parse Status Model

```
pending → parsing → complete
                  → failed
```

| Status | Meaning | Frontend Behavior |
|--------|---------|-------------------|
| `pending` | File uploaded, parsing not started | Show upload complete, waiting spinner |
| `parsing` | AI extraction in progress | Show progressive checklist |
| `complete` | Skills and experience extracted | Show full resume card with skill tags |
| `failed` | AI extraction failed | Show resume without skills, allow manual use |

### 8.3 Three-Stage Upload UX

**Stage 1 — File Upload**: Progress bar with percentage and estimated time. File streams to R2.

**Stage 2 — AI Parsing**: Progressive checklist appears:
- Name, email, location detected
- N years experience found
- N skills extracted
- Analyzing work history...

Frontend polls `GET /v1/resumes/{id}/parse-status` every 2 seconds until `complete` or `failed`.

**Stage 3 — Complete**: All checks marked done. Resume card displays extracted skill tags. "Continue" button activates.

### 8.4 Failure Handling

If AI parsing fails:
- **Transient errors** (429, 500, 503, timeout): retry up to 3 times with exponential backoff (same policy as Section 9.1). This uses the standard retry/fallback pipeline — if Anthropic fails, falls back to OpenAI for parsing.
- **Permanent errors** (400, malformed response): set `parse_status = 'failed'` immediately, no retry.
- Resume is still usable in either case — `content_text` is stored, user can proceed without extracted skills.
- User can trigger re-parse by re-uploading the same resume (new upload, new parse attempt).
- Log failure details to `audit_log` for debugging.

---

## 9. Retry and Fallback Strategy

This section fills a gap in the source architecture doc — retry/fallback behavior was stated ("falls back to the other provider if one fails") but not detailed.

### 9.1 Retry Policy

| Parameter | Value |
|-----------|-------|
| Max retries | 3 |
| Backoff | Exponential: 1s → 2s → 4s |
| Jitter | ± 500ms (avoid thundering herd) |
| Retry on | 429 (rate limit), 500 (server error), 503 (unavailable), network timeout |
| Do not retry on | 400 (bad request), 401 (auth error), 403 (forbidden) |

### 9.2 Circuit Breaker

Per-provider circuit breaker prevents cascading failures when a provider is having an outage.

| Parameter | Value |
|-----------|-------|
| Open after | 5 consecutive failures within 1 minute |
| Half-open after | 30 seconds |
| Close after | 2 consecutive successes in half-open state |
| When open | Immediately route to fallback provider (skip retries) |
| Both open | If both providers' circuits are open simultaneously, return `ErrUnavailable` immediately — no retries, no waiting. This is a total AI outage scenario; graceful degradation (Section 9.5) kicks in. |

**Per-task vs per-provider granularity**: The circuit breaker is per-provider, not per-task. This means a timeout on resume parsing (20s timeout) could trip the Anthropic circuit and affect cover letter generation, even though the cover letter endpoint (15s timeout) might succeed. This is a deliberate simplification for v1 — separate per-task circuit breakers would require 7 × 2 = 14 breaker instances and complicate monitoring. **v2 consideration**: if specific tasks consistently trip the provider circuit while others would succeed, introduce per-task circuit breakers (keyed by `{provider}:{task}`).

```mermaid
stateDiagram-v2
    [*] --> Closed
    Closed --> Open: 5 failures in 1 min
    Open --> HalfOpen: 30s elapsed
    HalfOpen --> Closed: 2 consecutive successes
    HalfOpen --> Open: any failure
```

### 9.3 Timeout Policy

Timeouts vary by task complexity. Longer generation tasks get more time.

| Task | Timeout | Rationale |
|------|---------|-----------|
| Cover letter generation | 15s | Longer output, higher quality model |
| Form answer generation | 10s | Shorter responses |
| Job insight extraction | 10s | Structured output |
| Required phrase extraction | 10s | Short structured output |
| Match explanation | 10s | Short text |
| Resume parsing | 20s | Potentially long documents |
| Profile suggestions | 10s | Moderate complexity |

On timeout: counts as a failure for retry and circuit breaker purposes.

### 9.4 Full Request Flow

```mermaid
flowchart TD
    A[AI Request] --> B{Cache hit?}
    B -->|Yes| C[Return cached response]
    B -->|No| D[Primary Provider]
    D --> E{Success?}
    E -->|Yes| F[Cache response + return]
    E -->|No| G{Retryable error?}
    G -->|No| H[Return error]
    G -->|Yes| I{Retries exhausted?}
    I -->|No| J[Wait with backoff] --> D
    I -->|Yes| K{Circuit open?}
    K -->|Already open| L[Fallback Provider]
    K -->|Now open| L
    L --> M{Success?}
    M -->|Yes| N[Cache response + return]
    M -->|No| O{Retries exhausted?}
    O -->|No| P[Wait with backoff] --> L
    O -->|Yes| Q[Return ErrUnavailable]
```

### 9.5 Graceful Degradation

Architecture principle #5 — Offline-safe AI: if every LLM provider is down, the application continues functioning with reduced capabilities.

| Feature | Degraded Behavior |
|---------|-------------------|
| Cover letter | Empty textarea with "AI unavailable — write your own" message |
| Form answers | Show empty form fields, user fills manually |
| Resume parsing | Resume stored and usable, `parse_status: 'failed'`, no extracted skills |
| Job insights | Job displayed without insight section |
| Required phrases | Job displayed without phrase tags |
| Match explanation | Show numeric score without text explanation |
| Profile suggestions | Skip onboarding step 5 entirely |

---

## 10. Cost Management

### 10.1 Token Budget

Conservative `max_tokens` settings per task prevent runaway costs from verbose model responses.

| Task | Max Tokens | Typical Output |
|------|-----------|----------------|
| Cover letter | 800 | ~350 words |
| Form answers | 400 | ~5 short answers |
| Job insights | 600 | ~10 structured fields |
| Phrase extraction | 400 | ~10-15 phrases |
| Resume parsing | 500 | ~JSON with 5 fields |
| Profile suggestions | 400 | ~3-5 suggestions |
| Match explanation | 300 | ~3 sentences |

### 10.2 Response Caching

Redis caches AI responses to avoid redundant LLM calls.

| Parameter | Value |
|-----------|-------|
| Key format | `{task_prefix}:{SHA-256(task-specific input)}` |
| Cover letter TTL | 24h |
| Extraction results TTL | 72h |
| Profile suggestions TTL | 24h |
| Match explanation TTL | 24h |
| Resume parsing | Not cached (stored directly in Postgres) |
| Cache hit rate target | ~30% for cover letters (same job applied by multiple users) |

**Regeneration**: when a user requests a new cover letter for the same job, the attempt count is appended to the cache key input, producing a different hash and bypassing the existing cache.

### 10.3 Usage Tracking

Every AI call is logged to the `audit_log` table for cost monitoring and debugging.

```sql
INSERT INTO audit_log (
    user_id, action, entity_type, entity_id,
    metadata  -- JSON: {provider, model, tokens_input, tokens_output, latency_ms, cost_estimate}
) VALUES ($1, 'ai_call', $2, $3, $4);
```

**Monitoring queries:**

```sql
-- Daily cost by provider
SELECT
    metadata->>'provider' AS provider,
    COUNT(*) AS calls,
    SUM((metadata->>'tokens_input')::int + (metadata->>'tokens_output')::int) AS total_tokens,
    SUM((metadata->>'cost_estimate')::numeric) AS total_cost
FROM audit_log
WHERE action = 'ai_call' AND created_at > NOW() - INTERVAL '1 day'
GROUP BY metadata->>'provider';
```

**Alerting**: if daily cost exceeds $5 (anomalous for 50-200 users), trigger an alert. This threshold is conservative — expected daily cost is under $1.

### 10.4 Cost Estimates

Based on current provider pricing, estimated for 50-200 active users:

| Task | Avg Tokens (in+out) | Cost per Call | Daily Calls (est.) | Daily Cost |
|------|---------------------|---------------|---------------------|------------|
| Cover letter | ~2000 | ~$0.018 | ~100 (50 users x 2) | $1.80 |
| Resume parse | ~1500 | ~$0.003 | ~5 | $0.015 |
| Job insights | ~800 | ~$0.0004 | ~200 | $0.08 |
| Phrase extraction | ~600 | ~$0.0003 | ~200 | $0.06 |
| Form answers | ~500 | ~$0.001 | ~50 | $0.05 |
| Match explanation | ~400 | ~$0.0008 | ~30 | $0.024 |
| Profile suggestions | ~600 | ~$0.001 | ~5 | $0.005 |
| **Daily total** | | | | **~$2.03** |
| **Monthly total** | | | | **~$25-50** |

> **Pricing note**: Cover letter cost uses Sonnet 4.6 pricing (~$3/$15 per MTok input/output). If costs exceed budget, switch cover letters to Haiku 4.5 (10x cheaper, ~10% quality reduction) or reduce `max_tokens` from 800 to 600. The task router makes this a config change, not a code change.

At this scale, AI costs are a rounding error (~$25/month). The caching layer exists for when usage scales — at 10x users, cache hits become meaningful cost savings.

---

## 11. Testing Strategy

### 11.1 Unit Tests

Mock the `Provider` interface to test AI service methods in isolation.

```go
type mockProvider struct {
    response *GenerateResponse
    err      error
}

func (m *mockProvider) GenerateText(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
    return m.response, m.err
}
```

Test each capability method: correct prompt construction, response parsing, error handling.

### 11.2 Prompt Tests

Golden file tests ensure prompt templates produce expected output for known inputs.

```go
func TestCoverLetterPrompt(t *testing.T) {
    input := CoverLetterInput{
        CompanyName: "Acme Corp",
        JobTitle:    "Senior Go Engineer",
        // ...
    }
    got := renderTemplate("cover_letter.tmpl", input)
    golden := readGoldenFile("testdata/cover_letter_prompt.golden")
    assert.Equal(t, golden, got)
}
```

Update golden files with `go test -update` flag when prompts intentionally change.

### 11.3 Response Parsing Tests

Verify structured extraction from sample AI responses — especially for resume parsing and job insights where the response must be valid JSON.

Test cases:
- Well-formed JSON response → correct parse
- JSON with extra fields → ignore extras, parse known fields
- Malformed JSON → return parse error, don't panic
- Empty response → return meaningful error

### 11.4 Fallback Tests

Simulate provider failures to verify routing behavior:
- Primary fails once → retry succeeds
- Primary fails 3x → fallback to secondary provider
- Both providers fail → return `ErrUnavailable`
- Circuit breaker opens → skip primary, go directly to fallback

### 11.5 Cache Tests

- Cache miss → call provider, store result
- Cache hit → return stored result, no provider call
- Regeneration → bypass cache, call provider, store with new key
- TTL expiry → cache miss on expired entry

### 11.6 Integration Tests

Optional live API tests, gated behind `AI_INTEGRATION_TEST=true` environment variable. Not run in CI — run manually during development or before release.

```bash
AI_INTEGRATION_TEST=true go test -count=1 -run TestIntegration ./internal/ai/...
```

---

## 12. Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `ANTHROPIC_API_KEY` | Yes | — | Claude API key |
| `OPENAI_API_KEY` | Yes | — | OpenAI API key |
| `AI_CACHE_TTL` | No | `24h` | Default Redis cache TTL |
| `AI_MAX_RETRIES` | No | `3` | Max retry count per provider |
| `AI_CIRCUIT_BREAKER_THRESHOLD` | No | `5` | Failures before circuit opens |
| `AI_CIRCUIT_BREAKER_COOLDOWN` | No | `30s` | Time before half-open |
| `AI_DAILY_COST_ALERT` | No | `5.0` | Dollar threshold for cost alert |

Both API keys are required at startup. If either is missing, the application logs a warning but starts — the missing provider's tasks will immediately fallback to the other provider.

---

## 13. Integration Points

```mermaid
graph LR
    subgraph "Callers"
        A[Application Service]
        B[Resume Service]
        C[Ingestion Enricher]
        D[User Service - Onboarding]
        E[Match Service]
    end

    subgraph "AI Service"
        F[ai.Service]
    end

    subgraph "Dependencies"
        G[Redis — response cache]
        H[audit_log — usage tracking]
        I[Anthropic API]
        J[OpenAI API]
    end

    A -->|GenerateCoverLetter, GenerateFormAnswers| F
    B -->|ParseResume| F
    C -->|ExtractJobInsights, ExtractRequiredPhrases| F
    D -->|GenerateProfileSuggestions| F
    E -->|GenerateMatchExplanation| F

    F --> G
    F --> H
    F --> I
    F --> J
```

**Initialization**: AI service is created during startup (step 5 in the boot sequence) and injected into domain services via functional options (`WithAIService(aiSvc)`).

---

## 14. Open Questions

| # | Question | Impact | Status |
|---|----------|--------|--------|
| 1 | Should extraction tasks (insights, phrases) run as part of ingestion or as a separate enrichment worker? | Ingestion latency vs. simplicity | Open |
| 2 | Do we need streaming for cover letter generation (SSE to frontend)? | UX vs. complexity | Open |
| 3 | Should we add a model version pinning strategy to avoid prompt regression on provider model updates? | Prompt stability | Open |
| 4 | Is per-user token quota needed at launch, or is daily cost alerting sufficient? | Cost control granularity | **Resolved**: Daily cost alerting ($5 threshold) is sufficient for v1 at 50-200 users. The daily application limit (2/day free) implicitly caps per-user AI usage. Per-user token quotas add complexity without meaningful cost savings at this scale. Revisit if any single user consistently triggers >10% of daily AI spend. |
| 5 | Should profile suggestions be regeneratable, or once per onboarding? | UX flexibility vs. cost | Open |
