const features = [
  {
    title: 'Smart Discovery',
    description:
      'Jobs sourced directly from Greenhouse, Lever, Ashby, and RemoteOK — no scrapers, no stale listings.',
  },
  {
    title: 'AI Cover Letters',
    description:
      'Personalized cover letters written for each role based on your resume, skills, and the job description.',
  },
  {
    title: "You're In Control",
    description:
      'Every application requires your explicit approval. We never submit anything without you reviewing it first.',
  },
];

export function Features() {
  return (
    <section id="features" className="py-20">
      <div className="grid gap-8 md:grid-cols-3">
        {features.map((feature) => (
          <div
            key={feature.title}
            className="rounded-xl border border-border bg-card p-6 shadow-sm"
          >
            <h3 className="mb-2 text-lg font-semibold">{feature.title}</h3>
            <p className="text-sm text-muted-foreground">{feature.description}</p>
          </div>
        ))}
      </div>
    </section>
  );
}
