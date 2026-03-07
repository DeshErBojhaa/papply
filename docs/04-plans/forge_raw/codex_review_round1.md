## Summary
The plan is well-structured, but it has several **must-fix architecture/correctness gaps** around NextAuth v5 token behavior, magic-link semantics, and onboarding routing. The biggest problem is that the current plan assumes Go can validate a NextAuth session token as HS256 JWT directly, which is not true with default v5 behavior. It also misses required handling for email encryption and audit logging from your stated decisions/spec.

## Findings

1. **Issue**: Assumes NextAuth session token is directly usable as Go Bearer JWT (HS256), which is incorrect by default in v5  
   **Location**: 2A.2, 2C.*, 2E.3, “JWT strategy” notes throughout  
   **Severity**: **CRITICAL**  
   **Rationale**: NextAuth/Auth.js JWT session cookies are not the same as a portable backend access token by default. The plan’s core flow (NextAuth issues HS256 JWT, Go validates it) is not implementable as written.  
   **Suggested Fix**: Define an explicit backend access-token design:
   - Either add a **custom JWT encode/decode** strategy in NextAuth compatible with Go validation, or
   - Mint a separate backend access token in Next.js (signed HS256 with shared secret) and send that to Go.
   Include exact claims (`sub`, `email`, `exp`, `iat`, `iss`, `aud`) and where token is issued/rotated.

2. **Issue**: User identity (`sub`) generation is unstable and can create duplicate users  
   **Location**: 2A.2 (`token.sub = crypto.randomUUID()...`)  
   **Severity**: **CRITICAL**  
   **Rationale**: Generating random `sub` on first sign-in event without a durable identity mapping causes new IDs for returning users (especially without adapter-backed user linkage), breaking AUTH-03 and JIT user continuity.  
   **Suggested Fix**: Make `sub` deterministic and stable:
   - Use adapter-backed user ID from Auth.js DB, or
   - Map provider account/email -> internal user ID in persistent store.
   Remove random UUID generation in JWT callback.

3. **Issue**: Magic-link provider flow likely incomplete without required persistence/adaptor decisions  
   **Location**: 2A.1–2A.3, “no database adapter needed” implication in 2A.2 design notes  
   **Severity**: **CRITICAL**  
   **Rationale**: Email/magic-link auth requires verification token persistence/validation behavior. The plan does not define the adapter/tables/token store path, so the flow is at risk of not working.  
   **Suggested Fix**: Add explicit Auth.js adapter strategy and schema/migrations for verification tokens/accounts/users (or a custom token store implementation), and wire it into NextAuth config.

4. **Issue**: AUTH-01 (10-minute expiry) is not concretely implemented  
   **Location**: 2A.2 provider config, Business Rules checklist  
   **Severity**: **MAJOR**  
   **Rationale**: Plan claims default behavior satisfies 10 minutes, which is unsafe. You need explicit provider/token TTL configuration.  
   **Suggested Fix**: Set magic-link token TTL explicitly to 10 minutes in provider/config and add a test for expiry boundary behavior.

5. **Issue**: AUTH-02/AUTH-03 (first-time vs returning redirect) is not actually implemented in frontend routing  
   **Location**: 2E.2, 2E.5, 2E.6  
   **Severity**: **MAJOR**  
   **Rationale**: Middleware redirects authenticated users to `/dashboard` unconditionally; no onboarded-status check is implemented, despite phase scope requiring first-time vs returning detection now.  
   **Suggested Fix**: Add deterministic post-auth landing logic:
   - Resolve `onboarded` via backend call/session-enriched claim on sign-in callback,
   - Redirect new users to `/onboarding`, returning users to `/dashboard`.

6. **Issue**: `SessionProvider` usage in App Router is inaccurate as written  
   **Location**: 2E.1  
   **Severity**: **MAJOR**  
   **Rationale**: `SessionProvider` is a client component; root layout is server by default. Current snippet is likely invalid without a client wrapper.  
   **Suggested Fix**: Add `src/components/providers.tsx` with `'use client'` and wrap `SessionProvider` there; import that from server layout.

7. **Issue**: Email encryption/HMAC lookup decision is not implemented at all  
   **Location**: 2D.* (store/service/schema discussion)  
   **Severity**: **MAJOR**  
   **Rationale**: Tech decisions require AES-256-GCM + HMAC-SHA256 lookup, but plan uses plain `email` storage/queries. This is a direct inconsistency.  
   **Suggested Fix**: Add explicit implementation steps:
   - Crypto utility for encrypt/decrypt email and hash generation,
   - Schema fields/index strategy (`email_ciphertext`, `email_hash`, nonce/tag as needed),
   - Store methods updated to query by hash and decrypt only when needed,
   - Key rotation/error handling tests.

8. **Issue**: Audit logging for auth events is missing  
   **Location**: Entire plan (especially 2A, 2C, 2D, 2F)  
   **Severity**: **MAJOR**  
   **Rationale**: Given mention of `audit_log` and auth-critical operations, missing event capture leaves observability/compliance gap (sign-in success/failure, onboarding gate denials, sign-out).  
   **Suggested Fix**: Add auth audit events with schema and write points (middleware + handlers), plus tests verifying emission.

9. **Issue**: JWT validation snippet does not enforce HS256 specifically  
   **Location**: 2C.3  
   **Severity**: **MINOR**  
   **Rationale**: Code accepts any HMAC signing method, while decision says HS256 only.  
   **Suggested Fix**: Enforce `alg == HS256` explicitly and reject others.

10. **Issue**: Env var naming is inconsistent and confusing across frontend/backend  
    **Location**: 2A.2, 2A.4, 2A.5  
    **Severity**: **MINOR**  
    **Rationale**: Mixes `AUTH_*`, `NEXTAUTH_SECRET`, backend `JWT_SECRET`, and `RESEND_API_KEY` with unclear single source of truth, increasing misconfiguration risk.  
    **Suggested Fix**: Standardize env names by layer and add a mapping table in plan (frontend-only vs backend-only vs shared secret).

11. **Issue**: `api.ts` token extraction is unresolved and currently non-implementable as written  
    **Location**: 2E.3  
    **Severity**: **MINOR**  
    **Rationale**: Placeholder `/* extract JWT from session */` leaves a critical code path undefined.  
    **Suggested Fix**: Replace with a concrete, selected approach (prefer server-side proxy/BFF if keeping tokens out of client), and update acceptance criteria accordingly.

12. **Issue**: Conflicting route wiring guidance between `server.go` and `main.go`  
    **Location**: 2C.5 vs 2D.6  
    **Severity**: **SUGGESTION**  
    **Rationale**: Two different places are described as route registration points; this can cause duplication/confusion.  
    **Suggested Fix**: Choose one canonical composition point and update all steps to match project architecture.

## Overall Assessment
Good structure and sequencing, but **auth token architecture and identity stability must be corrected first**. If you fix items 1–5 and 7–8, the plan becomes implementation-ready and aligned with Phase 2 business rules.