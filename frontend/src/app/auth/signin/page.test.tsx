import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import SignInPage from './page';

const mockPush = vi.fn();

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: mockPush }),
}));

beforeEach(() => {
  mockPush.mockClear();
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe('SignInPage', () => {
  it('renders email input and submit button', () => {
    render(<SignInPage />);
    expect(screen.getByLabelText(/email/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /send magic link/i })).toBeInTheDocument();
  });

  it('shows validation error for invalid email', async () => {
    render(<SignInPage />);
    // Set value directly and submit the form — more reliable than userEvent.type on email inputs
    const input = screen.getByLabelText(/email/i);
    fireEvent.change(input, { target: { value: 'notanemail' } });
    fireEvent.submit(input.closest('form')!);
    expect(await screen.findByText(/valid email/i)).toBeInTheDocument();
  });

  it('redirects to /auth/verify on successful submission', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValueOnce({ ok: true }));

    render(<SignInPage />);
    const user = userEvent.setup();
    await user.type(screen.getByLabelText(/email/i), 'user@example.com');
    await user.click(screen.getByRole('button', { name: /send magic link/i }));

    await waitFor(() =>
      expect(mockPush).toHaveBeenCalledWith(
        expect.stringContaining('/auth/verify?email=user%40example.com'),
      ),
    );
  });

  it('shows API error message when server responds with error', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValueOnce({
        ok: false,
        json: async () => ({ error: { message: 'Too many requests' } }),
      }),
    );

    render(<SignInPage />);
    const user = userEvent.setup();
    await user.type(screen.getByLabelText(/email/i), 'user@example.com');
    await user.click(screen.getByRole('button', { name: /send magic link/i }));

    expect(await screen.findByText('Too many requests')).toBeInTheDocument();
    expect(mockPush).not.toHaveBeenCalled();
  });

  it('shows network error message on fetch failure', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValueOnce(new Error('network')));

    render(<SignInPage />);
    const user = userEvent.setup();
    await user.type(screen.getByLabelText(/email/i), 'user@example.com');
    await user.click(screen.getByRole('button', { name: /send magic link/i }));

    expect(await screen.findByText(/network error/i)).toBeInTheDocument();
  });

  it('does not show OAuth buttons when providers are disabled', () => {
    render(<SignInPage />);
    expect(screen.queryByText(/continue with google/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/continue with github/i)).not.toBeInTheDocument();
  });
});
