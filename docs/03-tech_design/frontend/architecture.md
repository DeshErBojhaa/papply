# Frontend Architecture

**Status**: draft
**Date**: 2026-02-22
**Source**: [architecture-v2.md](../../01-discovery/architecture-v2.md) sections 6, 18, 19

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | 17 API client methods missing from Section 8: getApplications, getApplication, deleteApplication, getEvents, generateCoverLetter, generateFormAnswers, getJobInsights, getResumes, getResume, updateResume, deleteResume, downloadResume, completeOnboarding, getOnboardingSuggestions, deleteAccount, exportData, getNotificationPrefs, updateNotificationPrefs | Added missing methods to client table |
| 2 | 6 TanStack Query keys missing: `['events', appId]`, `['stats']`, `['job-insights', jobId]`, `['notification-prefs']`, `['onboarding-suggestions']`, `['resume', id]` | Added to query key table |
| 3 | No accessibility (a11y) section — critical for a production app | Added Section 19: Accessibility |
| 4 | Missing loading/empty states for Profile, Settings, Notes, expired Job | Added to Section 11 |
| 5 | Daily limit alternative actions unspecified | Added concrete alternatives |
| 6 | Server vs client component split not specified | Added Section 15.1 |
| 7 | Lazy loading targets incomplete | Added specific targets |
| 8 | Bundle size budget absent | Added budget target |

---

## 1. Overview

The Apply frontend is a Next.js 14+ application using the App Router. Server-side rendering handles the landing page for SEO. All authenticated pages use client components for interactive UI. The design system is built on shadcn/ui + Tailwind CSS for consistent, accessible components. TanStack Query manages all server state with caching, deduplication, and background refetching. Forms use React Hook Form with Zod schemas for type-safe validation. Authentication is handled by the Go backend — it issues HS256 JWTs stored in an `apply_session` HttpOnly cookie. The frontend has no auth deps: no token handling, no `Authorization` headers, just `credentials: 'include'`.

The frontend communicates exclusively with the Go backend via REST API. There is no direct database access from the frontend.

---

## 2. Tech Stack

| Layer | Choice | Rationale |
|-------|--------|-----------|
| Framework | Next.js 14+ (App Router) | SSR for landing page SEO, client components for interactive UI, file-based routing |
| UI Components | shadcn/ui | Copy-paste components, fully customizable, Tailwind-native, accessible by default |
| Styling | Tailwind CSS | Utility-first, consistent with shadcn/ui, no runtime CSS overhead |
| Server State | TanStack Query (React Query) | Cache management, optimistic updates, background refetch, request deduplication |
| Auth | Go backend (cookie-based) | Go issues HS256 JWT in `apply_session` HttpOnly cookie. Frontend reads auth state via `GET /v1/auth/session`. No frontend auth library needed. |
| Forms | React Hook Form + Zod | Type-safe validation, minimal re-renders, declarative schema definition |
| Icons | Lucide React | Consistent with shadcn/ui icon style, tree-shakeable |
| Toasts | sonner (or custom) | Lightweight, accessible, supports undo actions within dismiss window |

---

## 3. Application Structure

```mermaid
graph TB
    subgraph Pages["App Router"]
        Landing["/ Landing (SSR)"]
        Auth["/auth/*"]
        Onboarding["/onboarding/*"]
        Dashboard["/dashboard/*"]
    end

    subgraph Layouts["Layout"]
        RootLayout["Root Layout<br/>Auth + Toast + Query providers"]
        DashboardLayout["Dashboard Layout<br/>Sidebar + Header + Main"]
    end

    subgraph Features["Feature Components"]
        Jobs["jobs/ — cards, filters, detail, match"]
        Apps["applications/ — workspace, tracker, notes"]
        Resumes["resumes/ — upload, card, progress"]
        OnboardingSteps["onboarding/ — steps 1-5, complete"]
    end

    subgraph Shared["Shared"]
        SharedComponents["LoadingSkeleton, EmptyState,<br/>ConfirmDialog, DeleteConfirm,<br/>ToastProvider, CountdownTimer"]
    end

    subgraph Hooks["Hooks"]
        HooksList["use-jobs, use-saved-jobs,<br/>use-applications, use-notes,<br/>use-profile, use-resumes,<br/>use-daily-limit, use-toast"]
    end

    subgraph Infra["Infrastructure"]
        APIClient["API Client (lib/api.ts)"]
        AuthCtx["Auth Context (lib/auth-context.tsx)"]
        Middleware["Next.js Middleware (middleware.ts)"]
    end

    Pages --> Layouts
    Dashboard --> DashboardLayout
    DashboardLayout --> Features
    Features --> Shared
    Features --> Hooks
    Hooks --> APIClient
    Features --> AuthCtx
    Middleware -->|"reads apply_session cookie"| Middleware
```

---

## 4. Screen Map (22 Screens)

| # | Route | Screen Name | Auth | Data Dependencies |
|---|-------|-------------|------|-------------------|
| 1 | `/` | Landing Page | No | None |
| 2 | `/auth/signin` | Sign In | No | None |
| 3 | `/auth/verify` | Check Your Email | No | None |
| 4 | `/onboarding` (step 1) | Basic Info | Yes | None |
| 5 | `/onboarding` (step 2) | Target Roles | Yes | None |
| 6 | `/onboarding` (step 3) | Skills & Preferences | Yes | None |
| 7 | `/onboarding` (step 4) | Resume Upload | Yes | None |
| 8 | `/onboarding` (step 5) | AI Profile Review | Yes | Profile, parsed resume |
| 9 | `/onboarding/complete` | Onboarding Complete | Yes | None |
| 10 | `/dashboard` | Dashboard | Yes | Stats, top matches, daily limit |
| 11 | `/dashboard/jobs` | Job Feed | Yes | Jobs (paginated), filters, saved jobs |
| 12 | `/dashboard/jobs?filter=saved` | Saved Jobs | Yes | Saved jobs list |
| 13 | `/dashboard/jobs/[id]` | Job Detail | Yes | Job, match score, daily limit |
| 14 | `/dashboard/jobs/[id]` (limit state) | Daily Limit Reached | Yes | Daily limit, reset time |
| 15 | `/dashboard/applications` | Application Tracker | Yes | Applications list |
| 16 | `/dashboard/applications/[id]` (generating) | Application Workspace — Generating | Yes | Application, resume |
| 17 | `/dashboard/applications/[id]` (review) | Application Workspace — Review | Yes | Application draft, resume, match |
| 18 | `/dashboard/applications/[id]` (submitted) | Submitted Confirmation | Yes | Application, daily limit |
| 19 | `/dashboard/applications/[id]` (detail) | Application Detail | Yes | Application, notes, timeline |
| 20 | `/dashboard/resumes` | Resume Manager | Yes | Resumes list |
| 21 | `/dashboard/profile` | Edit Profile | Yes | Profile |
| 22 | `/dashboard/settings` | Settings | Yes | User account, plan |

Screens 13/14 and 16/17/18/19 share routes but render different states based on application/limit status. The frontend determines which state to show from the API response.

---

## 5. Navigation Architecture

### Sidebar Structure

Present on all authenticated `/dashboard/*` pages. Consistent icon + label pattern:

| Icon | Label | Route | Badge |
|------|-------|-------|-------|
| Home | Dashboard | `/dashboard` | — |
| Briefcase | Jobs | `/dashboard/jobs` | New match count |
| FileText | Applications | `/dashboard/applications` | — |
| FileUp | Resumes | `/dashboard/resumes` | — |
| User | Profile | `/dashboard/profile` | — |
| Settings | Settings | `/dashboard/settings` | — |

The Apply logo in the sidebar header links back to `/dashboard`.

### Route Hierarchy and Responsive Behavior

```mermaid
graph LR
    subgraph "Route Hierarchy"
        Root["/"] --> AuthRoutes["/auth/*"]
        Root --> OnboardingRoutes["/onboarding/*"]
        Root --> DashboardRoot["/dashboard"]

        DashboardRoot --> JobsIndex["/dashboard/jobs"]
        DashboardRoot --> AppsIndex["/dashboard/applications"]
        DashboardRoot --> ResumesPage["/dashboard/resumes"]
        DashboardRoot --> ProfilePage["/dashboard/profile"]
        DashboardRoot --> SettingsPage["/dashboard/settings"]

        JobsIndex --> JobDetail["/dashboard/jobs/[id]"]
        AppsIndex --> AppDetail["/dashboard/applications/[id]"]
    end
```

```mermaid
graph TD
    subgraph "Responsive Sidebar Behavior"
        Desktop["Desktop (>= 1024px)<br/>Full sidebar: icon + label<br/>240px fixed width"]
        Tablet["Tablet (768px - 1023px)<br/>Collapsed sidebar: icons only<br/>64px fixed width"]
        Mobile["Mobile (< 768px)<br/>Hamburger menu in header<br/>Slide-out overlay navigation"]
    end

    Desktop -->|"viewport shrinks"| Tablet
    Tablet -->|"viewport shrinks"| Mobile
    Mobile -->|"viewport grows"| Tablet
    Tablet -->|"viewport grows"| Desktop
```

---

## 6. Key User Journey Flows

### 6.1 Onboarding Flow

```mermaid
flowchart TD
    Landing["/ Landing Page"] --> SignIn["/auth/signin"]
    SignIn --> Verify["/auth/verify<br/>Check Your Email"]
    Verify --> Step1["Step 1: Basic Info<br/>Name, region, seniority"]
    Step1 --> Step2["Step 2: Target Roles<br/>Multi-select + freeform"]
    Step2 --> Step3["Step 3: Skills & Preferences<br/>Tags, remote pref, employment type"]
    Step3 --> Step4["Step 4: Resume Upload<br/>Drop zone > Upload > AI Parse"]
    Step4 --> Step5["Step 5: AI Profile Review<br/>(optional, skippable)"]
    Step5 --> Complete["/onboarding/complete<br/>All Set!"]
    Complete --> Dashboard["/dashboard"]

    Step4 -->|"Upload states"| Upload1["Drop zone<br/>Drag-and-drop or browse<br/>PDF/DOCX, 5MB max"]
    Upload1 --> Upload2["Uploading<br/>Progress bar + time remaining"]
    Upload2 --> Upload3["AI Parsing<br/>Progressive checklist:<br/>Name, experience, skills"]
    Upload3 --> Step5

    Step5 -->|"AI suggestions"| Suggestion["Cards with Accept/Reject:<br/>Add skills from resume?<br/>Update seniority level?<br/>Add target roles?"]
```

### 6.2 Job Feed to Application Flow

```mermaid
flowchart TD
    Feed["/dashboard/jobs<br/>Job Feed"] --> Filters["Filter Tabs<br/>All | >= 80% | Remote | Berlin | < 7d | Saved"]
    Filters --> Sort["Sort<br/>Relevance | Newest | Highest Match"]
    Sort --> Cards["Job Card List<br/>Score badge + bookmark toggle"]
    Cards -->|"click card"| Detail["/dashboard/jobs/[id]<br/>Job Detail"]

    Detail --> MatchBreakdown["Match Score + 7-Signal Breakdown<br/>Title, skills, seniority, remote,<br/>region, employment, recency"]
    Detail --> SkillsMatch["Skills Match<br/>Go, PostgreSQL, Docker, etc."]

    Detail -->|"click Apply"| LimitCheck{Daily limit<br/>reached?}

    LimitCheck -->|"Yes"| LimitScreen["Daily Limit Reached<br/>Countdown timer to reset<br/>Actions: Save Job, Browse More,<br/>Review Drafts, Update Profile"]

    LimitCheck -->|"No"| Generating["/dashboard/applications/[id]<br/>Generating State<br/>AI creating cover letter<br/>Progress indicator"]

    Generating --> Review["Review State<br/>Editable cover letter<br/>Resume card + match sidebar"]

    Review --> Edit["Edit cover letter"]
    Review --> Regenerate["Regenerate cover letter"]
    Review --> ChangeResume["Change resume"]
    Edit --> Review
    Regenerate --> Review
    ChangeResume --> Review

    Review -->|"Save Draft"| Draft["Draft saved<br/>(toast confirmation)"]
    Draft --> Review

    Review -->|"Submit Application"| Confirmation["/dashboard/applications/[id]<br/>Submitted Confirmation<br/>Celebration + next steps"]

    Confirmation --> CopyLetter["Copy cover letter"]
    Confirmation --> DownloadResume["Download resume"]
    Confirmation --> Tracker["/dashboard/applications<br/>Tracker updated"]
```

### 6.3 Application Lifecycle Flow

```mermaid
flowchart TD
    Submitted["Application Submitted"] --> AppDetail["/dashboard/applications/[id]<br/>Application Detail"]

    AppDetail --> Header["Header<br/>Job title, company, location<br/>Time since applied, status badge"]

    AppDetail --> StatusUpdate["Status Update Actions"]
    StatusUpdate --> PhoneScreen["Phone Screen"]
    StatusUpdate --> OnSite["On-site"]
    StatusUpdate --> Offer["Offer"]
    StatusUpdate --> Rejected["Rejected"]
    StatusUpdate --> Withdraw["Withdraw"]

    AppDetail --> CoverLetter["Submitted Cover Letter<br/>(read-only)"]

    AppDetail --> Notes["Notes Section<br/>Timestamped notes<br/>Add new note form"]

    AppDetail --> Timeline["Timeline<br/>Submitted, Draft created,<br/>Job discovered, Status changes"]

    AppDetail --> JobSidebar["Job Details Sidebar<br/>Match score, source,<br/>location, type"]
```

---

## 7. State Management Architecture

### 7.1 Server State (TanStack Query)

All server data flows through TanStack Query hooks. Query keys are structured arrays for granular cache invalidation.

| Query Key | Endpoint | Stale Time | Refetch Strategy | Optimistic |
|-----------|----------|------------|------------------|------------|
| `['jobs', filters]` | `GET /v1/jobs` | 5 min | On window focus | No |
| `['job', id]` | `GET /v1/jobs/{id}` | 10 min | No | No |
| `['match', jobId]` | `GET /v1/jobs/{id}/match` | 15 min | No | No |
| `['saved-jobs']` | `GET /v1/saved-jobs` | 1 min | On mutation | Yes |
| `['applications']` | `GET /v1/applications` | 2 min | On mutation | No |
| `['application', id]` | `GET /v1/applications/{id}` | 2 min | On mutation | No |
| `['notes', appId]` | `GET /v1/applications/{id}/notes` | 1 min | On mutation | Yes |
| `['daily-limit']` | `GET /v1/users/me/daily-limit` | 1 min | After submit | No |
| `['resumes']` | `GET /v1/resumes` | 5 min | After upload | No |
| `['resume-parse', id]` | `GET /v1/resumes/{id}/parse-status` | — | Poll 2s while parsing | No |
| `['profile']` | `GET /v1/users/me` | 10 min | No | No |
| `['stats']` | `GET /v1/users/me/stats` | 5 min | On window focus | No |
| `['events', appId]` | `GET /v1/applications/{id}/events` | 5 min | On mutation | No |
| `['job-insights', jobId]` | `POST /v1/jobs/{id}/insights` | 30 min | No | No |
| `['resume', id]` | `GET /v1/resumes/{id}` | 10 min | No | No |
| `['notification-prefs']` | `GET /v1/notifications/preferences` | 10 min | No | No |
| `['onboarding-suggestions']` | `GET /v1/users/me/onboarding/suggestions` | — | Once | No |

### 7.2 Client State (Minimal)

Client-only state is deliberately minimal. Most UI state derives from server state or URL parameters.

| State | Storage | Scope |
|-------|---------|-------|
| Toast queue | Context (or zustand) | Global |
| Sidebar open/closed | Local state | Dashboard layout |
| Tracker view mode (board/list) | `localStorage` | Tracker page |
| Onboarding step index | URL or local state | Onboarding wizard |
| Job feed active filters | URL search params | Job feed page |
| Job feed sort order | URL search params | Job feed page |

Filters and sort are stored in URL search params so that bookmarking and sharing URLs preserves the view state.

### 7.3 Optimistic Updates

**Saved Jobs Bookmark Toggle:**

```
User clicks bookmark on job card
  -> Immediately update UI (toggle bookmark icon)
  -> Mutate: POST /v1/saved-jobs or DELETE /v1/saved-jobs/{id}
  -> On success: invalidate ['saved-jobs'] query
  -> On error: rollback UI to previous state, show error toast
```

The `useSavedJobs` hook captures the previous query data in `onMutate`, updates the cache optimistically, and rolls back in `onError` using the snapshot.

**Note Creation:**

```
User submits note form
  -> Immediately append note to notes list in UI
  -> Mutate: POST /v1/applications/{id}/notes
  -> On success: invalidate ['notes', appId] to get server-assigned ID and timestamp
  -> On error: remove optimistic note, show error toast
```

---

## 8. API Client Layer

The API client is a typed wrapper around `fetch` that handles authentication, error parsing, and response typing. It lives in `lib/api.ts`.

### Client Methods

| Method | Endpoint | Purpose |
|--------|----------|---------|
| `getJobs(params)` | `GET /v1/jobs` | Job feed with filters/sort/pagination |
| `getJob(id)` | `GET /v1/jobs/{id}` | Job detail |
| `getMatchScore(jobId)` | `GET /v1/jobs/{id}/match` | Match breakdown for current user |
| `saveJob(jobId)` | `POST /v1/saved-jobs` | Bookmark a job |
| `unsaveJob(jobId)` | `DELETE /v1/saved-jobs/{jobId}` | Remove bookmark |
| `getSavedJobs(params)` | `GET /v1/saved-jobs` | List bookmarked jobs |
| `startApplication(jobId)` | `POST /v1/applications` | Create draft + trigger AI generation |
| `updateApplication(id, data)` | `PATCH /v1/applications/{id}` | Save edits to draft |
| `submitApplication(id)` | `POST /v1/applications/{id}/submit` | Submit with state validation |
| `updateStatus(id, status, sub)` | `POST /v1/applications/{id}/status` | Transition application status |
| `addNote(appId, content)` | `POST /v1/applications/{id}/notes` | Add timestamped note |
| `getNotes(appId)` | `GET /v1/applications/{id}/notes` | List application notes |
| `getDailyLimit()` | `GET /v1/users/me/daily-limit` | Remaining apps + reset time |
| `uploadResume(file)` | `POST /v1/resumes` | Multipart file upload |
| `getResumeParseStatus(id)` | `GET /v1/resumes/{id}/parse-status` | Poll AI parsing progress |
| `getProfile()` | `GET /v1/users/me` | Current user profile |
| `updateProfile(data)` | `PUT /v1/users/me` | Update profile fields |
| `deleteAccount()` | `DELETE /v1/users/me` | Delete account + all data (GDPR) |
| `exportData()` | `POST /v1/users/me/export` | Request GDPR data export |
| `completeOnboarding()` | `POST /v1/users/me/onboarding` | Complete onboarding, trigger matches |
| `getOnboardingSuggestions()` | `GET /v1/users/me/onboarding/suggestions` | AI profile suggestions |
| `getUserStats()` | `GET /v1/users/me/stats` | Dashboard statistics |
| `getApplications(params)` | `GET /v1/applications` | List applications with filters |
| `getApplication(id)` | `GET /v1/applications/{id}` | Application detail with timeline |
| `deleteApplication(id)` | `DELETE /v1/applications/{id}` | Withdraw/delete application |
| `getEvents(appId)` | `GET /v1/applications/{id}/events` | Application event timeline |
| `deleteNote(appId, noteId)` | `DELETE /v1/applications/{id}/notes/{nid}` | Delete a note |
| `generateCoverLetter(appId)` | `POST /v1/applications/{id}/generate-cover-letter` | Regenerate cover letter |
| `generateFormAnswers(appId)` | `POST /v1/applications/{id}/generate-form-answers` | Generate form answers |
| `getJobInsights(jobId)` | `POST /v1/jobs/{id}/insights` | AI job insights |
| `getResumes()` | `GET /v1/resumes` | List all resumes |
| `getResume(id)` | `GET /v1/resumes/{id}` | Resume metadata |
| `updateResume(id, data)` | `PUT /v1/resumes/{id}` | Update label, focus role, primary |
| `deleteResume(id)` | `DELETE /v1/resumes/{id}` | Delete resume + R2 file |
| `downloadResume(id)` | `GET /v1/resumes/{id}/download` | Get signed download URL |
| `getNotificationPrefs()` | `GET /v1/notifications/preferences` | Notification preferences |
| `updateNotificationPrefs(data)` | `PUT /v1/notifications/preferences` | Update preferences |

The client is a thin `fetch` wrapper with `credentials: 'include'` (browser sends `apply_session` cookie automatically), JSON parsing, and typed error handling (`ApiError` with status, message, code). It lives in `lib/api.ts`. No token injection needed — the cookie is sent automatically.

### Hook Integration Pattern

Each TanStack Query hook wraps the API client. Query hooks configure stale times and refetch behavior; mutation hooks handle optimistic updates and cache invalidation.

```typescript
// Query hook example — hooks/use-jobs.ts
export function useJobs(filters: JobFilters) {
  const api = useApiClient();
  return useQuery({
    queryKey: ['jobs', filters],
    queryFn: () => api.getJobs(filters),
    staleTime: 5 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

// Mutation hook with optimistic update — hooks/use-saved-jobs.ts
export function useSaveJob() {
  const api = useApiClient();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (jobId: string) => api.saveJob(jobId),
    onMutate: async (jobId) => {
      await queryClient.cancelQueries({ queryKey: ['saved-jobs'] });
      const previous = queryClient.getQueryData(['saved-jobs']);
      queryClient.setQueryData(['saved-jobs'], (old) => [...old, { jobId }]);
      return { previous };
    },
    onError: (_err, _jobId, ctx) => queryClient.setQueryData(['saved-jobs'], ctx?.previous),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['saved-jobs'] }),
  });
}
```

---

## 9. Component Architecture

### 9.1 Component Hierarchy — Key Pages

**Dashboard:**

```mermaid
graph TD
    DashboardPage["/dashboard page.tsx"]
    DashboardPage --> DashLayout["DashboardLayout"]
    DashLayout --> Sidebar["Sidebar"]
    DashLayout --> Header["Header"]
    DashLayout --> Main["Main Content"]
    Main --> StatCards["Stat Cards<br/>Active apps, matches today,<br/>response rate, remaining"]
    Main --> TopMatches["Top Matches<br/>2-3 highest scoring job cards"]
    Main --> QuickActions["Quick Actions<br/>Browse Jobs, Upload Resume"]
```

**Job Feed:**

```mermaid
graph TD
    JobFeedPage["/dashboard/jobs page.tsx"]
    JobFeedPage --> DashLayout["DashboardLayout"]
    DashLayout --> Main["Main Content"]
    Main --> FilterTabs["JobFilters<br/>All | >= 80% | Remote | Berlin | < 7d | Saved"]
    Main --> SortDropdown["JobSort<br/>Relevance | Newest | Highest Match"]
    Main --> JobCardList["Job Card List"]
    JobCardList --> JobCard1["JobCard<br/>Title, company, score badge,<br/>bookmark toggle, tags"]
    JobCardList --> JobCard2["JobCard"]
    JobCardList --> JobCardN["JobCard..."]
    Main --> Pagination["Pagination"]
```

**Application Workspace:**

```mermaid
graph TD
    AppWorkspace["/dashboard/applications/[id] page.tsx"]
    AppWorkspace --> DashLayout["DashboardLayout"]
    DashLayout --> Main["Main Content"]

    Main -->|"status: generating"| Generating["WorkspaceGenerating<br/>AI progress indicator<br/>Resume card"]

    Main -->|"status: review"| Review["WorkspaceReview<br/>Editable cover letter<br/>Regenerate / Copy actions<br/>Save Draft / Submit buttons"]

    Main -->|"status: submitted (first view)"| Confirmation["SubmittedConfirmation<br/>Celebration + next steps<br/>Copy letter, download resume"]

    Main -->|"status: submitted (return)"| Detail["ApplicationDetail<br/>Cover letter (read-only)<br/>Status actions<br/>Notes timeline"]

    Review --> MatchSidebar["Match Summary Sidebar<br/>Score, breakdown, skills"]
    Review --> ResumeCard["Resume Card<br/>Selected resume + change option"]
```

**Application Tracker:**

```mermaid
graph TD
    TrackerPage["/dashboard/applications page.tsx"]
    TrackerPage --> DashLayout["DashboardLayout"]
    DashLayout --> Main["Main Content"]

    Main --> ViewToggle["View Toggle: Board | List"]

    ViewToggle -->|"Board view (default)"| KanbanBoard["Kanban Board (CSS Grid)"]
    KanbanBoard --> ColDraft["Draft<br/>(count badge)"]
    KanbanBoard --> ColSubmitted["Submitted<br/>(count badge)"]
    KanbanBoard --> ColInterviewing["Interviewing<br/>(count badge)"]
    KanbanBoard --> ColOffer["Offer<br/>(count badge)"]
    KanbanBoard --> ColRejected["Rejected<br/>(count badge)"]

    ColDraft --> Card1["ApplicationCard<br/>Company initial, title,<br/>company, location,<br/>sub_status, time"]

    ViewToggle -->|"List view"| ListView["Table Format<br/>Status | Title | Company | Date"]
```

Kanban board uses CSS grid (no drag-and-drop in v1). Each column maps to a canonical application status. Interviewing cards show sub-status labels (Phone Screen, On-site, Technical, Final Round). Board view is the default; list view is the toggle alternative. On mobile (< md), list view is forced due to space constraints.

### 9.2 Shared Components

| Component | Key Props | Behavior |
|-----------|-----------|----------|
| `LoadingSkeleton` | `variant: 'dashboard' \| 'feed' \| 'detail' \| 'tracker' \| 'workspace'` | Shimmer placeholder matching real layout; prevents layout shift |
| `EmptyState` | `icon, title, description, cta: { label, href }` | Friendly guidance for first-time users or empty data |
| `ConfirmDialog` | `title, description, confirmLabel, onConfirm, onCancel` | Generic confirmation modal for non-destructive actions |
| `DeleteConfirm` | `title, consequences: string[], onConfirm` | Type "DELETE" to confirm; button disabled until exact match |
| `ToastProvider` | `children` | Toast container wrapping app; manages queue and positioning |
| `CountdownTimer` | `resetTime: Date` | HH:MM:SS countdown to daily application limit reset |

---

## 10. Toast Notification System

### 10.1 Toast Variants

| Variant | Color | Icon | Example Message | Actions |
|---------|-------|------|-----------------|---------|
| Success | Green | Checkmark | "Application submitted — Senior Backend Engineer at Stripe" | Dismiss |
| Save | Blue | Disk | "Draft saved — Auto-saved 2 seconds ago" | Dismiss |
| Warning | Amber | Alert | "1 application remaining today — Limit resets at midnight UTC" | Dismiss |
| Undo | Gray | Trash | "Job removed from saved" | Undo, Dismiss |
| Error | Red | X | "Submission failed — Please try again." | Retry, Dismiss |

### 10.2 Toast Trigger Map

| User Action | Toast Variant | Message |
|-------------|---------------|---------|
| Application submitted | Success | "Application submitted" |
| Draft auto-saved | Save | "Draft saved — Auto-saved Ns ago" |
| Cover letter regenerated | Success | "Cover letter regenerated" |
| Job bookmarked | Save | "Job saved" |
| Job un-bookmarked | Undo | "Job removed from saved" + Undo action |
| First daily app submitted | Warning | "1 application remaining today" |
| API error on submit | Error | "Submission failed" + Retry action |
| Profile updated | Success | "Profile updated — Recomputing matches" |
| Resume uploaded | Success | "Resume uploaded — Parsing skills" |
| Resume deleted | Undo | "Resume deleted" |
| Note added | Success | "Note added" |

### 10.3 Implementation

`ToastProvider` wraps the root layout. The `useToast` hook exposes a simple imperative API:

```typescript
const { toast } = useToast();

toast.success("Application submitted");
toast.save("Draft saved — Auto-saved 2s ago");
toast.warning("1 application remaining today");
toast.undo("Job removed from saved", { onUndo: () => restoreJob(jobId) });
toast.error("Submission failed", { onRetry: () => submitApplication(id) });
```

### 10.4 Behavior

| Property | Value |
|----------|-------|
| Position (desktop) | Bottom-right |
| Position (mobile) | Bottom-center |
| Max visible | 3 |
| Auto-dismiss | 4 seconds |
| Queue | Additional toasts queue behind visible ones |
| Undo window | Callback must fire within 4s before toast dismisses |
| Stack direction | Vertical, newest on top |
| Dismiss | Click X button or swipe on mobile |

---

## 11. Loading, Empty, and Error States

### 11.1 Skeleton Loading Variants

Every data-dependent page renders a shimmer skeleton matching the real layout to prevent layout shift.

| Page | Skeleton Elements |
|------|-------------------|
| Dashboard | 4 stat card rectangles, 2 job card shapes for top matches |
| Job Feed | Filter tabs bar, 5 job card shapes with score badge placeholders |
| Job Detail | Title block, description block, match breakdown (7 lines), skills row |
| Application Workspace | Cover letter textarea block, resume card block, match sidebar block |
| Tracker | Column headers (Draft, Submitted, etc.) + card placeholders per column |

### 11.2 Empty States

| Page | Illustration | Message | CTA |
|------|-------------|---------|-----|
| Dashboard | Scanning animation | "Finding your matches..." — scanning takes a few hours. Stats show 0/0/0. | Browse All Jobs, Complete Your Profile |
| Tracker | Empty board illustration | "No applications yet" | Browse Jobs |
| Job Feed (filtered) | No results icon | "No matches found" — filters may be too narrow | Clear Filters, Adjust Your Profile |
| Resumes | Upload illustration | "No resumes uploaded" | Upload Resume |
| Profile | — | N/A (profile always exists after onboarding) | — |
| Settings | — | N/A (settings page always has content) | — |
| Notes (application detail) | Notepad icon | "No notes yet — add your first note" | Focus note input |
| Expired Job | Warning icon | "This job is no longer active" | Browse Active Jobs |

### 11.3 Error States

| Scenario | Behavior |
|----------|----------|
| API timeout | Retry button replaces content area; error toast notification |
| 404 page | Friendly "Page not found" with search icon; CTAs: Go to Dashboard, Browse Jobs |
| AI generation failure | Cover letter textarea shows "Generation failed" with manual writing option |
| Resume parse failure | Resume card renders without skills; `parse_status: failed`; resume still usable |
| Network offline | Global banner at top: "You're offline. Some features may not work." |

---

## 12. Form Handling

All forms follow a consistent pattern using React Hook Form for state management and Zod for schema validation.

### Pattern

```
1. Define Zod schema (shared with backend contracts where possible)
2. Create React Hook Form with zodResolver
3. Inline field-level error messages
4. Server-side validation as backup — display server errors via toast
5. Disable submit button while submitting (prevent double-submit)
```

### Key Forms

| Form | Location | Fields | Validation |
|------|----------|--------|------------|
| Basic Info (onboarding) | Step 1 | Name, region (select), seniority (5-level select) | Required name, valid region |
| Target Roles (onboarding) | Step 2 | Role chips (multi-select) + freeform input | At least 1 role selected |
| Skills & Preferences (onboarding) | Step 3 | Skill tags, remote preference (4 options), employment type (4 options) | At least 1 skill |
| Resume Upload | Step 4 | File drop zone | PDF/DOCX only, 5MB max |
| Cover Letter Edit | Application workspace | Textarea | Non-empty, max 5000 chars |
| Add Note | Application detail | Textarea | Non-empty, max 2000 chars |
| Profile Edit | Profile page | Name, roles, skills, seniority, remote pref, region | Same as onboarding fields |
| Delete Account | Settings | Type "DELETE" confirmation | Exact string match |

---

## 13. Responsive Design

### Breakpoints

| Breakpoint | Width | Name |
|------------|-------|------|
| sm | >= 640px | Small (large phones) |
| md | >= 768px | Medium (tablets) |
| lg | >= 1024px | Large (desktops) |

### Responsive Behavior

| Element | Desktop (lg+) | Tablet (md) | Mobile (< md) |
|---------|---------------|-------------|----------------|
| Sidebar | Full width (240px), icon + label | Collapsed (64px), icons only | Hidden; hamburger menu in header |
| Job cards | 2-column grid | 2-column grid | Single column stack |
| Tracker | Kanban board (columns) | Kanban board (horizontal scroll) | List view (forced) |
| Job detail | Two-column (content + sidebar) | Two-column | Single column, sidebar below |
| Toast position | Bottom-right | Bottom-right | Bottom-center |
| Onboarding wizard | Centered card (max-w-lg) | Centered card | Full-width with padding |

---

## 14. Error Boundaries

React error boundaries wrap each major page section to prevent a single component crash from taking down the entire page.

### Strategy

```mermaid
graph TD
    RootBoundary["Root Error Boundary<br/>Catches unhandled errors<br/>Full-page fallback"]
    RootBoundary --> LayoutBoundary["Layout Error Boundary<br/>Wraps sidebar + header<br/>Falls back to minimal nav"]
    RootBoundary --> PageBoundary["Page Error Boundary<br/>Wraps each page's main content<br/>Shows retry UI within layout"]
    PageBoundary --> SectionBoundary["Section Error Boundary<br/>Wraps independent sections<br/>(e.g., notes timeline, match sidebar)"]
```

### Fallback UI

| Boundary Level | Fallback |
|----------------|----------|
| Root | "Something went wrong" full page with "Reload" button |
| Layout | Minimal header with logo + "Go to Dashboard" link |
| Page | "This page encountered an error" with "Retry" button; sidebar/header remain functional |
| Section | "Failed to load" inline message with "Retry" link; rest of page unaffected |

### Error Reporting

Errors captured by boundaries are reported to Sentry (or equivalent) with:
- Component stack trace
- User ID (anonymized)
- Current route
- Query cache state at time of error

---

## 15. Performance

| Strategy | Implementation |
|----------|---------------|
| Server components | Landing page (`/`), root layout, dashboard layout shell (sidebar, header) — no client interactivity needed |
| Client components | All `use client` pages under `/dashboard/*`, `/onboarding/*`, `/auth/*` — require hooks, state, event handlers |
| SSR | Landing page server-rendered for SEO (meta tags, structured data) |
| Client navigation | App Router prefetches linked routes on hover |
| Image optimization | `next/image` for company logos, avatars; WebP with fallback |
| Code splitting | Dynamic imports for heavy components: kanban board (`tracker-board.tsx`), match breakdown chart, resume upload with drag-and-drop, rich text editor if added |
| Query deduplication | TanStack Query deduplicates concurrent requests for the same query key |
| Background refetch | Stale data served instantly; fresh data fetched in background |
| Bundle analysis | `@next/bundle-analyzer` to monitor chunk sizes |
| Font optimization | `next/font` for self-hosted fonts; no layout shift from font loading |
| Bundle budget | Target: < 150KB initial JS (gzipped) for authenticated pages. Landing page: < 80KB. Monitor with `@next/bundle-analyzer` on each PR. |

---

## 16. Testing Strategy

| Layer | Tool | Target | Coverage |
|-------|------|--------|----------|
| Unit | Vitest + React Testing Library | Individual components, render logic, conditional states | > 70% |
| Hooks | Vitest + `renderHook` | TanStack Query hooks, custom hooks, optimistic update logic | > 80% |
| Integration | Vitest + MSW (Mock Service Worker) | Full page renders with mocked API responses, form submissions | Key flows |
| E2E | Playwright | Sign in, onboarding, job browse, application submit, tracker | Critical paths |
| Visual regression | Chromatic or Percy (optional) | Component snapshots, responsive layout checks | On PR |

### Key E2E Scenarios

1. **Sign in flow**: Landing > Sign In > Magic link > Dashboard
2. **Onboarding**: Steps 1-5 > Complete > Dashboard
3. **Apply flow**: Job Feed > Filter > Job Detail > Start Application > Review > Submit > Tracker
4. **Saved jobs**: Bookmark job > Filter to Saved > Unbookmark > Undo
5. **Application lifecycle**: Submit > Update status > Add note > View timeline

### MSW Handlers

All API endpoints have corresponding MSW handlers for deterministic integration tests. Handlers return realistic fixture data matching the TypeScript types in `types/index.ts`.

---

## 17. Directory Structure

```
frontend/
├── src/
│   ├── app/                              # App Router pages
│   │   ├── layout.tsx                    # Root layout: AuthProvider + ToastProvider + QueryProvider
│   │   ├── page.tsx                      # Landing page (SSR, unauthenticated)
│   │   ├── not-found.tsx                 # 404 error page
│   │   ├── auth/
│   │   │   ├── signin/page.tsx           # Email input + Google/GitHub OAuth
│   │   │   └── verify/page.tsx           # "Check your email" confirmation
│   │   ├── onboarding/
│   │   │   ├── page.tsx                  # Multi-step wizard (steps 1-5)
│   │   │   └── complete/page.tsx         # Celebration screen
│   │   ├── dashboard/
│   │   │   ├── page.tsx                  # Stats, top matches, quick actions
│   │   │   ├── jobs/
│   │   │   │   ├── page.tsx              # Job feed: filters + sort + cards
│   │   │   │   └── [id]/page.tsx         # Job detail + match + daily limit
│   │   │   ├── applications/
│   │   │   │   ├── page.tsx              # Tracker: kanban + list toggle
│   │   │   │   └── [id]/page.tsx         # Workspace / detail (state-dependent)
│   │   │   ├── resumes/
│   │   │   │   └── page.tsx              # Resume manager
│   │   │   ├── profile/
│   │   │   │   └── page.tsx              # Edit profile
│   │   │   └── settings/
│   │   │       └── page.tsx              # Account, notifications, GDPR, delete
│   │   └── api/
│   │       └── auth/
│   │           └── (no NextAuth route — Go handles auth)
│   │
│   ├── components/
│   │   ├── ui/                           # shadcn/ui (auto-generated)
│   │   ├── layout/
│   │   │   ├── sidebar.tsx               # Navigation sidebar (icon + label)
│   │   │   ├── header.tsx                # Top bar with mobile hamburger
│   │   │   └── mobile-nav.tsx            # Slide-out mobile navigation
│   │   ├── landing/
│   │   │   ├── hero.tsx                  # Hero: headline, CTA, features
│   │   │   └── features.tsx              # Feature cards
│   │   ├── jobs/
│   │   │   ├── job-card.tsx              # Card: title, company, score, bookmark
│   │   │   ├── job-filters.tsx           # Filter tabs
│   │   │   ├── job-sort.tsx              # Sort dropdown
│   │   │   ├── match-reasons.tsx         # 7-signal match breakdown
│   │   │   ├── skills-match.tsx          # Skills with match/partial indicators
│   │   │   ├── job-detail.tsx            # Full job detail view
│   │   │   └── daily-limit.tsx           # Rate limit screen with countdown
│   │   ├── applications/
│   │   │   ├── application-card.tsx      # Tracker card
│   │   │   ├── workspace-generating.tsx  # AI generation loading state
│   │   │   ├── workspace-review.tsx      # Editable cover letter + submit
│   │   │   ├── submitted-confirmation.tsx # Post-submit celebration
│   │   │   ├── application-detail.tsx    # Post-submit detail with timeline
│   │   │   ├── notes-timeline.tsx        # Timestamped notes + add form
│   │   │   ├── status-actions.tsx        # Status transition buttons
│   │   │   ├── status-badge.tsx          # Colored status indicator
│   │   │   └── tracker-board.tsx         # Kanban board + list view
│   │   ├── resumes/
│   │   │   ├── resume-upload.tsx         # Drop zone + upload + parse states
│   │   │   ├── resume-card.tsx           # Card: skills tags + usage count
│   │   │   └── resume-upload-progress.tsx # 3-state: upload > parse > done
│   │   ├── onboarding/
│   │   │   ├── step-basic-info.tsx       # Name, region, seniority
│   │   │   ├── step-roles.tsx            # Role selection
│   │   │   ├── step-skills.tsx           # Skills, remote, employment
│   │   │   ├── step-resume.tsx           # Resume upload within wizard
│   │   │   ├── step-ai-review.tsx        # AI suggestion cards
│   │   │   └── onboarding-complete.tsx   # Completion celebration
│   │   └── shared/
│   │       ├── loading-skeleton.tsx      # Shimmer skeletons per page variant
│   │       ├── empty-state.tsx           # Configurable empty state
│   │       ├── confirm-dialog.tsx        # Generic confirmation modal
│   │       ├── delete-confirm.tsx        # Type-to-confirm destructive modal
│   │       ├── toast-provider.tsx        # Toast container + queue
│   │       └── countdown-timer.tsx       # HH:MM:SS daily limit countdown
│   │
│   ├── hooks/
│   │   ├── use-jobs.ts                   # Job feed queries
│   │   ├── use-saved-jobs.ts             # Saved jobs with optimistic toggle
│   │   ├── use-applications.ts           # Application CRUD + status
│   │   ├── use-notes.ts                  # Note CRUD with optimistic add
│   │   ├── use-profile.ts               # Profile read/update
│   │   ├── use-resumes.ts               # Resume upload + parse polling
│   │   ├── use-daily-limit.ts            # Remaining apps + reset countdown
│   │   └── use-toast.ts                  # Toast notification hook
│   │
│   ├── lib/
│   │   ├── api.ts                        # Typed API client (fetch + credentials:include + errors)
│   │   ├── auth-context.tsx              # Auth state context + useAuth() hook
│   │   ├── auth-actions.ts               # sendMagicLink, signOut, OAuth redirects
│   │   └── utils.ts                      # Shared utilities (cn, formatDate, etc.)
│   │
│   └── types/
│       └── index.ts                      # TypeScript types matching API contracts
│
├── public/                               # Static assets
├── next.config.ts
├── tailwind.config.ts
├── package.json
└── tsconfig.json
```

---

## 18. Key Dependencies

| Package | Purpose |
|---------|---------|
| `next` (14+) | Framework: App Router, SSR, file-based routing |
| `react` / `react-dom` (18+) | UI library |
| ~~`next-auth`~~ | Not used — Go backend handles auth |
| `@tanstack/react-query` | Server state: caching, deduplication, background refetch |
| `react-hook-form` | Form state management with minimal re-renders |
| `zod` | Schema validation (shared with API contracts) |
| `shadcn/ui` | Pre-built accessible UI components |
| `tailwindcss` | Utility-first CSS framework |
| `lucide-react` | Icon library (consistent with shadcn/ui) |
| `sonner` | Toast notifications |
| `@hookform/resolvers` | Zod resolver for React Hook Form |

Dev dependencies:

| Package | Purpose |
|---------|---------|
| `vitest` | Test runner |
| `@testing-library/react` | Component testing utilities |
| `msw` | API mocking for integration tests |
| `playwright` | End-to-end browser testing |
| `@next/bundle-analyzer` | Bundle size monitoring |
| `typescript` | Type checking |
| `eslint` + `prettier` | Linting and formatting |

---

## 19. Integration Points

### Backend API

All data flows through the Go backend REST API. The frontend never accesses the database directly. See [api.md](../backend/api.md) for endpoint contracts.

- Base URL configured via `NEXT_PUBLIC_API_URL` environment variable
- All authenticated requests use `credentials: 'include'` — browser sends `apply_session` cookie automatically
- Error responses follow a consistent `{ error: { code, message, details } }` shape
- Pagination uses cursor-based `{ data, pagination: { per_page, next_cursor, has_more, total } }` pattern

### Auth (Go-issued cookie)

Authentication is owned entirely by the Go backend. The frontend has no auth library.

```
Magic link: Enter email → POST /v1/auth/magic-link → User clicks email link
           → GET /v1/auth/callback/magic-link → Go mints JWT → Set-Cookie: apply_session → redirect

OAuth:      Click Google/GitHub → GET /v1/auth/google → Provider flow
           → GET /v1/auth/callback/google → Go mints JWT → Set-Cookie: apply_session → redirect
```

The `apply_session` cookie is `HttpOnly; Secure; SameSite=Lax`. The browser sends it automatically on every request — no `Authorization` header injection, no token management in frontend code. Auth state is read via `GET /v1/auth/session` on mount (`AuthProvider` in root layout).

### Browser Extension (v1.1)

The browser extension (planned for v1.1) shares:
- **API client patterns**: Same typed client structure, same auth mechanism
- **Type definitions**: Shared `types/index.ts` contracts
- **Auth flow**: Extension uses the same `apply_session` cookie mechanism — same Go auth endpoints

The extension does not share React components with the web app (different rendering context), but the data layer is intentionally aligned to minimize divergence.

---

## 20. Accessibility (a11y)

### Standards

Target **WCAG 2.1 AA** compliance. shadcn/ui components are accessible by default (keyboard navigation, ARIA attributes, focus management), which covers ~70% of the work. The remaining effort is in custom components and page-level concerns.

### Key Requirements

| Area | Implementation |
|------|---------------|
| **Keyboard navigation** | All interactive elements reachable via Tab. Enter/Space to activate. Escape to close modals/panels. Arrow keys in dropdowns and kanban columns. |
| **Screen reader support** | Semantic HTML (`nav`, `main`, `article`, `section`). ARIA labels on icon-only buttons (bookmark, delete). Live regions (`aria-live="polite"`) for toast notifications and AI generation status updates. |
| **Focus management** | Focus trapped in modals (confirm dialog, delete confirm). Focus returns to trigger element on modal close. Auto-focus on first input in forms. Skip-to-main-content link. |
| **Color contrast** | All text meets 4.5:1 contrast ratio (AA). Score badge colors (green/amber/gray) tested against both light and dark backgrounds. |
| **Motion** | Respect `prefers-reduced-motion` — disable skeleton shimmer animations, toast slide-in, and loading spinners in favor of static indicators. |
| **Forms** | Labels associated with inputs via `htmlFor`. Error messages linked via `aria-describedby`. Required fields marked with `aria-required`. |
| **Images** | Company logos have alt text (`"Acme Corp logo"`). Decorative icons use `aria-hidden="true"`. |

### Testing

- **Automated**: `eslint-plugin-jsx-a11y` in CI catches common violations
- **Manual**: Keyboard-only navigation test for each key flow (onboarding, apply, tracker)
- **Screen reader**: Test with VoiceOver (macOS) for critical paths before launch

---

## 21. Open Questions

1. **State persistence**: Should onboarding wizard state persist across page refreshes (localStorage vs server draft)?
2. **Real-time updates**: Will the tracker need WebSocket/SSE for live status updates, or is polling sufficient for the initial user base (50-200)?
3. **Offline support**: Beyond the "you're offline" banner, should any data be cached in IndexedDB for offline viewing?
4. **Analytics**: Which analytics provider (Plausible, PostHog, Vercel Analytics)? Privacy-first constraint narrows options.
5. **i18n**: English-only for v1, but should the component structure anticipate internationalization?
