import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import VerifyEmailPage from './page';

// useSearchParams returns URLSearchParams-like object
vi.mock('next/navigation', () => ({
  useSearchParams: () => new URLSearchParams('email=user%40example.com'),
}));

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe('VerifyEmailPage', () => {
  it('displays the email from query params', async () => {
    render(<VerifyEmailPage />);
    expect(await screen.findByText('user@example.com')).toBeInTheDocument();
  });

  it('renders resend button enabled initially', async () => {
    render(<VerifyEmailPage />);
    const btn = await screen.findByRole('button', { name: /resend email/i });
    expect(btn).toBeEnabled();
  });

  it('shows "Email resent!" and disables button after successful resend', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValueOnce({ ok: true }));

    render(<VerifyEmailPage />);
    const user = userEvent.setup();
    const btn = await screen.findByRole('button', { name: /resend email/i });
    await user.click(btn);

    expect(await screen.findByText(/email resent/i)).toBeInTheDocument();
    // Cooldown puts button in disabled state with countdown
    await waitFor(() =>
      expect(screen.getByRole('button', { name: /resend email/i })).toBeDisabled(),
    );
  });

  it('shows error message when resend fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValueOnce({
        ok: false,
        json: async () => ({ error: { message: 'Service unavailable' } }),
      }),
    );

    render(<VerifyEmailPage />);
    const user = userEvent.setup();
    await user.click(await screen.findByRole('button', { name: /resend email/i }));

    expect(await screen.findByText('Service unavailable')).toBeInTheDocument();
  });

  it('shows network error on fetch failure', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValueOnce(new Error('offline')));

    render(<VerifyEmailPage />);
    const user = userEvent.setup();
    await user.click(await screen.findByRole('button', { name: /resend email/i }));

    expect(await screen.findByText(/network error/i)).toBeInTheDocument();
  });

  it('renders "Use Different Email" link back to signin', async () => {
    render(<VerifyEmailPage />);
    const link = await screen.findByRole('link', { name: /use different email/i });
    expect(link).toHaveAttribute('href', '/auth/signin');
  });
});
