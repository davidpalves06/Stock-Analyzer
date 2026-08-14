type PlaceholderPageProps = {
  title: string;
};

export function PlaceholderPage({ title }: PlaceholderPageProps) {
  return (
    <>
      <header>
        <p className="mb-3 text-sm font-medium text-primary">Workspace</p>
        <h1 className="text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
          {title}
        </h1>
      </header>

      <div className="mt-10 flex flex-1 items-center justify-center rounded-xl border border-dashed border-border bg-card/50 p-8 text-center">
        <p className="text-sm text-muted-foreground">
          {title} content will be added here.
        </p>
      </div>
    </>
  );
}
