1. **MAJOR** — `token.onboarded` becomes stale after onboarding completion.  
   In **2A.4** / **2E.2**, onboarding status is fetched only at sign-in (`trigger === 'signIn'`) and then used by middleware redirects. After `POST /v1/users/me/onboarding`, the JWT claim is not refreshed, so users can keep getting redirected to `/onboarding` until re-auth/session refresh.

2. **MAJOR** — OAuth is marked optional, but config hard-requires env vars and will crash when unset.  
   In **2A.5**, `Google/GitHub` providers use `process.env.AUTH_* !` while **2A.8** says these vars are optional for local dev. Providers need conditional registration or startup validation logic that matches the documented optional behavior.

3. **MAJOR** — Proposed internal audit endpoint is insecure as currently described.  
   In **2F.3**, `POST /v1/internal/audit` is described as unauthenticated. If implemented this way, it allows unauthenticated audit-log injection/spam. It must be protected (shared secret/mTLS/network restriction) or deferred.

**Rating: NEEDS_WORK**