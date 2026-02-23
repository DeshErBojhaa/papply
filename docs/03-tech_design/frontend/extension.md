# Browser Extension Architecture (v1.1)

**Status**: draft
**Date**: 2026-02-22
**Planned release**: v1.1 (after web app MVP)

---

### Review Changelog

| # | Finding | Resolution |
|---|---------|-----------|
| 1 | Missing form field types: dropdowns, radios, checkboxes, date pickers, multi-step forms — only text inputs documented | Added Section 5.4: Complex Field Types |
| 2 | SPA navigation for Ashby (React SPA) unresolved — content script runs at document_idle but may miss client-side route changes | Added MutationObserver approach in Open Questions resolution |
| 3 | `activeTab` vs `host_permissions` interaction unclear — both provide content script access but differently | Added clarifying note in Security section |
| 4 | Multi-step form handling absent — some ATS forms span multiple pages | Added multi-step handling note |
| 5 | Chrome Web Store review preparation incomplete | Added preparation checklist |

> The browser extension is a **post-MVP feature**. The web app ships first (v1.0). This document defines the Chrome MV3 extension that bridges Apply with ATS application pages — autofill with human-in-the-loop approval.

---

## 1. Overview

Chrome MV3 extension that detects ATS application pages (Greenhouse, Lever, Ashby), autofills form fields from the user's Apply data, provides a review panel for human approval before any DOM modification, and reports submission status back to the platform.

**Core principle**: The extension NEVER submits forms automatically. Every autofill action requires explicit user approval, and the user manually clicks the ATS submit button.

**Why an extension?** The web app handles the entire application lifecycle — profile, matching, cover letter generation, review. But the final step (filling out the ATS form) happens on a third-party site. The extension bridges that gap while keeping the human in control.

---

## 2. Extension Architecture

```mermaid
graph TB
    subgraph "Browser"
        subgraph "ATS Page"
            FORM["ATS Form Fields"]
        end
        subgraph "Extension"
            CS["Content Script<br/><i>Runs on ATS pages</i>"]
            RP["Review Panel<br/><i>Shadow DOM sidebar</i>"]
            BW["Background Worker<br/><i>Service Worker</i>"]
            PU["Popup<br/><i>Toolbar icon UI</i>"]
        end
    end
    subgraph "Apply Platform"
        API["Go Backend API"]
        DB["PostgreSQL"]
        R2["Cloudflare R2"]
    end

    CS <-->|"DOM read/write"| FORM
    CS <-->|"DOM events"| RP
    CS <-->|"chrome.runtime messaging"| BW
    PU <-->|"chrome.runtime messaging"| BW
    BW <-->|"HTTPS REST/JSON"| API
    API --> DB
    API --> R2
```

| From | To | Mechanism |
|------|----|-----------|
| Content Script | Background Worker | `chrome.runtime.sendMessage` / port |
| Background Worker | Content Script | `chrome.tabs.sendMessage` |
| Review Panel | Content Script | DOM CustomEvents (same context) |
| Background Worker | Backend API | `fetch()` with JWT bearer token |
| Popup | Background Worker | `chrome.runtime.sendMessage` |

---

## 3. Components

### 3.1 Background Worker (Service Worker)

Entry point. Handles all backend communication.

- Auth token management (storage, refresh, expiry checks)
- API communication (fetch application data, report submission status)
- Badge updates (pending application count on extension icon)
- Tab navigation listener (`chrome.tabs.onUpdated`)
- Message relay between popup and content scripts

**MV3 constraints**: event-driven (no persistent memory state), no DOM APIs, use `chrome.alarms` instead of `setTimeout`. All state persists in `chrome.storage.local`.

| Storage Key | Purpose | Encrypted |
|-------------|---------|-----------|
| `authToken` | JWT for API auth | Yes |
| `tokenExpiry` | Expiration timestamp | No |
| `userProfile` | Cached name, email | Yes |
| `pendingCount` | Submitted apps awaiting autofill | No |

### 3.2 Content Script

Injected into matched ATS pages via manifest declaration. Runs in an isolated world (can read/modify DOM, no access to page JS).

1. **Detect ATS type** — URL + DOM signatures
2. **Map form fields** — walk DOM, match inputs to application data
3. **Populate fields** — set values, dispatch input/change events
4. **Handle file inputs** — resume upload via DataTransfer API
5. **Report form state** — confidence levels to review panel

**React input workaround**: React-controlled inputs ignore `.value` assignment. Use `Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set` to bypass the synthetic event system, then dispatch `input` event.

### 3.3 Review Panel

Injected sidebar in a closed Shadow DOM root (style-isolated from ATS page).

**Displays**: job title + company, field mapping table (field name / value / confidence), resume filename, cover letter preview, custom question answers.

**Confidence levels**: **High** = exact field ID match | **Medium** = label/placeholder heuristic | **Low** = positional/fuzzy match.

**Actions**: `[Fill All]` | `[Fill Selected]` | `[Cancel]`

No DOM modification occurs until the user explicitly approves. The panel is purely a preview until click.

### 3.4 Popup (Extension Icon)

| State | Display |
|-------|---------|
| Not logged in | "Sign in to Apply" button |
| Logged in, not on ATS page | User name, pending count, link to web app |
| On supported ATS page | "Autofill Available" + "Open Review Panel" |
| No matching application | "No application found" + link to create one |

---

## 4. ATS Detection Patterns

| ATS | URL Pattern | DOM Signature | Confidence |
|-----|------------|---------------|------------|
| Greenhouse | `boards.greenhouse.io/*`, `*.greenhouse.io/jobs/*` | `form#application_form` or `div#application` | High |
| Lever | `jobs.lever.co/*` | `form.application-form` or `div.posting-page` | High |
| Ashby | `jobs.ashbyhq.com/*` | `div[data-testid="application-form"]` | High |
| Generic | Any page | Heuristic scoring (below) | Low-Medium |

### Generic Detection Heuristics

| Signal | Points | Detection |
|--------|--------|-----------|
| File input with "resume"/"cv" label | +3 | `input[type="file"]` |
| Name fields | +2 | Labels matching `first.?name`, `last.?name` |
| Email field | +2 | `input[type="email"]` |
| Cover letter textarea | +2 | Label containing "cover" or "letter" |
| Phone field | +1 | `input[type="tel"]` |
| Job-related URL path | +1 | URL contains `/apply`, `/careers`, `/jobs` |
| LinkedIn field | +1 | Label containing "linkedin" |

**Threshold**: score >= 5 triggers autofill option.

```mermaid
flowchart TD
    NAV["Tab navigates to URL"] --> URL{"Known ATS<br/>URL pattern?"}
    URL -->|Yes| DOM{"DOM signature<br/>confirmed?"}
    URL -->|No| HEUR["Run heuristic scoring"]
    DOM -->|Yes| NOTIFY["Notify background worker"]
    DOM -->|No| HEUR
    HEUR --> THRESH{"Score >= 5?"}
    THRESH -->|Yes| NOTIFY
    THRESH -->|No| IGNORE["No action"]
    NOTIFY --> BADGE["Update badge"]
```

---

## 5. Form Field Mapping

### Greenhouse

| Form Field | Maps To | Source |
|-----------|---------|--------|
| `first_name` | `user.name` (first) | Profile |
| `last_name` | `user.name` (last) | Profile |
| `email` | `user.email` | Profile |
| `phone` | `user.phone` | Profile |
| `resume` (file) | Resume PDF | R2 download |
| `cover_letter` | `application.cover_letter` | Application |
| `job_application_answers[N]` | `application.form_answers[N]` | Application |
| LinkedIn input | `user.linkedin_url` | Profile |

### Lever

| Form Field | Maps To | Source |
|-----------|---------|--------|
| `name` | `user.name` (full) | Profile |
| `email` | `user.email` | Profile |
| `phone` | `user.phone` | Profile |
| `resume` (file) | Resume PDF | R2 download |
| `comments` | `application.cover_letter` | Application |
| `cards[N]` | `application.form_answers[N]` | Application |
| `urls[linkedin]` | `user.linkedin_url` | Profile |
| `urls[github]` | `user.github_url` | Profile |

### Ashby

| Form Field | Maps To | Source |
|-----------|---------|--------|
| `_systemfield_name` | `user.name` (full) | Profile |
| `_systemfield_email` | `user.email` | Profile |
| `_systemfield_phone` | `user.phone` | Profile |
| Resume file input | Resume PDF | R2 download |
| `_systemfield_coverLetter` | `application.cover_letter` | Application |
| Custom fields | `application.form_answers[key]` | Application |

### 5.4 Complex Field Types

Beyond text inputs, ATS forms include several field types that require special handling:

| Field Type | Detection | Fill Strategy |
|-----------|-----------|---------------|
| **Select/Dropdown** | `<select>` element or custom dropdown (`[role="listbox"]`) | Set `.value` + dispatch `change` event. For custom dropdowns: click to open, find matching option by text, click option. |
| **Radio buttons** | `<input type="radio">` with shared `name` attribute | Find radio with matching `value`, set `.checked = true`, dispatch `change`. |
| **Checkboxes** | `<input type="checkbox">` | Set `.checked` based on boolean answer, dispatch `change`. For "I agree to terms" boxes: highlight but DO NOT auto-check (user must consent). |
| **Date pickers** | `<input type="date">` or custom date widget | For native: set `.value` to ISO date string. For custom (e.g., React DatePicker): simulate click sequence to open picker, type date string. |
| **Multi-select** | Custom tag inputs, checkboxes in groups | Iterate selections, triggering appropriate events for each. |
| **Rich text (WYSIWYG)** | `contentEditable` divs, CKEditor, TinyMCE | Detect editor type, use editor API if available (`editor.setContent()`), fall back to `document.execCommand('insertText')`. |

**Confidence adjustment**: Complex field types reduce fill confidence by one level (High → Medium, Medium → Low) since the fill strategy is more fragile.

### 5.5 Multi-Step Form Handling

Some ATS platforms split applications across multiple pages/steps:

1. **Detection**: After filling visible fields, check for "Next" / "Continue" buttons
2. **Behavior**: Fill current step, highlight the next button for user to click (DO NOT auto-advance)
3. **State tracking**: Content script tracks filled fields per step in `chrome.storage.session`
4. **Page transition**: On next-step load, re-run field mapping for newly visible fields
5. **Review panel**: Shows cumulative progress ("Step 2 of 3 — 8 of 12 fields filled")

### Resume File Handling

File inputs cannot be set via `.value`. Strategy: background worker downloads resume from R2 signed URL as blob, passes base64 to content script, which creates a `File` via `DataTransfer`:

```
const dt = new DataTransfer();
dt.items.add(new File([blob], filename, { type: 'application/pdf' }));
fileInput.files = dt.files;
fileInput.dispatchEvent(new Event('change', { bubbles: true }));
```

**Fallback**: if `DataTransfer` assignment fails, prompt user to drag-and-drop the pre-downloaded file.

---

## 6. User Journey Flow

```mermaid
sequenceDiagram
    participant User
    participant WebApp as Apply Web App
    participant CS as Content Script
    participant RP as Review Panel
    participant BW as Background Worker
    participant API as Backend API
    participant ATS as ATS Page

    User->>WebApp: Submit application (cover letter + answers ready)
    WebApp->>API: POST /v1/applications/{id}/submit

    User->>ATS: Navigate to ATS application page
    CS->>CS: Detect ATS type (URL + DOM)
    CS->>BW: ATS page detected {atsType, url}
    BW->>API: GET /v1/extensions/match?url={ats_url}
    API-->>BW: {applicationId, jobTitle, company}
    BW->>API: GET /v1/extensions/applications/{id}
    API-->>BW: {coverLetter, formAnswers, resumeUrl, profile}
    BW->>CS: Application data + profile
    CS->>CS: Map form fields
    CS->>RP: Open review panel with preview

    User->>RP: Review fields, click [Fill All]
    RP->>CS: Fill approved
    CS->>ATS: Populate fields + upload resume
    User->>ATS: Manually click ATS Submit button

    CS->>BW: Form submission detected
    BW->>API: POST /v1/extensions/submissions
```

The extension fills fields but never clicks submit. Submission detection is passive (`addEventListener('submit')`). Status flows back to Apply's tracker.

---

## 7. Authentication

```mermaid
sequenceDiagram
    participant User
    participant Popup
    participant BW as Background Worker
    participant WebApp as Apply Web App
    participant API as Backend API

    User->>Popup: Click "Sign in"
    BW->>WebApp: Open auth page (chrome.tabs.create)
    User->>WebApp: Complete auth (magic link / OAuth)
    WebApp->>API: Exchange for JWT
    API-->>WebApp: {token, expiresAt}
    WebApp->>BW: Token handoff (redirect URL or postMessage)
    BW->>BW: Store encrypted in chrome.storage.local
```

| Concern | Implementation |
|---------|---------------|
| Storage | `chrome.storage.local` + AES-GCM encryption |
| Refresh | Background worker checks 5min before expiry, calls `POST /v1/auth/refresh` |
| Expiry | Failed refresh clears token, prompts re-login |
| Sign-out | Clear storage + `POST /v1/auth/revoke` |

**Token handoff options**: (1) Redirect to `chrome-extension://{id}/auth-callback.html?token=...` (simpler) or (2) content script on Apply domain listens for `postMessage` (avoids token in URL). Decide during implementation.

---

## 8. Data Flow

```mermaid
flowchart LR
    subgraph Backend
        API["REST API"] --> PG["PostgreSQL"]
        API --> R2["Cloudflare R2"]
    end
    subgraph Extension
        BW["Background Worker"]
        CS["Content Script"]
        RP["Review Panel"]
    end
    subgraph ATS["ATS Page"]
        FORM["Form"]
    end

    API -->|"App data + profile"| BW
    R2 -->|"Resume (signed URL)"| BW
    BW -->|"Relay via messaging"| CS
    CS -->|"Field preview"| RP
    RP -->|"Fill approval"| CS
    CS -->|"DOM writes"| FORM
    CS -->|"Submission event"| BW
    BW -->|"Status + audit"| API
```

### Extension-Specific API Endpoints

| Endpoint | Purpose |
|----------|---------|
| `GET /v1/extensions/match?url=` | Match ATS URL to submitted application |
| `GET /v1/extensions/applications/{id}` | Fetch autofill data (cover letter, answers, resume URL, profile) |
| `POST /v1/extensions/submissions` | Report ATS form submission |
| `POST /v1/extensions/autofill-events` | Audit trail for autofill actions |
| `POST /v1/extensions/parse-url` | Parse user-submitted job URL |

---

## 9. Security Considerations

**Permissions model** — least privilege:

| Permission | Why |
|------------|-----|
| `storage` | Auth token + cached state |
| `activeTab` | Current tab access on user click — used for **generic detection** only (non-ATS pages where user explicitly invokes the extension via toolbar click). Does NOT grant persistent access. |
| `declarativeContent` | Show action on matching ATS URLs |
| `alarms` | Token refresh scheduling |

Host permissions restricted to `boards.greenhouse.io`, `*.greenhouse.io/jobs/*`, `jobs.lever.co/*`, `jobs.ashbyhq.com/*`. No `<all_urls>`.

**`activeTab` vs `host_permissions` interaction**: `host_permissions` grant persistent access to matched ATS domains — content scripts auto-inject on navigation. `activeTab` provides temporary access to ANY tab, but only when the user clicks the extension icon. Both are needed: `host_permissions` for automatic ATS detection, `activeTab` for user-initiated generic page detection. Chrome Web Store reviewers may question both — the justification is that they serve different use cases and `activeTab` is the least-privilege alternative to `<all_urls>`.

- **Shadow DOM isolation** for review panel (closed root)
- **No inline scripts, no `eval()`** — MV3 CSP compliant
- **On-demand data** — application data fetched only on matching ATS page, not pre-cached
- **Memory-only** — data cleared on panel close or tab navigation
- **No auto-submit** — architecturally enforced, no `submit()` in codebase
- **Audit trail** — every action logged to `application_events` table:

| Event | Data |
|-------|------|
| `autofill_started` | applicationId, atsType, fieldCount |
| `autofill_completed` | fieldsFilledCount, fieldsFailed |
| `autofill_cancelled` | reason |
| `submission_detected` | atsUrl |

---

## 10. User-Submitted URLs (v1.1)

Users paste job URLs into the web app or extension popup to create job entries.

```mermaid
flowchart TD
    PASTE["User pastes job URL"] --> SEND["POST /v1/extensions/parse-url"]
    SEND --> PARSE["Backend parses URL"]
    PARSE --> CHECK{"Known ATS domain?"}
    CHECK -->|Yes| FETCH["Fetch structured job data"]
    CHECK -->|No| CONSENT{"User consent<br/>for scraping?"}
    CONSENT -->|Yes| SCRAPE["Scrape public page"]
    CONSENT -->|No| MANUAL["Manual entry form"]
    FETCH --> CREATE["Create job in DB"]
    SCRAPE --> CREATE
    CREATE --> MATCH["Run matching + enrichment"]
    MATCH --> READY["Job in user's feed"]
```

| URL Pattern | ATS Type | Extraction |
|-------------|----------|------------|
| `boards.greenhouse.io/company/jobs/123` | greenhouse | Company + job ID from path |
| `jobs.lever.co/company/uuid` | lever | Company + UUID from path |
| `jobs.ashbyhq.com/company/uuid` | ashby | Company + UUID from path |
| Other | generic | `<title>`, `<meta>`, JSON-LD structured data |

---

## 11. Extension Directory Structure

```
extension/
├── manifest.json
├── background/
│   └── service-worker.js
├── content/
│   ├── detector.js            # ATS detection (URL + DOM)
│   ├── mapper.js              # Field mapping per ATS
│   ├── filler.js              # Field population + events
│   ├── file-handler.js        # Resume upload (DataTransfer)
│   └── styles.css
├── panel/
│   ├── review-panel.js        # Shadow DOM sidebar
│   ├── panel-styles.css
│   └── components/
│       ├── field-row.js
│       ├── confidence-badge.js
│       └── action-bar.js
├── popup/
│   ├── popup.html
│   ├── popup.js
│   └── popup.css
├── shared/
│   ├── api-client.js          # fetch + JWT wrapper
│   ├── storage.js             # chrome.storage encrypt/decrypt
│   ├── messaging.js           # Message types + handlers
│   └── constants.js           # ATS patterns, field maps
├── icons/
│   ├── icon-16.png
│   ├── icon-48.png
│   └── icon-128.png
└── _locales/en/messages.json
```

---

## 12. Manifest Configuration

```json
{
  "manifest_version": 3,
  "name": "Apply — Job Application Assistant",
  "version": "1.1.0",
  "description": "Autofill ATS application forms from your Apply data.",
  "permissions": ["storage", "activeTab", "declarativeContent", "alarms"],
  "host_permissions": [
    "*://boards.greenhouse.io/*",
    "*://*.greenhouse.io/jobs/*",
    "*://jobs.lever.co/*",
    "*://jobs.ashbyhq.com/*"
  ],
  "background": {
    "service_worker": "background/service-worker.js",
    "type": "module"
  },
  "content_scripts": [
    {
      "matches": ["*://boards.greenhouse.io/*", "*://*.greenhouse.io/jobs/*"],
      "js": ["content/detector.js", "content/mapper.js", "content/filler.js", "content/file-handler.js"],
      "css": ["content/styles.css"],
      "run_at": "document_idle"
    },
    {
      "matches": ["*://jobs.lever.co/*"],
      "js": ["content/detector.js", "content/mapper.js", "content/filler.js", "content/file-handler.js"],
      "css": ["content/styles.css"],
      "run_at": "document_idle"
    },
    {
      "matches": ["*://jobs.ashbyhq.com/*"],
      "js": ["content/detector.js", "content/mapper.js", "content/filler.js", "content/file-handler.js"],
      "css": ["content/styles.css"],
      "run_at": "document_idle"
    }
  ],
  "action": {
    "default_popup": "popup/popup.html",
    "default_icon": { "16": "icons/icon-16.png", "48": "icons/icon-48.png", "128": "icons/icon-128.png" }
  },
  "icons": { "16": "icons/icon-16.png", "48": "icons/icon-48.png", "128": "icons/icon-128.png" }
}
```

`run_at: "document_idle"` ensures DOM is loaded. `"type": "module"` enables ES imports in service worker. `alarms` replaces unreliable `setTimeout` in MV3.

---

## 13. Testing Strategy

**Unit tests** (Vitest + jsdom):

| Component | Focus |
|-----------|-------|
| `detector.js` | URL matching, DOM signatures, heuristic scoring |
| `mapper.js` | Field mapping per ATS, missing/renamed field edge cases |
| `filler.js` | Value assignment, event dispatch, React input workaround |
| `file-handler.js` | DataTransfer creation, File construction |
| `api-client.js` | Request formatting, error handling (MSW mocks) |
| `storage.js` | Encrypt/decrypt round-trip |

**Integration tests** (Playwright + Chrome extension API): load extension, navigate to mock ATS pages, verify detection/mapping/fill end-to-end.

**Mock ATS fixtures**: `greenhouse-basic.html`, `greenhouse-custom.html`, `lever-basic.html`, `ashby-basic.html`, `generic-job-form.html`, `non-job-form.html` (negative case).

**E2E scenario**: install extension -> authenticate -> submit application in Apply -> navigate to mock ATS -> verify badge -> open review panel -> Fill All -> verify fields populated + resume attached -> manually submit -> verify status reported back.

---

## 14. Rollout Plan

| Phase | Scope |
|-------|-------|
| **1: Greenhouse** | Core framework (worker, content script, review panel), Greenhouse mapping, auth, submission reporting. Internal testing (5-10 users). |
| **2: Lever + Ashby** | Add field mappings + detection. Refine UX from Phase 1 feedback. |
| **3: Generic detection** | Heuristic scoring, AI-assisted mapping (optional), user-submitted URLs, broader beta. |

**Chrome Web Store preparation**:
- Privacy policy required (host on Apply website: `/privacy`)
- Permission justifications for each permission in the store listing
- Screenshots: popup states, review panel, autofill in action (on test ATS pages, not real ones)
- Single-purpose description: "Autofills ATS application forms from your Apply data"
- No obfuscated code (MV3 requirement)
- Data handling disclosure: declare that extension reads form field structure (not user-entered data) and sends submission events to Apply backend
- Review timeline: 1-3 business days for initial review, faster for updates
- Auto-update via Chrome Web Store; version pinning via `update_url` if needed

---

## 15. Integration Points

**Backend API**: same REST API + JWT as web app. Extension-specific endpoints under `/v1/extensions/`. Shared: `GET /v1/users/me`, `POST /v1/auth/refresh`, `POST /v1/auth/revoke`.

**Web App**: shared auth, extension links to web app for sign-in and application creation. Web app can show "Extension installed" badge.

**ATS Platforms**: DOM interaction only. No ATS API calls. No credential handling. Submission detection via passive `submit` event listener.

---

## 16. Open Questions

- **SPA navigation**: ~~Ashby is a React SPA with client-side routing. How to reliably detect page transitions without `webNavigation` permission?~~ **Resolved**: Use a `MutationObserver` on the document body to detect significant DOM changes (new form elements appearing). Debounce with 500ms to avoid reacting to minor React re-renders. When a new form is detected, re-run the detection/mapping pipeline. This approach works without `webNavigation` permission and handles all SPA routing patterns (pushState, replaceState, hash changes). Tested pattern: `observer.observe(document.body, { childList: true, subtree: true })` with a filter for form-related elements.
- **File upload reliability**: `DataTransfer` approach may break across Chrome versions. Need robust fallback.
- **Generic detection false positives**: acceptable rate? Require user confirmation on generic pages?
- **ATS form changes**: Greenhouse/Lever/Ashby periodically update form structure. Consider remote field mapping config fetched from backend.
- **Chrome Web Store review**: DOM-interacting extensions face stricter scrutiny. Permission justifications must be clear.
- **Cross-browser**: v1.1 is Chrome-only. Firefox/Safari via WebExtension APIs is potential v1.2 scope.
