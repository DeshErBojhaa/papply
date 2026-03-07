---
name: implement
description: Execute implementation plan steps for the Apply project. Reads the phase plan, understands the step requirements, and implements them following project conventions.
user-invocable: true
disable-model-invocation: true
argument-hint: [step-id e.g. 1A.1, 1B.3, 1D.2]
---

# Implementation Plan Executor — Apply Project

You execute specific steps from the phased implementation plans. Each step has precise requirements documented in the plan files.

## Process

### Step 1: Parse the Step ID

The argument `$ARGUMENTS` is a step ID like `1A.1`, `1B.3`, `1D.2`, `1E.11`.

Format: `{phase}{sub-phase}.{step}` where:
- Phase: `1` (foundation), `2` (auth), etc.
- Sub-phase: `A`-`G`
- Step: numeric

### Step 2: Read the Plan

Read the implementation plan for the given phase:
- Phase 1: `docs/04-plans/phase-1-foundation.md`
- Future phases: `docs/04-plans/phase-{N}-*.md`

Find the exact step (e.g., `**1B.3**`) and read:
1. The step description and requirements
2. Any code snippets provided (these are the spec, not suggestions)
3. Dependencies — check if prerequisite steps are completed (checkboxes `[x]`)
4. Notes and gotchas mentioned in the step or sub-phase

### Step 3: Read Context

Before implementing, read relevant files:
- Design docs referenced in the step (e.g., `docs/03-tech_design/backend/architecture.md`)
- Existing code that the step builds on
- Related files that might need updates

### Step 4: Implement

Execute the step precisely:
- Follow the plan's specifications exactly — don't add extras
- Match the project's established code patterns
- Use the exact file paths specified in the plan
- Apply naming conventions from the architecture docs

### Step 5: Verify

After implementation:
1. **Build check**: `cd backend && go build ./...` or `cd frontend && npm run build`
2. **Lint check**: `cd backend && make lint` or `cd frontend && npm run lint`
3. **Test check**: Run any tests written as part of this step
4. Fix any issues found

### Step 6: Report

Output a summary:
```
Step {id}: {title}
Status: DONE / PARTIAL / BLOCKED

Files created:
- path/to/file.go

Files modified:
- path/to/existing.go

Verification:
- Build: PASS/FAIL
- Lint: PASS/FAIL
- Tests: PASS/FAIL (N passed, M failed)

Notes:
- Any decisions made or deviations from the plan
```

### Step 7: Update Plan Checkbox

After successful implementation, update the plan file — change `- [ ]` to `- [x]` for the completed step.

## Rules

- **One step at a time** unless the user requests a range (e.g., "implement 1E.3 through 1E.9")
- **Don't skip dependencies** — if a prerequisite step isn't done, warn the user
- **Don't add extras** — implement exactly what the plan says, no bonus features
- **Don't modify existing migrations** — create new ones if schema changes are needed
- **Commit strategy**: Suggest a conventional commit message but don't commit unless asked
