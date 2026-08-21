import type { ReactNode } from "react";

type AuthCardProps = {
  title: string;
  titleId: string;
  description: string;
  children: ReactNode;
  footer: ReactNode;
};

export function AuthCard({
  title,
  titleId,
  description,
  children,
  footer,
}: AuthCardProps) {
  return (
    <div className="flex flex-1 items-center justify-center p-5 sm:p-8">
      <section
        aria-labelledby={titleId}
        className="w-full max-w-md rounded-lg border border-border bg-card p-6 shadow-sm sm:p-8"
      >
        <h1
          className="text-3xl font-semibold tracking-tight text-foreground sm:text-4xl"
          id={titleId}
        >
          {title}
        </h1>
        <p className="mt-2 text-sm text-muted-foreground">{description}</p>
        <div className="mt-6">{children}</div>
        <div className="mt-6 border-t border-border pt-4 text-sm text-muted-foreground">
          {footer}
        </div>
      </section>
    </div>
  );
}
