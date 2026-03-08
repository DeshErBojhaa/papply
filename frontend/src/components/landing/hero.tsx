import Link from 'next/link';

export function Hero() {
  return (
    <section className="flex flex-col items-center gap-6 py-20 text-center">
      <div className="inline-flex items-center rounded-full border border-border bg-muted px-4 py-1.5 text-sm text-muted-foreground">
        5 credits on signup · 1 credit per application
      </div>

      <h1 className="max-w-3xl text-4xl font-bold tracking-tight sm:text-5xl md:text-6xl">
        Stop applying.{' '}
        <span className="text-primary">Start getting hired.</span>
      </h1>

      <p className="max-w-xl text-lg text-muted-foreground">
        AI-powered job discovery and application assistant. Find the right roles,
        write better cover letters, and apply faster — all with your approval at
        every step.
      </p>

      <div className="flex flex-col gap-3 sm:flex-row">
        <Link
          href="/auth/signin"
          className="inline-flex h-9 items-center justify-center rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground transition-all hover:bg-primary/80"
        >
          Start Free
        </Link>
        <a
          href="#features"
          className="inline-flex h-9 items-center justify-center rounded-lg border border-border bg-background px-4 text-sm font-medium transition-all hover:bg-muted"
        >
          See How It Works
        </a>
      </div>
    </section>
  );
}
