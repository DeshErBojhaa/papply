# 03 — Screen Inventory

**Status**: Draft  
**Last Updated**: 2026-02-23  
**Total Screens**: 22 primary + 5 supplementary states  
**Source**: [UI Blueprints](mockup.html)

---

## Screen Map

```mermaid
flowchart TB
    S01[S01: Landing Page<br/>/] --> S02[S02: Sign In<br/>/auth/signin]
    S02 --> S03[S03: Verify Email<br/>/auth/verify]
    S03 -->|new user| S04[S04: Onboarding 1 — Basic Info<br/>/onboarding]
    S03 -->|returning user| S10[S10: Dashboard<br/>/dashboard]

    subgraph Onboarding
        S04 --> S05[S05: Onboarding 2 — Target Roles]
        S05 --> S06[S06: Onboarding 3 — Skills & Prefs]
        S06 --> S07[S07: Onboarding 4 — Resume Upload]
        S07 --> S08[S08: Onboarding 5 — AI Review]
        S08 --> S09[S09: Onboarding Complete<br/>/onboarding/complete]
    end

    S09 --> S10

    subgraph App Shell
        S10 --> S11[S11: Job Feed<br/>/dashboard/jobs]
        S10 --> S16[S16: My Applications<br/>/dashboard/applications]
        S10 --> S17[S17: Resume Manager<br/>/dashboard/resumes]
        S10 --> S18[S18: Profile<br/>/dashboard/profile]
        S10 --> S19[S19: Settings<br/>/dashboard/settings]

        S11 --> S13[S13: Job Detail<br/>/dashboard/jobs/:id]

        S13 --> S14a[S14a: Application — Generating<br/>/dashboard/applications/:id]
        S14a --> S14b[S14b: Application — Review<br/>/dashboard/applications/:id]
        S14b --> S15a[S15a: Submitted Confirmation<br/>/dashboard/applications/:id]

        S15a --> S16
        S15a --> S11
        S16 --> S15b[S15b: Application Detail<br/>/dashboard/applications/:id]
        S15b --> S13

        S19 --> S20[S20: Delete Account<br/>modal overlay]
    end

    S20 -->|account deleted| S01

    S23[S23: Out of Credits] -.->|overlaid on| S13
    S24[S24: 404 Page] -.-> S10
    S24 -.-> S11
```

---

## Route Index

| ID | Screen | Route | Auth |
| -- | ------ | ----- | ---- |
| S01 | Landing Page | `/` | Public |
| S02 | Sign In | `/auth/signin` | Public |
| S03 | Verify Email | `/auth/verify` | Public |
| S04 | Onboarding 1 — Basic Info | `/onboarding` | Authenticated |
| S05 | Onboarding 2 — Target Roles | `/onboarding` | Authenticated |
| S06 | Onboarding 3 — Skills & Preferences | `/onboarding` | Authenticated |
| S07 | Onboarding 4 — Resume Upload | `/onboarding` | Authenticated |
| S08 | Onboarding 5 — AI Profile Review | `/onboarding` | Authenticated |
| S09 | Onboarding Complete | `/onboarding/complete` | Authenticated |
| S10 | Dashboard | `/dashboard` | Authenticated |
| S11 | Job Feed | `/dashboard/jobs` | Authenticated |
| S12 | Saved Jobs (v2) | `/dashboard/jobs?filter=saved` | Authenticated |
| S13 | Job Detail + Match Insights | `/dashboard/jobs/{job_id}` | Authenticated |
| S14a | Application Workspace — Generating | `/dashboard/applications/{app_id}` | Authenticated |
| S14b | Application Workspace — Review | `/dashboard/applications/{app_id}` | Authenticated |
| S15a | Application Submitted Confirmation | `/dashboard/applications/{app_id}` | Authenticated |
| S15b | Application Detail (Post-Submit) | `/dashboard/applications/{app_id}` | Authenticated |
| S16 | My Applications (List) | `/dashboard/applications` | Authenticated |
| S17 | Resume Manager | `/dashboard/resumes` | Authenticated |
| S18 | Profile | `/dashboard/profile` | Authenticated |
| S19 | Settings | `/dashboard/settings` | Authenticated |
| S20 | Delete Account Confirmation | `/dashboard/settings` (modal) | Authenticated |
| S21 | Empty States | (varies) | Authenticated |
| S22 | Loading States (Skeletons) | (varies) | Authenticated |
| S23 | Rate Limit / Out of Credits | `/dashboard/jobs/{job_id}` (overlay) | Authenticated |
| S24 | 404 Error Page | (any invalid route) | Any |

---

## Public Screens

---

### S01: Landing Page

**Route**: `/`  
**Layout**: Full-width hero, navigation bar, 3-column feature grid

#### S01: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Nav | Logo | "⚡ Apply" |
| Nav | CTA button | "Get Started →" |
| Hero | Heading | "Stop applying. Start getting hired." |
| Hero | Subtitle | "AI-powered job discovery and application assistant. Find relevant roles, generate tailored cover letters, and track everything — with you in control of every submission." |
| Hero | Primary CTA | "Start Free →" |
| Hero | Secondary CTA | "See How It Works" |
| Credit badge | Info badge | "5 credits on signup · 1 credit per application" |
| Feature card 1 | "🔍 Smart Discovery" | Jobs from Greenhouse, Lever, Ashby, RemoteOK |
| Feature card 2 | "✍️ AI Cover Letters" | Personalized cover letters |
| Feature card 3 | "🎯 You're In Control" | User approval required |

```mermaid
graph TB
    subgraph S01["S01: Landing Page"]
        Nav["Nav Bar<br/>Logo · Get Started →"]
        Hero["Hero Section<br/>Heading · Subtitle · 2 CTAs"]
        Badge["Credit Info Badge<br/>5 credits on signup · 1 per app"]
        Features["Feature Grid (3 columns)<br/>Smart Discovery · AI Cover Letters · You're In Control"]

        Nav --- Hero
        Hero --- Badge
        Badge --- Features
    end
```

#### S01: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "Get Started →" | Nav CTA | Navigate → S02 (Sign In) |
| Click "Start Free →" | Hero primary CTA | Navigate → S02 (Sign In) |

#### S01: Navigation

| From | To |
| ---- | ---- |
| — | S02: Sign In |

---

### S02: Sign In

**Route**: `/auth/signin`  
**Layout**: Centered card on gradient background

#### S02: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Logo | Brand | "⚡ Apply" |
| Heading | Title | "Welcome back" |
| Email input | Text field | Placeholder: "<you@example.com>" |
| Submit button | Primary | "Send Magic Link ✉️" |
| Divider | Separator | "or continue with" |
| OAuth button | Google | Google sign-in |
| OAuth button | GitHub | GitHub sign-in |
| Legal footer | Text | "By signing in, you agree to our Terms and Privacy Policy" |

```mermaid
graph TB
    subgraph S02["S02: Sign In"]
        Logo["Logo: ⚡ Apply"]
        Heading["Welcome back"]
        EmailInput["Email Input<br/>placeholder: you@example.com"]
        MagicLink["Send Magic Link ✉️"]
        Divider["— or continue with —"]
        OAuth["Google · GitHub"]
        Legal["Terms and Privacy Policy"]

        Logo --- Heading
        Heading --- EmailInput
        EmailInput --- MagicLink
        MagicLink --- Divider
        Divider --- OAuth
        OAuth --- Legal
    end
```

#### S02: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Enter email + click "Send Magic Link" | Form submit | Send magic link email, navigate → S03 |
| Click Google OAuth | Button click | Initiate Google OAuth flow |
| Click GitHub OAuth | Button click | Initiate GitHub OAuth flow |

#### S02: Navigation

| From | To |
| ---- | -- |
| S01: Landing Page | S03: Verify Email |

---

### S03: Check Your Email (Verify)

**Route**: `/auth/verify`  
**Layout**: Centered card on gradient background

#### S03: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Icon | Email icon | ✉️ |
| Heading | Title | "Check your email" |
| Email display | Highlighted text | Shows the user's email address |
| Instructions | Body text | "Click the link in the email to sign in. The link expires in 10 minutes." |
| Resend action | Link/button | "Resend Email" |
| Back action | Link | "← Use Different Email" |
| Hint | Help text | "Check your spam folder if you don't see it" |

#### S03: Business Rules

| Rule | Detail |
| ---- | ------ |
| Magic link expiry | 10 minutes |

#### S03: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "Resend Email" | Button click | Re-send magic link email |
| Click "← Use Different Email" | Link click | Navigate ← S02 (Sign In) |
| Click magic link in email (new user) | External | Navigate → S04 (Onboarding) |
| Click magic link in email (returning user) | External | Navigate → S10 (Dashboard) |

#### S03: Navigation

| From | To |
| ---- | -- |
| S02: Sign In | S04: Onboarding (new user) |
| S02: Sign In | S10: Dashboard (returning user) |

---

## Onboarding Screens

All onboarding steps share a consistent centered-card layout with a 5-dot progress indicator. Steps 1–5 share the route `/onboarding`; the completion screen uses `/onboarding/complete`.

---

### S04: Onboarding Step 1 — Basic Info

**Route**: `/onboarding`  
**Layout**: Centered card with progress indicator (5 dots, 1/5 filled)

#### S04: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Progress | Dots | 1 of 5 filled |
| Heading | Title | "Let's get started" |
| Subheading | Subtitle | "Tell us about yourself so we can find the right jobs." |
| Name | Text input | Required |
| Region | Text input | Required |
| Experience level | Single-select chips | Junior · Mid · Senior · Staff · Principal |
| Action | Button | "Continue →" |

```mermaid
graph TB
    subgraph S04["S04: Onboarding Step 1"]
        Progress["Progress: ● ○ ○ ○ ○"]
        Heading["Let's get started"]
        Form["Name (text)<br/>Region (text)<br/>Experience Level (chips)"]
        CTA["Continue →"]

        Progress --- Heading
        Heading --- Form
        Form --- CTA
    end
```

#### S04: Validation

| Field | Rule |
| ----- | ---- |
| Name | Required |
| Region | Required |
| Experience level | Required (one selected) |

#### S04: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Fill all fields + click "Continue →" | Button click | Navigate → S05 |

#### S04: Navigation

| From | To |
| ---- | -- |
| S03: Verify Email | S05: Onboarding Step 2 |

---

### S05: Onboarding Step 2 — Target Roles

**Route**: `/onboarding`  
**Layout**: Centered card, progress 2/5

#### S05: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Progress | Dots | 2 of 5 filled |
| Heading | Title | "What roles are you looking for?" |
| Subheading | Subtitle | "Select all that apply. You can always change these later." |
| Common roles | Multi-select chips | Software Engineer · Backend Engineer · Frontend Engineer · Full Stack Engineer · Platform Engineer · DevOps Engineer · SRE · Data Engineer · Engineering Manager · Staff Engineer |
| Custom role | Text input | Placeholder: "e.g. Infrastructure Engineer" |
| Custom role hint | Help text | "Press Enter to add" |
| Back action | Button | "← Back" |
| Continue action | Button | "Continue →" |

```mermaid
graph TB
    subgraph S05["S05: Onboarding Step 2"]
        Progress["Progress: ● ● ○ ○ ○"]
        Heading["What roles are you looking for?"]
        Chips["Common Roles (multi-select chips)<br/>10 predefined roles"]
        Custom["Custom Role Input<br/>Press Enter to add"]
        Actions["← Back · Continue →"]

        Progress --- Heading
        Heading --- Chips
        Chips --- Custom
        Custom --- Actions
    end
```

#### S05: Validation

| Field | Rule |
| ----- | ---- |
| Roles | At least 1 role required (predefined or custom) |

#### S05: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Select/deselect role chip | Chip click | Toggle selection |
| Type custom role + press Enter | Keyboard | Add custom role chip |
| Click "← Back" | Button click | Navigate ← S04 |
| Click "Continue →" | Button click | Navigate → S06 |

#### S05: Navigation

| From | To |
| ---- | -- |
| S04: Onboarding Step 1 | S06: Onboarding Step 3 |

---

### S06: Onboarding Step 3 — Skills & Preferences

**Route**: `/onboarding`  
**Layout**: Centered card, progress 3/5

#### S06: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Progress | Dots | 3 of 5 filled |
| Heading | Title | "Skills & preferences" |
| Subheading | Subtitle | "Help us understand what you bring and what you want." |
| Skills tags | Removable tag chips | e.g., Go ✕, PostgreSQL ✕, Docker ✕, React ✕, TypeScript ✕ |
| Skills input | Text input | Placeholder: "Type a skill and press Enter..." |
| Remote preference | Single-select chips | Remote only · Hybrid · On-site · No preference |
| Employment type | Multi-select chips | Full-time · Contract · Part-time · Freelance |
| Back action | Button | "← Back" |
| Continue action | Button | "Continue →" |

```mermaid
graph TB
    subgraph S06["S06: Onboarding Step 3"]
        Progress["Progress: ● ● ● ○ ○"]
        Heading["Skills & preferences"]
        Skills["Skills Tags (removable)<br/>+ Text input to add"]
        Remote["Remote Preference (single-select)<br/>Remote only · Hybrid · On-site · No preference"]
        Employment["Employment Type (multi-select)<br/>Full-time · Contract · Part-time · Freelance"]
        Actions["← Back · Continue →"]

        Progress --- Heading
        Heading --- Skills
        Skills --- Remote
        Remote --- Employment
        Employment --- Actions
    end
```

#### S06: Validation

| Field | Rule |
| ----- | ---- |
| Skills | At least 1 skill required |

#### S06: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Type skill + press Enter | Keyboard | Add skill tag |
| Click ✕ on skill tag | Click | Remove skill |
| Select remote preference | Chip click | Set preference (single) |
| Select employment types | Chip click | Toggle selection (multi) |
| Click "← Back" | Button click | Navigate ← S05 |
| Click "Continue →" | Button click | Navigate → S07 |

#### S06: Navigation

| From | To |
| ---- | -- |
| S05: Onboarding Step 2 | S07: Onboarding Step 4 |

---

### S07: Onboarding Step 4 — Resume Upload

**Route**: `/onboarding`  
**Layout**: Centered card, progress 4/5

#### S07: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Progress | Dots | 4 of 5 filled |
| Heading | Title | "Upload your resume" |
| Subheading | Subtitle | "We'll extract skills and experience to improve your matches." |
| Upload zone | Drag-and-drop area | "📄 Drag and drop your resume" or "browse files" |
| Upload hint | Help text | "PDF or DOCX · max 5MB" |
| Upload success | File card | Filename, file size, checkmark icon |
| Back action | Button | "← Back" |
| Continue action | Button | "Continue →" |

```mermaid
graph TB
    subgraph S07["S07: Onboarding Step 4"]
        Progress["Progress: ● ● ● ● ○"]
        Heading["Upload your resume"]
        Upload["Drag & Drop Zone<br/>PDF or DOCX · max 5MB"]
        FileCard["File Card (on success)<br/>filename · size · ✓"]
        Actions["← Back · Continue →"]

        Progress --- Heading
        Heading --- Upload
        Upload --> FileCard
        FileCard --- Actions
    end
```

#### S07: States

| State | Display |
| ----- | ------- |
| **Empty** | Upload zone with drag-and-drop prompt |
| **Uploading** | Progress bar (e.g., 68%), "Uploading…", estimated time remaining |
| **AI Parsing** | Checklist: ✓ Name, email, location / ✓ 15 years experience detected / ✓ 8 skills extracted / ⟳ Analyzing work history… |
| **Complete** | File card with filename, size, checkmark |

```mermaid
stateDiagram-v2
    [*] --> Empty
    Empty --> Uploading: File selected or dropped
    Uploading --> AIParsing: Upload complete
    AIParsing --> Complete: Parsing finished
    Uploading --> Empty: Upload failed / cancel
```

#### S07: Business Rules

| Rule | Detail |
| ---- | ------ |
| Allowed formats | PDF, DOCX |
| Max file size | 5MB |

#### S07: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Drag file onto zone | Drop event | Begin upload |
| Click "browse files" | File dialog | Select file, begin upload |
| Click "← Back" | Button click | Navigate ← S06 |
| Click "Continue →" | Button click | Navigate → S08 |

#### S07: Navigation

| From | To |
| ---- | -- |
| S06: Onboarding Step 3 | S08: Onboarding Step 5 |

---

### S08: Onboarding Step 5 — AI Profile Review (Skippable)

**Route**: `/onboarding`  
**Layout**: Centered card, progress 5/5

#### S08: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Progress | Dots | 5 of 5 filled |
| Heading | Title | "Let's refine your profile" |
| Subheading | Subtitle | "I analyzed your resume and have suggestions." |
| AI suggestion 1 | Chat bubble | Missing skills suggestion (e.g., Elasticsearch, Grafana, Laravel) |
| Suggestion 1 actions | Inline buttons | "Add all three" · "Pick individually" · "Skip" |
| AI suggestion 2 | Chat bubble | Seniority correction (e.g., Senior → Staff) |
| Suggestion 2 actions | Inline buttons | "Update to Staff" · "Keep Senior" |
| AI suggestion 3 | Chat bubble | New role suggestion (e.g., Infrastructure Engineer) |
| Suggestion 3 actions | Inline buttons | "Add it" · "No thanks" |
| Skip action | Button | "Skip this step" |
| Complete action | Button (green) | "Complete Setup ✓" |

```mermaid
graph TB
    subgraph S08["S08: AI Profile Review"]
        Progress["Progress: ● ● ● ● ●"]
        Heading["Let's refine your profile"]
        S1["AI Suggestion 1: Missing skills<br/>Add all three · Pick individually · Skip"]
        S2["AI Suggestion 2: Seniority correction<br/>Update to Staff · Keep Senior"]
        S3["AI Suggestion 3: New role<br/>Add it · No thanks"]
        Actions["Skip this step · Complete Setup ✓"]

        Progress --- Heading
        Heading --- S1
        S1 --- S2
        S2 --- S3
        S3 --- Actions
    end
```

#### S08: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "Add all three" | Suggestion 1 | Add all suggested skills to profile |
| Click "Pick individually" | Suggestion 1 | Show individual skill accept/reject |
| Click "Skip" | Suggestion 1 | Dismiss suggestion |
| Click "Update to Staff" | Suggestion 2 | Update seniority to Staff |
| Click "Keep Senior" | Suggestion 2 | Keep current seniority |
| Click "Add it" | Suggestion 3 | Add suggested role |
| Click "No thanks" | Suggestion 3 | Dismiss suggestion |
| Click "Skip this step" | Button click | Navigate → S09 (no changes) |
| Click "Complete Setup ✓" | Button click (green) | Navigate → S09 |

#### S08: Navigation

| From | To |
| ---- | -- |
| S07: Onboarding Step 4 | S09: Onboarding Complete |

---

### S09: Onboarding Complete

**Route**: `/onboarding/complete`  
**Layout**: Centered card with celebration

#### S09: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Progress | Dots | 5 of 5 filled |
| Celebration icon | Emoji | 🎉 |
| Heading | Title | "You're all set!" |
| Subheading | Subtitle | "We're building your personalized job feed now. This usually takes under a minute." |
| Status checklist | Status items | ✅ Profile ready / ⏳ Scanning ATS platforms / ⏳ Matching jobs / 📬 Daily digest coming |
| Progress bar | Animated | e.g., 65% |
| Status text | Live text | "Scanning Greenhouse, Lever, Ashby, RemoteOK…" |
| CTA | Button | "Go to Dashboard →" |

```mermaid
graph TB
    subgraph S09["S09: Onboarding Complete"]
        Icon["🎉"]
        Heading["You're all set!"]
        Checklist["✅ Profile ready<br/>⏳ Scanning ATS platforms<br/>⏳ Matching jobs<br/>📬 Daily digest coming"]
        ProgressBar["Animated Progress Bar (65%)"]
        Status["Scanning Greenhouse, Lever, Ashby, RemoteOK…"]
        CTA["Go to Dashboard →"]

        Icon --- Heading
        Heading --- Checklist
        Checklist --- ProgressBar
        ProgressBar --- Status
        Status --- CTA
    end
```

#### S09: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "Go to Dashboard →" | Button click | Navigate → S10 (Dashboard) |

#### S09: Navigation

| From | To |
| ---- | -- |
| S08: AI Profile Review | S10: Dashboard |

---

## Authenticated Screens (App Shell)

All authenticated screens share a persistent sidebar layout.

### App Shell — Sidebar

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Logo | Brand | "⚡ Apply" |
| Nav item 1 | Link | 🏠 Dashboard |
| Nav item 2 | Link | 💼 Jobs |
| Nav item 3 | Link | 📝 My Applications |
| Nav item 4 | Link | 📄 Resumes |
| Nav item 5 | Link | 👤 Profile |
| Nav item 6 | Link | ⚙️ Settings |
| Active state | Visual | Accent color highlight + right border |

```mermaid
graph TB
    subgraph Sidebar["App Shell Sidebar"]
        Logo["⚡ Apply"]
        Dashboard["🏠 Dashboard"]
        Jobs["💼 Jobs"]
        Applications["📝 My Applications"]
        Resumes["📄 Resumes"]
        Profile["👤 Profile"]
        Settings["⚙️ Settings"]

        Logo --- Dashboard
        Dashboard --- Jobs
        Jobs --- Applications
        Applications --- Resumes
        Resumes --- Profile
        Profile --- Settings
    end
```

---

### S10: Dashboard

**Route**: `/dashboard`  
**Layout**: App shell with sidebar + main content area

#### S10: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header greeting | Dynamic text | "Good morning, {name}" |
| Header credit counter | Info text | "{N} credits remaining" |
| Header CTA | Button | "Browse Jobs →" |
| Stat card 1 | Accent color | New matches (count) |
| Stat card 2 | Neutral color | Drafts pending (count) |
| Stat card 3 | Green | Applied (count) |
| Stat card 4 | Yellow | Credits remaining (count) |
| Section heading | Text | "Top Matches" |
| Job card (×2) | Card | Company avatar · job title · company · location · skill tags · match score · time posted |

```mermaid
graph TB
    subgraph S10["S10: Dashboard"]
        Header["Good morning, {name}<br/>{N} credits remaining · Browse Jobs →"]
        Stats["Stats Grid (4 cards)<br/>New matches · Drafts · Applied · Credits remaining"]
        TopMatches["Top Matches<br/>Job Card 1 · Job Card 2"]

        Header --- Stats
        Stats --- TopMatches
    end
```

#### S10: States

| State | Display |
| ----- | ------- |
| **Empty (first-time)** | Stats all 0. "🔍 Finding your matches…" + guidance text + "Browse All Jobs →" + "Complete Your Profile" |
| **Loading** | Skeleton shimmer on all placeholders |
| **Populated** | Full stats + top match cards |

#### S10: Business Rules

| Rule | Detail |
| ---- | ------ |
| Credit balance | Shown in header as "{N} credits remaining" |

#### S10: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "Browse Jobs →" | Header CTA | Navigate → S11 (Job Feed) |
| Click a job card | Card click | Navigate → S13 (Job Detail) |
| Click stat card | Card click | Navigate to relevant section |

#### S10: Navigation

| From | To |
| ---- | -- |
| S03: Verify (returning) / S09: Onboarding Complete | S11: Job Feed |
| — | S16: My Applications |
| — | S17: Resume Manager |
| — | S18: Profile |
| — | S19: Settings |

---

### S11: Job Feed

**Route**: `/dashboard/jobs`  
**Layout**: App shell with sidebar + main content (list layout)

#### S11: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header | Title | "Jobs" |
| Header | Count | "{N} matches found" |
| Header | Action | "⟳ Refresh" |
| Search bar | Text input | Placeholder: "Search by title, company, or keyword…" |
| Sort dropdown | Select | Relevance · Newest · Highest match |
| Filter chips | Toggleable | All Jobs · ≥ 80% Match · Remote · {Location} · Posted < 7d |
| Job card | Repeated | Company avatar · title · company · location · skill tags (✓ matched / ⚠ partial) · match score (color-coded) · time ago |

```mermaid
graph TB
    subgraph S11["S11: Job Feed"]
        Header["Jobs · {N} matches found · ⟳ Refresh"]
        Search["Search: title, company, keyword"]
        Sort["Sort: Relevance · Newest · Highest match"]
        Filters["Filters: All · ≥80% · Remote · Location · <7d"]
        Cards["Job Cards (repeated)<br/>avatar · title · company · location<br/>skill tags · score · time"]

        Header --- Search
        Search --- Sort
        Sort --- Filters
        Filters --- Cards
    end
```

#### S11: Business Rules

| Rule | Detail |
| ---- | ------ |
| Match score colors | High (≥80%): green · Mid (60–79%): orange · Low (<60%): red |
| Skill tag indicators | ✓ matched skill · ⚠ partial match |

#### S11: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Type in search bar | Keyboard input | Filter job list |
| Change sort | Dropdown select | Reorder job list |
| Toggle filter chip | Chip click | Filter job list |
| Click "✕" dismiss on job card | Icon click | Hide job from feed, show undo toast |
| Click "⟳ Refresh" | Button click | Re-fetch job data |
| Click a job card | Card click | Navigate → S13 (Job Detail) |

#### S11: Navigation

| From | To |
| ---- | -- |
| S10: Dashboard | S12: Saved Jobs (via filter) |
| — | S13: Job Detail |

---

### S12: Saved Jobs

> **Deferred to v2.** Saved Jobs is not in v1 scope. This screen is documented for future reference.

**Route**: `/dashboard/jobs?filter=saved`  
**Layout**: Same as Job Feed with "🔖 Saved" filter active

#### S12: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header | Count | "{N} saved jobs" |
| Sort | Dropdown | Date saved · Relevance · Highest match |
| Job cards | Repeated | Same as S11 + bookmark icon + "Saved Nd ago" |
| Footer | Text | "Showing all N saved jobs · Browse more jobs" |

#### S12: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click bookmark icon (unsave) | Icon click | Remove from saved, show undo toast |
| Click a job card | Card click | Navigate → S13 (Job Detail) |
| Click "Browse more jobs" | Footer link | Navigate → S11 (Job Feed) |

#### S12: Navigation

| From | To |
| ---- | -- |
| S11: Job Feed (via filter) | S13: Job Detail |
| — | S11: Job Feed |

---

### S13: Job Detail + Match Insights

**Route**: `/dashboard/jobs/{job_id}`  
**Layout**: 2-column (main content + sidebar)

#### S13: Components — Main Column

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Back button | Link | "← Back to Jobs" |
| Header | Job title | Title text |
| Header meta | Details | Company · location · type · posted time |
| Match score | Badge (large) | Score percentage, color-coded |
| About section | Heading + body | "About the role" + job description text |
| Requirements | Heading + bullets | "Requirements" + bullet list |
| Nice-to-have | Heading + bullets | "Nice to have" + bullet list |

#### S13: Components — Sidebar

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Match Breakdown | Card | 7 match signals, each with ✓ / ⚠ / ✕ icon |
| Skills Match | Card | Per-skill tags showing match status |
| Apply CTA | Button | "Start Application →" |
| Credit info | Text | Remaining credit count |

```mermaid
graph LR
    subgraph S13["S13: Job Detail"]
        subgraph Main["Main Column"]
            Back["← Back to Jobs"]
            JobHeader["Title · Company · Location · Type · Time"]
            Score["Match Score Badge"]
            About["About the role"]
            Reqs["Requirements"]
            Nice["Nice to have"]
        end
        subgraph Side["Sidebar"]
            Breakdown["Match Breakdown<br/>7 signals (✓/⚠/✕)"]
            SkillsMatch["Skills Match<br/>per-skill tags"]
            CTA["Start Application →"]
            Credits["Credit count"]
        end
    end
```

#### S13: Business Rules

| Rule | Detail |
| ---- | ------ |
| Match signals | 7 signals displayed with status icons |
| Credit info | Remaining credits shown near CTA |
| Score colors | ≥80%: green · 60–79%: orange · <60%: red |

#### S13: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "← Back to Jobs" | Link click | Navigate ← S11 (Job Feed) |
| Click "Start Application →" | Button click | Navigate → S14a (Application Generating) |

#### S13: Navigation

| From | To |
| ---- | -- |
| S11: Job Feed / S12: Saved Jobs | S14a: Application Workspace — Generating |

---

### S14a: Application Workspace — AI Generating

**Route**: `/dashboard/applications/{app_id}`  
**Layout**: 2-column (main + sidebar)

#### S14a: Components — Main Column

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Back link | Link | "← Back to Job Detail" |
| Header | Title | "Application: {title}" |
| Header meta | Status | "Company · Draft" |
| AI generation card | Card | AI avatar, "Generating cover letter…", skeleton lines, progress bar (e.g., 65%), "Analyzing job requirements and your profile…" |

#### S14a: Components — Sidebar

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Resume card | Card | Filename, "PRIMARY" badge, file size |
| Match card | Card | Match score + breakdown |

```mermaid
graph LR
    subgraph S14a["S14a: Application — Generating"]
        subgraph Main["Main"]
            Back["← Back to Job Detail"]
            Header["Application: {title}<br/>Company · Draft"]
            GenCard["AI Generating<br/>avatar · skeleton · progress 65%<br/>Analyzing job requirements…"]
        end
        subgraph Side["Sidebar"]
            Resume["Resume Card<br/>filename · PRIMARY · size"]
            Match["Match Card<br/>score + breakdown"]
        end
    end
```

#### S14a: States

| State | Display |
| ----- | ------- |
| **Generating** | Progress bar, skeleton lines, "Analyzing job requirements and your profile…" |
| **Error** | AI unavailable message with retry option |

#### S14a: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "← Back to Job Detail" | Link click | Navigate ← S13 |
| Generation completes | Auto | Transition → S14b (Review state) |

#### S14a: Navigation

| From | To |
| ---- | -- |
| S13: Job Detail | S14b: Application Workspace — Review |

---

### S14b: Application Workspace — Ready to Submit

**Route**: `/dashboard/applications/{app_id}`  
**Layout**: 2-column (main + sidebar)

#### S14b: Components — Main Column

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header | Title | "Application: {title}" |
| Header meta | Status | "Company · Draft — Ready for review" |
| Cover letter header | Section header | "Cover Letter" |
| Cover letter actions | Buttons | "⟳ Regenerate (Long / Short / Formal / Informal)" · "📋 Copy" |
| Cover letter editor | Editable textarea | Full cover letter text (~300 words) |
| Save action | Button | "Save Draft" |
| Submit action | Button (green) | "Submit Application ✓" |

#### S14b: Components — Sidebar

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Resume card | Card | Filename, badge, size + "Change resume" link |
| Match card | Card | Score + breakdown |
| Tip card | Info card | "💡 Tip: After submitting, you'll copy this cover letter to {Company}'s {ATS} form and upload your resume manually." |

```mermaid
graph LR
    subgraph S14b["S14b: Application — Review"]
        subgraph Main["Main"]
            Header["Application: {title}<br/>Draft — Ready for review"]
            CoverHeader["Cover Letter<br/>⟳ Regenerate (styles) · 📋 Copy"]
            Editor["Editable Textarea<br/>~300 words"]
            Actions["Save Draft · Submit Application ✓"]
        end
        subgraph Side["Sidebar"]
            Resume["Resume Card<br/>Change resume"]
            Match["Match Card"]
            Tip["💡 Tip: Copy cover letter<br/>to ATS form manually"]
        end
    end
```

#### S14b: Business Rules

| Rule | Detail |
| ---- | ------ |
| Human approval | Required before submission — no auto-submit |
| Cover letter | MUST be present to submit |

#### S14b: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Edit cover letter | Textarea input | Modify text in place |
| Click "⟳ Regenerate" | Button click + style select | Re-generate cover letter with selected style (long/short/formal/informal) |
| Click "📋 Copy" | Button click | Copy cover letter to clipboard |
| Click "Change resume" | Link click | Open resume selection |
| Click "Save Draft" | Button click | Save current state as draft |
| Click "Submit Application ✓" | Button click (green) | Submit application, navigate → S15a |

#### S14b: Navigation

| From | To |
| ---- | -- |
| S14a: Generating / S13: Job Detail | S15a: Submitted Confirmation |

---

### S15a: Application Submitted Confirmation

**Route**: `/dashboard/applications/{app_id}`  
**Layout**: Centered card on green gradient

#### S15a: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Celebration icon | Emoji | 🎉 |
| Heading | Title | "Application Submitted!" |
| Subheading | Subtitle | "{title} at {company}" |
| Next steps | Info box | Copy cover letter + apply on ATS · Download resume · Track in tracker · Daily digest mention |
| CTA 1 | Button | "Go to Tracker →" |
| CTA 2 | Link | "Browse More Jobs" |
| Credit info | Text | "1 credit used, {N} remaining" |

```mermaid
graph TB
    subgraph S15a["S15a: Submitted Confirmation"]
        Icon["🎉"]
        Heading["Application Submitted!"]
        Sub["{title} at {company}"]
        Steps["Next Steps<br/>1. Copy cover letter → apply on ATS<br/>2. Download resume<br/>3. Track in tracker<br/>4. Daily digest"]
        Credit["1 credit used, {N} remaining"]
        Actions["Go to Tracker → · Browse More Jobs"]

        Icon --- Heading
        Heading --- Sub
        Sub --- Steps
        Steps --- Credit
        Credit --- Actions
    end
```

#### S15a: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "Go to Tracker →" | Button click | Navigate → S16 (Tracker) |
| Click "Browse More Jobs" | Link click | Navigate → S11 (Job Feed) |

#### S15a: Navigation

| From | To |
| ---- | -- |
| S14b: Review | S16: Tracker |
| — | S11: Job Feed |

---

### S15b: Application Detail (Post-Submit)

**Route**: `/dashboard/applications/{app_id}`  
**Layout**: Simple centered content

> Apply does not track post-submission status. This page shows the submitted application for reference only.

#### S15b: Components — Main

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Back link | Link | "← Back to Applications" |
| Header | Title | Job title + company · location |
| Header meta | Status | "Applied {time}" |
| Status tag | Badge | "Applied" (green) |
| Cover letter | Read-only, scrollable | Submitted cover letter text |

#### S15b: Components — Sidebar

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Job details | Info card | Score · source · location · type |
| Resume used | Info card | Filename of the resume used |

#### S15b: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "← Back to Applications" | Link click | Navigate ← My Applications list |
| Click job details | Link | Navigate → S13 (Job Detail) |

#### S15b: Navigation

| From | To |
| ---- | -- |
| My Applications list | S13: Job Detail |

---

### S16: My Applications (List)

**Route**: `/dashboard/applications`  
**Layout**: App shell with sidebar + main content (list)

> Replaces the Kanban tracker. Apply tracks only `draft` and `applied` — no post-submission status tracking.

#### S16: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header | Title | "My Applications" |
| Header meta | Counts | "{N} total" |
| Filter tabs | Segmented control | All (default) / Drafts / Applied |
| Application row | Repeated card/row | Company avatar · title · company · location · status badge (Draft or Applied) · date |

#### S16: States

| State | Display |
| ----- | ------- |
| **Empty** | "No applications yet" + "Browse Jobs →" CTA |
| **Loading** | Skeleton shimmer on list |
| **Populated** | Application rows grouped or filterable by status |

#### S16: Business Rules

| Rule | Detail |
| ---- | ------ |
| Statuses | Draft, Applied |
| Sort | By date (newest first) |

#### S16: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click application row | Row click | Navigate → S15b (Application Detail) |
| Toggle filter tab | Tab click | Filter list by status |

#### S16: Navigation

| From | To |
| ---- | -- |
| S10: Dashboard (sidebar) | S15b: Application Detail |

---

### S17: Resume Manager

**Route**: `/dashboard/resumes`  
**Layout**: App shell with sidebar + main content

#### S17: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header | Title | "Resumes" |
| Header | Subtitle | "Manage your uploaded resumes" |
| Header | Action | "+ Upload Resume" |
| Upload limit | Info text | "Maximum 3 resumes" |
| Primary resume card | Card (highlighted border) | File icon · filename · "PRIMARY" tag · meta (size · upload date · "Used in N applications") · extracted skills tags · actions: Download, Replace |
| Secondary resume cards | Card(s) | Same structure as primary · actions: Set Primary, Delete |
| Tip | Info text | "The primary resume is auto-selected when starting new applications. You can change it per application." |

```mermaid
graph TB
    subgraph S17["S17: Resume Manager"]
        Header["Resumes · Manage your uploaded resumes<br/>+ Upload Resume"]
        Primary["Primary Resume Card (highlighted)<br/>filename · PRIMARY · size · date<br/>Used in N applications<br/>skills tags<br/>Download · Replace"]
        Secondary["Secondary Resume Cards<br/>Same structure<br/>Set Primary · Delete"]
        Tip["💡 Primary resume is auto-selected<br/>for new applications"]

        Header --- Primary
        Primary --- Secondary
        Secondary --- Tip
    end
```

#### S17: Business Rules

| Rule | Detail |
| ---- | ------ |
| Primary resume | Auto-selected when starting new applications |
| Usage tracking | Shows how many applications use each resume |

#### S17: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "+ Upload Resume" | Button click | Open upload flow |
| Click "Download" | Action click | Download resume file |
| Click "Replace" | Action click (primary) | Open file upload to replace |
| Click "Set Primary" | Action click (secondary) | Promote to primary resume |
| Click "Delete" | Action click (secondary) | Delete resume (with confirmation) |

#### S17: Navigation

| From | To |
| ---- | -- |
| Sidebar | Upload flow |

---

### S18: Profile

**Route**: `/dashboard/profile`  
**Layout**: App shell with sidebar + main content (form)

#### S18: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header | Title | "Profile" |
| Header | Action | "Save Changes" |
| Name | Text input | User's name |
| Region | Text input | User's region |
| Experience level | Single-select chips | Junior · Mid · Senior · Staff · Principal |
| Target roles | Tag input | Tags + text input for adding roles |
| Skills | Tag input | Tags + text input for adding skills |
| Remote preference | Single-select chips | Remote only · Hybrid · On-site · No preference |
| Hint | Info text | "Saving changes will recompute your job matches (may take a few minutes)" |

```mermaid
graph TB
    subgraph S18["S18: Profile"]
        Header["Profile · Save Changes"]
        Form["Name (text)<br/>Region (text)<br/>Experience Level (chips)<br/>Target Roles (tags + input)<br/>Skills (tags + input)<br/>Remote Preference (chips)"]
        Hint["⚠ Saving recomputes job matches"]

        Header --- Form
        Form --- Hint
    end
```

#### S18: Business Rules

| Rule | Detail |
| ---- | ------ |
| Match recomputation | Saving profile triggers match score recalculation (may take a few minutes) |

#### S18: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Edit any field | Input change | Mark form as dirty |
| Click "Save Changes" | Button click | Save profile, trigger recomputation |

#### S18: Navigation

| From | To |
| ---- | -- |
| Sidebar | S19: Settings (via sidebar) |

---

### S19: Settings

**Route**: `/dashboard/settings`  
**Layout**: App shell with sidebar + main content (sections)

#### S19: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Header | Title | "Settings" |
| **Notifications section** | | |
| Daily digest | Toggle | ON (default) |
| New high-match alerts | Toggle + threshold | ON (default), threshold ≥85% |
| Weekly recap | Toggle | OFF (default) |
| **Account section** | | |
| Email | Display + action | Current email + "Change" |
| Connected accounts | Display + action | Google/GitHub status + "Manage" |
| Export data | Action | "Download all your data (GDPR)" + "Export" button |
| **Plan section** | | |
| Current plan | Display | "Free Plan" |
| Limit info | Text | "5 credits on signup · 1 credit per application" |
| **Danger Zone section** | | |
| Delete account | Destructive action | "Delete Account" + "Permanently delete your account and all data" |

```mermaid
graph TB
    subgraph S19["S19: Settings"]
        Header["Settings"]
        Notif["Notifications<br/>Daily digest (ON) · High-match ≥85% (ON)<br/>Weekly recap (OFF)"]
        Account["Account<br/>Email · Connected accounts · Export data"]
        Plan["Plan<br/>Free Plan · Credit-based"]
        Danger["Danger Zone<br/>Delete Account"]

        Header --- Notif
        Notif --- Account
        Account --- Plan
        Plan --- Danger
    end
```

#### S19: Business Rules

| Rule | Detail |
| ---- | ------ |
| Credit system | 5 credits on signup, 1 per application |
| High-match threshold | Alerts for matches ≥85% |
| GDPR export | Download all user data |

#### S19: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Toggle notification | Toggle switch | Enable/disable notification type |
| Click "Change" (email) | Link click | Open email change flow |
| Click "Manage" (accounts) | Link click | Open OAuth management |
| Click "Export" | Button click | Trigger GDPR data export |
| Click "Delete Account" | Button click | Open → S20 (Delete Confirmation modal) |

#### S19: Navigation

| From | To |
| ---- | -- |
| Sidebar | S20: Delete Account Confirmation |

---

### S20: Delete Account Confirmation

**Route**: `/dashboard/settings` (modal overlay)  
**Layout**: Modal dialog over S19

#### S20: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Warning icon | Icon (red) | ⚠️ |
| Heading | Title (red) | "Delete your account?" |
| Message | Body text | "This action is permanent and cannot be undone." |
| Consequences | Bullet list | Profile + preferences · All resumes · All applications + cover letters · Complete history |
| Confirmation input | Text input (red border) | Type "DELETE" to confirm |
| Cancel button | Button | "Cancel" |
| Delete button | Destructive button | "Delete Account" (disabled until "DELETE" typed) |

```mermaid
graph TB
    subgraph S20["S20: Delete Account Confirmation"]
        Icon["⚠️"]
        Heading["Delete your account?"]
        Message["This action is permanent and cannot be undone."]
        Consequences["Will delete:<br/>• Profile + preferences<br/>• All resumes<br/>• All applications + cover letters<br/>• Complete history"]
        Input["Type DELETE to confirm"]
        Actions["Cancel · Delete Account (disabled)"]

        Icon --- Heading
        Heading --- Message
        Message --- Consequences
        Consequences --- Input
        Input --- Actions
    end
```

```mermaid
stateDiagram-v2
    [*] --> ModalOpen: Click Delete Account in Settings
    ModalOpen --> InputEmpty: Modal displayed
    InputEmpty --> InputPartial: User types
    InputPartial --> InputValid: Text matches "DELETE"
    InputValid --> Deleting: Click Delete Account
    Deleting --> Deleted: Cascade complete
    Deleted --> [*]: Redirect to Landing Page

    InputEmpty --> Cancelled: Click Cancel
    InputPartial --> Cancelled: Click Cancel
    Cancelled --> [*]: Return to Settings
```

#### S20: Business Rules

| Rule | Detail |
| ---- | ------ |
| Confirmation text | User MUST type exactly "DELETE" to enable the button |
| Cascade deletion | Deletes all data across R2 (files) + Redis (cache) + Postgres (records) |
| Irreversible | No recovery after confirmation |

#### S20: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Type in confirmation input | Keyboard input | Enable "Delete Account" when text === "DELETE" |
| Click "Cancel" | Button click | Close modal, return to S19 |
| Click "Delete Account" | Button click (enabled) | Delete all user data, redirect → S01 (Landing Page) |

#### S20: Navigation

| From | To |
| ---- | -- |
| S19: Settings | S01: Landing Page (after deletion) |

---

## Supplementary Screens

---

### S21: Empty States

These are context-specific empty states displayed within their parent screens when no data exists.

#### Dashboard Empty State

**Parent**: S10 (Dashboard)

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Stats | All cards | Show 0 |
| Icon | Emoji | 🔍 |
| Heading | Text | "Finding your matches…" |
| Guidance | Body text | Contextual help text |
| CTA 1 | Button | "Browse All Jobs →" |
| CTA 2 | Link | "Complete Your Profile" |

#### Tracker Empty State

**Parent**: S16 (Application Tracker)

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Icon | Emoji | 📝 |
| Heading | Text | "No applications yet" |
| Guidance | Body text | "Start by browsing jobs…" |
| CTA | Button | "Browse Jobs →" |

---

### S22: Loading States (Skeletons)

Skeleton placeholders shown while data is being fetched. Shimmer animation on all placeholder elements.

#### Dashboard Skeleton

**Parent**: S10 (Dashboard)

| Placeholder | Skeleton Element |
| ----------- | --------------- |
| Title | Shimmer rectangle |
| Subtitle | Shimmer rectangle (narrower) |
| Stat cards | 4 shimmer card rectangles |
| Job cards | 3 shimmer card rectangles with avatar, title, tags, score areas |

#### Job Feed Skeleton

**Parent**: S11 (Job Feed)

| Placeholder | Skeleton Element |
| ----------- | --------------- |
| Header | Shimmer rectangle |
| Search bar | Shimmer input rectangle |
| Filter chips | 4 shimmer pill shapes |
| Job cards | 3 shimmer cards with avatar, title, tag, and score areas |

---

### S23: Rate Limit / Out of Credits

**Route**: `/dashboard/jobs/{job_id}` (overlaid on job detail)  
**Layout**: Warning banner overlaid on S13 (Job Detail)

#### S23: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Banner | Warning (orange) | Icon ⏳ |
| Heading | Title | "Out of credits" |
| Message | Body text | Explanation of credit exhaustion |
| CTA 1 | Button | "🔖 Save for Later" |
| CTA 2 | Link | "Browse Other Jobs" |
| Alternative actions | Text list | Browse/save jobs · Edit profile · Review drafts · Update resume |

#### S23: Business Rules

| Rule | Detail |
| ---- | ------ |
| Credit system | Credits are purchased/earned (not daily reset). Free Plan also has a daily application cap of 2/day that resets at midnight UTC. |

#### S23: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "🔖 Save for Later" | Button click | Save job to bookmarks |
| Click "Browse Other Jobs" | Link click | Navigate → S11 (Job Feed) |

---

### S24: 404 Error Page

**Route**: Any invalid route  
**Layout**: Centered content

#### S24: Components

| Component | Element | Content / Spec |
| --------- | ------- | -------------- |
| Icon | Emoji | 🔍 |
| Error code | Large monospace text | "404" |
| Heading | Title | "Page not found" |
| Message | Body text | Helpful description |
| CTA 1 | Button | "Go to Dashboard" |
| CTA 2 | Link | "Browse Jobs" |

#### S24: Interactions

| Action | Trigger | Result |
| ------ | ------- | ------ |
| Click "Go to Dashboard" | Button click | Navigate → S10 (Dashboard) |
| Click "Browse Jobs" | Link click | Navigate → S11 (Job Feed) |

---

## Toast Notification System

**Position**: Bottom-right (desktop), bottom-center (mobile)  
**Auto-dismiss**: 4 seconds  
**Manual close**: ✕ button on all toasts

| Variant | Color | Icon | Example Title | Example Subtitle | Action |
| ------- | ----- | ---- | ------------- | ---------------- | ------ |
| Success | Green | ✓ | Application submitted | Senior Backend Engineer at Stripe | — |
| Info | Blue | 💾 | Draft saved | Auto-saved 2 seconds ago | — |
| Warning | Orange | ⚠ | 1 credit remaining | Purchase more credits | — |
| Undo | Gray | 🗑 | Job removed from saved | — | Undo (accent link) |
| Error | Red | ✕ | Submission failed | Please try again | Retry (link) |

```mermaid
graph LR
    subgraph Toast["Toast Notification"]
        Icon["Icon (variant)"]
        Content["Title + Subtitle"]
        Action["Action (optional)"]
        Close["✕ Close"]

        Icon --- Content
        Content --- Action
        Action --- Close
    end
```

### Toast Behavior

| Property | Value |
| -------- | ----- |
| Position (desktop) | Bottom-right |
| Position (tablet/mobile) | Bottom-center |
| Auto-dismiss duration | 4 seconds |
| Manual dismiss | ✕ button on all toasts |
| Stack behavior | New toasts push older ones up |

---

## Email Templates

> **Deferred to v2.** Email notifications are not in v1 scope.

### Daily Digest Email

| Property | Value |
| -------- | ----- |
| **Trigger** | 8am UTC daily |

#### Structure

| Section | Content |
| ------- | ------- |
| Header | Logo + "Your Daily Job Digest" + formatted date |
| New Matches (🆕) | Job title · company · location · match score |
| Drafts Pending (📝) | Count of pending drafts |
| Weekly Summary (📊) | Submitted count · Interviewing count · New matches count |
| CTA | "Open Apply →" |
| Footer | Unsubscribe link · Manage preferences link |

---

## Responsive Behavior

| Breakpoint | Width | Sidebar | Cards | Toasts | Applications |
| ---------- | ----- | ------- | ----- | ------ | ------------ |
| Desktop | ≥1024px | Full sidebar visible | Side-by-side layout | Bottom-right | Full list |
| Tablet | 768–1023px | Collapsed / overlay | Stacked layout | Bottom-center | Full list |
| Mobile | <768px | Hidden / hamburger menu | Full-width stacked | Bottom-center | Full list |

```mermaid
graph TB
    subgraph Desktop["Desktop ≥1024px"]
        D_Sidebar["Full Sidebar"]
        D_Content["Side-by-side Cards"]
        D_Toast["Toasts: Bottom-right"]
        D_Apps["Applications List"]
    end

    subgraph Tablet["Tablet 768–1023px"]
        T_Sidebar["Collapsed Sidebar"]
        T_Content["Stacked Cards"]
        T_Toast["Toasts: Bottom-center"]
        T_Apps["Applications List"]
    end

    subgraph Mobile["Mobile <768px"]
        M_Sidebar["Hamburger Menu"]
        M_Content["Full-width Cards"]
        M_Toast["Toasts: Bottom-center"]
        M_Apps["Applications List"]
    end
```
