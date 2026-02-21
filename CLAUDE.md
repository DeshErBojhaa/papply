# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Status

This repo contains an **active POC** for an AI-powered job application assistant. A developer is building and iterating on features in the existing code. **Do not refactor or rewrite POC code** unless explicitly asked.

In parallel, we are **designing the production architecture** from scratch. Architecture work lives in `docs/`. The POC code is a reference — it demonstrates intent and proves feasibility, but the final implementation may differ significantly.

## Two Modes of Work

### Design Mode (primary right now)
- Write and refine architecture docs in `docs/`
- Evaluate POC code to understand what works, what doesn't
- Produce ADRs, API specs, data model designs, sequence diagrams
- Create phased implementation plans
- **Output: documents, not code**

### POC Mode (ongoing by another developer)
- Existing code in `cmd/` and `internal/` is POC work
- Don't block or conflict with POC changes
- POC is a valid reference for understanding the domain

## Build & Test (POC)

```bash
make build          # Build all packages
make test           # Run all tests (-count=1 -shuffle=on)
make lint           # Run golangci-lint v2
make ci             # lint + test + build

# Single test
go test -count=1 -run TestFunctionName ./internal/package/...

# Skip DB tests (require Docker/testcontainers)
go test -count=1 -shuffle=on -short $(go list ./... | grep -v /internal/db)
```

## POC Architecture (Reference)

The current POC has two binaries (`cmd/api` HTTP server, `cmd/worker` ingestion) sharing a Postgres-backed data layer. Key patterns to evaluate during design:

- **Layered services**: `httpapi` → `{domain}/service` → `db/Store` → raw SQL
- **Functional options** for dependency injection (`WithStore`, `WithServices`)
- **Inline migrations** in `db.Migrate()` (CREATE TABLE IF NOT EXISTS)
- **Source connectors** in `internal/sources/{remoteok,greenhouse,lever,ashby,linkedin,indeed}` implementing `ingest.Source` interface
- **Compliance gate**: source allowlist via `compliance.Service` before fetching
- **Config**: env vars only via `config.Load()`
- **IDs**: 32-char random hex, **DB**: Postgres + pgx, **HTTP**: stdlib ServeMux with Go 1.22+ routing

## Docs Structure

```
docs/
├── decisions/        # Architecture Decision Records (ADRs)
│   └── 000-template.md
├── design/           # System design documents
│   └── overview.md   # High-level architecture (to be written)
├── api/              # API contracts and specs
├── data-model/       # Schema design and entity relationships
└── plans/            # Phased implementation plans
```

### ADR Convention
- File: `docs/decisions/NNN-short-title.md`
- Numbered sequentially (001, 002, ...)
- Status: `proposed` → `accepted` → `superseded`
- Each ADR captures: context, decision, consequences, alternatives considered

### Design Doc Convention
- Start with problem statement and constraints
- Include diagrams (Mermaid in markdown)
- List open questions at the bottom
- Mark status: `draft` → `review` → `final`

## What the Product Does

Job application assistant with human-in-the-loop workflow:
1. Ingest jobs from ATS platforms (Greenhouse, Lever, Ashby, RemoteOK, LinkedIn, Indeed)
2. Match/rank jobs against user profile and resumes
3. Generate cover letters and form answers
4. Browser extension autofills ATS forms
5. User reviews and approves before any submission
6. Track application status and enforce daily limits (free: 2/day, paid: 10/day)

Compliance-first: source allowlist, robots.txt/terms enforcement, audit trails, explicit user consent.
