import { useOutletContext } from "react-router-dom";

import { AnalystRatingWheel } from "@/components/features/AnalystRatingWheel";
import type { DetailedCompanyResponse } from "@/lib/company";
import { formatCurrency, formatSignedPercentage } from "@/lib/formatters";

function calculateUpside(price: number, target: string) {
  const targetPrice = Number(target.replaceAll(",", ""));

  if (!Number.isFinite(price) || price <= 0 || !Number.isFinite(targetPrice)) {
    return null;
  }

  return ((targetPrice - price) / price) * 100;
}

function getUpsideTone(value: number | null) {
  if (value === null) return "text-muted-foreground";
  if (value > 0) return "text-emerald-700 dark:text-emerald-400";
  if (value < 0) return "text-red-700 dark:text-red-400";
  return "text-muted-foreground";
}

export function AnalystsPage() {
  const { companyData, isLoading, error } = useOutletContext<{
    companyData: DetailedCompanyResponse;
    isLoading: boolean;
    error: string | null;
  }>();

  let financials = companyData?.financials;
  let profile = companyData?.profile;
  const upside = financials && profile
    ? calculateUpside(profile.price, financials.AnalystTargetPrice)
    : null;

  return (
    <section aria-labelledby="analysts-title">
      {isLoading ? (
        <p aria-live="polite" className="mt-6 text-sm text-muted-foreground">
          Loading analyst information…
        </p>
      ) : error || !companyData || !financials ? (
        <p aria-live="polite" className="mt-6 text-sm text-destructive" role="alert">
          {error ?? "Analyst information is not available."}
        </p>
      ) : (
        <div className="mt-6 flex flex-row flex-wrap  justify-between lg:justify-center gap-6 items-baseline ">
          <div className="p-5 rounded-lg border border-border bg-card min-w-24">
            <h3 className="text-lg font-semibold text-foreground">Price target</h3>
            <p className="mt-5 text-3xl font-semibold text-foreground">
              {formatCurrency(financials.AnalystTargetPrice, profile.currency)}
            </p>
            <p className="mt-2 text-sm text-muted-foreground">
              Difference from current price ({formatCurrency(String(profile.price), profile.currency)}): <span className={`${getUpsideTone(upside)}`}>{upside === null ? "N/A" : `${formatSignedPercentage(upside)}`}</span>
            </p>
          </div>

          <div className="p-5 rounded-lg border border-border bg-card">
            <h3 className="text-lg font-semibold text-foreground">Ratings</h3>
            <div className="mt-5">
              <AnalystRatingWheel companyData={companyData} />
            </div>
          </div>


        </div>
      )}
    </section>
  );
}
