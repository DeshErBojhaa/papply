import Link from 'next/link';
import { Hero } from '@/components/landing/hero';
import { Features } from '@/components/landing/features';

export default function LandingPage() {
  return (
    <div className="mx-auto max-w-5xl px-6">
      {/* Nav */}
      <nav className="flex items-center justify-between py-6">
        <span className="text-xl font-bold tracking-tight">Apply</span>
        <Link
          href="/auth/signin"
          className="inline-flex h-8 items-center justify-center rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground transition-all hover:bg-primary/80"
        >
          Get Started
        </Link>
      </nav>

      {/* Hero + Features */}
      <Hero />
      <Features />
    </div>
  );
}
