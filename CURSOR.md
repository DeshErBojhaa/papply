# CURSOR.md — Persistent Memory

This file is Cursor AI's dynamic journal for the `apply` project.
Always loaded via `.cursor/rules/cursor-memory.mdc`.
Static context lives in scoped rule files — see `.cursor/rules/`.

## Current State

- **Branch**: `tamjid/design-audit`
- **Focus**: Product specification and design documentation
- **Mode**: Design Mode — output is documents, not code

## Active Decisions

- **Application statuses**: `draft` (in-progress) and `submitted` (sent). NOT "applied." "Not interested" = dismissed jobs (separate table).
- **Credit policy**: Credit CHECK (gating) at "Generate Coverletter" time. Users with 0 credits cannot generate a cover letter, but can browse jobs. Credit DEDUCTION at submit time. No daily cap.
- **CTA label**: Job Detail page CTA is "Generate Coverletter" (not "Start Application"). Button disabled when credits < 1.
- **Submit flow (v1)**: No in-app submission or "Application Submitted" confirmation page. User saves draft → redirected to My Applications → applies externally → clicks "Mark as Submitted" button on the draft card. Submit button deferred to browser extension (v2).
- **Saved Jobs**: Strictly v2. No "Save for Later" CTAs in v1 flows.
- **Auth paths**: All auth API endpoints use `/v1/auth/*` prefix.
- **Rate-limit fallback**: In-memory sliding window when Redis is unavailable (not fail-open).
- **Pagination**: Max page size is 50. All paginated responses include `total_count`.

## Lessons Learned

- Product spec audit revealed 6 cross-document inconsistencies. Always verify terminology across all 8+ spec files when changing a concept (e.g., status names ripple through data models, API contracts, UI labels, business rules, Mermaid diagrams, and mockups).

## Open Threads

---

## Memory Updates (THIS FILE)

This file is my persistent memory. Always update this file with new knowledge, insights, lessons learned, or context gained during our conversations — even if I don't explicitly ask you to. The only time you should NOT update it is if I explicitly tell you not to. Condense new information into the appropriate section, or create a new section if needed. Keep it organized and non-redundant.
