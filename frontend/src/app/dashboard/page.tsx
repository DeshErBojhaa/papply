'use client';

import { useAuth } from '@/lib/auth-context';
import { signOut } from '@/lib/auth-actions';

export default function DashboardPage() {
  const { user } = useAuth();

  return (
    <div className="p-8">
      <h1 className="text-2xl font-bold">Dashboard</h1>
      <p className="mt-2 text-muted-foreground">Signed in as {user?.email}</p>
      <button
        onClick={() => void signOut()}
        className="mt-4 rounded bg-destructive px-4 py-2 text-sm font-medium text-white hover:opacity-90"
      >
        Sign Out
      </button>
    </div>
  );
}
