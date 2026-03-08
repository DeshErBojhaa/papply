import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

const COOKIE_NAME = 'apply_session';
const publicRoutes = new Set(['/', '/auth/signin', '/auth/verify']);

function decodeJwtPayload(token: string): Record<string, unknown> | null {
  try {
    const [, payload] = token.split('.');
    if (!payload) return null;
    return JSON.parse(atob(payload)) as Record<string, unknown>;
  } catch {
    return null;
  }
}

export function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const token = request.cookies.get(COOKIE_NAME)?.value;
  const claims = token ? decodeJwtPayload(token) : null;
  const isAuthenticated = !!claims?.sub;
  const onboarded = claims?.onboarded === true;

  // Unauthenticated user on a protected route → sign in
  if (!isAuthenticated && !publicRoutes.has(pathname)) {
    const signInUrl = new URL('/auth/signin', request.url);
    signInUrl.searchParams.set('callbackUrl', pathname);
    return NextResponse.redirect(signInUrl);
  }

  // Authenticated user on public auth pages → redirect based on onboarding
  if (isAuthenticated && publicRoutes.has(pathname)) {
    const dest = onboarded ? '/dashboard' : '/onboarding';
    return NextResponse.redirect(new URL(dest, request.url));
  }

  // Authenticated but not onboarded, trying to access dashboard
  if (isAuthenticated && !onboarded && pathname.startsWith('/dashboard')) {
    return NextResponse.redirect(new URL('/onboarding', request.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: ['/((?!api|_next/static|_next/image|favicon.ico).*)'],
};
