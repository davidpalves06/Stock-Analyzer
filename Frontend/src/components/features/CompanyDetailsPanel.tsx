import { useEffect, useState } from "react";
import { Building2 } from "lucide-react";

import { CompanyDescriptionDialog } from "@/components/features/CompanyDescriptionDialog";

type CompanyOverview = {
  Symbol: string;
  Name: string;
  Description: string;
  Exchange: string;
  Currency: string;
  Sector: string;
  Industry: string;
  MarketCapitalization: string;
};

type DetailedCompanyResponse = {
  overview: CompanyOverview | null;
};

const COMPANY_DETAILS_ENDPOINT = "http://localhost:8080/company";

function displayValue(value: string | undefined) {
  return value?.trim() || "Not available";
}

type CompanyDetailsPanelProps = {
  ticker: string;
};

export function CompanyDetailsPanel({ ticker }: CompanyDetailsPanelProps) {
  const [overview, setOverview] = useState<CompanyOverview | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [isDescriptionOpen, setIsDescriptionOpen] = useState(false);

  useEffect(() => {
    const controller = new AbortController();

    setOverview(null);
    setIsLoading(true);
    setError(null);
    setIsDescriptionOpen(false);

    fetch(
      `${COMPANY_DETAILS_ENDPOINT}/${encodeURIComponent(ticker)}/detailed`,
      { signal: controller.signal },
    )
      .then(async (response) => {
        if (!response.ok) {
          throw new Error("Unable to load company information.");
        }

        return (await response.json()) as DetailedCompanyResponse;
      })
      .then((data) => {
        if (!data.overview) {
          throw new Error("Company information is not available.");
        }

        setOverview(data.overview);
      })
      .catch((requestError) => {
        if (requestError instanceof DOMException && requestError.name === "AbortError") {
          return;
        }

        setError(
          requestError instanceof Error
            ? requestError.message
            : "Unable to load company information.",
        );
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setIsLoading(false);
        }
      });

    return () => controller.abort();
  }, [ticker]);

  if (isLoading) {
    return (
      <section aria-busy="true" aria-live="polite" className="mt-10 pt-10">
        <p className="text-sm text-muted-foreground">Loading company information…</p>
      </section>
    );
  }

  if (error || !overview) {
    return (
      <section
        aria-live="polite"
        className="mt-10 pt-10"
        role="alert"
      >
        <p className="text-sm text-destructive">
          {error ?? "Company information is not available."}
        </p>
      </section>
    );
  }

  const details = [
    ["Exchange", overview.Exchange],
    ["Currency", overview.Currency],
    ["Sector", overview.Sector],
    ["Industry", overview.Industry],
    ["Market cap", overview.MarketCapitalization],
  ] as const;

  return (
    <section
      aria-labelledby="company-details-title"
      className="mt-10 px-5"
    >
      <header className="flex flex-row gap-5 pb-8 border-b border-border items-stretch">
        <div
          aria-hidden="true"
          className="flex size-20 shrink-0 items-center justify-center rounded-2xl bg-primary/10 text-primary ring-1 ring-primary/20 h-auto w-30 self-stretch"
        >
          <Building2 className="size-16" strokeWidth={1.75} />
        </div>
        <div className="min-w-0">
          <h2
            className="text-3xl font-semibold tracking-tight text-foreground text-nowrap sm:text-4xl"
            id="company-details-title"
          >
            {displayValue(overview.Name)}
          </h2>
          <p className="mt-2 text-base font-medium text-muted-foreground">
            {displayValue(overview.Symbol)}
          </p>
          <button
            className="mt-5 min-h-11 rounded-lg border border-primary/30 px-4 text-sm font-medium text-primary transition-colors hover:bg-primary/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            onClick={() => setIsDescriptionOpen(true)}
            type="button"
          >
            View full description
          </button>
        </div>
      </header>

      <dl className="mx-auto mt-8 grid w-full grid-cols-[repeat(auto-fit,minmax(16rem,320px))] justify-center gap-6">
        {details.map(([label, value]) => (
          <div
            className="flex max-w-80 items-baseline gap-4 border-b border-border border-dashed p-2"
            key={label}
          >
            <dt className="text-sm font-medium text-muted-foreground text-nowrap">
              {label}:
            </dt>
            <dd className="text-nowrap text-base font-semibold text-foreground">
              {displayValue(value)}
            </dd>
          </div>
        ))}
      </dl>

      {isDescriptionOpen ? (
        <CompanyDescriptionDialog
          description={displayValue(overview.Description)}
          onClose={() => setIsDescriptionOpen(false)}
        />
      ) : null}
    </section>
  );
}
