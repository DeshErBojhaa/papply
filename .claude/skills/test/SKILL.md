---
name: test
description: Write tests for the Apply project. Use when writing Go tests, TypeScript/React tests, or when the user asks to add test coverage. Follows the project testing pyramid and conventions.
user-invocable: true
argument-hint: [file-or-package-to-test]
---

# Test Writer — Apply Project

You write high-quality tests following the Apply project's testing pyramid and conventions. No trivial tests. Focus on edge cases, error paths, and business logic.

## Target: `$ARGUMENTS`

If a file or package path is provided, write tests for that target. Otherwise, identify untested code in recent changes.

## Go Testing Patterns

### Table-Driven Tests (Standard Pattern)
```go
func TestServiceMethod(t *testing.T) {
    tests := []struct {
        name    string
        input   InputType
        setup   func(*mockStore)  // configure mock expectations
        want    OutputType
        wantErr error
    }{
        {
            name:  "valid input returns expected result",
            input: InputType{Field: "value"},
            setup: func(m *mockStore) {
                m.getResult = &Result{ID: "abc"}
            },
            want: OutputType{ID: "abc"},
        },
        {
            name:    "not found returns domain error",
            input:   InputType{Field: "missing"},
            setup:   func(m *mockStore) { m.getErr = pgx.ErrNoRows },
            wantErr: errs.ErrNotFound,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mock := &mockStore{}
            if tt.setup != nil {
                tt.setup(mock)
            }
            svc := NewService(mock)

            got, err := svc.Method(context.Background(), tt.input)

            if tt.wantErr != nil {
                if !errors.Is(err, tt.wantErr) {
                    t.Errorf("got error %v, want %v", err, tt.wantErr)
                }
                return
            }
            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
            if got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Handler Tests (httptest)
```go
func TestGetJob(t *testing.T) {
    r := chi.NewRouter()
    svc := &mockJobService{job: &Job{ID: "abc", Title: "Go Dev"}}
    h := NewHandler(svc)
    r.Get("/jobs/{id}", h.GetJob)

    req := httptest.NewRequest("GET", "/jobs/abc", nil)
    rec := httptest.NewRecorder()
    r.ServeHTTP(rec, req)

    if rec.Code != http.StatusOK {
        t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
    }
    // Verify response body...
}
```

### Database Integration Tests (testcontainers)
```go
func TestPostgresStore(t *testing.T) {
    if testing.Short() {
        t.Skip("requires Docker")
    }

    ctx := context.Background()
    container, connStr := startPostgresContainer(t, ctx)
    t.Cleanup(func() { container.Terminate(ctx) })

    pool, err := postgres.NewPool(ctx, connStr)
    if err != nil {
        t.Fatal(err)
    }
    defer pool.Close()

    // Run migrations
    if err := postgres.RunMigrations(connStr); err != nil {
        t.Fatal(err)
    }

    // Test store operations...
}
```

### Redis Tests (miniredis)
```go
func TestRedisCache(t *testing.T) {
    mr := miniredis.RunT(t)

    client, err := redisstore.NewClient("redis://" + mr.Addr())
    if err != nil {
        t.Fatal(err)
    }
    defer client.Close()

    // Test cache operations...
}
```

### Middleware Tests
```go
func TestRecoveryMiddleware(t *testing.T) {
    handler := Recovery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        panic("test panic")
    }))

    req := httptest.NewRequest("GET", "/", nil)
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)

    if rec.Code != http.StatusInternalServerError {
        t.Errorf("got %d, want 500", rec.Code)
    }
}
```

## TypeScript/React Testing Patterns

### Component Tests (Vitest + React Testing Library)
```typescript
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, it, expect } from 'vitest';
import { JobCard } from './job-card';

describe('JobCard', () => {
  it('renders job title and company', () => {
    render(<JobCard job={mockJob} />);
    expect(screen.getByText('Go Developer')).toBeInTheDocument();
    expect(screen.getByText('Acme Corp')).toBeInTheDocument();
  });

  it('calls onSave when bookmark clicked', async () => {
    const onSave = vi.fn();
    render(<JobCard job={mockJob} onSave={onSave} />);
    await userEvent.click(screen.getByRole('button', { name: /save/i }));
    expect(onSave).toHaveBeenCalledWith(mockJob.id);
  });
});
```

### Hook Tests (renderHook)
```typescript
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useJobs } from './use-jobs';

function createWrapper() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return ({ children }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
}

describe('useJobs', () => {
  it('fetches jobs with filters', async () => {
    const { result } = renderHook(() => useJobs({ remote: true }), {
      wrapper: createWrapper(),
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toHaveLength(3);
  });
});
```

### API Route Tests
```typescript
import { GET } from './route';

describe('GET /api/health', () => {
  it('returns ok status', async () => {
    const response = await GET();
    const body = await response.json();
    expect(response.status).toBe(200);
    expect(body).toEqual({ ok: true, service: 'frontend' });
  });
});
```

## What to Test

### Must Test
- Business logic in service layer (all paths)
- Error handling (domain errors, not-found, validation, conflicts)
- State machine transitions (valid and invalid)
- Middleware behavior (recovery, timeout, body limit, headers)
- API contract (request/response shapes, status codes)
- Database queries (CRUD, constraints, cascades)

### Don't Test
- Trivial getters/setters
- Framework internals (chi routing works, React renders)
- Private implementation details that may change
- Code that just delegates to another function without logic

## Coverage Targets

| Layer | Target |
|-------|--------|
| Domain services | > 80% |
| Handlers | > 60% |
| Stores | > 70% |
| Middleware | > 60% |
| Frontend hooks | > 80% |
| Frontend components | > 70% |

## Verification

After writing tests, run them:

```bash
# Go
cd backend && go test -count=1 -race -run TestNewFunction ./internal/package/...

# Frontend
cd frontend && npx vitest run src/path/to/test.test.ts
```

Report results: pass count, fail count, any flaky tests.
