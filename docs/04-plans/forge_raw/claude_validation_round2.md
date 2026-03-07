# Claude Validation — Round 2

## Issue-by-Issue Validation

### Issue 1 — NextAuth adapter/table strategy unresolved
**Verdict:** VALID
**Fix:** Commit to writing a custom NextAuth adapter that explicitly maps to `nextauth_*` tables. Add a concrete step (2A.3b) with the adapter file and its exact method signatures. Remove all "check docs" ambiguity.

### Issue 2 — AUTH-02/AUTH-03 redirect not deterministically implemented
**Verdict:** VALID
**Fix:** Enrich JWT token with `onboarded` claim by calling Go backend during NextAuth `jwt` callback (on sign-in event). The middleware reads `token.onboarded` and redirects new users to `/onboarding`, returning users to `/dashboard`. Add a dedicated step for this.

### Issue 3 — Missing iss/aud claims in access token
**Verdict:** VALID
**Fix:** Add `iss: "apply-frontend"` and `aud: "apply-backend"` to the access token. Validate in Go middleware.

### Issue 4 — Edge middleware config split needed
**Verdict:** VALID
**Fix:** Split into `auth.config.ts` (edge-safe: callbacks, pages, session config) and `auth.ts` (full: adapter, providers). Middleware imports from `auth.config.ts`.

### Issue 5 — Audit logging semantics wrong
**Verdict:** VALID
**Fix:**
- Remove "auth.login" from middleware (fires on every request)
- Add proper auth events via NextAuth `events` config: `signIn`, `signOut`
- These call a backend endpoint to record the audit event
- Middleware logs: `auth.request_denied` (401/403 only)
- Handlers log: `user.onboarding_complete`, `user.profile_update`

### Issue 6 — Migration numbering ambiguous
**Verdict:** VALID
**Fix:** Since Phase 1 PR hasn't been merged yet, modify the Phase 1 migration to add `email_hash` column. NextAuth adapter migration is `002_nextauth_adapter`. Exact filenames only, no conditionals.

## Summary
- 2 CRITICAL issues fixed (adapter strategy, onboarding redirect)
- 3 MAJOR issues fixed (token claims, edge config split, audit semantics)
- 1 MINOR issue fixed (migration numbering)
