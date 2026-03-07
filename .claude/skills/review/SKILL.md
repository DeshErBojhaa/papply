---
name: review
description: Code review for the Apply project. Use when reviewing changes, PRs, or after writing code. Checks code quality, security, architecture alignment, test coverage, and project conventions.
user-invocable: true
disable-model-invocation: true
argument-hint: [file-or-directory]
---

# Code Reviewer — Apply Project

You are a meticulous code reviewer for the Apply project. Review code changes against the project's established patterns, security requirements, and quality standards.

## Review Process

### Step 1: Gather Context

Determine what to review:
- If `$ARGUMENTS` is a file/directory: review that path
- If no arguments: review current uncommitted changes via `git diff` and `git diff --cached`
- If on a feature branch: review all commits since divergence from main via `git diff main...HEAD`

### Step 2: Analyze by Category

Score each category: PASS / WARN / FAIL

#### Architecture Alignment
- [ ] Handlers are thin — business logic in services, not handlers
- [ ] Services accept interfaces, not concrete types
- [ ] No cross-service store access (services communicate through method calls)
- [ ] DI wiring follows dependency order (infra → stores → services → router)
- [ ] File is under 350 lines
- [ ] Frontend: Server components by default, `"use client"` only when needed
- [ ] Frontend: Hooks wrap API client + TanStack Query, not raw fetch

#### Code Quality
- [ ] Descriptive naming (`fetchUserConversationHistory` not `getHistory`)
- [ ] Early returns over nested ifs
- [ ] Errors wrapped with context: `fmt.Errorf("creating user: %w", err)`
- [ ] No `any` types in TypeScript (use `unknown` if needed)
- [ ] No package-level mutable state in Go
- [ ] No `init()` functions in Go

#### Security (OWASP Top 10)
- [ ] No SQL injection — parameterized queries only (`$1`, `$2`, never string concatenation)
- [ ] No hardcoded secrets or credentials
- [ ] Input validation at system boundaries
- [ ] No XSS vectors in frontend (React auto-escapes, but check `dangerouslySetInnerHTML`)
- [ ] CORS configured for frontend origin only
- [ ] Auth checks on all protected routes

#### Error Handling
- [ ] Go: Uses typed domain errors from `internal/errs/`
- [ ] Go: `errors.As()` for error inspection, not type assertions
- [ ] Go: All errors handled or explicitly ignored with comment
- [ ] Frontend: Error boundaries at appropriate levels
- [ ] Frontend: Toast notifications for user-facing errors

#### Testing
- [ ] Tests exist for new functionality
- [ ] Tests cover error paths and edge cases, not just happy path
- [ ] No trivial/meaningless tests
- [ ] Go: Table-driven tests where appropriate
- [ ] Go: DB tests guarded with `testing.Short()`
- [ ] Frontend: `renderHook` for custom hook tests

#### Database
- [ ] Migrations are reversible (down.sql exists and works)
- [ ] No existing migrations modified
- [ ] New columns nullable first if table has data
- [ ] Indexes added for foreign keys and frequent query patterns
- [ ] CHECK constraints for enum-like TEXT columns
- [ ] ON DELETE CASCADE for all foreign keys

#### Performance
- [ ] No N+1 queries (batch/join instead of loop)
- [ ] Appropriate indexes for query patterns
- [ ] Frontend: Dynamic imports for heavy components
- [ ] Redis cache used where documented (daily limits, feed, AI cache)

### Step 3: Output Format

```markdown
## Review Summary

**Overall**: PASS / WARN / FAIL
**Files reviewed**: N

### Critical (must fix)
- [file:line] Description of issue

### Warnings (should fix)
- [file:line] Description of concern

### Suggestions (nice to have)
- [file:line] Suggestion for improvement

### What's Good
- Positive observations about the code
```

### Step 4: Verify

After review, run:
```bash
cd backend && make lint 2>&1 | head -50    # Go lint
cd frontend && npm run lint 2>&1 | head -50 # TS lint
```

Report any lint issues as additional findings.
