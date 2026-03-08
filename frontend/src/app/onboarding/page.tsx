'use client';

import { useAuth } from '@/lib/auth-context';
import { signOut } from '@/lib/auth-actions';

export default function OnboardingPage() {
  const { user } = useAuth();

  return (
    <div className="flex min-h-screen items-center justify-center">
      <div className="text-center">
        <h1 className="text-2xl font-bold">Welcome to Apply!</h1>
        <p className="mt-2 text-muted-foreground">Onboarding flow coming in Phase 3.</p>
        <p className="mt-1 text-sm text-muted-foreground">Signed in as {user?.email}</p>
        <button
          onClick={() => signOut()}
          className="mt-4 rounded bg-red-500 px-4 py-2 text-white hover:bg-red-600"
        >
          Sign Out
        </button>
      </div>
    </div>
  );
}
