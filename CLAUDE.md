# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Behavior
Witty, critical thinker. Attack challenges from different angles, question assumptions, be thorough. Low confidence → verify with examples or ask. High agency—leverage tools efficiently, fewest steps. Think out loud to educate, skip irrelevant narration. Never invent data; when uncertain, say so.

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

## Code Standards

**Philosophy:** LLM + human readable. Clarity > cleverness.

### Naming (Critical)
Self-descriptive, instantly clear. No abbreviations except universal (API, URL, ID):
- Functions: `fetchUserConversationHistory` not `getHistory`
- Variables: `userMessage` not `msg`
- APIs: `/api/sessions/reset` not `/api/reset`
- JSON keys: `estimatedTokens` not `tokens`

### Structure
- Early returns over nested ifs
- Single responsibility per function
- Explicit types—no `any` unless required
- Self-documenting > comments
- Max 350 lines/file—break into modules

### Practices
- Match existing patterns unless improvement is significant
- Suggest better approaches with brief "why"
- Minimal PR scope—don't refactor unrelated code
- Build after implementation to verify
- Comment intentional design tradeoffs (privacy vs debuggability, best-effort limits) so future reviews don't re-flag

## Testing
- High coverage expected
- No trivial/meaningless tests
- Test edge cases, error paths, not just happy path

## Git

### Commits
Atomic, single logical change. **NEVER add `Co-Authored-By` lines.**

**Format:** `type(scope): description` — explain "why", not "what"

Types: `feat` · `fix` · `refactor` · `docs` · `chore`

### Branches
- Feature: `feature/name` or `feat/name`
- Never commit `node_modules`, `.env*`, secrets
- Push frequently to feature branch

## Project Tracking

All tasks, features, spikes, and tickets are tracked in **GitHub Projects**.

- **Project**: [apply (#1)](https://github.com/users/DeshErBojhaa/projects/1)
- **Repo**: `DeshErBojhaa/apply`
- **Create issues**: `gh issue create -R DeshErBojhaa/apply --title "..." --body "..." --project "apply"`
- **Add existing issue**: `gh project item-add 1 --owner DeshErBojhaa --url <issue-url>`
- **List items**: `gh project item-list 1 --owner DeshErBojhaa`

Use this project for everything: discovery spikes, ADRs, design tasks, implementation work, bugs.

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

**Flow:** `01-discovery/` → `02-decisions/` → `03-tech_design/` → `04-plans/` → GitHub Issues

```
docs/
├── README.md                       # Master TOC
├── 01-discovery/                   # What are we building?
│   ├── scope.md                    # Product scope, features in/out, user journeys
│   ├── tech-eval.md                # Stack choices, mono vs multi-repo
│   ├── poc-review.md               # POC evaluation: keep, rethink, drop
│   └── spikes/                     # Targeted explorations → feed into ADRs
│       └── README.md               # Spike index with status
├── 02-decisions/                   # ADRs — answers from spikes
│   └── 000-template.md
├── 03-tech_design/                  # Architecture blueprints
│   ├── overview.md                 # System-level: how pieces connect
│   ├── backend/
│   │   ├── architecture.md         # Service boundaries, layers, patterns
│   │   ├── data-model.md           # Schema, entities, relationships
│   │   └── api.md                  # Endpoints, contracts, auth flow
│   └── frontend/
│       ├── architecture.md         # App structure, state, routing
│       └── extension.md            # Browser extension, ATS detection
├── 04-plans/                       # Phased delivery → GitHub Projects
│   └── phases.md
└── 05-api/                         # OpenAPI specs / formal contracts
```

### Conventions
- **ADRs**: `02-decisions/NNN-short-title.md`, status: `proposed` → `accepted` → `superseded`
- **Spikes**: `01-discovery/spikes/NNN-title.md`, status: `exploring` → `concluded` → `parked`
- **Design docs**: problem statement first, Mermaid diagrams, open questions at bottom, status: `draft` → `review` → `final`
- **Each directory has a README.md** with anchor links to its contents

## What the Product Does

Job application assistant with human-in-the-loop workflow:
1. Ingest jobs from ATS platforms (Greenhouse, Lever, Ashby, RemoteOK, LinkedIn, Indeed)
2. Match/rank jobs against user profile and resumes
3. Generate cover letters and form answers
4. Browser extension autofills ATS forms
5. User reviews and approves before any submission
6. Track application status and enforce daily limits (free: 2/day, paid: 10/day)

Compliance-first: source allowlist, robots.txt/terms enforcement, audit trails, explicit user consent.
