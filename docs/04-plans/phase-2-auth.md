# Phase 2: Authentication & Session Management — Implementation Plan

**Status**: Not Started
**Last Updated**: 2026-03-07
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
> - Frontend architecture: `docs/03-tech_design/frontend/architecture.md` (NextAuth config, protected routes, API client)
> - System overview: `docs/03-tech_design/overview.md` (auth flow sequence diagram)
> - Business rules: `docs/02-product_spec/06-business-rules-and-constraints.md` (AUTH-01 through AUTH-07)
> - Phase 1 plan: `docs/04-plans/phase-1-foundation.md` (what was already built)
>
> **Key tech decisions already made:**
> - **Auth framework**: NextAuth.js v5 on frontend — handles magic link + OAuth, issues JWTs
> - **Token architecture (two-token design)**:
>   - **Session token**: NextAuth JWE-encrypted cookie (browser ↔ Next.js). Not readable by Go.
>   - **Backend access token**: Separate HS256 JWT minted by Next.js, sent as `Authorization: Bearer <token>` to Go. Contains `sub`, `email`, `iat`, `exp`. Go validates this.
>   - Shared signing secret: `NEXTAUTH_SECRET` (frontend) = `JWT_SECRET` (backend)
> - **JWT lifetime**: 24 hours. NextAuth handles refresh transparently via session callback.
> - **Magic link delivery**: Resend (email provider). Links expire in 10 minutes (AUTH-01).
> - **OAuth providers**: Google + GitHub (both optional, magic link is primary)
> - **NextAuth database adapter**: Required for magic link verification tokens and stable user identity. Uses a **custom adapter** (`frontend/src/lib/auth-adapter.ts`) that maps to `nextauth_*` prefixed Postgres tables, keeping NextAuth storage cleanly separated from our domain `users` table.
> - **User provisioning**: JIT (Just-In-Time) — user row created in Go backend on first authenticated API call. NextAuth adapter stores minimal identity data; Go backend's `users` table is the source of truth.
> - **Email encryption**: AES-256-GCM at application level. HMAC-SHA256 `email_hash` column for deterministic lookups.
> - **Onboarding gate**: Non-onboarded users restricted to onboarding endpoints only (enforced in Go auth middleware + frontend redirect)
>
> **What Phase 1 already built:**
> - Monorepo (`backend/` + `frontend/`), CI/CD (GitHub Actions), Docker Compose
> - Postgres pool + migrations (`001_initial.up.sql` has `users` table with all columns)
> - Redis client, R2 storage client
> - Health checks (`/healthz`, `/readyz`), middleware stack (recovery, request-id, logger, timeout, body-limit, sec-headers, CORS)
> - Config loader (already reads `JWT_SECRET`, `NEXTAUTH_URL`, `EMAIL_ENCRYPTION_KEY`, `RESEND_API_KEY`)
> - Error types (`errs.ErrNotFound`, `errs.ErrValidation`, `errs.ErrForbidden`, etc.)
>
> **Deliverable**: Users can sign up via magic link or Google/GitHub OAuth and reach the authenticated app shell. New users (no profile) are redirected to onboarding. Returning users (profile complete) are redirected to dashboard. Non-onboarded users are restricted to onboarding endpoints.

---

## Token Architecture — Two-Token Design

This section explains the critical design decision that drives the entire auth implementation.

### Problem

NextAuth.js v5 encrypts its session cookie using JWE (JSON Web Encryption). The Go backend **cannot** decode this cookie — it doesn't have the JWE decryption logic. We need a separate token for Go API calls.

### Solution: Two Tokens

```
Browser ←→ Next.js:  NextAuth session cookie (JWE-encrypted, HTTP-only)
                      Managed entirely by NextAuth. Go never sees this.

Next.js → Go API:    Backend access token (HS256-signed JWT, standard format)
                      Minted in NextAuth JWT callback. Go validates this.
```

### Access Token Format

```json
{
  "iss": "apply-frontend",         // Issuer — identifies token origin
  "aud": "apply-backend",          // Audience — identifies intended consumer
  "sub": "a1b2c3d4e5f6...",       // User ID (from NextAuth adapter, stable across sessions)
  "email": "user@example.com",     // User email
  "iat": 1708905600,               // Issued at (Unix timestamp)
  "exp": 1709078400                // Expires at (24h after iat)
}
```

- **Signing**: HS256 with shared secret (`NEXTAUTH_SECRET` = `JWT_SECRET`)
- **Where minted**: NextAuth `jwt` callback, stored as `token.accessToken`
- **Where exposed**: NextAuth `session` callback, as `session.accessToken`
- **Where used**: API client reads from session, sends as `Authorization: Bearer <token>`
- **Where validated**: Go auth middleware — validates signature, enforces `iss`, `aud`, `sub`, `email`, `exp`

### Why Not a Single Token?

| Approach | Pros | Cons |
|----------|------|------|
| NextAuth JWE cookie only | Simple | Go can't read it. Need BFF proxy for every API call. |
| Custom JWT encode in NextAuth | Go can read session directly | Breaks NextAuth's security model. Session data exposed. |
| **Two tokens (chosen)** | **Clean separation. Standard JWT for Go. NextAuth untouched.** | **Slightly more code in JWT callback.** |

---

## Environment Variables — Master Reference

> All auth-related env vars across both layers, with clear ownership.

| Variable | Layer | Required | Description |
|----------|-------|----------|-------------|
| `NEXTAUTH_URL` | Frontend | Yes | NextAuth canonical URL (`http://localhost:3000` in dev) |
| `NEXTAUTH_SECRET` | Frontend | Yes | Shared signing secret (same value as `JWT_SECRET`) |
| `AUTH_RESEND_KEY` | Frontend | Yes | Resend API key for magic link emails |
| `AUTH_EMAIL_FROM` | Frontend | No | Sender email address (default: `Apply <noreply@yourdomain.com>`) |
| `AUTH_GOOGLE_ID` | Frontend | No | Google OAuth client ID (optional for dev) |
| `AUTH_GOOGLE_SECRET` | Frontend | No | Google OAuth client secret |
| `AUTH_GITHUB_ID` | Frontend | No | GitHub OAuth client ID (optional for dev) |
| `AUTH_GITHUB_SECRET` | Frontend | No | GitHub OAuth client secret |
| `DATABASE_URL` | Both | Yes | Postgres connection string (NextAuth adapter + Go backend) |
| `JWT_SECRET` | Backend | Yes | Shared signing secret (same value as `NEXTAUTH_SECRET`) |
| `EMAIL_ENCRYPTION_KEY` | Backend | Yes | AES-256 key for email encryption (32 bytes, hex-encoded) |
| `FRONTEND_URL` | Backend | Yes | CORS origin (`http://localhost:3000` in dev) |

**Critical**: `NEXTAUTH_SECRET` and `JWT_SECRET` **must be the same value**. This is what enables Go to validate tokens minted by NextAuth.

---

## Phase Overview

```mermaid
flowchart LR
    subgraph "Phase 2A"
        A1[Custom Adapter]
        A2[Edge Config]
        A3[Full Config + Providers]
        A4[Migration]
    end
    subgraph "Phase 2B"
        B1[Landing Page S01]
        B2[Sign-In Page S02]
        B3[Verify Email Page S03]
    end
    subgraph "Phase 2C"
        C1[Email Encryption]
        C2[User Store]
        C3[User Service]
        C4[User Handlers]
    end
    subgraph "Phase 2D"
        D1[JWT Middleware]
        D2[Onboarding Gate]
        D3[Route Wiring]
    end
    subgraph "Phase 2E"
        E1[Providers Wrapper]
        E2[Auth Middleware]
        E3[API Client]
        E4[Placeholders]
    end
    subgraph "Phase 2F"
        F1[Audit Logging]
    end
    subgraph "Phase 2G"
        G1[Backend Tests]
        G2[Frontend Tests]
        G3[E2E Verification]
    end

    A1 --> A3
    A2 --> A3
    A4 --> C2
    A3 --> B2
    B1 --> B2 --> B3
    C1 --> C2 --> C3 --> C4
    A2 --> D1 --> D2 --> D3
    C4 --> D3
    A2 --> E2
    E1 --> E2 --> E3 --> E4
    D3 --> F1
    F1 --> G1
    E4 --> G2
    G1 & G2 --> G3
```

---

## Sub-Phase 2A: NextAuth.js v5 Setup

**Goal**: Configure NextAuth.js with magic link (Resend) and OAuth (Google, GitHub) providers. Set up the database adapter for verification tokens and stable identity. Mint backend access tokens for Go API calls.

### Steps

- [ ] **2A.1** — Install NextAuth.js v5 and dependencies
  ```bash
  cd frontend
  npm install next-auth@beta
  npm install resend                       # Magic link email delivery
  npm install @neondatabase/serverless     # Neon serverless Postgres driver
  npm install zod                          # Schema validation (for email input)
  npm install jose                         # JWT signing for backend access token
  ```

  **Package purposes:**
  - `next-auth@beta` — NextAuth.js v5 (Auth.js). The `beta` tag is the current recommended version.
  - `@neondatabase/serverless` — Neon's serverless Postgres driver. Works in Next.js Edge Runtime and Node.js. Used by our custom NextAuth adapter.
  - `jose` — Standard JWT library for creating the backend access token (HS256 signing). NextAuth doesn't expose its internal JWT in a format Go can read, so we mint our own.
  - `zod` — Schema validation for email input on sign-in form.

  **Why no `@auth/pg-adapter`?** The default adapter uses table names that conflict with our domain `users` table. Instead, we write a custom adapter (~100 lines) that maps to `nextauth_*` prefixed tables. This keeps NextAuth storage cleanly separated from our domain data.

- [ ] **2A.2** — Create NextAuth adapter migration — `backend/internal/store/postgres/migrations/002_nextauth_adapter.up.sql`

  NextAuth's `@auth/pg-adapter` expects specific tables. These are **separate from our `users` table** — they are NextAuth's internal storage for identity and verification tokens.

  ```sql
  -- 002_nextauth_adapter.up.sql
  -- NextAuth.js adapter tables for magic link tokens and OAuth accounts.
  -- These are NextAuth's internal tables — our app's users table remains the source of truth.

  CREATE TABLE IF NOT EXISTS nextauth_users (
      id            TEXT PRIMARY KEY DEFAULT gen_random_uuid()::TEXT,
      name          TEXT,
      email         TEXT UNIQUE,
      "emailVerified" TIMESTAMPTZ,
      image         TEXT
  );

  CREATE TABLE IF NOT EXISTS nextauth_accounts (
      id                  TEXT PRIMARY KEY DEFAULT gen_random_uuid()::TEXT,
      "userId"            TEXT NOT NULL REFERENCES nextauth_users(id) ON DELETE CASCADE,
      type                TEXT NOT NULL,
      provider            TEXT NOT NULL,
      "providerAccountId" TEXT NOT NULL,
      refresh_token       TEXT,
      access_token        TEXT,
      expires_at          INTEGER,
      token_type          TEXT,
      scope               TEXT,
      id_token            TEXT,
      session_state       TEXT,
      UNIQUE(provider, "providerAccountId")
  );

  CREATE TABLE IF NOT EXISTS nextauth_verification_tokens (
      identifier TEXT NOT NULL,
      token      TEXT NOT NULL UNIQUE,
      expires    TIMESTAMPTZ NOT NULL
  );
  CREATE UNIQUE INDEX IF NOT EXISTS idx_nextauth_vt_id_token
      ON nextauth_verification_tokens(identifier, token);
  ```

  **`002_nextauth_adapter.down.sql`:**
  ```sql
  DROP TABLE IF EXISTS nextauth_verification_tokens;
  DROP TABLE IF EXISTS nextauth_accounts;
  DROP TABLE IF EXISTS nextauth_users;
  ```

  **Design notes:**
  - Table names prefixed with `nextauth_` to distinguish from our app's `users` table.
  - `@auth/pg-adapter` can be configured with custom table names (see 2A.3).
  - `nextauth_users` stores minimal identity (email, name). Our `users` table is the full profile.
  - `nextauth_verification_tokens` stores magic link tokens with expiry. NextAuth creates/deletes these automatically.
  - `nextauth_accounts` links OAuth provider accounts (Google, GitHub) to NextAuth users. Enables "Sign in with Google" to find the same user as "Sign in with email".
  - No `sessions` table — we use JWT strategy, not database sessions.

- [ ] **2A.3** — Create custom NextAuth adapter — `frontend/src/lib/auth-adapter.ts`

  We write a custom adapter instead of using `@auth/pg-adapter` because the default adapter uses table names (`users`, `accounts`) that conflict with our domain tables. Our adapter maps to `nextauth_*` prefixed tables.

  ```typescript
  // frontend/src/lib/auth-adapter.ts
  import type { Adapter, AdapterUser, AdapterAccount, VerificationToken } from 'next-auth/adapters';
  import { Pool } from '@neondatabase/serverless';

  export function NextAuthPgAdapter(pool: Pool): Adapter {
    return {
      async createUser(user: Omit<AdapterUser, 'id'>): Promise<AdapterUser> {
        const { rows } = await pool.query(
          `INSERT INTO nextauth_users (name, email, "emailVerified", image)
           VALUES ($1, $2, $3, $4)
           RETURNING id, name, email, "emailVerified", image`,
          [user.name, user.email, user.emailVerified, user.image],
        );
        return rows[0] as AdapterUser;
      },

      async getUser(id: string): Promise<AdapterUser | null> {
        const { rows } = await pool.query(
          'SELECT * FROM nextauth_users WHERE id = $1',
          [id],
        );
        return (rows[0] as AdapterUser) ?? null;
      },

      async getUserByEmail(email: string): Promise<AdapterUser | null> {
        const { rows } = await pool.query(
          'SELECT * FROM nextauth_users WHERE email = $1',
          [email],
        );
        return (rows[0] as AdapterUser) ?? null;
      },

      async getUserByAccount({ providerAccountId, provider }): Promise<AdapterUser | null> {
        const { rows } = await pool.query(
          `SELECT u.* FROM nextauth_users u
           JOIN nextauth_accounts a ON a."userId" = u.id
           WHERE a.provider = $1 AND a."providerAccountId" = $2`,
          [provider, providerAccountId],
        );
        return (rows[0] as AdapterUser) ?? null;
      },

      async updateUser(user: Partial<AdapterUser> & Pick<AdapterUser, 'id'>): Promise<AdapterUser> {
        const { rows } = await pool.query(
          `UPDATE nextauth_users SET name = COALESCE($2, name),
           email = COALESCE($3, email), "emailVerified" = COALESCE($4, "emailVerified"),
           image = COALESCE($5, image) WHERE id = $1
           RETURNING id, name, email, "emailVerified", image`,
          [user.id, user.name, user.email, user.emailVerified, user.image],
        );
        return rows[0] as AdapterUser;
      },

      async deleteUser(userId: string): Promise<void> {
        await pool.query('DELETE FROM nextauth_users WHERE id = $1', [userId]);
      },

      async linkAccount(account: AdapterAccount): Promise<void> {
        await pool.query(
          `INSERT INTO nextauth_accounts
           (id, "userId", type, provider, "providerAccountId", refresh_token,
            access_token, expires_at, token_type, scope, id_token, session_state)
           VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
          [account.userId, account.type, account.provider, account.providerAccountId,
           account.refresh_token, account.access_token, account.expires_at,
           account.token_type, account.scope, account.id_token, account.session_state],
        );
      },

      async unlinkAccount({ providerAccountId, provider }): Promise<void> {
        await pool.query(
          'DELETE FROM nextauth_accounts WHERE provider = $1 AND "providerAccountId" = $2',
          [provider, providerAccountId],
        );
      },

      async createVerificationToken(token: VerificationToken): Promise<VerificationToken> {
        const { rows } = await pool.query(
          `INSERT INTO nextauth_verification_tokens (identifier, token, expires)
           VALUES ($1, $2, $3) RETURNING identifier, token, expires`,
          [token.identifier, token.token, token.expires],
        );
        return rows[0] as VerificationToken;
      },

      async useVerificationToken({ identifier, token }): Promise<VerificationToken | null> {
        const { rows } = await pool.query(
          `DELETE FROM nextauth_verification_tokens
           WHERE identifier = $1 AND token = $2
           RETURNING identifier, token, expires`,
          [identifier, token],
        );
        return (rows[0] as VerificationToken) ?? null;
      },
    };
  }
  ```

  **Why custom?**
  - `@auth/pg-adapter` uses `users`, `accounts`, `verification_token` table names — conflicts with our domain `users` table.
  - Custom adapter gives us explicit control over table names (`nextauth_*` prefix).
  - ~100 lines of straightforward SQL — no magic, easy to debug.
  - No `sessions` table or `getSessionAndUser`/`createSession` methods — we use JWT strategy.

- [ ] **2A.4** — Create edge-safe auth config — `frontend/src/lib/auth.config.ts`

  **Why split the config?** NextAuth middleware runs on the Edge Runtime. The adapter and providers use Node.js APIs (Postgres connections, Resend HTTP calls) that aren't available on the Edge. We split the config into:
  - `auth.config.ts` — Edge-safe: session strategy, callbacks, pages. Imported by middleware.
  - `auth.ts` — Full: adapter, providers. Imported by API route handler.

  ```typescript
  // frontend/src/lib/auth.config.ts
  // Edge-safe config — no adapter, no providers, no Node.js dependencies
  import { SignJWT } from 'jose';
  import type { NextAuthConfig } from 'next-auth';

  const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

  // Mint a backend access token (HS256 JWT) for Go API calls
  async function createAccessToken(userId: string, email: string): Promise<string> {
    const secret = new TextEncoder().encode(process.env.NEXTAUTH_SECRET);
    return new SignJWT({ email })
      .setProtectedHeader({ alg: 'HS256' })
      .setSubject(userId)
      .setIssuer('apply-frontend')
      .setAudience('apply-backend')
      .setIssuedAt()
      .setExpirationTime('24h')
      .sign(secret);
  }

  // Fetch onboarding status from Go backend
  async function fetchOnboardingStatus(accessToken: string): Promise<boolean> {
    try {
      const res = await fetch(`${API_BASE}/v1/users/me`, {
        headers: { 'Authorization': `Bearer ${accessToken}` },
      });
      if (!res.ok) return false;
      const user = await res.json();
      return user.onboarded === true;
    } catch {
      return false;
    }
  }

  export const authConfig: NextAuthConfig = {
    session: {
      strategy: 'jwt',
      maxAge: 24 * 60 * 60, // 24 hours
    },

    pages: {
      signIn: '/auth/signin',
      verifyRequest: '/auth/verify',
    },

    callbacks: {
      async jwt({ token, user, trigger }) {
        // On first sign-in, persist the adapter-assigned user ID
        if (user?.id) {
          token.sub = user.id;
          token.email = user.email ?? '';
        }

        // Mint backend access token on every JWT creation/rotation
        if (token.sub && token.email) {
          token.accessToken = await createAccessToken(
            token.sub,
            token.email as string,
          );
        }

        // Fetch onboarding status on sign-in and on explicit session update
        // Frontend calls session.update() after completing onboarding to refresh this
        if ((trigger === 'signIn' || trigger === 'update') && token.accessToken) {
          token.onboarded = await fetchOnboardingStatus(token.accessToken as string);
        }

        return token;
      },

      async session({ session, token }) {
        session.user.id = token.sub ?? '';
        session.accessToken = token.accessToken as string;
        (session as any).onboarded = token.onboarded ?? false;
        return session;
      },
    },

    secret: process.env.NEXTAUTH_SECRET,
  };
  ```

  **Key design points:**
  1. **`iss` and `aud` claims**: Access token includes `iss: "apply-frontend"` and `aud: "apply-backend"` for token scoping. Go middleware validates both.
  2. **Onboarding status** (`token.onboarded`): Fetched from Go backend on sign-in (`trigger === 'signIn'`). Stored in JWT and exposed in session. Enables frontend middleware to redirect new users to `/onboarding` without a page flash.
  3. **Edge-safe**: No Postgres imports, no provider imports. Only `jose` (Edge-compatible).

- [ ] **2A.5** — Create full auth config — `frontend/src/lib/auth.ts`

  ```typescript
  // frontend/src/lib/auth.ts
  // Full config — adapter + providers. Used by API route handler only.
  import NextAuth from 'next-auth';
  import Google from 'next-auth/providers/google';
  import GitHub from 'next-auth/providers/github';
  import Resend from 'next-auth/providers/resend';
  import { Pool } from '@neondatabase/serverless';
  import { NextAuthPgAdapter } from './auth-adapter';
  import { authConfig } from './auth.config';

  const pool = new Pool({ connectionString: process.env.DATABASE_URL });

  // Build providers list — OAuth providers only registered when credentials are set
  const providers: any[] = [
    Resend({
      apiKey: process.env.AUTH_RESEND_KEY,
      from: process.env.AUTH_EMAIL_FROM || 'Apply <noreply@yourdomain.com>',
      maxAge: 10 * 60, // AUTH-01: Magic link expires after 10 minutes
    }),
  ];

  if (process.env.AUTH_GOOGLE_ID && process.env.AUTH_GOOGLE_SECRET) {
    providers.push(
      Google({
        clientId: process.env.AUTH_GOOGLE_ID,
        clientSecret: process.env.AUTH_GOOGLE_SECRET,
        allowDangerousEmailAccountLinking: true,
      }),
    );
  }

  if (process.env.AUTH_GITHUB_ID && process.env.AUTH_GITHUB_SECRET) {
    providers.push(
      GitHub({
        clientId: process.env.AUTH_GITHUB_ID,
        clientSecret: process.env.AUTH_GITHUB_SECRET,
        allowDangerousEmailAccountLinking: true,
      }),
    );
  }

  export const {
    handlers,
    signIn,
    signOut,
    auth,
  } = NextAuth({
    ...authConfig,
    adapter: NextAuthPgAdapter(pool),
    providers,
  });
  ```

  **Design decisions:**
  1. **`NextAuthPgAdapter(pool)`**: Our custom adapter from 2A.3. Maps to `nextauth_*` tables.
  2. **`maxAge: 10 * 60`** on Resend: Enforces AUTH-01 (10-minute magic link expiry).
  3. **`allowDangerousEmailAccountLinking: true`**: Allows same email across magic link and OAuth. Safe because both methods verify email ownership.
  4. **`session.strategy: 'jwt'`** (from base config): Despite having a database adapter, we use JWT sessions. The adapter stores identity and verification tokens only, not sessions.
  5. **Spreads `authConfig`**: Inherits callbacks, pages, session strategy from edge-safe config.

- [ ] **2A.6** — Create `frontend/src/app/api/auth/[...nextauth]/route.ts` (NextAuth API route)
  ```typescript
  // frontend/src/app/api/auth/[...nextauth]/route.ts
  import { handlers } from '@/lib/auth';

  export const { GET, POST } = handlers;
  ```

  **What this does:** NextAuth.js v5 exposes GET and POST handlers for `/api/auth/*` routes. These handle:
  - `POST /api/auth/signin/resend` — sends the magic link email
  - `POST /api/auth/signin/google` / `github` — initiates OAuth flow
  - `GET /api/auth/callback/resend` — verifies magic link token, creates session
  - `GET /api/auth/callback/google` / `github` — handles OAuth callback
  - `GET /api/auth/session` — returns current session (used by `useSession()` hook)
  - `POST /api/auth/signout` — destroys session

- [ ] **2A.7** — Create auth type extensions — `frontend/src/types/auth.ts`

  Extend NextAuth's default types to include our custom fields:

  ```typescript
  // frontend/src/types/auth.ts
  import 'next-auth';
  import 'next-auth/jwt';

  declare module 'next-auth' {
    interface Session {
      user: {
        id: string;
        email: string;
        name?: string | null;
        image?: string | null;
      };
      accessToken: string;
      onboarded: boolean;
    }
  }

  declare module 'next-auth/jwt' {
    interface JWT {
      sub: string;
      email: string;
      accessToken?: string;
      onboarded?: boolean;
    }
  }
  ```

  **Why type extensions?** NextAuth's default `Session` type doesn't include `accessToken`, `onboarded`, or `user.id`. Without these declarations, TypeScript will show errors when accessing `session.accessToken` or `session.onboarded`.

- [ ] **2A.8** — Update `frontend/.env.example` with auth environment variables

  ```env
  # === NextAuth.js v5 ===
  NEXTAUTH_URL=http://localhost:3000
  NEXTAUTH_SECRET=dev-nextauth-secret-change-in-production
  # IMPORTANT: NEXTAUTH_SECRET must equal JWT_SECRET in backend/.env

  # Database (same as backend — NextAuth adapter needs it)
  DATABASE_URL=postgres://apply:apply@localhost:5432/apply?sslmode=disable

  # Magic Link — Resend (required)
  AUTH_RESEND_KEY=re_dev_xxxx
  AUTH_EMAIL_FROM=Apply <noreply@yourdomain.com>

  # OAuth — Google (optional for local dev)
  AUTH_GOOGLE_ID=
  AUTH_GOOGLE_SECRET=

  # OAuth — GitHub (optional for local dev)
  AUTH_GITHUB_ID=
  AUTH_GITHUB_SECRET=

  # === API ===
  NEXT_PUBLIC_API_URL=http://localhost:8080
  ```

- [ ] **2A.9** — Update root `.env.example` with new variables
  - Add the frontend auth variables to the root `.env.example`
  - Add comment: `# NEXTAUTH_SECRET and JWT_SECRET MUST be the same value`
  - Add `DATABASE_URL` to the frontend section (same value as backend — NextAuth adapter needs it)

---

## Sub-Phase 2B: Auth Pages (Frontend)

**Goal**: Build the three auth screens — Landing Page (S01), Sign In (S02), and Verify Email (S03).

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
  # Form management
  npm install react-hook-form @hookform/resolvers
  ```

  **Why these packages?**
  - `shadcn/ui` — Accessible, customizable UI components built on Radix. Components are copied into `src/components/ui/` — no runtime dependency.
  - `lucide-react` — Icon library (consistent, tree-shakable)
  - `react-hook-form` + `@hookform/resolvers` — Performant form management with zod schema validation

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
  - Check session server-side with `auth()`. If authenticated, redirect to `/dashboard`.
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
  | Google OAuth button | Calls `signIn('google')` |
  | GitHub OAuth button | Calls `signIn('github')` |
  | Legal footer | "By signing in, you agree to our Terms and Privacy Policy" |

  **Implementation details:**
  - **Client component** (`'use client'`) — needs form state and event handlers
  - Use `react-hook-form` + `zod` resolver for email validation:
    ```typescript
    const signInSchema = z.object({
      email: z.string().email('Please enter a valid email address'),
    });
    ```
  - On email submit: call `signIn('resend', { email, redirect: false })` → on success, `router.push('/auth/verify?email=...')`
  - On OAuth click: call `signIn('google', { callbackUrl: '/dashboard' })` or `signIn('github', { callbackUrl: '/dashboard' })`
  - **Conditional OAuth buttons**: Only show Google/GitHub buttons if the corresponding provider is configured. Pass available providers from server to client via props or a config endpoint. This matches the conditional provider registration in `auth.ts`.
  - **Loading state**: Disable submit button + show spinner during API call
  - **Error state**: Show inline error below email input if validation fails or NextAuth returns an error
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
  | Resend button | "Resend Email" — re-triggers `signIn('resend', { email })` |
  | Back link | "Use Different Email" → navigates to `/auth/signin` |
  | Help text | "Check your spam folder if you don't see it" |

  **Implementation details:**
  - **Client component** — needs `useSearchParams()` and resend functionality
  - Email from query param: `/auth/verify?email=user@example.com`
  - **Resend cooldown**: After clicking "Resend Email", disable button for 60 seconds with countdown timer. Prevents email spam.
  - This page is **informational only** — token verification happens when user clicks the magic link, which hits NextAuth's callback route directly.
  - Centered card layout (same gradient as S02)

  **Business rules:**
  - AUTH-01: Magic link expires after 10 minutes (configured in Resend provider `maxAge`)
  - Resend invalidates the previous token (NextAuth deletes old token on new send)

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

### Schema Adjustment

The Phase 1 migration created `users.email TEXT NOT NULL UNIQUE`. With encryption, we need to adjust:
- `email` column stores encrypted ciphertext (still TEXT, but content changes)
- Add `email_hash` column (TEXT, UNIQUE) for deterministic lookups
- The UNIQUE constraint moves from `email` to `email_hash`

> **Decision point**: Either create a new migration `003_users_email_encryption.up.sql` to add `email_hash` and drop the UNIQUE constraint on `email`, OR modify the Phase 1 migration before it's merged to main. Since Phase 1 is still on a feature branch, modifying the initial migration is cleaner.

### Steps

- [ ] **2C.1** — Modify Phase 1 migration to add `email_hash` column

  Since Phase 1 is still on a feature branch (`feat/phase-1-foundation`, PR #31, not yet merged to `main`), we modify the existing migration directly. This is cleaner than adding a separate migration.

  **Update `backend/internal/store/postgres/migrations/001_initial.up.sql`:**
  - Change the `users` table `email` column — it now stores AES-256-GCM encrypted ciphertext
  - Add `email_hash TEXT NOT NULL UNIQUE` column for deterministic lookups
  - Remove the UNIQUE constraint from `email` (encrypted ciphertext is non-deterministic, can't use for uniqueness)
  - The UNIQUE constraint moves to `email_hash`

  ```sql
  -- In the users CREATE TABLE:
  email       TEXT NOT NULL,                  -- AES-256-GCM encrypted ciphertext (base64)
  email_hash  TEXT NOT NULL UNIQUE,           -- HMAC-SHA256 hash for deterministic lookups
  ```

  **Migration sequence (definitive):**
  | Number | File | Purpose |
  |--------|------|---------|
  | 001 | `001_initial.up.sql` | All domain tables (users with email_hash, jobs, resumes, etc.) |
  | 002 | `002_nextauth_adapter.up.sql` | NextAuth adapter tables (nextauth_users, accounts, verification_tokens) |

- [ ] **2C.2** — Create `backend/internal/crypto/email.go` (email encryption utilities)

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

- [ ] **2C.3** — Create `backend/internal/domain/user.go` (User domain model)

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

- [ ] **2C.4** — Create `backend/internal/store/postgres/user_store.go` (UserStore implementation)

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

- [ ] **2C.5** — Create `backend/internal/service/user_service.go` (User domain service)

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

  // FindOrCreate is called by auth middleware for JIT provisioning.
  // Encrypts email before store operations.
  func (s *UserService) FindOrCreate(ctx context.Context, id, email string) (*MinimalUser, error)

  // DeleteUser removes user and all associated data (GDPR Article 17).
  func (s *UserService) DeleteUser(ctx context.Context, userID string) error
  ```

  **`FindOrCreate` flow (called by auth middleware):**
  ```
  1. Receive plain email from JWT claims
  2. Hash email → emailHash
  3. Call store.FindOrCreate(id, encrypt(email), emailHash)
  4. Return MinimalUser{ID, Onboarded} (middleware only needs these fields)
  ```

  **`MinimalUser`** — used by auth middleware to avoid returning full profile:
  ```go
  type MinimalUser struct {
      ID        string
      Onboarded bool
  }
  ```

  **Why a service layer?** Later phases add business rules (e.g., Phase 5: trigger match recomputation on skill changes). Having the service from the start keeps handlers thin and business logic testable.

- [ ] **2C.6** — Create `backend/internal/handler/user.go` (User HTTP handlers)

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
      respondJSON(w, http.StatusOK, user)
  }

  // UpdateProfile — PUT /v1/users/me
  // Request: { "name": "...", "region": "...", "seniority": "...", ... }
  func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
      userID, _ := middleware.UserIDFromContext(r.Context())
      var req service.UpdateProfileRequest
      if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
          respondError(w, errs.NewValidation("invalid request body"))
          return
      }
      user, err := h.service.UpdateProfile(r.Context(), userID, req)
      if err != nil {
          respondError(w, err)
          return
      }
      respondJSON(w, http.StatusOK, user)
  }

  // CompleteOnboarding — POST /v1/users/me/onboarding
  func (h *UserHandler) CompleteOnboarding(w http.ResponseWriter, r *http.Request) {
      userID, _ := middleware.UserIDFromContext(r.Context())
      if err := h.service.CompleteOnboarding(r.Context(), userID); err != nil {
          respondError(w, err)
          return
      }
      respondJSON(w, http.StatusOK, map[string]string{"message": "Onboarding complete"})
  }
  ```

- [ ] **2C.7** — Create `backend/internal/handler/response.go` (JSON response helpers)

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

## Sub-Phase 2D: Go Backend Auth Middleware

**Goal**: JWT validation middleware that validates backend access tokens, extracts user identity, provisions users on first request, and enforces the onboarding gate.

### Auth Flow — Backend Perspective

```mermaid
sequenceDiagram
    participant Browser
    participant NextJS as Next.js
    participant GoAPI as Go Backend

    Browser->>NextJS: Request (session cookie)
    NextJS->>NextJS: Read session, get accessToken
    Browser->>GoAPI: API call + Authorization: Bearer <accessToken>

    GoAPI->>GoAPI: 1. Extract Bearer token from header
    GoAPI->>GoAPI: 2. Validate JWT (HS256 only, check exp)
    GoAPI->>GoAPI: 3. Extract sub (user_id) + email
    GoAPI->>GoAPI: 4. FindOrCreate user in DB (JIT)

    alt User not found
        GoAPI->>GoAPI: Create user (INSERT ON CONFLICT DO NOTHING)
    end

    alt User not onboarded + route not in allowlist
        GoAPI-->>Browser: 403 "Complete onboarding first"
    end

    GoAPI->>GoAPI: 5. Inject user_id into context
    GoAPI-->>Browser: Response
```

### Steps

- [ ] **2D.1** — Install Go JWT library
  ```bash
  cd backend
  go get github.com/golang-jwt/jwt/v5
  ```

- [ ] **2D.2** — Create `backend/internal/middleware/auth.go` (JWT validation + onboarding gate)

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

  **JWT parsing (HS256 only, with issuer/audience validation):**
  ```go
  type jwtClaims struct {
      jwt.RegisteredClaims
      Email string `json:"email"`
  }

  const (
      expectedIssuer   = "apply-frontend"
      expectedAudience = "apply-backend"
  )

  func validateJWT(tokenString, secret string) (*jwtClaims, error) {
      token, err := jwt.ParseWithClaims(tokenString, &jwtClaims{},
          func(token *jwt.Token) (interface{}, error) {
              // CRITICAL: Enforce HS256 specifically, reject all others
              if token.Method != jwt.SigningMethodHS256 {
                  return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
              }
              return []byte(secret), nil
          },
          jwt.WithIssuer(expectedIssuer),
          jwt.WithAudience(expectedAudience),
      )
      if err != nil {
          return nil, err
      }
      claims, ok := token.Claims.(*jwtClaims)
      if !ok || !token.Valid {
          return nil, fmt.Errorf("invalid token claims")
      }
      if claims.Subject == "" {
          return nil, fmt.Errorf("missing sub claim")
      }
      if claims.Email == "" {
          return nil, fmt.Errorf("missing email claim")
      }
      return claims, nil
  }

  func extractBearerToken(header string) string {
      const prefix = "Bearer "
      if len(header) > len(prefix) && header[:len(prefix)] == prefix {
          return header[len(prefix):]
      }
      return ""
  }
  ```

  **Validation checks (in order):**
  1. Signing algorithm is exactly HS256
  2. Signature is valid (using shared secret)
  3. Token is not expired (`exp` claim)
  4. Issuer is `"apply-frontend"` (`iss` claim)
  5. Audience is `"apply-backend"` (`aud` claim)
  6. `sub` claim is non-empty (user ID)
  7. `email` claim is non-empty

  **Interface for user lookup** (middleware depends on, service implements):
  ```go
  // UserFinder is the interface the auth middleware needs for JIT provisioning.
  type UserFinder interface {
      FindOrCreate(ctx context.Context, id, email string) (*MinimalUser, error)
  }

  type MinimalUser struct {
      ID        string
      Onboarded bool
  }
  ```

  **Middleware function:**
  ```go
  func AuthMiddleware(jwtSecret string, userFinder UserFinder) func(http.Handler) http.Handler {
      return func(next http.Handler) http.Handler {
          return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
              token := extractBearerToken(r.Header.Get("Authorization"))
              if token == "" {
                  respondError(w, 401, "unauthorized", "Missing authentication token")
                  return
              }

              claims, err := validateJWT(token, jwtSecret)
              if err != nil {
                  respondError(w, 401, "unauthorized", "Invalid or expired token")
                  return
              }

              user, err := userFinder.FindOrCreate(r.Context(), claims.Subject, claims.Email)
              if err != nil {
                  slog.Error("failed to resolve user", "error", err, "user_id", claims.Subject)
                  respondError(w, 500, "internal", "Failed to resolve user")
                  return
              }

              if !user.Onboarded && !isOnboardingRoute(r.Method, r.URL.Path) {
                  respondError(w, 403, "forbidden", "Complete onboarding first")
                  return
              }

              ctx := context.WithValue(r.Context(), userIDKey, user.ID)
              next.ServeHTTP(w, r.WithContext(ctx))
          })
      }
  }
  ```

- [ ] **2D.3** — Define onboarding allowlist

  Routes that non-onboarded users ARE allowed to access:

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
      // Exact match first
      if methods[path] {
          return true
      }
      // Prefix match for parameterized routes (e.g., /v1/resumes/{id}/parse-status)
      for prefix := range methods {
          if strings.HasPrefix(path, prefix+"/") {
              return true
          }
      }
      return false
  }
  ```

  **Why these routes?** Non-onboarded users need to:
  - Read/update their profile during onboarding (`GET/PUT /v1/users/me`)
  - Complete onboarding (`POST /v1/users/me/onboarding`)
  - Get AI profile suggestions (`GET /v1/users/me/onboarding/suggestions`)
  - Upload/view resumes (`POST/GET /v1/resumes`)

- [ ] **2D.4** — Wire everything into the server — `backend/internal/server/server.go`

  This is the **canonical composition point** for route registration. `main.go` constructs dependencies and passes them to the server.

  Update `main.go` dependency construction:
  ```go
  // In main() — after Postgres pool, Redis, and config are initialized:

  // Email encryption
  encryptor, err := crypto.NewEmailEncryptor(cfg.EmailEncryptionKey)
  // handle error

  // User stack
  userStore := postgres.NewUserStore(pgPool)
  userService := service.NewUserService(userStore, encryptor)
  userHandler := handler.NewUserHandler(userService)

  // Pass to server
  srv := server.New(cfg, pgPool, redisClient, userService, userHandler)
  ```

  Update `server.go` to register routes:
  ```go
  func (s *Server) routes() http.Handler {
      r := chi.NewRouter()

      // Global middleware (all requests)
      r.Use(s.recovery)
      r.Use(s.requestID)
      r.Use(s.logger)
      r.Use(s.timeout(30 * time.Second))
      r.Use(s.bodyLimit(1 << 20))
      r.Use(s.secHeaders)
      r.Use(s.cors)

      // Public routes (no auth)
      r.Get("/healthz", s.healthHandler.Healthz)
      r.Get("/readyz", s.healthHandler.Readyz)

      // Authenticated routes
      r.Group(func(r chi.Router) {
          r.Use(middleware.AuthMiddleware(s.cfg.JWTSecret, s.userService))

          r.Get("/v1/users/me", s.userHandler.GetProfile)
          r.Put("/v1/users/me", s.userHandler.UpdateProfile)
          r.Post("/v1/users/me/onboarding", s.userHandler.CompleteOnboarding)
      })

      return r
  }
  ```

  **Key point:** Health checks (`/healthz`, `/readyz`) are **outside** the auth group — always accessible without a token.

---

## Sub-Phase 2E: Frontend Auth Integration

**Goal**: Wire NextAuth into the app shell. Protected routes redirect unauthenticated users. API client attaches JWT. New vs returning user routing works.

### Steps

- [ ] **2E.1** — Create client providers wrapper — `frontend/src/components/providers.tsx`

  `SessionProvider` is a client component, but Next.js App Router root layout is a server component. We need a `'use client'` wrapper:

  ```typescript
  // frontend/src/components/providers.tsx
  'use client';

  import { SessionProvider } from 'next-auth/react';
  import type { ReactNode } from 'react';

  export function Providers({ children }: { children: ReactNode }) {
    return (
      <SessionProvider>
        {children}
      </SessionProvider>
    );
  }
  ```

  Update root layout to use it:
  ```typescript
  // frontend/src/app/layout.tsx (modify existing file)
  import { Providers } from '@/components/providers';

  export default function RootLayout({ children }: { children: React.ReactNode }) {
    return (
      <html lang="en">
        <body>
          <Providers>
            {children}
          </Providers>
        </body>
      </html>
    );
  }
  ```

  **Why a separate wrapper?** The root layout must be a server component (Next.js requirement for metadata, streaming). `SessionProvider` needs `'use client'`. Extracting the client wrapper is the standard App Router pattern.

- [ ] **2E.2** — Create Next.js auth middleware — `frontend/src/middleware.ts`

  Runs on the Edge Runtime before every request. Handles route protection and onboarding-aware redirects.

  **Important:** This middleware imports from `auth.config.ts` (edge-safe), NOT from `auth.ts` (full config with adapter/providers). This avoids Edge Runtime bundling issues.

  ```typescript
  // frontend/src/middleware.ts
  import NextAuth from 'next-auth';
  import { authConfig } from '@/lib/auth.config';
  import { NextResponse } from 'next/server';

  const { auth } = NextAuth(authConfig);

  const publicRoutes = new Set(['/', '/auth/signin', '/auth/verify']);

  export default auth((req) => {
    const { nextUrl, auth: session } = req;
    const isAuthenticated = !!session?.user;
    const path = nextUrl.pathname;

    // Unauthenticated user trying to access protected route → sign in
    if (!isAuthenticated && !publicRoutes.has(path)) {
      const signInUrl = new URL('/auth/signin', nextUrl);
      signInUrl.searchParams.set('callbackUrl', path);
      return NextResponse.redirect(signInUrl);
    }

    // Authenticated user on public auth pages → redirect based on onboarding status
    if (isAuthenticated && publicRoutes.has(path)) {
      const onboarded = (session as any).onboarded ?? false;
      if (onboarded) {
        return NextResponse.redirect(new URL('/dashboard', nextUrl));
      } else {
        return NextResponse.redirect(new URL('/onboarding', nextUrl));
      }
    }

    // Authenticated but not onboarded user trying to access dashboard → onboarding
    if (isAuthenticated && path.startsWith('/dashboard')) {
      const onboarded = (session as any).onboarded ?? false;
      if (!onboarded) {
        return NextResponse.redirect(new URL('/onboarding', nextUrl));
      }
    }

    return NextResponse.next();
  });

  export const config = {
    matcher: ['/((?!api|_next/static|_next/image|favicon.ico).*)'],
  };
  ```

  **Onboarding redirect strategy — three layers:**

  | Layer | Where | How | When |
  |-------|-------|-----|------|
  | 1. Frontend middleware | `middleware.ts` | Reads `session.onboarded` (set in JWT callback at sign-in) | Before page renders — no flash |
  | 2. Go backend | Auth middleware | Returns 403 for non-allowlisted routes when `onboarded = false` | Authoritative server-side gate |
  | 3. Frontend API client | `api.ts` | On 403 from backend, redirects to `/onboarding` | Fallback for stale session |

  **AUTH-02 (new → onboarding):** Layer 1 redirects at middleware level. Layer 2 blocks at API level. Layer 3 handles edge cases.
  **AUTH-03 (returning → dashboard):** Layer 1 redirects at middleware level. Dashboard loads normally.

- [ ] **2E.3** — Create API client with JWT injection — `frontend/src/lib/api.ts`

  ```typescript
  // frontend/src/lib/api.ts
  import { getSession } from 'next-auth/react';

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
    const session = await getSession();

    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...((options.headers as Record<string, string>) || {}),
    };

    // Attach backend access token from session
    if (session?.accessToken) {
      headers['Authorization'] = `Bearer ${session.accessToken}`;
    }

    const response = await fetch(`${API_BASE}${path}`, {
      ...options,
      headers,
    });

    if (!response.ok) {
      const body = await response.json().catch(() => ({}));
      const error = new ApiError(
        response.status,
        body?.error?.code || 'unknown',
        body?.error?.message || response.statusText,
      );

      // Handle onboarding gate: redirect to /onboarding on 403
      if (response.status === 403 && body?.error?.code === 'forbidden') {
        if (typeof window !== 'undefined') {
          window.location.href = '/onboarding';
        }
      }

      // Handle auth expiry: redirect to sign-in on 401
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

  **Key decisions:**
  - `session.accessToken` is the HS256 JWT minted in the NextAuth JWT callback (step 2A.3). This is the token Go can validate.
  - **403 handling**: When the Go backend returns 403 (onboarding gate), the API client redirects to `/onboarding`. This implements AUTH-02 (first-time users → onboarding).
  - **401 handling**: When the token expires, redirect to sign-in.
  - Methods are typed but minimal for Phase 2. More methods added in later phases.

- [ ] **2E.4** — Create placeholder dashboard page — `frontend/src/app/dashboard/page.tsx`

  Minimal authenticated page proving the auth flow works:

  ```typescript
  'use client';

  import { useSession, signOut } from 'next-auth/react';

  export default function DashboardPage() {
    const { data: session } = useSession();

    return (
      <div className="p-8">
        <h1 className="text-2xl font-bold">Dashboard</h1>
        <p className="mt-2 text-muted-foreground">
          Signed in as {session?.user?.email}
        </p>
        <button
          onClick={() => signOut({ callbackUrl: '/' })}
          className="mt-4 rounded bg-red-500 px-4 py-2 text-white hover:bg-red-600"
        >
          Sign Out
        </button>
      </div>
    );
  }
  ```

  **Placeholder** — replaced in Phase 6 with the real dashboard (S10).

- [ ] **2E.5** — Create placeholder onboarding page — `frontend/src/app/onboarding/page.tsx`

  ```typescript
  'use client';

  import { useSession } from 'next-auth/react';

  export default function OnboardingPage() {
    const { data: session } = useSession();

    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-2xl font-bold">Welcome to Apply!</h1>
          <p className="mt-2 text-muted-foreground">
            Onboarding flow coming in Phase 3.
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Signed in as {session?.user?.email}
          </p>
        </div>
      </div>
    );
  }
  ```

  **Purpose:** When new users complete auth, they need somewhere to land. Phase 3 replaces this with the full multi-step onboarding wizard.

  **Important for Phase 3:** After completing onboarding (`POST /v1/users/me/onboarding`), the frontend must call `update()` from NextAuth's `useSession()` hook to refresh the JWT's `onboarded` claim. This triggers the `jwt` callback with `trigger === 'update'`, which re-fetches onboarding status from the backend. Without this, the middleware will keep redirecting to `/onboarding` until the JWT naturally expires/refreshes.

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

- [ ] **2F.2** — Add audit logging to auth middleware (denied requests only)

  The auth middleware logs **denial events only** — not every successful request:
  - **Auth denied** (invalid/expired token): `action: "auth.request_denied"`, `metadata: { "reason": "invalid_token" | "expired" | "missing" }`
  - **Onboarding gate block**: `action: "auth.onboarding_gate_denied"`, `metadata: { "blocked_path": "..." }`

  **Do NOT log "auth.login" here** — middleware fires on every API request, not on actual login events. Login events are captured in step 2F.3.

  **Note:** Audit logging should be **fire-and-forget** — don't fail the request if audit insert fails. Log the failure with slog and continue.

- [ ] **2F.3** — Add audit logging to user handlers

  Log events in user handlers:
  - **Onboarding complete**: `action: "user.onboarding_complete"` in `CompleteOnboarding` handler
  - **Profile update**: `action: "user.profile_update"` in `UpdateProfile` handler

  These fire after successful operations — no separate endpoint needed, handlers already have user context and store access.

  > **Deferred to Phase 10 (Observability):** Login/logout audit events from NextAuth callbacks. These require either an authenticated internal endpoint or a shared-secret-protected route — too much infrastructure for Phase 2. The middleware denial logs and handler event logs provide sufficient security observability for now.

---

## Sub-Phase 2G: Testing & Verification

**Goal**: Comprehensive tests for the auth flow — backend middleware, user store, user service, email encryption, and frontend auth pages.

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

- [ ] **2G.2** — Write auth middleware unit tests — `backend/internal/middleware/auth_test.go`

  Test cases:
  | Test | Input | Expected |
  |------|-------|----------|
  | Missing token | No `Authorization` header | 401 `unauthorized` |
  | Malformed token | `Authorization: Bearer invalid` | 401 `unauthorized` |
  | Wrong signing method | JWT signed with RS256 | 401 `unauthorized` |
  | Wrong signing key | JWT signed with different secret | 401 `unauthorized` |
  | Expired token | Valid JWT but `exp` in past | 401 `unauthorized` |
  | Missing sub claim | Valid JWT but no `sub` | 401 `unauthorized` |
  | Valid token, new user | Valid JWT, user not in DB | 200, user JIT-created |
  | Valid token, existing user | Valid JWT, user in DB | 200, user from DB |
  | Non-onboarded, allowed route | `GET /v1/users/me` | 200 (passes through) |
  | Non-onboarded, blocked route | `GET /v1/jobs` | 403 `forbidden` |
  | Onboarded, any route | `GET /v1/jobs` | 200 (passes through) |

  **Implementation:**
  - Create test JWTs using `golang-jwt/jwt/v5` with a known test secret
  - Mock `UserFinder` interface (simple in-memory map)
  - Use `httptest.NewRecorder` + `httptest.NewRequest`
  - No database needed

- [ ] **2G.3** — Write user store integration tests — `backend/internal/store/postgres/user_store_test.go`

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
  - Run migrations (including `002_nextauth_adapter`) before tests
  - Fresh user per test (unique ID)
  - Guard with `testing.Short()`

- [ ] **2G.4** — Write user service unit tests — `backend/internal/service/user_service_test.go`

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

- [ ] **2G.5** — Write user handler unit tests — `backend/internal/handler/user_test.go`

  Test cases:
  | Test | Description |
  |------|-------------|
  | GetProfile 200 | Valid user context → returns profile JSON |
  | UpdateProfile 200 | Valid body → returns updated profile JSON |
  | UpdateProfile 400 | Invalid body → validation error |
  | CompleteOnboarding 200 | Valid request → success message |

  **Implementation:** Inject `user_id` into context, mock `UserService`, verify HTTP response.

- [ ] **2G.6** — Write frontend auth component tests

  **Sign-in page tests:**
  | Test | Description |
  |------|-------------|
  | Renders form | Email input, submit button, OAuth buttons visible |
  | Email validation | Invalid email → error message |
  | Submit calls signIn | Valid email → NextAuth `signIn('resend')` called |
  | Loading state | Submit button disabled + spinner during submission |

  **Verify page tests:**
  | Test | Description |
  |------|-------------|
  | Shows email | Displays email from URL param |
  | Resend cooldown | Button disabled for 60 seconds after click |
  | Back link | "Use Different Email" links to `/auth/signin` |

  **Implementation:**
  - Vitest + React Testing Library (already set up in Phase 1)
  - Mock `next-auth/react` hooks (`signIn`, `useSession`)
  - Mock `next/navigation` (`useRouter`, `useSearchParams`)

- [ ] **2G.7** — End-to-end verification (manual)

  1. **Magic link flow:**
     - `make dev` → visit `http://localhost:3000`
     - Landing page → "Get Started" → Sign-in page
     - Enter email → "Send Magic Link" → Verify page shows email
     - Check Resend dashboard for magic link URL
     - Click magic link → authenticated → redirected to dashboard (or onboarding for new user)
     - `GET /v1/users/me` returns profile

  2. **OAuth flow** (requires Google/GitHub app credentials):
     - Sign-in page → "Continue with Google" → complete OAuth
     - → Authenticated, redirected correctly

  3. **Backend auth middleware:**
     - No token: `curl http://localhost:8080/v1/users/me` → 401
     - Valid token: `curl -H "Authorization: Bearer <jwt>" http://localhost:8080/v1/users/me` → 200
     - Non-onboarded + blocked route: → 403

  4. **Sign out:**
     - Click "Sign Out" → landing page
     - Cannot access `/dashboard` without re-authenticating

  5. **Redirect logic:**
     - Authenticated → `/` → redirected to `/dashboard`
     - Authenticated → `/auth/signin` → redirected to `/dashboard`
     - Unauthenticated → `/dashboard` → redirected to `/auth/signin`
     - New user (not onboarded) → API call to non-allowlisted route → 403 → redirected to `/onboarding`

---

## Business Rules Verification Checklist

| ID | Rule | Implemented in | Verified by |
|----|------|---------------|-------------|
| AUTH-01 | Magic link expires after 10 minutes | 2A.3: Resend provider `maxAge: 10 * 60` | 2G.7: Manual test |
| AUTH-02 | First-time users redirected to onboarding | 2D.2: Onboarding gate (403) + 2E.3: API client redirect | 2G.7: New user flow |
| AUTH-03 | Returning users redirected to dashboard | 2E.2: Middleware redirects authenticated users to `/dashboard` | 2G.7: Returning user flow |
| AUTH-04 | Non-onboarded users restricted to onboarding endpoints | 2D.2 + 2D.3: Auth middleware onboarding gate | 2G.2: Unit tests |
| AUTH-05 | No password storage | Architecture: Only magic link + OAuth. No password field in schema. | Code review |
| AUTH-06 | Session managed by NextAuth.js v5 | 2A.3: NextAuth configuration | 2G.7: Manual test |
| AUTH-07 | OAuth providers: Google, GitHub | 2A.3: Provider setup | 2G.7: OAuth flow test |

---

## File Inventory — What Phase 2 Creates

### New Backend Files

| File | Purpose |
|------|---------|
| `backend/internal/crypto/email.go` | AES-256-GCM email encryption + HMAC-SHA256 hashing |
| `backend/internal/crypto/email_test.go` | Email encryption unit tests |
| `backend/internal/domain/user.go` | User domain model |
| `backend/internal/middleware/auth.go` | JWT validation, JIT provisioning, onboarding gate |
| `backend/internal/middleware/auth_test.go` | Auth middleware unit tests |
| `backend/internal/store/postgres/user_store.go` | User Postgres store (CRUD, FindOrCreate) |
| `backend/internal/store/postgres/user_store_test.go` | User store integration tests |
| `backend/internal/store/postgres/audit_store.go` | Audit log Postgres store |
| `backend/internal/store/postgres/migrations/002_nextauth_adapter.up.sql` | NextAuth adapter tables |
| `backend/internal/store/postgres/migrations/002_nextauth_adapter.down.sql` | Rollback NextAuth tables |
| `backend/internal/service/user_service.go` | User business logic + email encryption |
| `backend/internal/service/user_service_test.go` | User service unit tests |
| `backend/internal/handler/user.go` | User HTTP handlers (profile, onboarding) |
| `backend/internal/handler/user_test.go` | User handler unit tests |
| `backend/internal/handler/response.go` | Shared JSON response helpers |

### New Frontend Files

| File | Purpose |
|------|---------|
| `frontend/src/lib/auth.config.ts` | Edge-safe NextAuth config (callbacks, session, pages) |
| `frontend/src/lib/auth.ts` | Full NextAuth config (adapter, providers) |
| `frontend/src/lib/auth-adapter.ts` | Custom NextAuth Postgres adapter (maps to nextauth_* tables) |
| `frontend/src/lib/api.ts` | Typed API client with JWT injection + error handling |
| `frontend/src/types/auth.ts` | NextAuth type extensions |
| `frontend/src/middleware.ts` | Next.js route protection middleware |
| `frontend/src/components/providers.tsx` | `'use client'` wrapper for SessionProvider |
| `frontend/src/app/api/auth/[...nextauth]/route.ts` | NextAuth API route handler |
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
| `backend/cmd/server/main.go` | Wire encryptor → user store → service → handler, add auth middleware |
| `backend/internal/server/server.go` | Register authenticated route group |
| `backend/internal/store/postgres/migrations/001_initial.up.sql` | Add `email_hash` column (if modifying Phase 1) |
| `frontend/src/app/page.tsx` | Replace Phase 1 placeholder with Landing Page (S01) |
| `frontend/src/app/layout.tsx` | Wrap with `Providers` component |
| `frontend/.env.example` | Add auth environment variables |
| `.env.example` | Add auth environment variables |

---

## Acceptance Criteria

Phase 2 is complete when ALL of the following are true:

1. **Magic link sign-in works**: Enter email → receive magic link → click link → authenticated
2. **OAuth sign-in works**: Click Google/GitHub → complete OAuth → authenticated
3. **JWT validation works**: Go backend validates HS256 access tokens correctly
4. **JIT provisioning works**: First API call creates user row with encrypted email
5. **Onboarding gate works**: Non-onboarded users get 403 on non-allowlisted routes
6. **Redirect logic works**: Auth pages redirect authenticated users; protected pages redirect unauthenticated users; non-onboarded users land on onboarding
7. **Sign out works**: Session destroyed, user redirected to landing page
8. **Landing page (S01) matches spec**: Nav, hero, features, CTAs all present
9. **Sign-in page (S02) matches spec**: Email input, OAuth buttons, loading states
10. **Verify page (S03) matches spec**: Email display, resend action, back link
11. **Email encryption works**: Emails stored as ciphertext, lookups via HMAC hash
12. **Audit logging works**: Auth events logged to `audit_log` table
13. **All backend tests pass**: Crypto, middleware, store, service, handler tests
14. **All frontend tests pass**: Component tests for auth pages
15. **CI passes**: Both backend and frontend CI workflows green
16. **No regressions**: Health checks, existing middleware stack still work
