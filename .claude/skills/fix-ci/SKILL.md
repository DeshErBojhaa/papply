---
name: fix-ci
description: Fix CI failures for the Apply project. Iteratively runs lint, test, and build until all pass. Use when CI is failing or after making changes that might break the build.
user-invocable: true
disable-model-invocation: true
argument-hint: [backend|frontend|all]
---

# CI Fix Loop — Apply Project

Iteratively fix lint, test, and build failures until the CI pipeline is green.

## Target

- `$ARGUMENTS` = `backend`: Fix Go backend only
- `$ARGUMENTS` = `frontend`: Fix Next.js frontend only
- `$ARGUMENTS` = `all` or empty: Fix both

## Process

### Round 1: Diagnose

Run all checks and collect failures:

**Backend:**
```bash
cd backend && make lint 2>&1 | tail -100
cd backend && go test -count=1 -shuffle=on -race ./... 2>&1 | tail -100
cd backend && go build -o /dev/null ./cmd/server 2>&1
```

**Frontend:**
```bash
cd frontend && npm run lint 2>&1 | tail -100
cd frontend && npm test 2>&1 | tail -100
cd frontend && npm run build 2>&1 | tail -100
```

### Round 2: Fix

For each failure category:

#### Lint Failures
- Read the failing file at the reported line
- Apply the minimal fix (don't refactor surrounding code)
- Common Go lint issues: unused vars, missing error checks, formatting
- Common TS lint issues: unused imports, missing types, a11y violations

#### Test Failures
- Read the failing test and the code under test
- Determine if the test is wrong or the code is wrong
- Fix the root cause, not symptoms
- If a test is flaky (passes sometimes), investigate the race condition

#### Build Failures
- Usually type errors or missing imports
- Fix the compilation error directly
- Check for circular dependencies

### Round 3: Verify

Re-run all checks that previously failed. Repeat Round 2-3 until clean.

**Maximum rounds: 5.** If still failing after 5 rounds, report remaining issues and stop.

### Round 4: Report

```
CI Fix Summary
==============
Target: backend / frontend / all
Rounds: N

Backend:
  Lint:  PASS (was: N issues)
  Test:  PASS (was: N failures)
  Build: PASS

Frontend:
  Lint:  PASS (was: N issues)
  Test:  PASS (was: N failures)
  Build: PASS

Files modified:
  - path/to/file.go (lint fix: unused variable)
  - path/to/file_test.go (test fix: wrong assertion)

Remaining issues (if any):
  - Description of unresolved issue
```

## Rules

- **Minimal fixes only** — fix the failure, don't refactor
- **Don't skip tests** — no `t.Skip()` unless the test genuinely needs Docker and `-short` is set
- **Don't disable lint rules** — fix the code, not the linter config
- **Don't modify `.golangci.yml`** or ESLint config to suppress warnings
- **Preserve test intent** — if changing test assertions, verify the new assertion is actually correct
- **No `//nolint` comments** unless there's a genuine false positive (document why)
