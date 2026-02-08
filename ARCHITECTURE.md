# High-Level Architecture (Go Backend)

## Goal

Build a compliant, human-in-the-loop job discovery and application assistant with ATS autofill.

## System Overview

1. Web App (Next.js)
2. Browser Extension (Chrome/Edge MV3)
3. Go Backend API
4. Background Workers
5. Data Stores
6. External Sources and Compliance Gate

### 1. Web App

- Onboarding, preferences, resume upload, and profile editing.
- Job feed with relevance ranking and filters.
- Application review workspace with generated cover letter and form answers.
- Application tracker and daily limits display.

### 2. Browser Extension

- Detects ATS pages and maps fields.
- Autofills fields and uploads the selected resume.
- Shows a review panel and requires explicit user approval.
- Sends completion status back to backend.

### 3. Go Backend API

- REST/JSON API for web app and extension.
- Auth, user profile, resume metadata, job feed, and application pipeline.
- Policy enforcement for daily limits and compliance.
- Document generation service for cover letters and form responses.

### 4. Background Workers

- Source ingestion: scheduled pulls or compliant crawling.
- Job parsing and normalization.
- Matching and ranking pipeline.
- Notification dispatch and daily digest creation.

### 5. Data Stores

- Postgres for core entities and analytics.
- Object storage for resume files and generated documents.
- Redis for queues, rate limits, and caching.
- Vector index for matching and similarity search.

### 6. External Sources and Compliance Gate

- Source-specific connectors with rate limits and robots/terms enforcement.
- Allowlist of approved sources only.
- Audit trail of fetches, user actions, and submissions.

## Data Flow (Happy Path)

1. User completes onboarding and uploads up to 3 resumes.
2. Ingestion workers pull jobs from approved sources.
3. Parser normalizes fields and deduplicates jobs.
4. Matching service ranks jobs per user.
5. User selects a job and requests application.
6. Generator creates cover letter and form answers.
7. User reviews and approves.
8. Extension fills ATS fields and submits with user confirmation.
9. Submission status recorded and tracked.

## Key Services (Go)

- Auth Service
- Profile Service
- Resume Service
- Job Ingestion Service
- Job Matching Service
- Application Orchestrator
- Compliance and Audit Service
- Notification Service

## Security and Compliance

- Explicit user consent before any submission.
- Encryption for PII and documents.
- Access logs and per-source audit trails.
- Rate limiting and usage caps.

## Scaling Notes

- Start with monolith + worker model.
- Split ingestion and matching into separate services once volume grows.
