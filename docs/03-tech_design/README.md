# Design

System architecture and detailed design documents. Written after [discovery](../01-discovery/) is complete and key [decisions](../02-decisions/) are made.

## Documents

- [Overview](./overview.md) — System-level architecture, how all pieces connect
- [Backend](./backend/) — Service architecture, data model, API design
- [Frontend](./frontend/) — App architecture, browser extension design

## Backend

- [Architecture](./backend/architecture.md) — Service boundaries, layers, patterns
- [Data Model](./backend/data-model.md) — Schema, entities, relationships
- [API](./backend/api.md) — Endpoints, contracts, auth flow
- [Ingestion](./backend/ingestion.md) — Job ingestion pipeline, ATS connectors, enrichment
- [Matching](./backend/matching.md) — 7-signal scoring engine, weights, caching
- [AI Integration](./backend/ai-integration.md) — Multi-provider LLM layer, task routing, prompts

## Frontend

- [Architecture](./frontend/architecture.md) — App structure, state management, routing
- [Extension](./frontend/extension.md) — Browser extension, ATS detection, comms protocol
