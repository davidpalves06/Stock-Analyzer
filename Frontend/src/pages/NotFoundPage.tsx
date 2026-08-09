import { Link } from "react-router-dom";

export function NotFoundPage() {
  return (
    <section aria-labelledby="not-found-title">
      <p className="mb-3 text-sm font-medium text-primary">Error</p>
      <h1
        className="text-3xl font-semibold tracking-tight text-foreground sm:text-4xl"
        id="not-found-title"
      >
        Page not found
      </h1>
      <p className="mt-4 text-sm text-muted-foreground">
        The page you requested does not exist.
      </p>
      <Link
        className="mt-6 inline-flex min-h-11 items-center rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
        to="/"
      >
        Return home
      </Link>
    </section>
  );
}
