# MVP Scope Checklist

## Core Product

- User onboarding with region, roles, and remote preference.
- Upload and manage up to 3 resumes.
- Job feed from approved sources.
- Job detail view with key requirements extracted.
- Relevance scoring and ranking.
- Generate cover letter per job.
- Ensure cover letters read as human-written with natural tone, specificity, and minimal templating.
- Draft form answers for common ATS questions.
- Detect and surface required phrases or keywords from job postings and application instructions.
- Require user confirmation when inserting required phrases into emails or cover letters.
- Human-in-the-loop review and approval.
- Browser extension to autofill ATS fields and upload resume.
- Application tracking and basic statuses.
- Free tier daily limit: 2 applications.
- Paid tier daily limit: 10 applications.

## Compliance

- Source allowlist and robots/terms enforcement.
- Rate limiting per source and per user.
- Audit logging for fetches and submissions.

## Security

- Auth and access control.
- PII encryption at rest and in transit.
- Secure document storage.

## Observability

- Basic metrics for ingestion and submission success rates.
- Error logging for extension and backend flows.

## Out of Scope (MVP)

- Fully automated submission without review.
- Advanced analytics dashboards.
- Interview prep features.
- Multi-language support.
