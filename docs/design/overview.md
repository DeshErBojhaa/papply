# System Design Overview

**Status**: draft
**Last updated**: 2026-02-21

## Problem Statement

Build a compliant, human-in-the-loop job application assistant that automates discovery, matching, and form-filling while keeping users in full control of submissions.

## Constraints

- Compliance-first: only approved sources, respect robots.txt/terms
- Human-in-the-loop: no submission without explicit user approval
- Multi-tenant: free (2 apps/day) and paid (10 apps/day) tiers

## Open Questions

> These need to be resolved through design spikes and ADRs.

- [ ] Monolith vs service boundaries — what splits are worth it from day one?
- [ ] Migration strategy — framework (goose, atlas) vs inline SQL?
- [ ] Queue/scheduling — Redis-backed, Postgres-backed (pgq/LISTEN), or external (SQS)?
- [ ] Auth approach — sessions, JWT, OAuth2 providers?
- [ ] How much of the POC DB schema is worth keeping?
- [ ] API style — REST, GraphQL, or hybrid?
- [ ] Browser extension architecture — communication protocol with backend
- [ ] AI/LLM integration for cover letter generation — which model, how to manage prompts?
- [ ] Object storage strategy — S3, GCS, or local filesystem for dev?
- [ ] Observability stack — structured logging, metrics, tracing choices
- [ ] Testing strategy — unit/integration/e2e boundaries, test DB approach
