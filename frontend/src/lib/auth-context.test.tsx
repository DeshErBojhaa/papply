import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AuthProvider, useAuth } from './auth-context';

// Exposes hook values into the DOM for assertions
function AuthConsumer() {
  const auth = useAuth();
  return (
    <div>
      <span data-testid="loading">{String(auth.isLoading)}</span>
      <span data-testid="authenticated">{String(auth.isAuthenticated)}</span>
      <span data-testid="onboarded">{String(auth.onboarded)}</span>
      <span data-testid="email">{auth.user?.email ?? ''}</span>
      <button onClick={() => void auth.refresh()}>refresh</button>
    </div>
  );
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe('AuthProvider', () => {
  it('starts in loading state', () => {
    // Fetch never resolves — loading stays true
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => {})),
    );
    render(
      <AuthProvider>
        <AuthConsumer />
      </AuthProvider>,
    );
    expect(screen.getByTestId('loading').textContent).toBe('true');
    expect(screen.getByTestId('authenticated').textContent).toBe('false');
  });

  it('sets authenticated state when session returns user', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValueOnce({
        json: async () => ({
          authenticated: true,
          onboarded: true,
          user: { id: 'u1', email: 'user@example.com' },
        }),
      }),
    );

    render(
      <AuthProvider>
        <AuthConsumer />
      </AuthProvider>,
    );

    await waitFor(() => expect(screen.getByTestId('loading').textContent).toBe('false'));
    expect(screen.getByTestId('authenticated').textContent).toBe('true');
    expect(screen.getByTestId('email').textContent).toBe('user@example.com');
    expect(screen.getByTestId('onboarded').textContent).toBe('true');
  });

  it('stays unauthenticated when session returns authenticated:false', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValueOnce({
        json: async () => ({ authenticated: false }),
      }),
    );

    render(
      <AuthProvider>
        <AuthConsumer />
      </AuthProvider>,
    );

    await waitFor(() => expect(screen.getByTestId('loading').textContent).toBe('false'));
    expect(screen.getByTestId('authenticated').textContent).toBe('false');
    expect(screen.getByTestId('email').textContent).toBe('');
  });

  it('handles fetch error gracefully — stays unauthenticated', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValueOnce(new Error('network down')));

    render(
      <AuthProvider>
        <AuthConsumer />
      </AuthProvider>,
    );

    await waitFor(() => expect(screen.getByTestId('loading').textContent).toBe('false'));
    expect(screen.getByTestId('authenticated').textContent).toBe('false');
  });

  it('refresh() re-fetches and updates state', async () => {
    const fetchMock = vi
      .fn()
      // First call (mount): unauthenticated
      .mockResolvedValueOnce({ json: async () => ({ authenticated: false }) })
      // Second call (refresh): authenticated
      .mockResolvedValueOnce({
        json: async () => ({
          authenticated: true,
          onboarded: false,
          user: { id: 'u2', email: 'refreshed@example.com' },
        }),
      });
    vi.stubGlobal('fetch', fetchMock);

    render(
      <AuthProvider>
        <AuthConsumer />
      </AuthProvider>,
    );

    await waitFor(() => expect(screen.getByTestId('loading').textContent).toBe('false'));
    expect(screen.getByTestId('authenticated').textContent).toBe('false');

    await userEvent.click(screen.getByRole('button', { name: 'refresh' }));

    await waitFor(() => expect(screen.getByTestId('authenticated').textContent).toBe('true'));
    expect(screen.getByTestId('email').textContent).toBe('refreshed@example.com');
  });
});
