# Data Model Outline

## Users

- id
- email
- password_hash
- plan_tier (free, paid)
- region
- preferred_roles (array)
- remote_only (bool)
- created_at
- updated_at

## Profiles

- id
- user_id
- full_name
- headline
- skills (array)
- years_experience
- education (json)
- portfolio_links (array)
- created_at
- updated_at

## Resumes

- id
- user_id
- label
- focus_role
- file_url
- file_hash
- is_primary
- created_at
- updated_at

## Jobs

- id
- source (linkedin, indeed, remoteok, greenhouse, lever, ashby)
- source_job_id
- url
- title
- company
- location
- remote_type (remote, hybrid, onsite)
- seniority
- description_text
- requirements (array)
- posted_at
- created_at
- updated_at

## JobMatches

- id
- user_id
- job_id
- score
- matched_resume_id
- reasons (array)
- created_at

## Applications

- id
- user_id
- job_id
- resume_id
- status (draft, ready_for_review, approved, submitted, rejected, withdrawn)
- cover_letter_url
- form_answers (json)
- submitted_at
- created_at
- updated_at

## ApplicationEvents

- id
- application_id
- event_type (created, reviewed, approved, autofill_started, submitted, failed)
- metadata (json)
- created_at

## DailyUsage

- id
- user_id
- date
- applications_submitted
- plan_limit

## Audits

- id
- user_id
- action
- target_type
- target_id
- metadata (json)
- created_at
