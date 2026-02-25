# 02 — User Journeys

**Status**: Draft
**Last Updated**: 2026-02-23

---

## 1. Journey Overview Map

The complete user journey spans 21 primary screens plus supplementary states (empty, loading, error, rate-limit).

```mermaid
flowchart TD
    Landing["Landing Page"]
    SignIn["Sign In"]
    Verify["Verify Email"]
    OB1["Onboard: Basic Info"]
    OB2["Onboard: Target Roles"]
    OB3["Onboard: Skills & Prefs"]
    OB4["Onboard: Resume Upload"]
    OB5["Onboard: AI Review"]
    OBDone["Onboarding Complete"]
    Dash["Dashboard"]
    Feed["Job Feed"]
    Detail["Job Detail"]
    AppGen["Application Workspace\n(Generating)"]
    AppReview["Application Workspace\n(Review)"]
    AppDetail["Application Detail"]
    Apps["My Applications\n(List)"]
    Resumes["Resume Manager"]
    Profile["Profile"]
    Settings["Settings"]
    DeleteConfirm["Delete Confirmation"]

    Landing --> SignIn
    SignIn -->|Magic Link| Verify
    SignIn -->|OAuth| Dash
    Verify -->|New User| OB1
    Verify -->|Returning User| Dash
    OB1 --> OB2 --> OB3 --> OB4 --> OB5
    OB5 -->|Skip or Complete| OBDone
    OBDone --> Dash

    Dash --> Feed
    Dash --> Apps
    Dash --> Resumes
    Dash --> Profile
    Dash --> Settings

    Feed --> Detail
    Detail --> AppGen
    AppGen --> AppReview
    AppReview -->|Save Draft| Apps

    Apps --> AppDetail
    AppDetail --> Detail

    Settings --> DeleteConfirm
    DeleteConfirm -->|Confirmed| Landing

    style Landing fill:#e8f5e9,stroke:#2e7d32
    style Dash fill:#e3f2fd,stroke:#1565c0
    style DeleteConfirm fill:#ffebee,stroke:#c62828
```

**Supplementary screens** (not shown above — overlaid contextually):

| Screen | Trigger |
| ------ | ------- |
| Empty States | No jobs, no saved, no applications |
| Loading Skeletons | Any data-fetch in progress |
| Rate Limit / Out of Credits | Credit balance = 0 or rate limit hit |
| 404 Error | Unknown route |

---

## 2. Authentication Journey

### 2.1 New User Registration

```mermaid
sequenceDiagram
    actor User
    participant LP as Landing Page
    participant SI as Sign In
    participant BE as Backend
    participant Email as Email (Resend)
    participant VF as Verify Screen
    participant OB as Onboarding

    User->>LP: Visits site
    LP->>SI: Click "Get Started"
    User->>SI: Enter email address
    SI->>BE: POST /v1/auth/magic-link
    BE->>Email: Send magic link
    Email-->>User: Magic link email
    SI->>VF: Redirect to "Check your email"

    alt User clicks link within 10 min
        User->>BE: GET /v1/auth/verify?token=xxx
        BE->>BE: Validate token, create session
        BE-->>User: Set session cookie
        BE->>OB: Redirect (new user, no profile)
    else Link expired
        User->>VF: Click "Resend Email"
        VF->>BE: POST /v1/auth/magic-link
        BE->>Email: Send new magic link
    else Wrong email
        User->>VF: Click "Use Different Email"
        VF->>SI: Redirect back
    end
```

### 2.2 Returning User Login

```mermaid
sequenceDiagram
    actor User
    participant SI as Sign In
    participant BE as Backend
    participant Email as Email (Resend)
    participant VF as Verify Screen
    participant Dash as Dashboard

    User->>SI: Enter email
    SI->>BE: POST /v1/auth/magic-link
    BE->>Email: Send magic link
    SI->>VF: "Check your email"
    Email-->>User: Magic link email
    User->>BE: GET /v1/auth/verify?token=xxx
    BE->>BE: Validate token, find existing user
    BE-->>User: Set session cookie
    BE->>Dash: Redirect (profile exists)
```

### 2.3 OAuth Login

```mermaid
sequenceDiagram
    actor User
    participant SI as Sign In
    participant OAuth as Google / GitHub
    participant BE as Backend
    participant Dash as Dashboard
    participant OB as Onboarding

    User->>SI: Click "Continue with Google" or "Continue with GitHub"
    SI->>OAuth: Redirect to OAuth provider
    User->>OAuth: Authorize
    OAuth->>BE: Callback with auth code
    BE->>BE: Exchange code for token, upsert user

    alt New user (no profile)
        BE->>OB: Redirect to onboarding
    else Returning user
        BE->>Dash: Redirect to dashboard
    end
```

**Authentication Rules:**

| Rule | Detail |
| ---- | ------ |
| Magic link expiry | 10 minutes from send |
| Resend | Available on verify screen; invalidates previous link |
| Use Different Email | Returns to sign-in screen |
| New user detection | User exists but has no profile → onboarding |
| Returning user routing | User with completed profile → dashboard |
| OAuth providers | Google, GitHub |
| Session | HTTP-only cookie |

---

## 3. Onboarding Journey

```mermaid
flowchart LR
    S1["Step 1\nBasic Info"]
    S2["Step 2\nTarget Roles"]
    S3["Step 3\nSkills & Prefs"]
    S4["Step 4\nResume Upload"]
    S5["Step 5\nAI Review"]
    Done["✅ Complete"]
    Dash["Dashboard"]

    S1 -->|Continue| S2
    S2 -->|Continue| S3
    S3 -->|Continue| S4
    S4 -->|Continue| S5
    S5 -->|Complete Setup| Done
    S5 -.->|Skip| Done
    Done -->|Go to Dashboard| Dash

    S2 -->|Back| S1
    S3 -->|Back| S2
    S4 -->|Back| S3

    style S5 stroke-dasharray: 5 5
    style Done fill:#e8f5e9,stroke:#2e7d32
```

### 3.1 Step 1: Basic Info

| Field | Type | Constraints |
| ----- | ---- | ----------- |
| Name | Text input | Required |
| Region | Text input | Required |
| Experience Level | Single-select chips | Required. Options: Junior, Mid, Senior, Staff, Principal |

- **Validation**: All fields required before "Continue" enables.
- **Navigation**: Continue →

### 3.2 Step 2: Target Roles

| Field | Type | Constraints |
| ----- | ---- | ----------- |
| Common Roles | Multi-select chips | Pre-populated list below |
| Custom Role | Freeform text | Press Enter to add as chip |

**Pre-populated roles**: Software Engineer, Backend Engineer, Frontend Engineer, Full Stack Engineer, Platform Engineer, DevOps Engineer, SRE, Data Engineer, Engineering Manager, Staff Engineer

- **Validation**: At least 1 role selected or entered.
- **Navigation**: ← Back, Continue →

### 3.3 Step 3: Skills & Preferences

| Field | Type | Constraints |
| ----- | ---- | ----------- |
| Skills | Tag-based input | Removable tags. At least 1 required. |
| Remote Preference | Single-select | Remote only, Hybrid, On-site, No preference |
| Employment Type | Multi-select | Full-time, Contract, Part-time, Freelance |

- **Validation**: At least 1 skill required.
- **Navigation**: ← Back, Continue →

### 3.4 Step 4: Resume Upload

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Uploading: User drops file
    Uploading --> Parsing: Upload complete
    Parsing --> Extracted: AI parsing done
    Extracted --> [*]

    state Uploading {
        [*] --> ProgressBar
        note right of ProgressBar
            Progress percentage
            Estimated time remaining
        end note
    }

    state Parsing {
        [*] --> ExtractingFields
        note right of ExtractingFields
            ✓ Name / email / location
            ✓ Experience detected
            ✓ Skills extracted
            ⟳ Work history analyzing
        end note
    }

    state Extracted {
        [*] --> FileCard
        note right of FileCard
            File card with ✓ checkmark
            Filename, size, parsed date
        end note
    }
```

- **Accepted formats**: PDF, DOCX
- **Max size**: 5 MB
- **Three-stage progress**: Uploading → AI Parsing → Extracted
- **Navigation**: ← Back, Continue →

### 3.5 Step 5: AI Profile Review (Skippable)

The AI analyzes the uploaded resume against the profile built in steps 1–3 and suggests improvements:

| Suggestion Type | Example | User Action |
| --------------- | ------- | ----------- |
| Missing skills | "Your resume mentions Kubernetes but it's not in your skills" | Accept / Reject |
| Seniority correction | "8 years experience suggests Senior rather than Mid" | Accept / Reject |
| Additional roles | "Your resume shows DevOps work — add DevOps Engineer?" | Accept / Reject |

- **Navigation**: "Skip this step" (proceeds without changes), "Complete Setup ✓" (applies accepted suggestions and proceeds)

### 3.6 Onboarding Complete

```mermaid
flowchart TD
    Celebrate["🎉 You're all set!"]
    P1["✓ Profile ready"]
    P2["⟳ Scanning ATS platforms..."]
    P3["⟳ Matching jobs to your profile..."]
    CTA["Go to Dashboard →"]

    Celebrate --> P1 --> P2 --> P3 --> CTA

    style Celebrate fill:#fff3e0,stroke:#e65100
    style CTA fill:#e3f2fd,stroke:#1565c0
```

- Animated progress bar while background processes (ingestion scan, match compute) run.
- CTA becomes active immediately — background matching continues asynchronously.

---

## 4. Job Discovery Journey

### 4.1 Dashboard Overview

```mermaid
flowchart TD
    Dash["Dashboard"]
    Stats["Stats Bar"]
    Quick["Quick Actions"]

    Dash --> Stats
    Dash --> Quick

    Stats --> S1["🔵 New Matches\n(accent)"]
    Stats --> S2["⚪ Drafts Pending\n(neutral)"]
    Stats --> S3["🟢 Submitted\n(green)"]
    Stats --> S4["🟡 Credits Remaining\n(yellow)"]

    Quick --> Feed["Job Feed"]
    Quick --> Applications["My Applications"]
    Quick --> Resumes["Resume Manager"]
    Quick --> Profile["Profile"]
    Quick --> Settings["Settings"]
```

### 4.2 Job Feed → Job Detail → Application

```mermaid
sequenceDiagram
    actor User
    participant Feed as Job Feed
    participant Detail as Job Detail
    participant BE as Backend
    participant AI as AI Service
    participant WS as App Workspace
    participant Apps as My Applications

    User->>Feed: Browse / search / filter jobs
    User->>Feed: Click job card
    Feed->>Detail: Navigate to job detail

    Note over Detail: Full description + match breakdown sidebar

    User->>Detail: Click "Generate Coverletter →"
    Detail->>BE: POST /v1/applications (creates draft)

    alt Credits available
        BE->>BE: Deduct 1 credit
        BE->>AI: Queue cover letter generation
        BE-->>WS: Redirect to workspace (generating state)
        AI-->>BE: Cover letter ready
        BE-->>WS: Poll returns content
        WS->>WS: Display for review/edit

        User->>WS: Edit cover letter (optional)
        User->>WS: Regenerate (style: long/short/formal/informal)
        User->>WS: Click "Save Draft"
        WS-->>Apps: Redirect to My Applications
        Note over Apps: User applies externally, then clicks "Mark as Submitted"
        User->>Apps: Click "Mark as Submitted"
        Apps->>BE: POST /v1/applications/:id/submit
        BE->>BE: Set status=submitted
    else No credits
        BE-->>User: Out of credits screen
    end
```

### 4.3 Job Dismissal ("Not Interested")

Users can dismiss jobs they don't want to see. Dismissed jobs are hidden from the feed.

```mermaid
flowchart LR
    Feed["Job Feed"]
    Dismiss["Click ✕ Not Interested"]
    Hidden["Job hidden from feed"]
    Toast["Toast: 'Job dismissed' + Undo"]
    Undo["Click Undo within 4s"]
    Restored["Job restored to feed"]

    Feed --> Dismiss --> Hidden --> Toast
    Toast --> Undo --> Restored
```

**Job Feed Features:**

| Feature | Detail |
| ------- | ------ |
| Search | By title, company, keyword |
| Sort | Relevance (default), Newest, Highest match |
| Filters | All Jobs, ≥80% Match, Remote, Location, Posted <7d |
| Not Interested | Dismiss a job from the feed (with 4s undo toast) |
| Pagination | Cursor-based (infinite scroll) |

**Job Detail — Match Breakdown:**

| Signal | Weight | Icon |
| ------ | ------ | ------ |
| Title match | 0.25 | ✓ / ⚠ / ✕ |
| Skills overlap | 0.25 | ✓ / ⚠ / ✕ |
| Seniority fit | 0.15 | ✓ / ⚠ / ✕ |
| Remote match | 0.15 | ✓ / ⚠ / ✕ |
| Location | 0.10 | ✓ / ⚠ / ✕ |
| Employment type | 0.05 | ✓ / ⚠ / ✕ |
| Recency | 0.05 | ✓ / ⚠ / ✕ |

**Match Score Thresholds:**

| Range | Label | Color |
| ----- | ----- | ----- |
| ≥ 80% | High match | 🟢 Green |
| 60–79% | Mid match | 🟠 Orange |
| < 60% | Low match | 🔴 Red |

**Skills breakdown**: Per-skill color coding — matched (✓ green), partial (⚠ orange), missing (✕ red).

---

## 5. Application Journey

### 5.1 Application Lifecycle

Apply does **not** track detailed application status (interviews, offers, rejections). The ATS tracks those. Apply only tracks two states: **draft** (in-progress) and **submitted** (application sent).

```mermaid
stateDiagram-v2
    [*] --> Draft: User clicks "Generate Coverletter" (costs 1 credit)

    Draft --> Draft: Edit cover letter
    Draft --> Submitted: Mark as Submitted

    Submitted --> [*]
```

### 5.2 Cover Letter Generation Flow

```mermaid
sequenceDiagram
    actor User
    participant UI as App Workspace
    participant BE as Backend
    participant Queue as Job Queue
    participant AI as AI Service
    participant DB as Database

    User->>UI: Click "Generate Coverletter"
    UI->>BE: POST /v1/applications
    BE->>DB: Create application (status=draft)
    BE->>Queue: Enqueue cover letter generation
    BE-->>UI: 201 Created (application_id)
    UI->>UI: Show generating state (spinner + progress)

    loop Poll every 2s
        UI->>BE: GET /v1/applications/:id
        BE-->>UI: status: generating / ready
    end

    Queue->>AI: Generate cover letter (job + profile + resume)
    AI-->>Queue: Cover letter text
    Queue->>DB: Save cover letter to application

    UI->>UI: Poll returns content → display editor

    User->>UI: Review and edit cover letter
    User->>UI: Click "Save Draft"
    UI->>UI: Redirect to My Applications
```

### 5.3 My Applications (List)

A simple list of all applications. No Kanban board — Apply does not track post-submission status.

```mermaid
flowchart TD
    List["My Applications"]
    Drafts["📝 Drafts\n(in-progress applications)"]
    Submitted["📤 Submitted\n(sent applications)"]
    Detail["Application Detail\n(view cover letter + job info)"]

    List --> Drafts
    List --> Submitted
    Drafts --> Detail
    Submitted --> Detail
```

**Application Rules:**

| Rule | Detail |
| ---- | ------ |
| Credit cost | 1 credit deducted on cover letter generation (not on submit) |
| Cover letter required | Cannot submit without a cover letter |
| No duplicates | Unique constraint on (user_id, job_id) |
| Transition guard | Only `draft` → `submitted` is allowed |
| Statuses tracked | `draft` (in-progress), `submitted` (application sent). No post-submission tracking. |

---

## 6. Profile Management Journey

### 6.1 Profile Edit → Match Recompute

```mermaid
sequenceDiagram
    actor User
    participant UI as Profile Page
    participant BE as Backend
    participant DB as Database
    participant Queue as Job Queue
    participant Feed as Job Feed

    User->>UI: Edit skills / roles / preferences
    User->>UI: Click "Save"
    UI->>BE: PATCH /v1/users/me
    BE->>DB: Update profile
    BE->>Queue: Enqueue match recompute
    BE-->>UI: 200 OK (profile updated)

    Queue->>DB: Recompute match scores for all active jobs
    Queue->>DB: Update match scores

    Note over Feed: Next feed load reflects new scores
```

### 6.2 Resume Management

```mermaid
flowchart TD
    RM["Resume Manager"]
    Upload["Upload New Resume"]
    Parse["AI Parse"]
    Extract["Extract Skills"]
    Primary["Set as Primary ⭐"]
    Use["Auto-selected for\nnew applications"]
    Delete["Delete Resume"]
    Check{"Active applications\nusing this resume?"}
    Block["❌ Cannot delete\n(in use)"]
    OneLeft{"Last remaining\nresume?"}
    Block2["❌ Must keep at least one"]
    Confirm["✓ Deleted"]

    RM --> Upload --> Parse --> Extract --> Primary --> Use
    RM --> Delete --> Check
    Check -->|Yes| Block
    Check -->|No| OneLeft
    OneLeft -->|Yes| Block2
    OneLeft -->|No| Confirm
```

**Resume Rules:**

| Rule | Detail |
| ---- | ------ |
| Accepted formats | PDF, DOCX |
| Max size | 5 MB |
| Max resumes per user | 3 |
| Primary resume | One resume marked as primary; auto-selected for new applications |
| AI extraction | Skills, experience years, education |
| Usage tracking | "Used in N applications" shown on card |
| Delete cascade | Removes from R2 storage |
| Delete guard | At least one resume must remain if user has active applications |

---

## 7. Settings & Account Journey

### 7.1 Notification Settings (v2)

> **Note**: Email notifications are a v2 feature. The toggles exist in the Settings UI for v1 (preparing the interface) but email delivery is deferred to v2.

| Setting | Type | Default |
| ------- | ---- | ------- |
| Daily digest email (8am UTC) | Toggle | ON |
| High-match alerts (≥85% match) | Toggle | ON |
| Weekly recap (Monday 8am UTC) | Toggle | OFF |

### 7.2 GDPR Data Export

```mermaid
sequenceDiagram
    actor User
    participant UI as Settings Page
    participant BE as Backend
    participant DB as Database
    participant R2 as R2 Storage
    participant Email as Email (Resend)

    User->>UI: Click "Export My Data"
    UI->>BE: POST /v1/users/me/export
    BE->>DB: Gather profile, applications, resumes metadata
    BE->>R2: Gather stored files
    BE->>BE: Package as JSON
    BE->>R2: Upload export file
    BE->>Email: Send download link to user
    Email-->>User: "Your data export is ready"
    BE-->>UI: "Export requested — check your email"
```

### 7.3 Account Deletion

```mermaid
sequenceDiagram
    actor User
    participant UI as Settings Page
    participant Modal as Delete Confirmation
    participant BE as Backend
    participant DB as Postgres
    participant R2 as R2 Storage
    participant Redis as Redis
    participant LP as Landing Page

    User->>UI: Click "Delete Account"
    UI->>Modal: Show confirmation dialog
    Modal->>Modal: Prompt: type "DELETE" to confirm
    User->>Modal: Types "DELETE" + clicks Confirm

    Modal->>BE: DELETE /v1/users/me
    BE->>R2: Delete all resumes & exports
    BE->>Redis: Delete sessions & cache
    BE->>DB: Cascade delete user + all related data
    BE-->>UI: 200 OK
    UI->>LP: Redirect to landing page
```

---

## 8. Error & Edge Case Journeys

### 8.1 Out of Credits

```mermaid
flowchart TD
    Start["Click 'Generate Coverletter'"]
    Check{"Credits > 0?"}
    Proceed["Create draft\n→ generate cover letter"]
    OOC["Out of Credits Screen"]
    Browse["🔍 Browse Other Jobs"]
    Buy["💳 Purchase Credits"]

    Start --> Check
    Check -->|Yes| Proceed
    Check -->|No| OOC
    OOC --> Browse
    OOC --> Buy

    style OOC fill:#fff3e0,stroke:#e65100
```

**Credit Rules:**

| Rule | Detail |
| ---- | ------ |
| Initial credits | 5 on signup |
| Cost per application | 1 credit on cover letter generation |
| Zero credits behavior | Block application start (no draft, no cover letter generation), show purchase CTA + alternatives. User can still browse jobs. |

### 8.2 AI Service Unavailable

```mermaid
flowchart TD
    Trigger["User clicks 'Generate Coverletter'"]
    Draft["Create draft (status=draft)"]
    Queue["Enqueue AI generation"]
    Timeout{"AI responds\nwithin timeout?"}
    Success["Display generated cover letter"]
    Fallback["Show empty editor\n+ 'AI unavailable' banner"]
    Manual["User writes cover letter manually"]
    Save["Save Draft → My Applications"]

    Trigger --> Draft --> Queue --> Timeout
    Timeout -->|Yes| Success --> Save
    Timeout -->|No| Fallback --> Manual --> Save

    style Fallback fill:#ffebee,stroke:#c62828
```

- AI timeout triggers a fallback: user can still write a cover letter manually.
- The application remains in draft state until the user explicitly marks it as submitted from My Applications.

### 8.3 404 / Page Not Found

- Friendly illustration with message: "This page doesn't exist"
- CTAs: "Go to Dashboard", "Browse Jobs"
- No automatic redirect — user decides.

### 8.4 Rate Limiting

| Tier | Limit |
| ---- | ----- |
| Authenticated requests | 100 req/min |
| Unauthenticated requests | 30 req/min |
| AI endpoints | 10 req/min |

- Rate-limited requests receive HTTP 429 with `Retry-After` header.
- UI shows a non-intrusive toast: "Too many requests — please wait a moment."

---

## 9. Background Process Journeys

### 9.1 Job Ingestion Pipeline

```mermaid
sequenceDiagram
    participant Cron as Cron (4x/day)
    participant Worker as Ingestion Worker
    participant Src as ATS Sources
    participant Compliance as Compliance Service
    participant DB as Database
    participant Queue as Match Queue

    Cron->>Worker: Trigger ingestion run

    loop For each source
        Worker->>Compliance: Check source allowlist
        Compliance-->>Worker: Allowed / Blocked

        alt Source allowed
            Worker->>Src: Fetch jobs (Greenhouse / Lever / Ashby / RemoteOK)
            Src-->>Worker: Job listings
            Worker->>DB: Upsert jobs (deduplicate by external_id)
        else Source blocked
            Worker->>Worker: Skip + log
        end
    end

    Worker->>Queue: Trigger match recompute for new/updated jobs
    Queue->>DB: Recompute scores for all users against new jobs
```

**Ingestion sources:**

| Source | API Type |
| ------ | -------- |
| Greenhouse | REST API |
| Lever | REST API |
| Ashby | REST API |
| RemoteOK | REST API |

### 9.2 Email Notification Pipeline (v2)

> **Note**: Email notifications are deferred to v2. This section documents the planned design.

```mermaid
sequenceDiagram
    participant Cron as Scheduler
    participant BE as Backend
    participant DB as Database
    participant Email as Email (Resend)
    actor User

    Note over Cron: Daily Digest — 8am UTC
    Cron->>BE: Trigger daily digest
    BE->>DB: Fetch users with daily_digest=ON
    BE->>DB: Get new matches since last digest per user

    loop For each eligible user
        BE->>Email: Send personalized digest
        Email-->>User: "X new matches for you"
    end

    Note over Cron: Weekly Recap — Monday 8am UTC
    Cron->>BE: Trigger weekly recap
    BE->>DB: Fetch users with weekly_recap=ON
    BE->>DB: Get weekly stats per user

    loop For each eligible user
        BE->>Email: Send weekly summary
        Email-->>User: "Your week: X submitted, Y new matches"
    end

    Note over BE: High-Match Alert — Event-driven
    BE->>DB: New job ingested with match ≥85%
    BE->>DB: Fetch users with high_match_alerts=ON matching the job

    loop For each matching user
        BE->>Email: Send high-match alert
        Email-->>User: "New 92% match: Senior Backend Engineer at Acme"
    end
```

**Notification schedule:**

| Notification | Trigger | Default |
| ------------ | ------- | ------- |
| Daily digest | 8am UTC daily | ON |
| Weekly recap | Monday 8am UTC | OFF |
| High-match alert | New job ≥ 85% match | ON |
