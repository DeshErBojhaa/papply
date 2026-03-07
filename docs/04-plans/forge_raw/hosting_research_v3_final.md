# Free-Tier Backend Hosting Alternatives (Fly.io Replacement)

**Date**: 2026-03-07
**Status**: Final
**Context**: Fly.io no longer offers a free tier for new organizations. We need a replacement for deploying the Go backend during development.
**Review**: Produced by Claude, reviewed by Codex (3 rounds), validated and corrected.

---

## Why Fly.io Is Out

Fly.io discontinued free plans for new customers (October 2024). New organizations get only a 2-hour trial or 7 days of access (whichever comes first). Legacy customers on grandfathered Launch/Scale plans still have free allowances (3 shared-CPU VMs, 256MB each), but new signups cannot access this.

Source: [Fly.io Free Trial Docs](https://fly.io/docs/about/free-trial/), [Fly.io Pricing](https://fly.io/docs/about/pricing/)

---

## Requirements for Apply

| Requirement | Priority | Notes |
|---|---|---|
| Free tier (permanent) | Must | Dev mode, 1-50 users |
| Always-on compute | Must | Cron-based job ingestion runs 4x/day, digest workers |
| Docker support | Must | Existing multi-stage Dockerfile |
| EU/Frankfurt region | Should | Co-locate with Neon Postgres (Frankfurt) |
| No credit card | Should | Dev convenience |
| Easy setup (PaaS) | Should | Minimal ops overhead |
| Easy to migrate later | Must | Docker = portable to any container platform |
| Single binary deployment | Must | API + background workers in one process |
| Scheduled execution reliability | Should | Cron must survive restarts/deploys |

---

## Important: Scheduled Execution Reliability

**"Always-on" does not mean "jobs never miss."** Even on an always-on free tier, your service can restart during deploys, platform maintenance, or transient failures.

**Mitigations (apply regardless of hosting choice):**
1. **Idempotent jobs** -- use "last successful run" timestamps
2. **External trigger** -- GitHub Actions scheduled workflows, Upstash QStash, or cron-job.org
3. **Catch-up logic** -- on startup, check if any scheduled runs were missed
4. **Health-based monitoring** -- alert if the last ingestion run is older than expected

---

## Option 1: Northflank (Managed PaaS) -- RECOMMENDED

**Verdict: PRIMARY RECOMMENDATION -- truly always-on, best fit for Apply**

| Spec | Value |
|---|---|
| Free tier | Developer Sandbox, forever free |
| Compute | 0.1 vCPU, 256MB RAM per service |
| Services | 2 services |
| Cron jobs | 2 included (platform-native) |
| Build minutes | Verify in dashboard after signup |
| Persistent storage | 2GB |
| Databases | 1 addon (Redis or Postgres, 0.1vCPU, 256MB, 4GB disk) |
| Regions | Frankfurt (`europe-west-frankfurt`) confirmed |
| Always-on | **YES -- truly 24/7, no sleep, no scale-to-zero** |
| Go support | Docker, buildpacks |
| Credit card | Not required |

Source: [Northflank Pricing](https://northflank.com/pricing), [Northflank Regions](https://northflank.com/docs/v1/application/run/deploy-to-a-region)

**Pros:**
- **Truly always-on** -- no sleep, no idle timeout, no scale-to-zero. The key differentiator.
- 2 services -- can run API and worker separately if needed
- 2 platform-native cron jobs -- perfect for scheduled job ingestion
- Includes 1 database addon (could replace Upstash Redis for dev)
- Frankfurt region confirmed -- co-located with Neon Postgres
- No credit card required
- Docker and buildpack support
- Generous team member limits on free tier

**Cons:**
- 256MB RAM per service -- tighter than Koyeb's 512MB, but workable for Go (~50-100MB runtime)
- Build minutes may be limited (verify in dashboard after signup)
- Smaller community than Render/Railway

**Setup complexity: LOW-MEDIUM**

---

## Option 2: Koyeb (Managed PaaS) -- STRONG ALTERNATIVE

**Verdict: Best if you accept sleep behavior + external triggers**

| Spec | Value |
|---|---|
| Free tier | Forever free (credit card status unclear -- verify at signup) |
| Compute | 0.1 vCPU, 512MB RAM |
| Services | 1 web service |
| Custom domains | 5 included |
| Regions | Frankfurt (fra) available |
| Always-on | **NO -- forces scale-to-zero after 1 hour idle; cannot be disabled on free tier** |
| Wake time | ~200ms (Light Sleep) or 1-5s (Deep Sleep) |
| Go support | Docker, buildpacks |

Source: [Koyeb Pricing](https://www.koyeb.com/pricing), [Koyeb Scale-to-Zero](https://www.koyeb.com/docs/run-and-scale/scale-to-zero)

**Critical caveat: Koyeb Free Instance automatically scales to zero after 1 hour of no HTTP traffic. This cannot be disabled on the free tier.** In-process background workers and cron jobs will be killed when the service sleeps.

**Workable IF** you use external HTTP triggers (QStash, GitHub Actions) + Light Sleep (~200ms wake).

**Setup complexity: LOW** (service) + **MEDIUM** (external triggers)

---

## Option 3: Oracle Cloud + Coolify (Self-Hosted PaaS)

**Verdict: MOST POWERFUL, but most effort and risk**

| Spec | Value |
|---|---|
| Free tier | Always Free (never expires) |
| Compute | 4 OCPUs ARM (Ampere A1), 24GB RAM |
| Storage | 200GB block storage |
| Always-on | Yes (you manage uptime) |
| Credit card | REQUIRED |

Source: [Oracle Cloud Free Tier](https://www.oracle.com/cloud/free/), [Coolify](https://coolify.io/)

Massive free resources but requires credit card, self-management, and carries account termination risk. ~3 hour setup.

---

## Disqualified / Screened Out

| Platform | Reason |
|---|---|
| **Fly.io** | No free tier for new orgs (2-hour trial only) |
| **Render** | Sleeps after 15min, 30-60s cold start |
| **Railway** | $1/month credit insufficient for always-on |
| **Heroku** | Free tier discontinued (Nov 2022) |
| **Back4app** | Sleep behavior undocumented |
| **Clever Cloud** | No permanent free tier; trial credits only |
| **Adaptable.io** | Free tier sleeps on inactivity |
| **Deta / Deta Space** | Limited runtime; not general Docker |
| **fl0** | Shut down; no longer accepting new users |
| **Qoddi** | Free instances are static sites only |
| **Zeabur** | Credit-based ($5/month); burns with always-on |
| **DigitalOcean App Platform** | Free tier is static sites only |

---

## Comparison Matrix

| Criteria | Northflank | Koyeb | OCI + Coolify | Render | Railway |
|---|---|---|---|---|---|
| **Free forever** | Yes | Yes | Yes | Yes | Yes ($1/mo) |
| **Always-on** | **YES (24/7)** | NO (1h idle sleep) | Yes (self-managed) | NO (15min sleep) | Burns credits |
| **RAM** | 256MB | 512MB | 24GB | 512MB | Usage-based |
| **CPU** | 0.1 vCPU | 0.1 vCPU | 4 OCPU ARM | 0.1 CPU | Usage-based |
| **EU/Frankfurt** | Yes (confirmed) | Yes | Varies | Yes | Varies |
| **Credit card** | No | Unclear | YES | No | No (trial) |
| **Docker** | Yes | Yes | Yes | Yes | Yes |
| **Cron support** | 2 built-in | External trigger | Full control | Broken (sleep) | Yes |
| **Services** | 2 + 2 cron | 1 | Unlimited | 1 | Usage-based |
| **Wake time** | N/A (always on) | ~200ms Light Sleep | N/A | 30-60s | N/A |
| **Setup** | ~20 min | ~15 min + triggers | ~3 hours | ~15 min | ~15 min |
| **Portability** | High | High | Medium (ARM) | High | High |

---

## Recommendation

### Primary: Northflank
Truly always-on, Frankfurt confirmed, 2 services + 2 cron jobs, no credit card, Docker-native. 256MB RAM is tight but sufficient for Go.

### Alternative: Koyeb
512MB RAM, ~200ms Light Sleep wake, but requires external triggers for cron. Best for API-first workloads.

### Power Option: Oracle Cloud + Coolify
24GB RAM, 4 ARM cores. Full control but credit card + self-managed + termination risk.

---

## Sources (Official Documentation)

- [Northflank Pricing](https://northflank.com/pricing)
- [Northflank Regions](https://northflank.com/docs/v1/application/run/deploy-to-a-region)
- [Koyeb Pricing](https://www.koyeb.com/pricing)
- [Koyeb Scale-to-Zero](https://www.koyeb.com/docs/run-and-scale/scale-to-zero)
- [Koyeb Light Sleep](https://www.koyeb.com/blog/avoid-cold-starts-with-scale-to-zero-light-sleep)
- [Oracle Cloud Free Tier](https://www.oracle.com/cloud/free/)
- [Coolify](https://coolify.io/)
- [Render Free Docs](https://render.com/docs/free)
- [Railway Pricing](https://railway.com/pricing)
- [Fly.io Free Trial](https://fly.io/docs/about/free-trial/)
- [Back4app Container Pricing](https://www.back4app.com/pricing/container-as-a-service)
