# Product Specification — Apply

**Version**: 1.0  
**Date**: 2026-02-23  
**Status**: Draft  
**Source Documents**: [Architecture v2](../01-discovery/architecture-v2.md) · [UI Blueprints](mockup.html)

---

## Documents

| # | Document | Description |
| -- | ------- | ----------- |
| 1 | [Product Overview](01-product-overview.md) | Vision, goals, target audience, key decisions |
| 2 | [User Journeys](02-user-journeys.md) | End-to-end user flows with Mermaid diagrams |
| 3 | [Screen Inventory](03-screen-inventory.md) | All 22+ screens: layout, components, states |
| 4 | [Feature Specifications](04-feature-specifications.md) | Every feature with acceptance criteria and rules |
| 5 | [Data Models & API](05-data-models-and-api.md) | Database schema, API endpoints, contracts |
| 6 | [Business Rules & Constraints](06-business-rules-and-constraints.md) | All rules, limits, and validations aggregated |
| 7 | [Non-Functional Requirements](07-non-functional-requirements.md) | Performance, security, compliance, observability |
| 8 | [Phased Delivery](08-phased-delivery.md) | Implementation phases with scope and deliverables |

## Cross-References

- **Architecture**: [System Architecture v2](../01-discovery/architecture-v2.md)
- **UI Blueprints**: [Wireframes](mockup.html) (open in browser)
- **Design Docs**: [Backend Architecture](../03-design/backend/architecture.md) · [API Design](../03-design/backend/api.md) · [Matching Engine](../03-design/backend/matching.md) · [AI Integration](../03-design/backend/ai-integration.md)

## Architecture Divergences

This product specification intentionally diverges from `architecture-v2.md` in several places. These are deliberate improvements, not oversights:

| Area | Architecture v2 | Product Spec | Rationale |
| ---- | ---------------- | ----------- | --------- |
| HTTP methods | `PUT` for profile/resume/prefs | `PATCH` | Partial update semantics are correct for these endpoints |
| Column naming | `preferred_roles`, `remote_pref`, `source_job_id` | `target_roles`, `remote_preference`, `external_id` | Clearer, more self-descriptive names per project naming standards |
| Score type | `REAL` | `NUMERIC(4,3)` | Avoids floating-point precision issues |
| Pagination response | Nested `{ data, pagination }` | Flat `{ resource[], next_cursor, total_count }` | Simpler client-side handling |
| Notification defaults | `weekly_recap: true` | `weekly_recap: false` | Reduces email noise for new users |
| Max page size | Not specified | 50 | Prevents expensive queries |

When implementing, **this product spec takes precedence** over architecture-v2.md. The architecture doc remains useful for understanding intent and context.

## Open Questions

These items need resolution before implementation:

1. ~~**Credit system vs daily limits**~~: **Resolved.** Credits are the sole constraint. There is no daily application cap. Users spend credits (5 on signup, 1 per application) with no daily limit.
2. **Salary data**: ATS sources often include salary ranges. Should `jobs` table include `salary_min`, `salary_max`, `salary_currency` fields?
3. **`apply_url` field**: The browser extension (v1.1) needs the ATS application URL. Should this be captured during ingestion?

## Conventions

- Status: `draft` → `review` → `final`
- Mermaid diagrams for flows and state machines
- Each feature has acceptance criteria
- Business rules use MUST/SHOULD/MAY (RFC 2119)
- All numbers, thresholds, and limits are explicit — no assumptions
