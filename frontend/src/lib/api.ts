export const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

interface ErrorBody {
  error?: { code?: string; message?: string };
}

async function apiFetch<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...((options.headers as Record<string, string>) ?? {}),
    },
  });

  if (!response.ok) {
    const body = (await response.json().catch(() => ({}))) as ErrorBody;
    const error = new ApiError(
      response.status,
      body?.error?.code ?? 'unknown',
      body?.error?.message ?? response.statusText,
    );

    if (response.status === 403 && body?.error?.code === 'forbidden') {
      if (typeof window !== 'undefined') {
        window.location.href = '/onboarding';
      }
    }

    if (response.status === 401) {
      if (typeof window !== 'undefined') {
        window.location.href = '/auth/signin';
      }
    }

    throw error;
  }

  return response.json() as Promise<T>;
}

interface UserResponse {
  id: string;
  email: string;
  name: string;
  plan_tier: string;
  region: string;
  preferred_roles: string[];
  skills: string[];
  seniority: string;
  remote_pref: string;
  employment_pref: string;
  onboarded: boolean;
  created_at: string;
  updated_at: string;
}

interface UpdateProfileRequest {
  name?: string;
  region?: string;
  preferred_roles?: string[];
  skills?: string[];
  seniority?: string;
  remote_pref?: string;
  employment_pref?: string;
}

export const api = {
  getProfile: () => apiFetch<UserResponse>('/v1/users/me'),
  updateProfile: (data: UpdateProfileRequest) =>
    apiFetch<UserResponse>('/v1/users/me', { method: 'PUT', body: JSON.stringify(data) }),
  completeOnboarding: () =>
    apiFetch<{ message: string }>('/v1/users/me/onboarding', { method: 'POST' }),
};
