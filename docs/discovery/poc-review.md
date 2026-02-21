# POC Review

**Status**: not started

## Overview

Evaluate the existing POC (`cmd/` and `internal/`) to understand what works, what doesn't, and what to carry forward into the production build.

## POC Architecture Summary

Two binaries (`cmd/api` HTTP server, `cmd/worker` ingestion) sharing a Postgres-backed data layer.

- **Layered services**: `httpapi` → `{domain}/service` → `db/Store` → raw SQL
- **Functional options** for dependency injection (`WithStore`, `WithServices`)
- **Inline migrations** in `db.Migrate()` (CREATE TABLE IF NOT EXISTS)
- **Source connectors** implementing `ingest.Source` interface
- **Compliance gate**: source allowlist via `compliance.Service`
- **Config**: env vars only via `config.Load()`
- **IDs**: 32-char random hex, **DB**: Postgres + pgx, **HTTP**: stdlib ServeMux (Go 1.22+)

## What Works Well

<!-- Patterns, approaches, code worth keeping -->

## What Needs Rethinking

<!-- Pain points, limitations, tech debt -->

## Carry Forward

<!-- Specific code, patterns, or schemas to reuse -->

## Drop

<!-- What to leave behind and why -->
