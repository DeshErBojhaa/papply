# Claude Validation — Round 1

## Issue-by-Issue Validation

### Issue 1 — NextAuth session token not directly usable as Go Bearer JWT
**Verdict:** VALID
**Rationale:** NextAuth v5 encrypts the session cookie using JWE (JSON Web Encryption), not a plain HS256-signed JWT. The Go backend cannot decode this. We need to mint a separate, standard HS256 JWT as a "backend access token" that Go can validate.
**Fix:** Add explicit step for creating a backend access token in the NextAuth JWT callback. The access token is a standard HS256 JWT signed with the shared secret, containing `sub`, `email`, `iat`, `exp`. Exposed via `session.accessToken`.

### Issue 2 — User identity (`sub`) is unstable with random UUID generation
**Verdict:** VALID
**Rationale:** Without a database adapter, NextAuth has no persistent user record. `crypto.randomUUID()` would generate a new ID on every sign-in. We need a NextAuth database adapter for stable identity.
**Fix:** Add a NextAuth database adapter. Use @auth/pg-adapter (Postgres) or a custom adapter. The adapter persists users and accounts in NextAuth-specific tables, providing stable `user.id` across sessions. The Go backend's JIT provisioning uses this stable ID.

### Issue 3 — Magic link requires verification token persistence
**Verdict:** VALID
**Rationale:** NextAuth's Email/Resend provider requires storing verification tokens (to validate magic links when clicked). Without an adapter, there's nowhere to store them.
**Fix:** Same fix as #2 — the database adapter also handles verification_tokens. Add a migration for NextAuth adapter tables (users, accounts, verification_tokens, sessions — though sessions table unused with JWT strategy).

### Issue 4 — AUTH-01 (10-minute expiry) not explicitly configured
**Verdict:** VALID
**Rationale:** NextAuth's default verification token expiry is 24 hours, not 10 minutes. Must set explicitly.
**Fix:** Set `maxAge: 10 * 60` (600 seconds) in the Resend provider config.

### Issue 5 — AUTH-02/AUTH-03 redirect not implemented in frontend
**Verdict:** VALID
**Rationale:** The middleware redirects all authenticated users to `/dashboard` regardless of onboarding status. New users should go to `/onboarding`.
**Fix:** After authentication, check the user's `onboarded` status (via a backend call or session claim enrichment) and redirect accordingly. Add this to the NextAuth signIn callback and the Next.js middleware.

### Issue 6 — SessionProvider usage in App Router
**Verdict:** VALID
**Rationale:** `SessionProvider` is a client component. Root layout is a server component by default. Need a `'use client'` wrapper.
**Fix:** Create `src/components/providers.tsx` with `'use client'` directive, wrapping SessionProvider. Import into root layout.

### Issue 7 — Email encryption not addressed
**Verdict:** PARTIAL
**Rationale:** The data model spec requires AES-256-GCM encryption. However, implementing full email encryption adds significant complexity to Phase 2. The Phase 1 migration already created the `email` column as plain TEXT. Adding encryption changes the query patterns significantly.
**Fix:** Add an explicit step for email encryption utilities and update store queries. Note that this requires schema awareness — the `email` column stores ciphertext, and a separate `email_hash` column (or the existing UNIQUE constraint approach) is used for lookups.

**Important consideration:** The Phase 1 migration already created `users.email` as `TEXT NOT NULL UNIQUE`. If we're encrypting emails, the UNIQUE constraint on email won't work with ciphertext (non-deterministic encryption). We need the `email_hash` column for uniqueness. This may require a new migration or schema adjustment. Will add this as a step.

### Issue 8 — Audit logging for auth events missing
**Verdict:** PARTIAL
**Rationale:** Good to have but not critical for Phase 2 MVP. The audit_log table exists. Adding auth events is straightforward.
**Fix:** Add a step for logging auth events (sign-in, sign-out, onboarding completion, failed auth attempts). Keep it simple — insert rows in auth middleware and handlers.

### Issue 9 — JWT HS256 enforcement
**Verdict:** VALID (minor)
**Fix:** Change the HMAC check to specifically check `token.Method == jwt.SigningMethodHS256`.

### Issue 10 — Env var naming inconsistency
**Verdict:** VALID (minor)
**Fix:** Add an env var mapping table to the plan.

### Issue 11 — api.ts token extraction unresolved
**Verdict:** VALID (minor)
**Fix:** Resolve with the access token approach from Issue 1. The session exposes `accessToken`, API client reads it from `session.accessToken`.

### Issue 12 — Route wiring duplication
**Verdict:** VALID (suggestion)
**Fix:** Consolidate route registration in `server.go` (the canonical composition point). `main.go` just constructs dependencies and passes them to the server.

## Summary
- **3 CRITICAL issues fixed** (token architecture, user identity, verification token storage)
- **5 MAJOR issues fixed** (10-min expiry, redirect logic, SessionProvider, email encryption, audit logging)
- **3 MINOR issues fixed** (HS256 enforcement, env vars, token extraction)
- **1 SUGGESTION applied** (route wiring consolidation)
