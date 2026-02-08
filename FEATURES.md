# Job Application Assistant - Feature Set

## Goal

Provide compliant, human-in-the-loop job discovery and application assistance for remote-first roles.

## Core Features

- User onboarding with region, preferred roles/titles, and remote preference.
- Profile and skills inventory used for matching and form answers.
- Resume management with up to 3 resumes per user and role-focused tags.
- Job discovery from compliant sources and user-provided URLs.
- Job parsing and normalization (title, location, seniority, skills, remote type).
- Job insight extraction to highlight key requirements and skill gaps.
- Relevance scoring to rank jobs against user profile and resumes.
- AI-generated cover letters per job with edit-before-submit.
- Form answer drafting for common ATS questions.
- Human-in-the-loop review and approval before any submission.
- Browser extension autofill for ATS forms and resume upload.
- Intelligent field detection and mapping for diverse form layouts.
- Preview mode before any form fill or submission.
- Application tracking with statuses, notes, and reminders.
- Duplicate detection across sources and user submissions.
- Notifications for new matches and review-ready applications.
- Audit logs for compliance and user actions.

## Compliance-First Sourcing

- Prefer official APIs, partner feeds, or sources that permit indexing.
- Honor robots.txt and site terms for crawling and automation.
- Rate limiting and per-source access policies.

## ATS and Job Boards (Initial Targets)

- LinkedIn
- Indeed
- RemoteOK
- Greenhouse
- Lever
- Ashby

## Usage Limits

- Free tier: 2 applications per day.
- Paid tier: 10 applications per day.

## Security and Privacy

- PII encryption at rest and in transit.
- User consent and data export/delete controls.
- Storage separation for resumes and generated documents.
- Optional local-only storage for extension profile data.
