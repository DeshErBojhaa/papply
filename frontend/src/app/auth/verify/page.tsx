'use client';

import { Suspense, useEffect, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { Mail } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';
const RESEND_COOLDOWN = 60;

function VerifyEmailContent() {
  const params = useSearchParams();
  const email = params.get('email') ?? '';

  const [cooldown, setCooldown] = useState(0);
  const [resendError, setResendError] = useState<string | null>(null);
  const [resendSent, setResendSent] = useState(false);

  useEffect(() => {
    if (cooldown <= 0) return;
    const id = setTimeout(() => setCooldown((c) => c - 1), 1000);
    return () => clearTimeout(id);
  }, [cooldown]);

  async function handleResend() {
    if (!email || cooldown > 0) return;
    setResendError(null);
    setResendSent(false);
    try {
      const res = await fetch(`${API_BASE}/v1/auth/magic-link`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email }),
        credentials: 'include',
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        setResendError(body?.error?.message ?? 'Failed to resend');
        return;
      }
      setResendSent(true);
      setCooldown(RESEND_COOLDOWN);
    } catch {
      setResendError('Network error — please try again');
    }
  }

  return (
    <Card>
      <CardHeader className="space-y-3 text-center">
        <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-muted">
          <Mail className="h-6 w-6 text-muted-foreground" />
        </div>
        <CardTitle>Check your email</CardTitle>
      </CardHeader>

      <CardContent className="space-y-4 text-center">
        {email && <p className="text-sm font-medium">{email}</p>}
        <p className="text-sm text-muted-foreground">
          Click the link in the email to sign in. The link expires in 10 minutes.
        </p>

        {resendSent && <p className="text-sm text-green-600">Email resent!</p>}
        {resendError && (
          <p className="text-sm text-destructive">{resendError}</p>
        )}

        <Button
          variant="outline"
          className="w-full"
          onClick={handleResend}
          disabled={cooldown > 0}
        >
          {cooldown > 0 ? `Resend Email (${cooldown}s)` : 'Resend Email'}
        </Button>

        <p className="text-xs text-muted-foreground">
          Check your spam folder if you don&apos;t see it.
        </p>

        <Link
          href="/auth/signin"
          className="block text-sm text-muted-foreground underline-offset-4 hover:underline"
        >
          Use Different Email
        </Link>
      </CardContent>
    </Card>
  );
}

export default function VerifyEmailPage() {
  return (
    <Suspense>
      <VerifyEmailContent />
    </Suspense>
  );
}
