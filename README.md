# apply

AI agent to automate your job application process

## Config

- `DATABASE_URL`: Postgres connection string (required for `cmd/api` and `cmd/worker`).
- `REMOTEOK_ENABLED`: Enable/disable RemoteOK feed (`true` by default).
- `GREENHOUSE_BOARDS`: Comma-separated Greenhouse board tokens.
- `LEVER_SITES`: Comma-separated Lever site slugs.
- `ASHBY_BOARDS`: Comma-separated Ashby job board names.
- `LINKEDIN_PARTNER_KEY`: Partner key for LinkedIn source access.
- `INDEED_PARTNER_KEY`: Partner key for Indeed source access.
- `APPROVED_JOB_SOURCES`: Comma-separated source allowlist for worker policy enforcement.
- `SOURCE_USER_AGENT`: User agent applied to HTTP source connectors (`apply-worker/1.0` by default).
