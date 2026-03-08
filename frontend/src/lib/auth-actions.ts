import { API_BASE } from './api';

export async function sendMagicLink(email: string): Promise<{ ok: boolean; error?: string }> {
  try {
    const res = await fetch(`${API_BASE}/v1/auth/magic-link`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email }),
      credentials: 'include',
    });
    if (!res.ok) {
      const body = (await res.json().catch(() => ({}))) as { error?: { message?: string } };
      return { ok: false, error: body?.error?.message ?? 'Failed to send email' };
    }
    return { ok: true };
  } catch {
    return { ok: false, error: 'Network error — please try again' };
  }
}

export function signInWithGoogle() {
  window.location.href = `${API_BASE}/v1/auth/google`;
}

export function signInWithGitHub() {
  window.location.href = `${API_BASE}/v1/auth/github`;
}

export async function signOut(): Promise<void> {
  try {
    await fetch(`${API_BASE}/v1/auth/signout`, {
      method: 'POST',
      credentials: 'include',
    });
  } finally {
    // Always redirect, even if the network request fails — the cookie will expire naturally.
    window.location.href = '/';
  }
}
