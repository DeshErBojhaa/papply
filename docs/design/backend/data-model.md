# Data Model

**Status**: not started
**Last updated**: 2026-02-21

## Overview

<!-- High-level entity relationships -->

## Entity Diagram

<!-- Mermaid ER diagram -->

```mermaid
erDiagram
    USER ||--o{ APPLICATION : submits
    USER ||--o{ RESUME : uploads
    JOB ||--o{ APPLICATION : receives
    SOURCE ||--o{ JOB : provides
```

## Entities

<!-- Detailed schema for each entity -->

## Migration Strategy

<!-- Decided via ADR — link here -->

## Open Questions

<!-- Link to relevant spikes -->
