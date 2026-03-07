# Context Brief

## Task
Create a detailed implementation plan for Phase 2 (Authentication & Session Management) of the Apply project.

## Mode
direct: plan

## Context Sources
- Phase 1 plan (format reference): `docs/04-plans/phase-1-foundation.md`
- Phased delivery overview: `docs/02-product_spec/08-phased-delivery.md`
- Screen specs (S01-S03): `docs/02-product_spec/03-screen-inventory.md`
- Feature specs (F01): `docs/02-product_spec/04-feature-specifications.md`
- Data model (users table): `docs/03-tech_design/backend/data-model.md`
- API design (auth endpoints): `docs/03-tech_design/backend/api.md`
- Backend architecture: `docs/03-tech_design/backend/architecture.md`
- Frontend architecture: `docs/03-tech_design/frontend/architecture.md`
- System overview: `docs/03-tech_design/overview.md`
- Business rules: `docs/02-product_spec/06-business-rules-and-constraints.md`

## Target
`docs/04-plans/phase-2-auth.md`

## Requirements
- Break down into sub-phases with clear steps
- Each step should be clearly understandable and easy to implement
- Include required context/summary for reviewer understanding
- Follow Phase 1 plan format (checkboxes, code examples, design notes)
- Cover: NextAuth setup, auth pages, JWT middleware, user store/service, frontend integration, testing

## Acceptance Criteria
- Plan covers all Phase 2 scope from phased delivery doc
- Steps are ordered by dependency
- Each step has enough detail for an AI agent or developer to implement without ambiguity
- Business rules AUTH-01 through AUTH-07 are addressed
- Testing strategy covers backend + frontend
