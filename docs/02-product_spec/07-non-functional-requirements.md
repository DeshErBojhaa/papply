# 07 — Non-Functional Requirements

**Status**: Draft  
**Last Updated**: 2026-02-23

---

## 1. Performance Requirements

### 1.1 Response Time Targets

| Operation | Target | Notes |
| --------- | ------ | ----- |
| API endpoint (p95) | <200ms | Standard CRUD operations |
| Job feed query | <100ms | With Redis cache hit |
| Match computation (per pair) | ~50μs | Structured scoring |
| Match computation (batch) | ~12s | 200 users × 10K jobs |
| AI cover letter generation | 5-15s | Async with polling |
| Resume upload + parse | 10-30s | 3-stage pipeline |
| Page load (SSR) | <1.5s | Next.js App Router with streaming |

### 1.2 Throughput

| Metric | Target |
| ------ | ------ |
| Concurrent users | 50-200 |
| Requests/minute (peak) | 1,000 |
| AI generations/day | ~200 |
| Job ingestion/batch | ~5,000 jobs |

### 1.3 Caching Strategy

| Cache | TTL | Invalidation |
| ----- | --- | ----------- |
| Job feed (per-user) | 15 minutes | Profile update, new ingestion |
| AI responses | 24-72 hours | By input hash |
| Match scores | Until recomputed | Profile update, new ingestion |
| Rate limit counters | Sliding window | Automatic expiry |

### 1.4 Database Performance

- Connection pooling: pgx pool with concurrent load tuning
- Indexes: match_scores (user_id, score DESC), audit_log (user_id, created_at DESC), jobs (source, external_id)
- Storage estimate: ~1GB for match_scores at scale (2M rows × ~500 bytes)
- Query optimization: EXPLAIN ANALYZE on slow queries

## 2. Scalability

### 2.1 Current Scale Target

| Dimension | Target |
| --------- | ------ |
| Users | 50-2,000 |
| Jobs in database | 10,000-50,000 |
| Applications/day | 100-400 |
| Match score rows | Up to 2M (2,000 users × 10K active jobs) |

### 2.2 Scaling Strategy

- **Monolith-first**: Single Go binary serves API + workers. Do not extract services until proven bottleneck.
- **Vertical scaling**: Increase Fly.io VM size (backend) before horizontal scaling
- **Database**: Postgres handles this scale easily. Consider read replicas only above 2,000 users.
- **Redis**: Single instance sufficient at this scale
- **File storage**: Cloudflare R2 scales automatically

### 2.3 Future Scaling Considerations

- Extract background workers to separate process if CPU contention
- Add pgvector for semantic matching (when structured scoring isn't enough)
- Message queue (Redis Streams or NATS) if job volume exceeds cron capacity
- CDN for static assets if global user base grows

## 3. Reliability & Availability

### 3.1 Availability Target

- **Target**: 99.5% uptime (allows ~3.6 hours downtime/month)
- **Justification**: Small community product, not mission-critical

### 3.2 Graceful Degradation

| Component | Failure Mode | Behavior |
| --------- | ------------ | -------- |
| LLM Provider (Anthropic) | Timeout/5xx | Fallback to OpenAI |
| LLM Provider (both) | All providers down | Empty textarea, "AI unavailable" message |
| Redis | Connection failure | Rate limits fallback to in-memory sliding window (WARN log), cache miss to Postgres |
| Cloudflare R2 | Unavailable | Resume upload fails with retry message |
| Email (Resend) | Delivery failure | Queue retry, log error |
| PostgreSQL | Connection failure | 503 Service Unavailable |

### 3.3 Circuit Breaker (AI Providers)

- Open after: 5 consecutive failures
- Open duration: 30 seconds
- Half-open: probe with single request
- Close: after 2 consecutive successes

### 3.4 Retry Policy (AI Providers)

- Max retries: 3
- Backoff: Exponential (1s → 2s → 4s) with ±500ms jitter
- Retry on: 429, 500, 503, timeout
- Do NOT retry on: 400, 401, 403

### 3.5 Graceful Shutdown

- 8-phase shutdown sequence with timeouts
- Drain HTTP connections before stopping
- Complete in-flight background jobs

## 4. Security Requirements

### 4.1 Authentication

- NextAuth.js v5 with email magic link (primary)
- Optional OAuth: Google, GitHub
- No password storage
- Magic link expiry: 10 minutes
- Session tokens: JWT (managed by NextAuth.js)

### 4.2 Authorization

- All API endpoints (except /healthz, /readyz, auth endpoints) require authentication
- Non-onboarded users restricted to onboarding endpoints
- Users can only access their own data (user_id scoping on every query)
- No admin interface in v1

### 4.3 Data Security

- PII encrypted at rest (PostgreSQL encryption)
- TLS in transit (all connections)
- File integrity: SHA-256 hash on resume upload
- Cloudflare R2: private bucket, no public URLs (signed URLs for download)
- JSON endpoint body limit: 1MB
- Resume upload limit: 5MB

### 4.4 API Security

- CORS: configured for frontend origin only
- CSP headers on Next.js
- Rate limiting: per-user + per-IP (Redis-backed)
- Input sanitization on all endpoints
- SQL injection protection: pgx parameterized queries
- AI generation endpoint abuse prevention: regeneration requires valid workflow state (application ownership, draft status, prior generation); rejects fabricated jobIDs or freeform text to prevent LLM proxy abuse
- Request ID on every request for traceability

### 4.5 Middleware Stack Order

1. Recovery (panic handler)
2. Request ID generation
3. Logger (structured, slog)
4. Timeout (request deadline)
5. Body Limit (1MB JSON, 5MB multipart)
6. Security Headers (CORS, CSP)
7. Rate Limit (Redis-backed)
8. Auth (JWT validation)

## 5. Compliance & GDPR

### 5.1 User Rights

| Right | Implementation |
| ----- | -------------- |
| Right to access | GET /v1/users/me (profile), POST /v1/users/me/export (full data) |
| Right to rectification | PATCH /v1/users/me (edit profile) |
| Right to erasure | DELETE /v1/users/me (cascade delete) |
| Right to data portability | POST /v1/users/me/export (JSON format) |

### 5.2 Data Deletion Cascade

Order: R2 files → Redis keys → Postgres cascade → user row → audit log (anonymized, not deleted)

### 5.3 Data Retention

| Data | Retention |
| ---- | --------- |
| Active jobs | Indefinite while active |
| Expired jobs | Inactive after 90 days, deleted after 180 days |
| User data | Until account deletion |
| Audit logs | Retained indefinitely (anonymized on account deletion) |
| AI response cache | 24-72 hours TTL |

### 5.4 Source Compliance

- Source allowlisting: every source must be in allowlist before fetching
- robots.txt: respected before every fetch
- Audit trail: every source fetch logged
- No gray-area scraping

### 5.5 Consent

- Explicit consent at every submission step (human-in-the-loop)
- Terms of Service acceptance at sign-in
- Privacy Policy linked at sign-in

## 6. Observability

### 6.1 Logging

- Structured logging: Go stdlib slog
- Log fields: request_id, user_id, duration, status_code
- Log levels: DEBUG, INFO, WARN, ERROR
- Sensitive data: PII never logged in plaintext

### 6.2 Error Tracking

- Sentry integration: frontend + backend
- Error grouping by type and endpoint
- Alert on error rate spikes

### 6.3 Business Metrics

| Metric | Description |
| ------ | ----------- |
| Daily active users | Unique logins per day |
| Applications per day | Total submissions |
| AI generation count | Cover letters + resume parses |
| Ingestion success rate | Successful fetches / total attempts |
| Match computation time | p50, p95, p99 |
| Credit usage rate | Credits consumed / credits issued |

### 6.4 Health Checks

- `GET /healthz` — Liveness probe (always 200 if process is running)
- `GET /readyz` — Readiness probe (checks database, Redis, R2 connectivity)

## 7. Infrastructure

### 7.1 Deployment Architecture

```mermaid
graph TB
    subgraph "Vercel"
        NextJS[Next.js Frontend<br/>Edge CDN, SSR]
    end

    subgraph "Fly.io (Frankfurt)"
        GoAPI[Go API + Workers<br/>Single VM, 256MB]
    end

    subgraph "Data Stores"
        Postgres[(Neon Postgres<br/>Frankfurt, 0.5GB free)]
        Redis[(Upstash Redis<br/>10K cmds/day)]
        R2[Cloudflare R2<br/>10GB, zero egress]
    end

    subgraph "External Services"
        Anthropic[Anthropic API]
        OpenAI[OpenAI API]
        Resend[Resend Email]
    end

    NextJS -->|HTTPS| GoAPI
    GoAPI --> Postgres
    GoAPI --> Redis
    GoAPI --> R2
    GoAPI --> Anthropic
    GoAPI --> OpenAI
    GoAPI --> Resend
```

### 7.2 Cost Breakdown

| Resource | Provider | Tier | Cost |
| -------- | -------- | ---- | ---- |
| Go API VM | Fly.io | Free (256MB shared, Frankfurt) | $0* |
| Next.js frontend | Vercel | Free (Hobby, 100GB bandwidth, edge CDN) | $0** |
| PostgreSQL | Neon | Free (0.5GB, 190 compute hrs, Frankfurt) | $0 |
| Redis | Upstash | Free (256MB, 10K cmds/day) | $0 |
| R2 Storage | Cloudflare | Free (10GB, 0 egress) | $0 |
| Email | Resend | Free (3K/month, 100/day) | $0 |
| Anthropic API | Anthropic | Pay-per-token | ~$35/mo |
| OpenAI API | OpenAI | Pay-per-token | ~$10/mo |
| **Total** | | | **~$45/mo** |

\* Fly free tier may be legacy-only. Budget ~$5-10/mo if unavailable.
\*\* Vercel Hobby is non-commercial. Credit monetization likely requires Pro ($20/mo).

### 7.3 Environment Configuration

- All configuration via environment variables (no config files)
- No secrets in code or version control
- Required env vars: DATABASE_URL, REDIS_URL, R2_ENDPOINT, ANTHROPIC_API_KEY, OPENAI_API_KEY, RESEND_API_KEY, NEXTAUTH_SECRET
