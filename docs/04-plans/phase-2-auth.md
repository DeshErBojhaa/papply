# Phase 2: Authentication & Session Management — Implementation Plan

**Status**: Not Started
**Last Updated**: 2026-03-08
**Phase Duration**: ~7 days
**Prerequisites**: Phase 1 complete (repo, CI, DB, health checks all working)

---

## Context for AI Agents

> **What is this file?** This is the implementation plan for Phase 2 of the Apply project — an AI-powered job application assistant. This phase adds authentication (magic link + OAuth), session management, user storage, and the first three screens (Landing, Sign In, Verify Email).
>
> **How to use this file:** Work through each sub-phase in order (2A → 2B → 2C → 2D → 2E → 2F → 2G). Within each sub-phase, steps are mostly independent and can be done in parallel unless noted. Mark each checkbox `[x]` when complete. If a sub-phase is blocked, note the reason next to it.
>
> **Where to find context:**
> - Product spec: `docs/02-product_spec/` (especially `02-user-journeys.md`, `03-screen-inventory.md`, `04-feature-specifications.md`)
> - Data model: `docs/03-tech_design/backend/data-model.md` (users table, audit_log)
> - API design: `docs/03-tech_design/backend/api.md` (auth endpoints, JWT structure, middleware logic)
> - Backend architecture: `docs/03-tech_design/backend/architecture.md` (middleware stack, domain services)
> - Frontend architecture: `docs/03-tech_design/frontend/architecture.md` (protected routes, API client)
> - System overview: `docs/03-tech_design/overview.md` (auth flow sequence diagram)
> - Business rules: `docs/02-product_spec/06-business-rules-and-constraints.md` (AUTH-01 through AUTH-07)
> - Phase 1 plan: `docs/04-plans/phase-1-foundation.md` (what was already built)
>
> **Key tech decisions already made:**
> - **Auth issuer**: Go backend — handles magic link and OAuth flows, issues JWTs, sets cookies
> - **Token architecture (single token)**:
>   - Go mints an HS256-signed JWT and stores it in an `HttpOnly; Secure; SameSite=Lax` cookie
>   - Browser sends the cookie automatically on every request (`credentials: 'include'`)
>   - Go validates the JWT on every authenticated request
>   - Frontend never touches the token directly — no manual `Authorization` header injection
> - **JWT lifetime**: 24 hours
> - **Magic link delivery**: Resend (email provider), called from Go. Links expire in 10 minutes (AUTH-01).
> - **OAuth providers**: Google + GitHub (both optional, magic link is primary)
> - **User provisioning**: JIT (Just-In-Time) — user row created in Go backend on first authenticated request. The `users` table is the single source of truth.
> - **Email encryption**: AES-256-GCM at application level. HMAC-SHA256 `email_hash` column for deterministic lookups.
> - **Onboarding gate**: Non-onboarded users restricted to onboarding endpoints only (enforced in Go auth middleware + frontend redirect)
> - **CSRF protection**: `SameSite=Lax` cookie + `Origin` header check on mutations. No CSRF tokens needed.
>
> **Why Go-as-issuer instead of NextAuth.js?**
> NextAuth creates a two-token problem: it encrypts its session cookie with JWE that Go can't read, forcing a second HS256 JWT for Go API calls. This means: two tokens, edge-runtime config splits, a custom adapter, three `nextauth_*` tables, and frontend JWT minting logic. Go-as-issuer eliminates all of this — single token, single cookie, Go handles everything.
>
> **What Phase 1 already built:**
> - Monorepo (`backend/` + `frontend/`), CI/CD (GitHub Actions), Docker Compose
> - Postgres pool + migrations (`001_initial.up.sql` has `users` table — will be updated in-place to add auth tables since no production data exists)
> - Redis client, R2 storage client
> - Health checks (`/healthz`, `/readyz`), middleware stack (recovery, request-id, logger, timeout, body-limit, sec-headers, CORS — already has `AllowCredentials: true`)
> - Config loader (already reads `JWT_SECRET`, `FRONTEND_URL`, `EMAIL_ENCRYPTION_KEY`, `RESEND_API_KEY`)
> - Error types (`errs.ErrNotFound`, `errs.ErrValidation`, `errs.ErrForbidden`, etc.)
>
> **Deliverable**: Users can sign up via magic link or Google/GitHub OAuth and reach the authenticated app shell. New users (no profile) are redirected to onboarding. Returning users (profile complete) are redirected to dashboard. Non-onboarded users are restricted to onboarding endpoints.

---

## Token Architecture — Single Token Design

### How It Works

```
Go Backend:   Mints HS256-signed JWT → stores in HttpOnly cookie
Browser:      Sends cookie automatically on every request (same-site)
Go Backend:   Validates JWT on every authenticated request
```

No frontend token handling. No manual `Authorization` header. The browser does all the work.

### JWT Format

```json
{
  "sub": "a1b2c3d4e5f6...",       // User ID (stable, from users table)
  "email": "user@example.com",     // User email (plaintext in JWT, encrypted in DB)
  "onboarded": true,               // Onboarding status (for frontend redirect decisions)
  "iat": 1708905600,               // Issued at (Unix timestamp)
  "exp": 1709078400                // Expires at (24h after iat)
}
```

- **Signing**: HS256 with `JWT_SECRET`
- **Where minted**: Go auth handlers (magic link callback, OAuth callback)
- **Where stored**: `apply_session` cookie — `HttpOnly; Secure; SameSite=Lax; Path=/`
- **Where validated**: Go auth middleware on every authenticated request
- **Frontend access**: Next.js middleware decodes JWT payload (base64, no secret needed) for redirect logic. Client components call `GET /v1/auth/session` for auth state.

### Cookie Configuration

| Attribute | Development | Production |
|-----------|------------|------------|
| `HttpOnly` | `true` | `true` |
| `Secure` | `false` (HTTP) | `true` (HTTPS) |
| `SameSite` | `Lax` | `Lax` |
| `Path` | `/` | `/` |
| `Domain` | `localhost` | `.yourdomain.com` |
| `Max-Age` | `86400` (24h) | `86400` (24h) |

### Cross-Origin Cookie Sharing (Development)

Frontend on `:3000`, backend on `:8080` — both on `localhost`.

- Cookies with `Domain=localhost` are shared across all ports on localhost
- `SameSite=Lax` allows same-site requests (same registrable domain regardless of port)
- CORS middleware already has `AllowCredentials: true` and specific origin (`FRONTEND_URL`)
- Auth callbacks (magic link, OAuth) use HTTP redirects — CORS doesn't apply to navigations

### Why Not NextAuth.js?

| Approach | Pros | Cons |
|----------|------|------|
| NextAuth.js | "Standard" for Next.js | JWE cookie Go can't read → forces two tokens, adapter tables, edge-runtime splits |
| **Go-as-issuer (chosen)** | **Single token, single cookie, Go owns everything, frontend has zero auth deps** | **OAuth callback code in Go (~100 lines per provider)** |

---

## Environment Variables — Master Reference

> All auth-related env vars, with clear ownership.

| Variable | Layer | Required | Description |
|----------|-------|----------|-------------|
| `JWT_SECRET` | Backend | Yes | HS256 signing key for JWTs |
| `EMAIL_ENCRYPTION_KEY` | Backend | Yes | AES-256 key for email encryption (32 bytes, hex-encoded) |
| `RESEND_API_KEY` | Backend | Yes | Resend API key for magic link emails |
| `FRONTEND_URL` | Backend | Yes | Frontend origin for CORS + auth redirects (`http://localhost:3000` in dev) |
| `DATABASE_URL` | Backend | Yes | Postgres connection string |
| `REDIS_URL` | Backend | Yes | Redis for OAuth state (CSRF protection) |
| `GOOGLE_CLIENT_ID` | Backend | No | Google OAuth client ID (optional for dev) |
| `GOOGLE_CLIENT_SECRET` | Backend | No | Google OAuth client secret |
| `GITHUB_CLIENT_ID` | Backend | No | GitHub OAuth client ID (optional for dev) |
| `GITHUB_CLIENT_SECRET` | Backend | No | GitHub OAuth client secret |
| `NEXT_PUBLIC_API_URL` | Frontend | Yes | Go backend URL (`http://localhost:8080` in dev) |
| `NEXT_PUBLIC_AUTH_GOOGLE_ENABLED` | Frontend | No | Show Google OAuth button (`true`/`false`) |
| `NEXT_PUBLIC_AUTH_GITHUB_ENABLED` | Frontend | No | Show GitHub OAuth button (`true`/`false`) |

**Changes from Phase 1:**
- `NEXTAUTH_URL` — **removed** (no longer needed)
- `NEXTAUTH_SECRET` — **removed** (no longer needed)
- `RESEND_API_KEY` — now **required** (Go sends magic link emails)
- `EMAIL_ENCRYPTION_KEY` — now **required**
- OAuth vars — **moved to backend** (Go handles OAuth, not frontend)

---

## Phase Overview

```mermaid
flowchart LR
    subgraph "Phase 2A"
        A1[Update 001_initial.sql]
        A2[Config updates]
        A3[Resend email client]
        A4[Cookie + JWT helpers]
    end
    subgraph "Phase 2B"
        B1[Landing Page S01]
        B2[Sign-In Page S02]
        B3[Verify Email Page S03]
    end
    subgraph "Phase 2C"
        C1[Email Encryption]
        C2[User Domain Model]
        C3[User Store]
        C4[User Service]
        C5[User Handlers]
        C6[Response Helpers]
    end
    subgraph "Phase 2D"
        D1[Magic Link Handlers]
        D2[OAuth Handlers]
        D3[Session + Signout]
        D4[JWT Middleware]
        D5[Onboarding Gate]
        D6[Route Wiring]
    end
    subgraph "Phase 2E"
        E1[Auth Context + Hook]
        E2[Next.js Middleware]
        E3[API Client]
        E4[Placeholder Pages]
    end
    subgraph "Phase 2F"
        F1[Audit Logging]
    end
    subgraph "Phase 2G"
        G1[Backend Tests]
        G2[Frontend Tests]
        G3[E2E Verification]
    end

    A1 --> C3
    A2 --> A3
    A2 --> A4
    A3 --> D1
    A4 --> D1 & D2 & D4
    C1 --> C3 --> C4 --> C5
    C2 --> C3
    C6 --> C5
    C4 --> D4
    D1 & D2 & D3 --> D6
    D4 --> D5 --> D6
    C5 --> D6
    B1 --> B2 --> B3
    E1 --> E2 --> E3 --> E4
    D6 --> F1
    F1 --> G1
    E4 --> G2
    G1 & G2 --> G3
```

---

## Sub-Phase 2A: Go Auth Infrastructure

**Goal**: Set up the database tables, configuration, email client, and JWT/cookie helpers needed by the auth handlers.

### Steps

- [ ] **2A.1** — Install Go dependencies
  ```bash
  cd backend
  go get github.com/golang-jwt/jwt/v5
  go get golang.org/x/oauth2
  go get golang.org/x/crypto
  ```

  **Package purposes:**
  - `golang-jwt/jwt/v5` — JWT creation (signing) and validation (parsing, signature check, expiry)
  - `golang.org/x/oauth2` — OAuth2 client (authorization URL generation, code exchange, token fetch)
  - `golang.org/x/crypto` — HKDF for deriving HMAC key from encryption key (email hashing)

- [ ] **2A.2** — Update `001_initial.up.sql` to include auth tables

  **Why modify in-place instead of adding a new migration?** No production data exists. No deployed environments have run the migration. Adding ALTER TABLE + new migrations creates unnecessary complexity for a greenfield app. Cleaner to get the schema right from the start.

  **Changes to `backend/internal/store/postgres/migrations/001_initial.up.sql`:**

  1. **`users` table**: Replace `email TEXT NOT NULL UNIQUE` with `email_hash TEXT NOT NULL UNIQUE` and keep `email TEXT NOT NULL` (no unique constraint — stores encrypted ciphertext):
     ```sql
     -- In CREATE TABLE users:
     email         TEXT NOT NULL,              -- AES-256-GCM encrypted ciphertext
     email_hash    TEXT NOT NULL UNIQUE,       -- HMAC-SHA256 hash for deterministic lookups
     -- (remove the old: email TEXT NOT NULL UNIQUE)
     ```

  2. **Add `verification_tokens` table** (magic link tokens):
     ```sql
     -- Verification tokens for magic link auth (one-time use, short-lived)
     CREATE TABLE verification_tokens (
         token      TEXT PRIMARY KEY,
         email      TEXT NOT NULL,
         expires_at TIMESTAMPTZ NOT NULL,
         created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
     );
     CREATE INDEX idx_verification_tokens_email ON verification_tokens(email);
     CREATE INDEX idx_verification_tokens_expires ON verification_tokens(expires_at);
     ```

  3. **Add `oauth_accounts` table** (OAuth provider links):
     ```sql
     -- OAuth provider account links (Google, GitHub → user)
     CREATE TABLE oauth_accounts (
         id                  TEXT PRIMARY KEY DEFAULT gen_random_uuid()::TEXT,
         user_id             TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
         provider            TEXT NOT NULL,
         provider_account_id TEXT NOT NULL,
         created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
         UNIQUE(provider, provider_account_id)
     );
     CREATE INDEX idx_oauth_accounts_user_id ON oauth_accounts(user_id);
     ```

  4. **Update `001_initial.down.sql`**: Add `DROP TABLE IF EXISTS oauth_accounts;` and `DROP TABLE IF EXISTS verification_tokens;` before the existing drops (order matters — FK dependencies).

  **After modification, run locally:**
  ```bash
  cd backend
  make migrate-down   # rollback existing 001
  make migrate        # re-run updated 001
  ```

  **Design notes:**
  - `verification_tokens.token` is the primary key — tokens are unique random strings (32 bytes, hex-encoded).
  - Tokens are deleted on use (one-time) and on new send for same email (invalidates old link).
  - `oauth_accounts` links OAuth providers to our `users` table directly — no parallel user table.
  - `email_hash` column uses HMAC-SHA256 (deterministic) for WHERE clause lookups since encrypted `email` is non-deterministic (random nonce per encryption).
  - Single migration file — no migration sequencing to worry about.

- [ ] **2A.3** — Update config — `backend/internal/config/config.go`

  Changes:
  1. **Remove** `NextAuthURL` field and its validation
  2. **Add** `EmailEncryptionKey` as required
  3. **Add** `ResendAPIKey` as required
  4. **Add** optional OAuth fields: `GoogleClientID`, `GoogleClientSecret`, `GithubClientID`, `GithubClientSecret`

  ```go
  // Auth — updated fields in Config struct:
  JWTSecret          string
  ResendAPIKey       string
  EmailEncryptionKey string

  // OAuth (optional — magic link works without these)
  GoogleClientID     string
  GoogleClientSecret string
  GithubClientID     string
  GithubClientSecret string
  ```

  Remove from `Load()`:
  ```go
  // DELETE: NextAuthURL: os.Getenv("NEXTAUTH_URL"),
  ```

  Add to `Load()`:
  ```go
  GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
  GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
  GithubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
  GithubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
  ```

  Update `validate()`:
  ```go
  // REMOVE:
  // if c.NextAuthURL == "" { errs = append(errs, "NEXTAUTH_URL is required") }

  // ADD:
  if c.ResendAPIKey == "" {
      errs = append(errs, "RESEND_API_KEY is required")
  }
  if c.EmailEncryptionKey == "" {
      errs = append(errs, "EMAIL_ENCRYPTION_KEY is required")
  }
  ```

  **Helper methods:**
  ```go
  // GoogleOAuthConfigured returns true if Google OAuth credentials are set.
  func (c *Config) GoogleOAuthConfigured() bool {
      return c.GoogleClientID != "" && c.GoogleClientSecret != ""
  }

  // GithubOAuthConfigured returns true if GitHub OAuth credentials are set.
  func (c *Config) GithubOAuthConfigured() bool {
      return c.GithubClientID != "" && c.GithubClientSecret != ""
  }
  ```

- [ ] **2A.4** — Create Resend email client — `backend/internal/email/resend.go`

  Simple HTTP client for Resend API. No SDK needed — just a POST request.

  ```go
  // backend/internal/email/resend.go
  package email

  // Sender sends transactional emails via Resend.
  type Sender struct {
      apiKey string
      from   string
  }

  // NewSender creates a Resend email sender.
  func NewSender(apiKey, from string) *Sender

  // SendMagicLink sends a magic link email to the given address.
  // The link points to the backend callback endpoint.
  func (s *Sender) SendMagicLink(to, callbackURL string) error
  ```

  **Implementation notes:**
  - POST to `https://api.resend.com/emails` with JSON body: `{ "from", "to", "subject", "html" }`
  - Subject: `"Sign in to Apply"`
  - HTML body: clean, minimal email with the magic link button and "Link expires in 10 minutes" note
  - API key in `Authorization: Bearer {apiKey}` header
  - `from` defaults to `Apply <noreply@yourdomain.com>` if not configured
  - Returns error with context on failure (non-2xx response, network error)

- [ ] **2A.5** — Create JWT + cookie helpers — `backend/internal/auth/token.go`

  ```go
  // backend/internal/auth/token.go
  package auth

  import (
      "net/http"
      "time"
      "github.com/golang-jwt/jwt/v5"
  )

  const (
      CookieName = "apply_session"
      TokenTTL   = 24 * time.Hour
  )

  // Claims represents the JWT payload.
  type Claims struct {
      jwt.RegisteredClaims
      Email     string `json:"email"`
      Onboarded bool   `json:"onboarded"`
  }

  // MintToken creates an HS256-signed JWT with the given claims.
  func MintToken(secret, userID, email string, onboarded bool) (string, error)

  // ParseToken validates and parses an HS256-signed JWT.
  // Checks: signature, expiry, non-empty sub and email.
  func ParseToken(tokenString, secret string) (*Claims, error)

  // SetSessionCookie writes the JWT as an HttpOnly cookie on the response.
  func SetSessionCookie(w http.ResponseWriter, token string, secure bool)

  // ClearSessionCookie removes the session cookie.
  func ClearSessionCookie(w http.ResponseWriter, secure bool)

  // CookieDomain returns the appropriate domain for cookies:
  // "localhost" in development, derived from FRONTEND_URL in production.
  func CookieDomain(frontendURL string, isDev bool) string
  ```

  **Cookie helper implementation:**
  ```go
  func SetSessionCookie(w http.ResponseWriter, token string, secure bool) {
      http.SetCookie(w, &http.Cookie{
          Name:     CookieName,
          Value:    token,
          Path:     "/",
          MaxAge:   int(TokenTTL.Seconds()),
          HttpOnly: true,
          Secure:   secure,
          SameSite: http.SameSiteLaxMode,
      })
  }
  ```

  **Why no `iss`/`aud` claims?** Go is both issuer and validator — there's no cross-service trust boundary where these claims add value. If we add more services later, we can add them then.

- [ ] **2A.6** — Add `ErrUnauthorized` to errs package — `backend/internal/errs/errors.go`

  The existing errs package has no 401 error type. Auth middleware needs one.

  ```go
  ErrUnauthorized = &DomainError{Code: "unauthorized", Status: http.StatusUnauthorized}

  func NewUnauthorized(format string, args ...any) error {
      return &DomainError{Code: ErrUnauthorized.Code, Message: fmt.Sprintf(format, args...), Status: ErrUnauthorized.Status}
  }
  ```

---

## Sub-Phase 2B: Auth Pages (Frontend)

**Goal**: Build the three auth screens — Landing Page (S01), Sign In (S02), and Verify Email (S03). Forms interact with Go backend endpoints directly.

### Screen Flow

```mermaid
flowchart LR
    S01["S01: Landing Page<br/>/"] -->|"Get Started"| S02["S02: Sign In<br/>/auth/signin"]
    S02 -->|"Send Magic Link"| S03["S03: Verify Email<br/>/auth/verify"]
    S03 -->|"Magic Link (new user)"| S04["S04: Onboarding<br/>/onboarding"]
    S03 -->|"Magic Link (returning)"| S10["S10: Dashboard<br/>/dashboard"]
    S02 -->|"OAuth (new user)"| S04
    S02 -->|"OAuth (returning)"| S10
```

### Steps

- [ ] **2B.1** — Install UI dependencies
  ```bash
  cd frontend
  # shadcn/ui init (sets up component infrastructure)
  npx shadcn@latest init
  # Add components needed for auth pages
  npx shadcn@latest add button input card separator label
  # Icon library
  npm install lucide-react
  # Form management + validation
  npm install react-hook-form @hookform/resolvers zod
  ```

  **Why these packages?**
  - `shadcn/ui` — Accessible, customizable UI components built on Radix. Components copied into `src/components/ui/` — no runtime dependency.
  - `lucide-react` — Icon library (consistent, tree-shakable)
  - `react-hook-form` + `@hookform/resolvers` + `zod` — Performant form management with schema validation

  **NOT needed (vs old plan):**
  - ~~`next-auth`~~ — Go handles auth
  - ~~`jose`~~ — No frontend JWT minting
  - ~~`@neondatabase/serverless`~~ — Frontend doesn't touch the database

- [ ] **2B.2** — Create Landing Page (S01) — `frontend/src/app/page.tsx`

  **Route**: `/` (unauthenticated, server-rendered)

  **Spec** (from screen inventory S01):

  | Component | Content |
  |-----------|---------|
  | Nav bar | Logo "Apply" + "Get Started" CTA button |
  | Hero heading | "Stop applying. Start getting hired." |
  | Hero subtitle | "AI-powered job discovery and application assistant..." |
  | Primary CTA | "Start Free" → navigates to `/auth/signin` |
  | Secondary CTA | "See How It Works" → scrolls to features section |
  | Credit badge | "5 credits on signup · 1 credit per application" |
  | Feature card 1 | "Smart Discovery" — Jobs from Greenhouse, Lever, Ashby, RemoteOK |
  | Feature card 2 | "AI Cover Letters" — Personalized cover letters |
  | Feature card 3 | "You're In Control" — User approval required |

  **Implementation notes:**
  - **Server component** (no `'use client'`) — static content, only `Link` elements for navigation
  - Redirect authenticated users server-side (check cookie existence)
  - Extract into components:
    - `src/components/landing/hero.tsx` — Hero section with CTAs
    - `src/components/landing/features.tsx` — 3-column feature card grid
  - Responsive: single column on mobile, 3-column grid on `md:` breakpoint

  **File structure:**
  ```
  frontend/src/
  ├── app/
  │   └── page.tsx                    # Landing page (imports hero + features)
  └── components/
      └── landing/
          ├── hero.tsx                # Hero section with CTAs
          └── features.tsx            # Feature card grid
  ```

- [ ] **2B.3** — Create Sign In Page (S02) — `frontend/src/app/auth/signin/page.tsx`

  **Route**: `/auth/signin` (unauthenticated, client component)

  **Spec** (from screen inventory S02):

  | Component | Content |
  |-----------|---------|
  | Logo | "Apply" brand |
  | Heading | "Welcome back" |
  | Email input | Placeholder: "you@example.com", validated with zod |
  | Submit button | "Send Magic Link" |
  | Divider | "or continue with" |
  | Google OAuth button | Redirects to `{API_BASE}/v1/auth/google` |
  | GitHub OAuth button | Redirects to `{API_BASE}/v1/auth/github` |
  | Legal footer | "By signing in, you agree to our Terms and Privacy Policy" |

  **Implementation details:**
  - **Client component** (`'use client'`) — needs form state and event handlers
  - Use `react-hook-form` + `zod` resolver for email validation:
    ```typescript
    const signInSchema = z.object({
      email: z.string().email('Please enter a valid email address'),
    });
    ```
  - On email submit: POST to `{API_BASE}/v1/auth/magic-link` with `{ email }` and `credentials: 'include'`. On success, `router.push('/auth/verify?email=...')`
  - On OAuth click: `window.location.href = '{API_BASE}/v1/auth/google'` (or github). This navigates to Go, which redirects to the OAuth provider.
  - **Conditional OAuth buttons**: Show/hide based on `NEXT_PUBLIC_AUTH_GOOGLE_ENABLED` and `NEXT_PUBLIC_AUTH_GITHUB_ENABLED` env vars.
  - **Loading state**: Disable submit button + show spinner during API call
  - **Error state**: Show inline error below email input if validation fails or API returns an error
  - Centered card layout on gradient background

- [ ] **2B.4** — Create Verify Email Page (S03) — `frontend/src/app/auth/verify/page.tsx`

  **Route**: `/auth/verify` (unauthenticated, client component)

  **Spec** (from screen inventory S03):

  | Component | Content |
  |-----------|---------|
  | Mail icon | `lucide-react` `Mail` icon |
  | Heading | "Check your email" |
  | Email display | Shows the user's email from URL query param |
  | Instructions | "Click the link in the email to sign in. The link expires in 10 minutes." |
  | Resend button | "Resend Email" — re-triggers `POST /v1/auth/magic-link` |
  | Back link | "Use Different Email" → navigates to `/auth/signin` |
  | Help text | "Check your spam folder if you don't see it" |

  **Implementation details:**
  - **Client component** — needs `useSearchParams()` and resend functionality
  - Email from query param: `/auth/verify?email=user@example.com`
  - **Resend cooldown**: After clicking "Resend Email", disable button for 60 seconds with countdown timer. Prevents email spam.
  - This page is **informational only** — token verification happens when user clicks the magic link, which hits Go's callback endpoint directly.
  - Centered card layout (same gradient as S02)

  **Business rules:**
  - AUTH-01: Magic link expires after 10 minutes (configured in Go handler)
  - Resend invalidates the previous token (Go deletes old tokens for same email)

- [ ] **2B.5** — Create auth layout — `frontend/src/app/auth/layout.tsx`

  Shared layout for `/auth/*` pages:
  ```typescript
  // frontend/src/app/auth/layout.tsx
  export default function AuthLayout({ children }: { children: React.ReactNode }) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-slate-50 to-slate-100">
        <div className="w-full max-w-md p-6">
          {children}
        </div>
      </div>
    );
  }
  ```

  - Centered card on gradient background
  - Consistent max-width and padding
  - No sidebar/nav (auth pages are standalone)

---

## Sub-Phase 2C: User Store, Service & Email Encryption (Backend)

**Goal**: User CRUD operations in Postgres, email encryption utilities, JSON response helpers, and user-related API handlers.

### Email Encryption Design

The data model spec requires email encryption at the application level. The approach:

```
Storage:   email column stores AES-256-GCM encrypted ciphertext (base64-encoded)
Lookup:    email_hash column stores HMAC-SHA256 hash for deterministic WHERE clauses
Key:       EMAIL_ENCRYPTION_KEY env var (32 bytes, hex-encoded)
```

```mermaid
flowchart LR
    A[Plain email] --> B[AES-256-GCM Encrypt]
    A --> C[HMAC-SHA256 Hash]
    B --> D[email column: base64 ciphertext]
    C --> E[email_hash column: hex digest]
    E --> F[WHERE email_hash = $1]
    D --> G[Decrypt on read]
    G --> A
```

**Why two operations?** AES-256-GCM is non-deterministic (random nonce per encryption). The same email encrypted twice produces different ciphertext, so you can't use `WHERE email = <ciphertext>`. The HMAC-SHA256 hash is deterministic — same email always produces the same hash — enabling lookups.

### Steps

- [ ] **2C.1** — Create `backend/internal/crypto/email.go` (email encryption utilities)

  ```go
  // backend/internal/crypto/email.go
  package crypto

  // EmailEncryptor handles AES-256-GCM encryption and HMAC-SHA256 hashing for emails.
  type EmailEncryptor struct {
      encryptionKey []byte // 32 bytes for AES-256
      hmacKey       []byte // Derived from encryption key via HKDF
  }

  // NewEmailEncryptor creates an encryptor from a hex-encoded 32-byte key.
  func NewEmailEncryptor(hexKey string) (*EmailEncryptor, error)

  // Encrypt encrypts an email address with AES-256-GCM.
  // Returns base64-encoded ciphertext (nonce + ciphertext + tag).
  func (e *EmailEncryptor) Encrypt(email string) (string, error)

  // Decrypt decrypts a base64-encoded AES-256-GCM ciphertext.
  // Returns the plaintext email.
  func (e *EmailEncryptor) Decrypt(ciphertext string) (string, error)

  // Hash returns the deterministic HMAC-SHA256 hash of an email (hex-encoded).
  // Used for WHERE clause lookups.
  func (e *EmailEncryptor) Hash(email string) string
  ```

  **Implementation notes:**
  - Encryption key: 32 bytes (AES-256) from `EMAIL_ENCRYPTION_KEY` env var (hex-encoded → 64 chars)
  - HMAC key: derived from encryption key via HKDF to avoid key reuse
  - Nonce: 12 bytes, randomly generated per encryption (stored as prefix of ciphertext)
  - Email is lowercased and trimmed before encryption/hashing (normalize)
  - This is a pure utility with no database dependency — easy to unit test

- [ ] **2C.2** — Create `backend/internal/domain/user.go` (User domain model)

  ```go
  // backend/internal/domain/user.go
  package domain

  import "time"

  type User struct {
      ID                string
      Email             string       // Decrypted plaintext email
      Name              string
      PlanTier          string
      Region            string
      PreferredRoles    []string
      Skills            []string
      Seniority         string
      RemotePref        string
      EmploymentPref    string
      Onboarded         bool
      TermsAcceptedAt   *time.Time
      NotificationPrefs map[string]bool
      CreatedAt         time.Time
      UpdatedAt         time.Time
  }
  ```

  **Directory decision:** Create `backend/internal/domain/` for shared domain types. This avoids circular imports between `store/`, `handler/`, and `service/` packages. The `domain` package has zero dependencies — it only defines types.

- [ ] **2C.3** — Create `backend/internal/store/postgres/user_store.go` (UserStore implementation)

  **Interface:**
  ```go
  type UserStore interface {
      FindByID(ctx context.Context, id string) (*domain.User, error)
      FindByEmailHash(ctx context.Context, emailHash string) (*domain.User, error)
      Create(ctx context.Context, user *domain.User) error
      Update(ctx context.Context, user *domain.User) error
      FindOrCreate(ctx context.Context, id, encryptedEmail, emailHash string) (*domain.User, error)
      SetOnboarded(ctx context.Context, id string) error
      Delete(ctx context.Context, id string) error
  }
  ```

  The store receives **already-encrypted** email and hash from the service layer. It does not handle encryption itself.

  **Key SQL queries:**

  ```sql
  -- FindByID
  SELECT id, email, email_hash, name, plan_tier, region, preferred_roles, skills,
         seniority, remote_pref, employment_pref, onboarded,
         terms_accepted_at, notification_prefs, created_at, updated_at
  FROM users WHERE id = $1;

  -- FindByEmailHash (for "does this email already exist?" checks)
  SELECT ... FROM users WHERE email_hash = $1;

  -- Create (JIT provisioning — ON CONFLICT handles race condition)
  INSERT INTO users (id, email, email_hash, created_at, updated_at)
  VALUES ($1, $2, $3, NOW(), NOW())
  ON CONFLICT (id) DO NOTHING;

  -- Update profile fields
  UPDATE users SET name = $2, region = $3, preferred_roles = $4,
         skills = $5, seniority = $6, remote_pref = $7,
         employment_pref = $8, updated_at = NOW()
  WHERE id = $1
  RETURNING id, email, email_hash, name, ...;

  -- SetOnboarded
  UPDATE users SET onboarded = TRUE, updated_at = NOW()
  WHERE id = $1;

  -- Delete (GDPR)
  DELETE FROM users WHERE id = $1;
  ```

  **Design notes:**
  - `FindOrCreate` uses optimistic approach: try find first (common for returning users), create on miss.
  - `ON CONFLICT (id) DO NOTHING` handles JIT race conditions (two concurrent first requests).
  - Store returns encrypted email in the `Email` field — the service layer decrypts before returning to handlers.
  - Use `pgx.Row.Scan()` directly — no ORM. Match Phase 1 patterns (`postgres.go`, `migrate.go`).

- [ ] **2C.4** — Create `backend/internal/service/user_service.go` (User domain service)

  The service sits between handlers and store. It handles encryption/decryption and business logic.

  ```go
  type UserService struct {
      store     UserStore
      encryptor *crypto.EmailEncryptor
  }

  func NewUserService(store UserStore, encryptor *crypto.EmailEncryptor) *UserService

  // GetProfile returns the user's profile with decrypted email.
  func (s *UserService) GetProfile(ctx context.Context, userID string) (*domain.User, error)

  // UpdateProfile updates user profile fields.
  func (s *UserService) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (*domain.User, error)

  // CompleteOnboarding marks the user as onboarded (idempotent).
  func (s *UserService) CompleteOnboarding(ctx context.Context, userID string) error

  // FindOrCreate is called by auth handlers and middleware for JIT provisioning.
  // Encrypts email before store operations.
  func (s *UserService) FindOrCreate(ctx context.Context, id, email string) (*domain.User, error)

  // DeleteUser removes user and all associated data (GDPR Article 17).
  func (s *UserService) DeleteUser(ctx context.Context, userID string) error
  ```

  **`FindOrCreate` flow (called by auth handlers after magic link / OAuth verification):**
  ```
  1. Receive plain email from verified auth flow
  2. Hash email → emailHash
  3. Try store.FindByEmailHash(emailHash)
  4. If found → return existing user
  5. If not found → encrypt email, call store.Create(id, encryptedEmail, emailHash)
  6. Return user
  ```

  **Why a service layer?** Later phases add business rules (e.g., Phase 5: trigger match recomputation on skill changes). Having the service from the start keeps handlers thin and business logic testable.

- [ ] **2C.5** — Create `backend/internal/handler/user.go` (User HTTP handlers)

  **Endpoints for Phase 2:**

  | Method | Path | Handler | Description |
  |--------|------|---------|-------------|
  | GET | `/v1/users/me` | `GetProfile` | Return authenticated user's profile |
  | PUT | `/v1/users/me` | `UpdateProfile` | Update profile fields |
  | POST | `/v1/users/me/onboarding` | `CompleteOnboarding` | Mark onboarding as complete |

  ```go
  type UserHandler struct {
      service *service.UserService
  }

  func NewUserHandler(service *service.UserService) *UserHandler

  // GetProfile — GET /v1/users/me
  func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
      userID, _ := middleware.UserIDFromContext(r.Context())
      user, err := h.service.GetProfile(r.Context(), userID)
      if err != nil {
          respondError(w, err)
          return
      }
      respondJSON(w, http.StatusOK, toUserResponse(user))
  }

  // UpdateProfile — PUT /v1/users/me
  // Request: { "name": "...", "region": "...", "seniority": "...", ... }
  func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request)

  // CompleteOnboarding — POST /v1/users/me/onboarding
  func (h *UserHandler) CompleteOnboarding(w http.ResponseWriter, r *http.Request)
  ```

  **`toUserResponse`** maps the domain `User` to a JSON-safe response (excludes internal fields, formats timestamps).

- [ ] **2C.6** — Create `backend/internal/handler/response.go` (JSON response helpers)

  ```go
  // respondJSON writes a JSON response with the given status code.
  func respondJSON(w http.ResponseWriter, status int, data interface{})

  // respondError writes a JSON error response.
  // Extracts status code from domain errors, defaults to 500.
  func respondError(w http.ResponseWriter, err error)
  ```

  **Error response format** (from API spec):
  ```json
  {
    "error": {
      "code": "unauthorized",
      "message": "Missing authentication token"
    }
  }
  ```

---

## Sub-Phase 2D: Go Auth Handlers & JWT Middleware

**Goal**: Implement the auth flow endpoints (magic link, OAuth, session, signout), JWT validation middleware, and the onboarding gate. Wire everything into the server.

### Auth Flow — Full Sequence

```mermaid
sequenceDiagram
    participant Browser
    participant NextJS as Next.js
    participant GoAPI as Go Backend
    participant Resend
    participant Google

    Note over Browser,GoAPI: Magic Link Flow
    Browser->>NextJS: Submit email on /auth/signin
    NextJS->>GoAPI: POST /v1/auth/magic-link {email}
    GoAPI->>GoAPI: Generate token, store in verification_tokens
    GoAPI->>Resend: Send email with callback link
    GoAPI-->>NextJS: 200 OK
    NextJS->>Browser: Redirect to /auth/verify

    Browser->>Browser: User clicks link in email
    Browser->>GoAPI: GET /v1/auth/callback/magic-link?token=xxx
    GoAPI->>GoAPI: Verify token, find/create user, mint JWT
    GoAPI-->>Browser: Set-Cookie: apply_session=JWT + 302 redirect

    alt New User
        Browser->>NextJS: GET /onboarding (cookie sent automatically)
    else Returning User
        Browser->>NextJS: GET /dashboard (cookie sent automatically)
    end

    Note over Browser,Google: OAuth Flow (Google)
    Browser->>GoAPI: GET /v1/auth/google (navigation)
    GoAPI->>GoAPI: Generate state, store in Redis
    GoAPI-->>Browser: 302 → Google auth URL
    Browser->>Google: User authorizes
    Google-->>Browser: 302 → /v1/auth/callback/google?code=xxx&state=yyy
    Browser->>GoAPI: GET /v1/auth/callback/google?code=xxx&state=yyy
    GoAPI->>GoAPI: Validate state, exchange code, get email
    GoAPI->>GoAPI: Find/create user, link OAuth account, mint JWT
    GoAPI-->>Browser: Set-Cookie + 302 redirect

    Note over Browser,GoAPI: Authenticated API Call
    Browser->>GoAPI: GET /v1/users/me (cookie sent automatically)
    GoAPI->>GoAPI: Validate JWT from cookie, extract user_id
    GoAPI-->>Browser: 200 {user profile}
```

### Steps

- [ ] **2D.1** — Create `backend/internal/store/postgres/token_store.go` (verification token store)

  ```go
  type TokenStore interface {
      Create(ctx context.Context, token, email string, expiresAt time.Time) error
      FindAndDelete(ctx context.Context, token string) (email string, err error)
      DeleteByEmail(ctx context.Context, email string) error
      DeleteExpired(ctx context.Context) (int64, error)
  }
  ```

  **Key SQL queries:**
  ```sql
  -- Create (store new magic link token)
  INSERT INTO verification_tokens (token, email, expires_at)
  VALUES ($1, $2, $3);

  -- FindAndDelete (verify + consume in one atomic operation)
  DELETE FROM verification_tokens
  WHERE token = $1 AND expires_at > NOW()
  RETURNING email;

  -- DeleteByEmail (invalidate old tokens on resend)
  DELETE FROM verification_tokens WHERE email = $1;

  -- DeleteExpired (cleanup — called opportunistically)
  DELETE FROM verification_tokens WHERE expires_at <= NOW();
  ```

  **Design:** `FindAndDelete` is atomic — the token is consumed (deleted) in the same query that reads it. No TOCTOU race.

- [ ] **2D.2** — Create `backend/internal/store/postgres/oauth_store.go` (OAuth account store)

  ```go
  type OAuthStore interface {
      FindUserByProvider(ctx context.Context, provider, providerAccountID string) (*domain.User, error)
      LinkAccount(ctx context.Context, userID, provider, providerAccountID string) error
  }
  ```

  **Key SQL queries:**
  ```sql
  -- FindUserByProvider (find existing user by OAuth provider account)
  SELECT u.id, u.email, u.email_hash, u.onboarded, ...
  FROM users u
  JOIN oauth_accounts oa ON oa.user_id = u.id
  WHERE oa.provider = $1 AND oa.provider_account_id = $2;

  -- LinkAccount (upsert — handle re-linking same provider)
  INSERT INTO oauth_accounts (user_id, provider, provider_account_id)
  VALUES ($1, $2, $3)
  ON CONFLICT (provider, provider_account_id) DO NOTHING;
  ```

- [ ] **2D.3** — Create magic link handlers — `backend/internal/handler/auth.go`

  ```go
  type AuthHandler struct {
      tokenStore   TokenStore
      oauthStore   OAuthStore
      userService  *service.UserService
      emailSender  *email.Sender
      jwtSecret    string
      frontendURL  string
      secureCookie bool
      // OAuth configs (may be nil if not configured)
      googleOAuth  *oauth2.Config
      githubOAuth  *oauth2.Config
      redisClient  *redis.Client
  }

  func NewAuthHandler(...) *AuthHandler
  ```

  **`POST /v1/auth/magic-link`** — Send magic link email:
  ```go
  func (h *AuthHandler) SendMagicLink(w http.ResponseWriter, r *http.Request) {
      // 1. Parse + validate email from request body
      // 2. Normalize email (lowercase, trim)
      // 3. Delete any existing tokens for this email (invalidate old links)
      // 4. Generate secure random token (32 bytes, hex-encoded)
      // 5. Store token in verification_tokens with 10-minute expiry
      // 6. Build callback URL: {BACKEND_BASE}/v1/auth/callback/magic-link?token={token}
      // 7. Send email via Resend
      // 8. Return 200 { "ok": true }
  }
  ```

  **`GET /v1/auth/callback/magic-link`** — Verify magic link (user clicks link in email):
  ```go
  func (h *AuthHandler) VerifyMagicLink(w http.ResponseWriter, r *http.Request) {
      // 1. Extract token from query param
      // 2. FindAndDelete token from verification_tokens (atomic: verify + consume)
      // 3. If not found or expired → redirect to {FRONTEND_URL}/auth/signin?error=invalid_link
      // 4. Find or create user by email (via userService.FindOrCreate)
      // 5. Mint JWT with user ID, email, onboarded status
      // 6. Set session cookie
      // 7. Redirect to {FRONTEND_URL}/dashboard (if onboarded) or /onboarding (if not)
  }
  ```

  **Security:**
  - Token is 32 bytes of `crypto/rand` → 64 hex chars → 256 bits of entropy
  - One-time use: `FindAndDelete` consumes the token atomically
  - 10-minute expiry enforced at DB level (`expires_at > NOW()`)
  - Old tokens invalidated on resend (`DeleteByEmail`)

- [ ] **2D.4** — Create OAuth handlers (in same `auth.go`)

  **`GET /v1/auth/google`** — Start Google OAuth:
  ```go
  func (h *AuthHandler) GoogleRedirect(w http.ResponseWriter, r *http.Request) {
      // 1. If Google OAuth not configured → redirect to signin with error
      // 2. Generate random state (32 bytes, hex)
      // 3. Store state in Redis with 10-minute TTL (CSRF protection)
      // 4. Build Google auth URL with: client_id, redirect_uri, state, scope=openid+email+profile
      // 5. Redirect 302 to Google
  }
  ```

  **`GET /v1/auth/callback/google`** — Google OAuth callback:
  ```go
  func (h *AuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
      // 1. Extract code and state from query params
      // 2. Validate state against Redis (CSRF check) — delete on read
      // 3. If state invalid → redirect to signin with error
      // 4. Exchange code for Google access token
      // 5. Fetch user info from Google (email, name)
      // 6. Verify email is present
      // 7. Try oauthStore.FindUserByProvider("google", googleUserID)
      // 8. If found → user exists, get onboarded status
      // 9. If not found → userService.FindOrCreate(newID, email), then oauthStore.LinkAccount
      // 10. Mint JWT, set cookie, redirect to dashboard/onboarding
  }
  ```

  **Same pattern for GitHub** (`GithubRedirect`, `GithubCallback`).

  **Google user info**: GET `https://www.googleapis.com/oauth2/v2/userinfo` with Bearer token.
  **GitHub user info**: GET `https://api.github.com/user` + GET `https://api.github.com/user/emails` (for primary verified email).

  **OAuth config setup** (in `NewAuthHandler` or `main.go`):
  ```go
  googleOAuth := &oauth2.Config{
      ClientID:     cfg.GoogleClientID,
      ClientSecret: cfg.GoogleClientSecret,
      RedirectURL:  cfg.BackendBaseURL() + "/v1/auth/callback/google",
      Endpoint:     google.Endpoint,
      Scopes:       []string{"openid", "email", "profile"},
  }
  ```

  For GitHub, define the endpoint manually:
  ```go
  githubEndpoint := oauth2.Endpoint{
      AuthURL:  "https://github.com/login/oauth/authorize",
      TokenURL: "https://github.com/login/oauth/access_token",
  }
  ```

- [ ] **2D.5** — Create session + signout handlers (in same `auth.go`)

  **`GET /v1/auth/session`** — Return current auth state:
  ```go
  func (h *AuthHandler) GetSession(w http.ResponseWriter, r *http.Request) {
      // 1. Read apply_session cookie
      // 2. If no cookie → return { "authenticated": false }
      // 3. Parse + validate JWT
      // 4. If invalid/expired → clear cookie, return { "authenticated": false }
      // 5. Return { "authenticated": true, "user": { "id", "email" }, "onboarded": true/false }
  }
  ```

  **`POST /v1/auth/signout`** — Sign out:
  ```go
  func (h *AuthHandler) SignOut(w http.ResponseWriter, r *http.Request) {
      // 1. Clear session cookie (set Max-Age=0)
      // 2. Return 200 { "ok": true }
  }
  ```

  **Note:** `GetSession` does NOT go through the auth middleware — it IS the session check. It's a public endpoint that reads the cookie directly.

- [ ] **2D.6** — Create JWT validation middleware — `backend/internal/middleware/auth.go`

  **Context key and extraction helper:**
  ```go
  // Unexported context key type to prevent collisions
  type contextKey string
  const userIDKey contextKey = "user_id"

  // UserIDFromContext extracts the authenticated user ID from the request context.
  func UserIDFromContext(ctx context.Context) (string, bool) {
      id, ok := ctx.Value(userIDKey).(string)
      return id, ok
  }
  ```

  **Middleware function:**
  ```go
  func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
      return func(next http.Handler) http.Handler {
          return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
              // 1. Read apply_session cookie
              cookie, err := r.Cookie(auth.CookieName)
              if err != nil {
                  writeJSONError(w, 401, "unauthorized", "Missing authentication token")
                  return
              }

              // 2. Parse and validate JWT
              claims, err := auth.ParseToken(cookie.Value, jwtSecret)
              if err != nil {
                  writeJSONError(w, 401, "unauthorized", "Invalid or expired token")
                  return
              }

              // 3. Inject user_id into context
              ctx := context.WithValue(r.Context(), userIDKey, claims.Subject)
              next.ServeHTTP(w, r.WithContext(ctx))
          })
      }
  }
  ```

  **Key difference from old plan:** No JIT user provisioning in middleware. Users are created during the auth flow (magic link verify or OAuth callback) — by the time they hit authenticated endpoints, they already exist in the DB. The middleware only validates the JWT and extracts the user ID.

  **Error response helper** (self-contained in middleware package):
  ```go
  func writeJSONError(w http.ResponseWriter, status int, code, message string) {
      w.Header().Set("Content-Type", "application/json")
      w.WriteHeader(status)
      _ = json.NewEncoder(w).Encode(map[string]any{
          "error": map[string]string{"code": code, "message": message},
      })
  }
  ```

- [ ] **2D.7** — Create onboarding gate middleware — `backend/internal/middleware/onboarding.go`

  Separate from auth middleware for cleaner composition. Depends on a user lookup.

  ```go
  // OnboardingChecker is the interface the gate needs to check onboarding status.
  type OnboardingChecker interface {
      IsOnboarded(ctx context.Context, userID string) (bool, error)
  }

  func OnboardingGate(checker OnboardingChecker) func(http.Handler) http.Handler {
      return func(next http.Handler) http.Handler {
          return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
              userID, _ := UserIDFromContext(r.Context())

              if isOnboardingRoute(r.Method, r.URL.Path) {
                  next.ServeHTTP(w, r)
                  return
              }

              onboarded, err := checker.IsOnboarded(r.Context(), userID)
              if err != nil {
                  writeJSONError(w, 500, "internal", "Failed to check user status")
                  return
              }

              if !onboarded {
                  writeJSONError(w, 403, "forbidden", "Complete onboarding first")
                  return
              }

              next.ServeHTTP(w, r)
          })
      }
  }
  ```

  **Onboarding allowlist:**
  ```go
  var onboardingAllowlist = map[string]map[string]bool{
      "GET": {
          "/v1/users/me":                        true,
          "/v1/users/me/onboarding/suggestions": true,
          "/v1/resumes":                         true,
      },
      "PUT": {
          "/v1/users/me": true,
      },
      "POST": {
          "/v1/users/me/onboarding": true,
          "/v1/resumes":             true,
      },
  }

  func isOnboardingRoute(method, path string) bool {
      methods, ok := onboardingAllowlist[method]
      if !ok {
          return false
      }
      return methods[path]
  }
  ```

  **Why exact match only?** Prefix matching would implicitly allow any subpath. Exact matching is safer. If Phase 3+ needs parameterized routes, they must be added explicitly.

- [ ] **2D.8** — Wire everything into the server

  Update `backend/cmd/server/main.go` dependency construction:
  ```go
  // In run() — after Postgres pool, Redis, and config are initialized:

  // Email encryption
  encryptor, err := crypto.NewEmailEncryptor(cfg.EmailEncryptionKey)
  // handle error

  // Stores
  userStore := postgres.NewUserStore(pgPool)
  tokenStore := postgres.NewTokenStore(pgPool)
  oauthStore := postgres.NewOAuthStore(pgPool)

  // Services
  userService := service.NewUserService(userStore, encryptor)
  emailSender := email.NewSender(cfg.ResendAPIKey, "Apply <noreply@yourdomain.com>")

  // Handlers
  userHandler := handler.NewUserHandler(userService)
  authHandler := handler.NewAuthHandler(
      tokenStore, oauthStore, userService, emailSender,
      cfg.JWTSecret, cfg.FrontendURL, !cfg.IsDevelopment(),
      redisClient,
      // OAuth configs (nil if not configured)
  )

  // Server
  srv := server.New(cfg, pgPool, redisClient, userService, userHandler, authHandler)
  ```

  Update `backend/internal/server/server.go` to register routes:
  ```go
  func (s *Server) routes() http.Handler {
      r := chi.NewRouter()

      // Global middleware (all requests)
      r.Use(middleware.Recovery)
      r.Use(middleware.RequestID)
      r.Use(middleware.Logger)
      r.Use(middleware.Timeout(30 * time.Second))
      r.Use(middleware.BodyLimit(1 << 20))
      r.Use(middleware.SecHeaders)
      r.Use(middleware.CORS(s.cfg.FrontendURL))

      // Public routes (no auth)
      r.Get("/healthz", s.healthHandler.Healthz)
      r.Get("/readyz", s.healthHandler.Readyz)

      // Auth routes (public — no JWT required)
      r.Post("/v1/auth/magic-link", s.authHandler.SendMagicLink)
      r.Get("/v1/auth/callback/magic-link", s.authHandler.VerifyMagicLink)
      r.Get("/v1/auth/google", s.authHandler.GoogleRedirect)
      r.Get("/v1/auth/callback/google", s.authHandler.GoogleCallback)
      r.Get("/v1/auth/github", s.authHandler.GithubRedirect)
      r.Get("/v1/auth/callback/github", s.authHandler.GithubCallback)
      r.Get("/v1/auth/session", s.authHandler.GetSession)
      r.Post("/v1/auth/signout", s.authHandler.SignOut)

      // Authenticated routes
      r.Group(func(r chi.Router) {
          r.Use(middleware.AuthMiddleware(s.cfg.JWTSecret))
          r.Use(middleware.OnboardingGate(s.userService))

          r.Get("/v1/users/me", s.userHandler.GetProfile)
          r.Put("/v1/users/me", s.userHandler.UpdateProfile)
          r.Post("/v1/users/me/onboarding", s.userHandler.CompleteOnboarding)
      })

      return r
  }
  ```

  **Key points:**
  - Health checks (`/healthz`, `/readyz`) are outside the auth group
  - Auth routes (`/v1/auth/*`) are public — they handle their own auth (cookies, tokens)
  - All `/v1/users/*` routes go through `AuthMiddleware` → `OnboardingGate`
  - `OnboardingGate` is separate from `AuthMiddleware` for cleaner composition

---

## Sub-Phase 2E: Frontend Auth Integration

**Goal**: Wire auth into the app shell. Build an auth context, protected route middleware, and API client. No NextAuth dependency.

### Steps

- [ ] **2E.1** — Create auth context + hook — `frontend/src/lib/auth-context.tsx`

  Replaces NextAuth's `SessionProvider` + `useSession`. Provides auth state to client components.

  ```typescript
  // frontend/src/lib/auth-context.tsx
  'use client';

  import { createContext, useContext, useEffect, useState, useCallback } from 'react';

  interface AuthUser {
    id: string;
    email: string;
  }

  interface AuthState {
    user: AuthUser | null;
    isAuthenticated: boolean;
    isLoading: boolean;
    onboarded: boolean;
    refresh: () => Promise<void>;
  }

  const AuthContext = createContext<AuthState>({
    user: null,
    isAuthenticated: false,
    isLoading: true,
    onboarded: false,
    refresh: async () => {},
  });

  const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

  export function AuthProvider({ children }: { children: React.ReactNode }) {
    const [user, setUser] = useState<AuthUser | null>(null);
    const [isLoading, setIsLoading] = useState(true);
    const [onboarded, setOnboarded] = useState(false);

    const refresh = useCallback(async () => {
      try {
        const res = await fetch(`${API_BASE}/v1/auth/session`, {
          credentials: 'include',
        });
        const data = await res.json();
        if (data.authenticated) {
          setUser(data.user);
          setOnboarded(data.onboarded);
        } else {
          setUser(null);
          setOnboarded(false);
        }
      } catch {
        setUser(null);
        setOnboarded(false);
      } finally {
        setIsLoading(false);
      }
    }, []);

    useEffect(() => { refresh(); }, [refresh]);

    return (
      <AuthContext.Provider value={{
        user,
        isAuthenticated: !!user,
        isLoading,
        onboarded,
        refresh,
      }}>
        {children}
      </AuthContext.Provider>
    );
  }

  export function useAuth() {
    return useContext(AuthContext);
  }
  ```

  **Key design points:**
  - `refresh()` calls `GET /v1/auth/session` (Go backend reads cookie, returns auth state)
  - Called once on mount — no polling
  - `refresh()` is exposed so components can re-fetch after onboarding completion
  - No JWT handling — the cookie is sent automatically via `credentials: 'include'`

  **Auth action helpers** — `frontend/src/lib/auth-actions.ts`:
  ```typescript
  const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

  export async function sendMagicLink(email: string): Promise<{ ok: boolean; error?: string }> {
    const res = await fetch(`${API_BASE}/v1/auth/magic-link`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email }),
      credentials: 'include',
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      return { ok: false, error: body?.error?.message || 'Failed to send email' };
    }
    return { ok: true };
  }

  export function signInWithGoogle() {
    window.location.href = `${API_BASE}/v1/auth/google`;
  }

  export function signInWithGitHub() {
    window.location.href = `${API_BASE}/v1/auth/github`;
  }

  export async function signOut(): Promise<void> {
    await fetch(`${API_BASE}/v1/auth/signout`, {
      method: 'POST',
      credentials: 'include',
    });
    window.location.href = '/';
  }
  ```

  **How much simpler this is vs NextAuth:** No `signIn('resend', {...})`, no `signIn('google', {...})`, no provider configuration, no session token management. Just fetch calls and redirects.

- [ ] **2E.2** — Update root layout — `frontend/src/app/layout.tsx`

  Wrap with `AuthProvider`:
  ```typescript
  // frontend/src/app/layout.tsx (modify existing file)
  import { AuthProvider } from '@/lib/auth-context';

  export default function RootLayout({ children }: { children: React.ReactNode }) {
    return (
      <html lang="en">
        <body>
          <AuthProvider>
            {children}
          </AuthProvider>
        </body>
      </html>
    );
  }
  ```

- [ ] **2E.3** — Create Next.js middleware — `frontend/src/middleware.ts`

  Runs on the Edge Runtime before every page request. Handles route protection and onboarding-aware redirects.

  **Important:** This middleware reads the JWT cookie and decodes the payload (base64) without validation. This is NOT a security measure — it's purely for UX redirects. Go validates the JWT on actual API calls.

  ```typescript
  // frontend/src/middleware.ts
  import { NextResponse } from 'next/server';
  import type { NextRequest } from 'next/server';

  const COOKIE_NAME = 'apply_session';
  const publicRoutes = new Set(['/', '/auth/signin', '/auth/verify']);

  function decodeJwtPayload(token: string): Record<string, unknown> | null {
    try {
      const [, payload] = token.split('.');
      return JSON.parse(atob(payload));
    } catch {
      return null;
    }
  }

  export function middleware(request: NextRequest) {
    const { pathname } = request.nextUrl;
    const token = request.cookies.get(COOKIE_NAME)?.value;
    const claims = token ? decodeJwtPayload(token) : null;
    const isAuthenticated = !!claims?.sub;
    const onboarded = claims?.onboarded === true;

    // Unauthenticated user trying to access protected route → sign in
    if (!isAuthenticated && !publicRoutes.has(pathname)) {
      const signInUrl = new URL('/auth/signin', request.url);
      signInUrl.searchParams.set('callbackUrl', pathname);
      return NextResponse.redirect(signInUrl);
    }

    // Authenticated user on public auth pages → redirect based on onboarding
    if (isAuthenticated && publicRoutes.has(pathname)) {
      if (onboarded) {
        return NextResponse.redirect(new URL('/dashboard', request.url));
      } else {
        return NextResponse.redirect(new URL('/onboarding', request.url));
      }
    }

    // Authenticated but not onboarded → redirect to onboarding
    if (isAuthenticated && pathname.startsWith('/dashboard') && !onboarded) {
      return NextResponse.redirect(new URL('/onboarding', request.url));
    }

    return NextResponse.next();
  }

  export const config = {
    matcher: ['/((?!api|_next/static|_next/image|favicon.ico).*)'],
  };
  ```

  **Security note:** What if someone forges a JWT with `onboarded: true` to skip the redirect? They'd see the dashboard page, but every API call fails (Go validates the real JWT signature). Worst case: a broken page, not a security bypass.

  **Onboarding redirect strategy — three layers:**

  | Layer | Where | How | When |
  |-------|-------|-----|------|
  | 1. Frontend middleware | `middleware.ts` | Decodes JWT payload, reads `onboarded` | Before page renders — no flash |
  | 2. Go backend | Onboarding gate middleware | Checks DB `onboarded` flag, returns 403 | Authoritative server-side gate |
  | 3. Frontend API client | `api.ts` | On 403, redirects to `/onboarding` | Fallback for stale JWT |

- [ ] **2E.4** — Create API client — `frontend/src/lib/api.ts`

  ```typescript
  // frontend/src/lib/api.ts
  const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

  export class ApiError extends Error {
    constructor(
      public status: number,
      public code: string,
      message: string,
    ) {
      super(message);
      this.name = 'ApiError';
    }
  }

  async function apiFetch<T>(path: string, options: RequestInit = {}): Promise<T> {
    const response = await fetch(`${API_BASE}${path}`, {
      ...options,
      credentials: 'include',  // Browser sends cookie automatically
      headers: {
        'Content-Type': 'application/json',
        ...((options.headers as Record<string, string>) || {}),
      },
    });

    if (!response.ok) {
      const body = await response.json().catch(() => ({}));
      const error = new ApiError(
        response.status,
        body?.error?.code || 'unknown',
        body?.error?.message || response.statusText,
      );

      // Handle onboarding gate: redirect on 403
      if (response.status === 403 && body?.error?.code === 'forbidden') {
        if (typeof window !== 'undefined') {
          window.location.href = '/onboarding';
        }
      }

      // Handle auth expiry: redirect on 401
      if (response.status === 401) {
        if (typeof window !== 'undefined') {
          window.location.href = '/auth/signin';
        }
      }

      throw error;
    }

    return response.json();
  }

  // Typed API methods
  export const api = {
    getProfile: () => apiFetch<User>('/v1/users/me'),
    updateProfile: (data: UpdateProfileRequest) =>
      apiFetch<User>('/v1/users/me', { method: 'PUT', body: JSON.stringify(data) }),
    completeOnboarding: () =>
      apiFetch<{ message: string }>('/v1/users/me/onboarding', { method: 'POST' }),
  };
  ```

  **Key simplification vs old plan:** No manual `Authorization: Bearer` header injection. Just `credentials: 'include'` — the browser sends the cookie automatically. Zero token management in frontend code.

- [ ] **2E.5** — Create placeholder dashboard page — `frontend/src/app/dashboard/page.tsx`

  ```typescript
  'use client';

  import { useAuth } from '@/lib/auth-context';
  import { signOut } from '@/lib/auth-actions';

  export default function DashboardPage() {
    const { user } = useAuth();

    return (
      <div className="p-8">
        <h1 className="text-2xl font-bold">Dashboard</h1>
        <p className="mt-2 text-muted-foreground">
          Signed in as {user?.email}
        </p>
        <button
          onClick={() => signOut()}
          className="mt-4 rounded bg-red-500 px-4 py-2 text-white hover:bg-red-600"
        >
          Sign Out
        </button>
      </div>
    );
  }
  ```

  **Placeholder** — replaced in Phase 6 with the real dashboard (S10).

- [ ] **2E.6** — Create placeholder onboarding page — `frontend/src/app/onboarding/page.tsx`

  ```typescript
  'use client';

  import { useAuth } from '@/lib/auth-context';

  export default function OnboardingPage() {
    const { user } = useAuth();

    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-2xl font-bold">Welcome to Apply!</h1>
          <p className="mt-2 text-muted-foreground">
            Onboarding flow coming in Phase 3.
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Signed in as {user?.email}
          </p>
        </div>
      </div>
    );
  }
  ```

  **Important for Phase 3:** After completing onboarding (`POST /v1/users/me/onboarding`), the frontend must call `refresh()` from the `useAuth()` hook to re-fetch session state. The Go backend will return the updated `onboarded: true` from the session endpoint. The JWT cookie also needs to be re-minted — the `CompleteOnboarding` handler should set a fresh cookie with `onboarded: true`.

- [ ] **2E.7** — Update env files

  **`frontend/.env.example`:**
  ```env
  NEXT_PUBLIC_API_URL=http://localhost:8080

  # OAuth buttons (set to "true" to show)
  NEXT_PUBLIC_AUTH_GOOGLE_ENABLED=
  NEXT_PUBLIC_AUTH_GITHUB_ENABLED=
  ```

  **Root `.env.example`** — update:
  ```env
  # === Backend ===
  # ... (existing server, db, redis, r2 vars) ...

  # Auth
  JWT_SECRET=dev-jwt-secret-change-in-production
  RESEND_API_KEY=re_dev_xxxx
  EMAIL_ENCRYPTION_KEY=0000000000000000000000000000000000000000000000000000000000000000

  # OAuth — Google (optional for local dev)
  GOOGLE_CLIENT_ID=
  GOOGLE_CLIENT_SECRET=

  # OAuth — GitHub (optional for local dev)
  GITHUB_CLIENT_ID=
  GITHUB_CLIENT_SECRET=

  # === Frontend ===
  NEXT_PUBLIC_API_URL=http://localhost:8080
  NEXT_PUBLIC_AUTH_GOOGLE_ENABLED=
  NEXT_PUBLIC_AUTH_GITHUB_ENABLED=
  ```

  **Remove** from root `.env.example`:
  ```env
  # DELETE: NEXTAUTH_URL=http://localhost:3000
  # DELETE: NEXTAUTH_SECRET=dev-nextauth-secret-change-in-production
  ```

  **Update `backend/.env`:**
  - Remove `NEXTAUTH_URL`
  - Add `RESEND_API_KEY=re_dev_xxxx`
  - Add `EMAIL_ENCRYPTION_KEY=` (64-char hex — generate with `openssl rand -hex 32`)

---

## Sub-Phase 2F: Audit Logging for Auth Events

**Goal**: Log auth-related events to the `audit_log` table for security observability and GDPR compliance.

### Steps

- [ ] **2F.1** — Create `backend/internal/store/postgres/audit_store.go` (AuditStore)

  ```go
  type AuditStore interface {
      Log(ctx context.Context, entry AuditEntry) error
  }

  type AuditEntry struct {
      UserID     string            // May be empty for failed auth attempts
      Action     string            // e.g., "auth.login", "auth.login_failed", "user.onboarding_complete"
      EntityType string            // e.g., "user", "session"
      EntityID   string            // e.g., user ID
      Metadata   map[string]string // Additional context (provider, IP hash, etc.)
      IPAddress  string            // SHA-256 hashed for GDPR
  }
  ```

  **SQL:**
  ```sql
  INSERT INTO audit_log (id, user_id, action, entity_type, entity_id, metadata, ip_address, created_at)
  VALUES ($1, $2, $3, $4, $5, $6, $7, NOW());
  ```

  The `audit_log` table already exists from Phase 1 migration. No new migration needed.

- [ ] **2F.2** — Add audit logging to auth handlers

  Auth handlers log **auth events** — not middleware:
  - **Successful login** (magic link or OAuth): `action: "auth.login"`, `metadata: { "provider": "magic_link" | "google" | "github" }`
  - **Failed magic link** (invalid/expired token): `action: "auth.login_failed"`, `metadata: { "reason": "invalid_token" | "expired" }`
  - **Signout**: `action: "auth.signout"`

  These fire inside the auth handlers (`VerifyMagicLink`, `GoogleCallback`, `GithubCallback`, `SignOut`) — the natural place since that's where auth events happen.

  **Note:** Audit logging should be **fire-and-forget** — don't fail the request if audit insert fails. Log the failure with slog and continue.

- [ ] **2F.3** — Add audit logging to user handlers

  Log events in user handlers:
  - **Onboarding complete**: `action: "user.onboarding_complete"` in `CompleteOnboarding` handler
  - **Profile update**: `action: "user.profile_update"` in `UpdateProfile` handler

  These fire after successful operations.

- [ ] **2F.4** — Add audit logging to auth middleware (denied requests only)

  The auth middleware logs **denial events only**:
  - **Auth denied** (invalid/expired token): `action: "auth.request_denied"`, `metadata: { "reason": "invalid_token" | "expired" | "missing" }`
  - **Onboarding gate block**: `action: "auth.onboarding_gate_denied"`, `metadata: { "blocked_path": "..." }`

---

## Sub-Phase 2G: Testing & Verification

**Goal**: Comprehensive tests for the auth flow — backend middleware, auth handlers, user store, user service, email encryption, and frontend auth pages.

### Steps

- [ ] **2G.1** — Write email encryption unit tests — `backend/internal/crypto/email_test.go`

  Test cases:
  | Test | Description |
  |------|-------------|
  | Encrypt then decrypt | Roundtrip: encrypt email → decrypt → matches original |
  | Different nonces | Encrypting same email twice produces different ciphertext |
  | Hash deterministic | Hashing same email twice produces same hash |
  | Hash different emails | Different emails produce different hashes |
  | Invalid key | Bad encryption key → error on construction |
  | Tampered ciphertext | Modified ciphertext → decrypt fails |
  | Email normalization | `User@Example.COM` normalizes to `user@example.com` |

- [ ] **2G.2** — Write JWT + cookie unit tests — `backend/internal/auth/token_test.go`

  Test cases:
  | Test | Description |
  |------|-------------|
  | MintToken roundtrip | Mint → Parse → claims match |
  | Expired token | Token with past expiry → parse fails |
  | Tampered token | Modified payload → parse fails |
  | Wrong secret | Parse with different secret → fails |
  | Empty claims | Missing sub or email → parse fails |
  | SetSessionCookie | Verify cookie attributes (HttpOnly, SameSite, etc.) |
  | ClearSessionCookie | Verify Max-Age=0 |

- [ ] **2G.3** — Write auth middleware unit tests — `backend/internal/middleware/auth_test.go`

  Test cases:
  | Test | Input | Expected |
  |------|-------|----------|
  | Missing cookie | No `apply_session` cookie | 401 `unauthorized` |
  | Invalid cookie | `apply_session=invalid` | 401 `unauthorized` |
  | Expired token | Valid JWT but `exp` in past | 401 `unauthorized` |
  | Valid token | Valid JWT in cookie | 200, user_id in context |
  | Onboarding gate: allowed route | Non-onboarded + `GET /v1/users/me` | 200 (passes through) |
  | Onboarding gate: blocked route | Non-onboarded + `GET /v1/jobs` | 403 `forbidden` |
  | Onboarding gate: onboarded | Onboarded + `GET /v1/jobs` | 200 (passes through) |

  **Implementation:**
  - Create test JWTs using `golang-jwt/jwt/v5` with a known test secret
  - Mock `OnboardingChecker` interface (simple in-memory map)
  - Use `httptest.NewRecorder` + `httptest.NewRequest`
  - Set cookie on test request with `req.AddCookie()`
  - No database needed

- [ ] **2G.4** — Write auth handler unit tests — `backend/internal/handler/auth_test.go`

  Test cases:
  | Test | Description |
  |------|-------------|
  | SendMagicLink: valid email | Returns 200, token stored, email sent |
  | SendMagicLink: invalid email | Returns 400 validation error |
  | SendMagicLink: invalidates old | Old tokens deleted for same email |
  | VerifyMagicLink: valid token | Cookie set, redirect to frontend |
  | VerifyMagicLink: expired token | Redirect to signin with error |
  | VerifyMagicLink: invalid token | Redirect to signin with error |
  | VerifyMagicLink: new user | User JIT-created, redirect to /onboarding |
  | VerifyMagicLink: returning user | Existing user, redirect to /dashboard |
  | GetSession: valid cookie | Returns authenticated: true with user data |
  | GetSession: no cookie | Returns authenticated: false |
  | GetSession: expired cookie | Returns authenticated: false, clears cookie |
  | SignOut | Cookie cleared, returns 200 |

  **Implementation:** Mock stores and services. Use `httptest.NewRecorder`. Verify Set-Cookie headers and redirect URLs.

- [ ] **2G.5** — Write user store integration tests — `backend/internal/store/postgres/user_store_test.go`

  Test cases:
  | Test | Description |
  |------|-------------|
  | Create user | Insert new user with encrypted email, verify all fields |
  | Create duplicate ID | Insert same ID twice → no error (ON CONFLICT) |
  | FindByID found | Create then find by ID → returns user |
  | FindByID not found | Find non-existent ID → `errs.ErrNotFound` |
  | FindByEmailHash found | Create then find by email hash → returns user |
  | FindByEmailHash not found | Find non-existent hash → `errs.ErrNotFound` |
  | FindOrCreate new | Non-existent user → created and returned |
  | FindOrCreate existing | Existing user → returned without modification |
  | Update user | Update name, region, skills → verify changes persisted |
  | SetOnboarded | Set onboarded flag → verify `onboarded = true` |
  | Delete user | Delete user → FindByID returns not found |

  **Implementation:**
  - `testcontainers-go` for ephemeral Postgres (same pattern as Phase 1's `postgres_test.go`)
  - Run migrations (updated 001) before tests
  - Fresh user per test (unique ID)
  - Guard with `testing.Short()`

- [ ] **2G.6** — Write token store + OAuth store integration tests

  Token store tests:
  | Test | Description |
  |------|-------------|
  | Create + FindAndDelete | Roundtrip: create token, consume it |
  | FindAndDelete expired | Expired token → not found |
  | FindAndDelete non-existent | Unknown token → not found |
  | FindAndDelete idempotent | Second call → not found (consumed) |
  | DeleteByEmail | Old tokens deleted when email resends |

  OAuth store tests:
  | Test | Description |
  |------|-------------|
  | LinkAccount + FindUserByProvider | Link, then find by provider |
  | FindUserByProvider not found | Unknown provider → not found |
  | LinkAccount idempotent | Double-link → no error (ON CONFLICT) |

- [ ] **2G.7** — Write user service unit tests — `backend/internal/service/user_service_test.go`

  Test cases:
  | Test | Description |
  |------|-------------|
  | GetProfile success | Returns user with decrypted email |
  | GetProfile not found | Store returns error → service returns error |
  | UpdateProfile success | Calls store update, returns updated user |
  | CompleteOnboarding success | Sets onboarded flag |
  | CompleteOnboarding idempotent | Already onboarded → no error |
  | FindOrCreate encrypts email | Verifies email is encrypted before store call |
  | DeleteUser success | Calls store delete |

  **Implementation:** Mock `UserStore` interface, real `EmailEncryptor` with test key.

- [ ] **2G.8** — Write frontend auth component tests

  **Sign-in page tests:**
  | Test | Description |
  |------|-------------|
  | Renders form | Email input, submit button, OAuth buttons visible |
  | Email validation | Invalid email → error message |
  | Submit calls API | Valid email → fetch to `/v1/auth/magic-link` |
  | Loading state | Submit button disabled + spinner during submission |
  | OAuth buttons | Conditional rendering based on env vars |

  **Verify page tests:**
  | Test | Description |
  |------|-------------|
  | Shows email | Displays email from URL param |
  | Resend cooldown | Button disabled for 60 seconds after click |
  | Back link | "Use Different Email" links to `/auth/signin` |

  **Auth context tests:**
  | Test | Description |
  |------|-------------|
  | Loads session on mount | Fetches `/v1/auth/session`, sets user |
  | Handles unauthenticated | Returns null user when no session |
  | Refresh updates state | Calling `refresh()` re-fetches session |

  **Implementation:**
  - Vitest + React Testing Library (already set up in Phase 1)
  - Mock `fetch` for API calls
  - Mock `next/navigation` (`useRouter`, `useSearchParams`)

- [ ] **2G.9** — End-to-end verification (manual)

  1. **Magic link flow:**
     - `make dev` → visit `http://localhost:3000`
     - Landing page → "Get Started" → Sign-in page
     - Enter email → "Send Magic Link" → Verify page shows email
     - Check Resend dashboard for magic link URL
     - Click magic link → browser hits Go callback → cookie set → redirected to onboarding (new user)
     - `GET /v1/auth/session` returns `{ authenticated: true, onboarded: false }`

  2. **OAuth flow** (requires Google/GitHub app credentials):
     - Sign-in page → "Continue with Google" → complete OAuth
     - → Cookie set, redirected correctly

  3. **Backend auth middleware:**
     - No cookie: `curl http://localhost:8080/v1/users/me` → 401
     - Valid cookie: `curl --cookie "apply_session=<jwt>" http://localhost:8080/v1/users/me` → 200
     - Non-onboarded + blocked route: → 403

  4. **Sign out:**
     - Click "Sign Out" → cookie cleared → landing page
     - Cannot access `/dashboard` without re-authenticating

  5. **Redirect logic:**
     - Authenticated → `/` → redirected to `/dashboard`
     - Authenticated → `/auth/signin` → redirected to `/dashboard`
     - Unauthenticated → `/dashboard` → redirected to `/auth/signin`
     - New user (not onboarded) → dashboard attempt → redirected to `/onboarding`

---

## Business Rules Verification Checklist

| ID | Rule | Implemented in | Verified by |
|----|------|---------------|-------------|
| AUTH-01 | Magic link expires after 10 minutes | 2D.3: Token store `expires_at` (10 min from creation) | 2G.4 + 2G.9: handler tests + manual test |
| AUTH-02 | First-time users redirected to onboarding | 2D.3: Magic link callback redirects based on `onboarded` flag | 2G.9: New user flow |
| AUTH-03 | Returning users redirected to dashboard | 2D.3: Magic link callback redirects based on `onboarded` flag | 2G.9: Returning user flow |
| AUTH-04 | Non-onboarded users restricted to onboarding endpoints | 2D.7: Onboarding gate middleware (exact match only) | 2G.3: Middleware tests |
| AUTH-05 | No password storage | Architecture: Only magic link + OAuth. No password field in schema. | Code review |
| AUTH-06 | Session managed by Go JWT in HttpOnly cookie | 2A.5 + 2D.6: Token helpers + auth middleware | 2G.2 + 2G.3: Unit tests |
| AUTH-07 | OAuth providers: Google, GitHub | 2D.4: OAuth handlers | 2G.9: OAuth flow test |

---

## File Inventory — What Phase 2 Creates

### New Backend Files

| File | Purpose |
|------|---------|
| `backend/internal/auth/token.go` | JWT minting/parsing + cookie helpers |
| `backend/internal/auth/token_test.go` | JWT + cookie unit tests |
| `backend/internal/crypto/email.go` | AES-256-GCM email encryption + HMAC-SHA256 hashing |
| `backend/internal/crypto/email_test.go` | Email encryption unit tests |
| `backend/internal/domain/user.go` | User domain model |
| `backend/internal/email/resend.go` | Resend email client for magic links |
| `backend/internal/handler/auth.go` | Auth handlers (magic link, OAuth, session, signout) |
| `backend/internal/handler/auth_test.go` | Auth handler unit tests |
| `backend/internal/handler/user.go` | User handlers (profile, onboarding) |
| `backend/internal/handler/user_test.go` | User handler unit tests |
| `backend/internal/handler/response.go` | Shared JSON response helpers |
| `backend/internal/middleware/auth.go` | JWT validation middleware (reads cookie) |
| `backend/internal/middleware/onboarding.go` | Onboarding gate middleware |
| `backend/internal/middleware/auth_test.go` | Auth + onboarding middleware tests |
| `backend/internal/service/user_service.go` | User business logic + email encryption |
| `backend/internal/service/user_service_test.go` | User service unit tests |
| `backend/internal/store/postgres/user_store.go` | User Postgres store (CRUD, FindOrCreate) |
| `backend/internal/store/postgres/user_store_test.go` | User store integration tests |
| `backend/internal/store/postgres/token_store.go` | Verification token store |
| `backend/internal/store/postgres/token_store_test.go` | Token store integration tests |
| `backend/internal/store/postgres/oauth_store.go` | OAuth account link store |
| `backend/internal/store/postgres/oauth_store_test.go` | OAuth store integration tests |
| `backend/internal/store/postgres/audit_store.go` | Audit log Postgres store |

### New Frontend Files

| File | Purpose |
|------|---------|
| `frontend/src/lib/auth-context.tsx` | Auth state context + `useAuth()` hook |
| `frontend/src/lib/auth-actions.ts` | Auth action helpers (signIn, signOut, OAuth redirects) |
| `frontend/src/lib/api.ts` | Typed API client with `credentials: 'include'` |
| `frontend/src/middleware.ts` | Next.js route protection middleware (reads cookie) |
| `frontend/src/app/api/auth/[...nextauth]/route.ts` | **NOT CREATED** (no NextAuth) |
| `frontend/src/app/auth/layout.tsx` | Shared layout for auth pages |
| `frontend/src/app/auth/signin/page.tsx` | Sign-in page (S02) |
| `frontend/src/app/auth/verify/page.tsx` | Verify email page (S03) |
| `frontend/src/app/dashboard/page.tsx` | Placeholder dashboard |
| `frontend/src/app/onboarding/page.tsx` | Placeholder onboarding |
| `frontend/src/components/landing/hero.tsx` | Landing page hero section |
| `frontend/src/components/landing/features.tsx` | Landing page feature cards |

### Modified Files

| File | Changes |
|------|---------|
| `backend/internal/store/postgres/migrations/001_initial.up.sql` | Add `email_hash` to users, add `verification_tokens` + `oauth_accounts` tables |
| `backend/internal/store/postgres/migrations/001_initial.down.sql` | Add drops for new tables |
| `backend/internal/config/config.go` | Remove `NextAuthURL`, add OAuth vars, require `ResendAPIKey` + `EmailEncryptionKey` |
| `backend/internal/errs/errors.go` | Add `ErrUnauthorized` |
| `backend/cmd/server/main.go` | Wire encryptor → stores → services → handlers |
| `backend/internal/server/server.go` | Register auth routes (public) + authenticated route group |
| `backend/.env` | Remove `NEXTAUTH_URL`, add `RESEND_API_KEY`, `EMAIL_ENCRYPTION_KEY`, OAuth vars |
| `frontend/src/app/page.tsx` | Replace Phase 1 placeholder with Landing Page (S01) |
| `frontend/src/app/layout.tsx` | Wrap with `AuthProvider` |
| `frontend/.env.example` | Remove NextAuth vars, add `NEXT_PUBLIC_AUTH_*_ENABLED` |
| `.env.example` | Remove NextAuth vars, add auth vars |

### Deleted/Not Created (vs old plan)

| File (from old plan) | Reason |
|------|--------|
| ~~`frontend/src/lib/auth.config.ts`~~ | No NextAuth — no edge-safe config split needed |
| ~~`frontend/src/lib/auth.ts`~~ | No NextAuth — Go handles auth |
| ~~`frontend/src/lib/auth-adapter.ts`~~ | No NextAuth — no adapter needed |
| ~~`frontend/src/types/auth.ts`~~ | No NextAuth — no type extensions needed |
| ~~`frontend/src/components/providers.tsx`~~ | No SessionProvider — our AuthProvider lives in `auth-context.tsx` |
| ~~`frontend/src/app/api/auth/[...nextauth]/route.ts`~~ | No NextAuth API route |
| ~~`migrations/002_nextauth_adapter.up.sql`~~ | No nextauth_* tables — auth tables added directly to `001_initial.up.sql` |
| ~~`migrations/003_users_email_hash.up.sql`~~ | email_hash added directly to `001_initial.up.sql` |

---

## Design Docs to Update

The following docs reference NextAuth.js and should be updated for consistency after Phase 2 implementation:

| Doc | What to Change |
|-----|---------------|
| `docs/03-tech_design/backend/api.md` | Auth endpoints (replace NextAuth session exchange with Go auth endpoints), JWT middleware reads cookie not Bearer header |
| `docs/03-tech_design/backend/architecture.md` | Middleware stack description (auth reads cookie, not header) |
| `docs/03-tech_design/frontend/architecture.md` | Remove NextAuth config section, update API client (credentials: include), update auth context |
| `docs/03-tech_design/overview.md` | Auth flow sequence diagram (Go issues token, single cookie) |
| `docs/02-product_spec/06-business-rules-and-constraints.md` | AUTH-06: change "NextAuth.js v5" to "Go backend JWT in HttpOnly cookie" |

---

## Acceptance Criteria

Phase 2 is complete when ALL of the following are true:

1. **Magic link sign-in works**: Enter email → receive magic link → click link → cookie set → authenticated
2. **OAuth sign-in works**: Click Google/GitHub → complete OAuth → cookie set → authenticated
3. **JWT validation works**: Go backend validates HS256 JWT from cookie on every authenticated request
4. **JIT provisioning works**: First auth creates user row with encrypted email
5. **Onboarding gate works**: Non-onboarded users get 403 on non-allowlisted routes
6. **Redirect logic works**: Auth pages redirect authenticated users; protected pages redirect unauthenticated users; non-onboarded users land on onboarding
7. **Sign out works**: Cookie cleared, user redirected to landing page
8. **Landing page (S01) matches spec**: Nav, hero, features, CTAs all present
9. **Sign-in page (S02) matches spec**: Email input, OAuth buttons, loading states
10. **Verify page (S03) matches spec**: Email display, resend action, back link
11. **Email encryption works**: Emails stored as ciphertext, lookups via HMAC hash
12. **Audit logging works**: Auth events logged to `audit_log` table
13. **All backend tests pass**: Crypto, auth, middleware, store, service, handler tests
14. **All frontend tests pass**: Component tests for auth pages, auth context tests
15. **CI passes**: Both backend and frontend CI workflows green
16. **No regressions**: Health checks, existing middleware stack still work
