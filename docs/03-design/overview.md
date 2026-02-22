# System Design Overview

**Status**: not started
**Last updated**: 2026-02-21

## Problem Statement

Build a compliant, human-in-the-loop job application assistant that automates discovery, matching, and form-filling while keeping users in full control of submissions.

## System Diagram

<!-- Mermaid diagram: how backend, frontend, extension, and external services connect -->

```mermaid
graph TB
    subgraph Client
        FE[Web App]
        EXT[Browser Extension]
    end

    subgraph Backend
        API[API Server]
        WRK[Worker]
        Q[Queue]
    end

    DB[(Database)]
    S3[Object Storage]
    ATS[ATS Platforms]
    LLM[LLM Provider]

    FE --> API
    EXT --> API
    API --> DB
    API --> Q
    Q --> WRK
    WRK --> ATS
    WRK --> LLM
    WRK --> DB
    API --> S3
```

## Components

<!-- High-level description of each component and its responsibility -->

## Constraints

- Compliance-first: only approved sources, respect robots.txt/terms
- Human-in-the-loop: no submission without explicit user approval
- Multi-tenant: free (2 apps/day) and paid (10 apps/day) tiers

## Cross-Cutting Concerns

<!-- Auth, observability, error handling, rate limiting -->

## Open Questions

> Tracked in [Discovery](../01-discovery/). Resolved via [Spikes](../01-discovery/spikes/) → [ADRs](../02-decisions/).
