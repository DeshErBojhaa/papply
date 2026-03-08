'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Github } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

const signInSchema = z.object({
  email: z.string().email('Please enter a valid email address'),
});
type SignInValues = z.infer<typeof signInSchema>;

export default function SignInPage() {
  const router = useRouter();
  const [apiError, setApiError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SignInValues>({ resolver: zodResolver(signInSchema) });

  async function onSubmit(values: SignInValues) {
    setApiError(null);
    try {
      const res = await fetch(`${API_BASE}/v1/auth/magic-link`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: values.email }),
        credentials: 'include',
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        setApiError(body?.error?.message ?? 'Failed to send magic link');
        return;
      }
      router.push(`/auth/verify?email=${encodeURIComponent(values.email)}`);
    } catch {
      setApiError('Network error — please try again');
    }
  }

  const googleEnabled = process.env.NEXT_PUBLIC_AUTH_GOOGLE_ENABLED === 'true';
  const githubEnabled = process.env.NEXT_PUBLIC_AUTH_GITHUB_ENABLED === 'true';

  return (
    <Card>
      <CardHeader className="space-y-1 text-center">
        <p className="text-2xl font-bold">Apply</p>
        <CardTitle className="text-xl font-semibold">Welcome back</CardTitle>
      </CardHeader>

      <CardContent className="space-y-4">
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-3">
          <div className="space-y-1">
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              placeholder="you@example.com"
              autoComplete="email"
              {...register('email')}
            />
            {errors.email && (
              <p className="text-sm text-destructive">{errors.email.message}</p>
            )}
            {apiError && (
              <p className="text-sm text-destructive">{apiError}</p>
            )}
          </div>

          <Button type="submit" className="w-full" disabled={isSubmitting}>
            {isSubmitting ? 'Sending…' : 'Send Magic Link'}
          </Button>
        </form>

        {(googleEnabled || githubEnabled) && (
          <>
            <div className="relative">
              <Separator />
              <span className="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 bg-card px-2 text-xs text-muted-foreground">
                or continue with
              </span>
            </div>

            <div className="flex flex-col gap-2">
              {googleEnabled && (
                <Button
                  variant="outline"
                  className="w-full"
                  onClick={() => {
                    window.location.href = `${API_BASE}/v1/auth/google`;
                  }}
                >
                  {/* Simple "G" text since we're not adding a Google SVG dep */}
                  <span className="mr-2 font-bold">G</span>
                  Continue with Google
                </Button>
              )}
              {githubEnabled && (
                <Button
                  variant="outline"
                  className="w-full"
                  onClick={() => {
                    window.location.href = `${API_BASE}/v1/auth/github`;
                  }}
                >
                  <Github className="mr-2 h-4 w-4" />
                  Continue with GitHub
                </Button>
              )}
            </div>
          </>
        )}

        <p className="text-center text-xs text-muted-foreground">
          By signing in, you agree to our Terms and Privacy Policy.
        </p>
      </CardContent>
    </Card>
  );
}
