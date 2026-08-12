import { useOutletContext } from "react-router-dom";

import { AnalystRatingWheel } from "@/components/features/AnalystRatingWheel";
import type { CompanyOverview } from "@/lib/company";
import { formatDollars } from "@/lib/formatters";

export function AnalystsPage() {
  const { overview, isLoading, error } = useOutletContext<{
    overview: CompanyOverview | null;
    isLoading: boolean;
    error: string | null;
  }>();

  return (
    <section aria-labelledby="analysts-title">
      {isLoading ? (
        <p aria-live="polite" className="mt-6 text-sm text-muted-foreground">
          Loading analyst information…
        </p>
      ) : error || !overview ? (
        <p aria-live="polite" className="mt-6 text-sm text-destructive" role="alert">
          {error ?? "Analyst information is not available."}
        </p>
      ) : (
        <div className="mt-6 flex flex-row flex-wrap  justify-between lg:justify-center gap-6 items-baseline ">
          <div className="p-5 rounded-lg border border-border bg-card min-w-24">
            <h3 className="text-lg font-semibold text-foreground">Price target</h3>
            <p className="mt-5 text-3xl font-semibold text-foreground">
              {formatDollars(overview.AnalystTargetPrice)}
            </p>
          </div>

          <div className="p-5 rounded-lg border border-border bg-card">
            <h3 className="text-lg font-semibold text-foreground">Ratings</h3>
            <div className="mt-5">
              <AnalystRatingWheel overview={overview} />
            </div>
          </div>


        </div>
      )}
    </section>
  );
}
