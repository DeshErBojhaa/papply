# Infrastructure Evaluation

> Consolidated from evaluations by **Claude**, **Gemini**, and **ChatGPT**.
> Sources are tagged as **[Claude]**, **[Gemini]**, **[ChatGPT]**.

---

## 1. Go Backend (API + Workers)


|                       | **Fly.io**               | **Railway**                  | **Render**                  | **Koyeb**                |
| --------------------- | ------------------------ | ---------------------------- | --------------------------- | ------------------------ |
| **Free Tier**         | 3 shared VMs, 256MB each | $5 credit/mo                 | Spin-down after 15min       | 1 web service, 512MB RAM |
| **Frankfurt**         | Yes                      | No (US only on free)         | Paid tier only              | Yes                      |
| **Always-on**         | Yes                      | Yes (until credits run out)  | No — cold starts ~30s       | Yes                      |
| **Fits cron workers** | Yes                      | ~2 weeks before credits burn | No — asleep when crons fire | Yes                      |
| **Suggested by**      | Claude, Gemini, ChatGPT  | Claude (rejected)            | Claude, ChatGPT (rejected)  | Gemini (as alternative)  |


**Winner: Fly.io** — All three agents agree. Go's low memory footprint fits 256MB. Frankfurt region = low latency for EU users.

**Caveats:**

- **[ChatGPT]** Fly's free allowances (3x 256MB VMs) are **legacy-only** — new orgs may not get $0 compute. Budget for some spend.
- **[ChatGPT]** Run one "worker leader" instance with a distributed lock (Postgres advisory lock or Redis) to prevent duplicate cron runs across instances.
- **[Gemini]** Koyeb's 512MB gives more breathing room for background workers — worth considering if Fly free tier is unavailable.

---

## 2. Next.js Frontend (SSR + NextAuth)


|                                  | **Vercel**                            | **Fly.io**             | **Cloudflare Pages**                           |
| -------------------------------- | ------------------------------------- | ---------------------- | ---------------------------------------------- |
| **Free Tier**                    | 100GB bandwidth, serverless, edge CDN | Uses a VM slot (256MB) | Unlimited bandwidth, 500 builds/mo             |
| **Next.js support**              | Native (same company)                 | Docker container       | Partial — `@cloudflare/next-on-pages`          |
| **ISR / image opt / edge cache** | Built-in                              | Manual setup           | Limited                                        |
| **Preview deploys**              | Automatic on PRs                      | Manual                 | Yes                                            |
| **App Router compat**            | Full                                  | Full                   | Rough — middleware, server actions have issues |
| **Suggested by**                 | Claude, Gemini                        | ChatGPT (as option)    | ChatGPT (as option)                            |


**Winner: Vercel** — Claude and Gemini strongly recommend. Frees up a Fly VM slot, gives best-in-class Next.js hosting.

**Caveats:**

- **[ChatGPT]** Vercel Hobby plan is **non-commercial / personal-use only**. Credit monetization likely pushes you to Pro ($20/mo). This is a real concern.
- **[Claude]** Only cost vs Fly is CORS config between `your-app.vercel.app` and Fly API — already handled in middleware.
- **[Gemini]** Slight network latency (ms) between Vercel and Fly backend — negligible for a job tracker.

---

## 3. PostgreSQL


|                        | **Neon**                          | **Fly Postgres**      | **Supabase**               | **Render Postgres**    |
| ---------------------- | --------------------------------- | --------------------- | -------------------------- | ---------------------- |
| **Free Tier**          | 0.5GB storage, 190 compute hrs/mo | 256MB RAM, 1GB disk   | 500MB storage, 2 core      | Expires after 30 days  |
| **Managed**            | Fully (backups, PITR, branching)  | No — self-managed     | Fully                      | N/A                    |
| **Frankfurt**          | Yes                               | Yes (co-located)      | Yes                        | —                      |
| **Scale-to-zero**      | Yes                               | No                    | No                         | —                      |
| **Connection pooling** | Built-in                          | No PgBouncer included | Built-in                   | —                      |
| **Inactivity pause**   | No                                | No                    | **Yes — 7 days**           | **Expires in 30 days** |
| **Suggested by**       | Claude, Gemini, ChatGPT           | Claude (rejected)     | Claude, ChatGPT (rejected) | ChatGPT (rejected)     |


**Winner: Neon** — Unanimous. Managed backups, PITR, DB branching, scale-to-zero, connection pooling. No operational burden.

**Caveats:**

- **[ChatGPT]** 0.5GB fills fast if you store full job descriptions. **Fix:** store descriptions in R2, keep only searchable metadata in Postgres.
- **[ChatGPT]** Fly Postgres is marked **"Unsupported"** by Fly — it's just another Fly app + volumes, not a managed service.
- **[Claude]** Supabase's 7-day inactivity pause is a dealbreaker with scheduled cron workers writing to DB.

---

## 4. Redis / Cache / Queue


|                  | **Upstash**                                    | **Fly Redis**               | **Self-hosted (Dragonfly/KeyDB)** |
| ---------------- | ---------------------------------------------- | --------------------------- | --------------------------------- |
| **Free Tier**    | 256MB, 10K cmds/day                            | Same Upstash under the hood | Uses a Fly VM slot                |
| **Serverless**   | Yes — pay per command                          | Yes (via Upstash)           | No — self-managed                 |
| **Use cases**    | Rate limiting, AI cache, credit checks, queues | Same                        | Same                              |
| **Suggested by** | Claude, Gemini, ChatGPT                        | Claude (minor alternative)  | Claude (rejected)                 |


**Winner: Upstash** — Unanimous. Serverless model matches bursty usage perfectly.

**Capacity:** 50 users x 20 API calls x 2 Redis ops = ~2K cmds + ~1-2K cron = well within 10K/day. **[Claude]**

**Caveats:**

- **[ChatGPT]** Rate limiting burns commands fast. Use local in-memory limits for unauthenticated traffic; reserve Redis for authenticated/user-level enforcement.

---

## 5. Email (Magic Links + Transactional)


|                          | **Resend**                               | **Postmark**             | **Amazon SES**                              |
| ------------------------ | ---------------------------------------- | ------------------------ | ------------------------------------------- |
| **Free Tier**            | 3K emails/mo, 100/day                    | 100 emails/mo            | ~$0.10 per 1K emails                        |
| **DX**                   | React templates (react-email), great SDK | Excellent deliverability | Complex (domain verification, sandbox, IAM) |
| **NextAuth integration** | First-class                              | Manual                   | Manual                                      |
| **Upgrade path**         | $20/mo for 50K                           | ~$15/mo                  | Pay-as-you-go                               |
| **Suggested by**         | Claude, Gemini, ChatGPT                  | Claude (rejected)        | Claude (rejected)                           |


**Winner: Resend** — Unanimous. Clean API, NextAuth integration, sufficient free tier.

**Capacity:** 50 users x 1 digest = 50/day + magic links + alerts = under 100/day. Gets tight at 100+ users. **[Claude, ChatGPT]**

---

## 6. File Storage (Resumes + Generated Docs)


|                   | **Cloudflare R2**          | **AWS S3**             | **Backblaze B2**  |
| ----------------- | -------------------------- | ---------------------- | ----------------- |
| **Free Tier**     | 10GB, 10M Class B req/mo   | 5GB for 12 months only | 10GB              |
| **Egress fees**   | **Zero**                   | Yes — adds up          | Yes               |
| **S3-compatible** | Yes                        | Native                 | Yes               |
| **Capacity**      | ~50K resumes at 200KB each | ~25K resumes           | ~50K resumes      |
| **Suggested by**  | Claude, Gemini, ChatGPT    | Claude (rejected)      | Claude (rejected) |


**Winner: Cloudflare R2** — Unanimous. Zero egress is the killer feature. No reason to pick anything else.

---

## Summary: Recommended Stack


| Component        | Service                | Free Tier                      | Est. Cost/mo |
| ---------------- | ---------------------- | ------------------------------ | ------------ |
| Go Backend       | **Fly.io** (Frankfurt) | 3 shared VMs, 256MB each       | $0*          |
| Next.js Frontend | **Vercel**             | 100GB bandwidth, edge CDN      | $0**         |
| PostgreSQL       | **Neon** (Frankfurt)   | 0.5GB storage, 190 compute hrs | $0           |
| Redis            | **Upstash**            | 256MB, 10K cmds/day            | $0           |
| File Storage     | **Cloudflare R2**      | 10GB, zero egress              | $0           |
| Email            | **Resend**             | 3K emails/mo, 100/day          | $0           |
| Error Tracking   | **Sentry**             | 5K events/mo                   | $0           |
| LLM APIs         | Anthropic + OpenAI     | Pay-as-you-go                  | ~$45         |
|                  |                        | **Total**                      | **~$45/mo**  |


 Fly free tier may be legacy-only. Budget ~$5-10/mo if starting fresh.
 Vercel Hobby is non-commercial. May need Pro ($20/mo) if monetizing.

---

## Scaling Breakpoints


| Trigger                     | Component | Mitigation                                               |
| --------------------------- | --------- | -------------------------------------------------------- |
| Job descriptions fill 0.5GB | Neon      | Store full descriptions in R2, metadata-only in Postgres |
| 100+ daily active users     | Resend    | Upgrade to paid ($20/mo for 50K emails)                  |
| Fly free tier unavailable   | Fly.io    | Budget ~$5-10/mo or evaluate Koyeb (512MB free)          |
| Commercial use detected     | Vercel    | Upgrade to Pro ($20/mo) or move frontend to Fly          |
| Redis commands > 10K/day    | Upstash   | Add in-memory rate limiting, upgrade Upstash ($10/mo)    |


---

## Deployment Checklist


| Concern          | Approach                                                             |
| ---------------- | -------------------------------------------------------------------- |
| Environments     | dev (local), staging, prod                                           |
| CI/CD            | GitHub Actions deploy on push to main                                |
| Secrets          | Platform-native (Fly secrets, Vercel env vars, CF env vars)          |
| DB migrations    | `golang-migrate` in CI before rolling backend deploy                 |
| Release strategy | Rolling deploy; keep DB backward-compatible                          |
| Backups          | Neon handles automatically (point-in-time recovery)                  |
| Cron safety      | Distributed lock (Postgres advisory lock or Redis) — one worker only |


