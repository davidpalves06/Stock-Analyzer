import { useState } from "react";
import { NavLink } from "react-router-dom";

import { CompanyDescriptionDialog } from "@/components/features/CompanyDescriptionDialog";
import { CompanyLogo } from "@/components/features/CompanyLogo";
import type { DetailedCompanyResponse } from "@/lib/company";
import {
  displayValue,
  formatCurrency,
  formatSignedCurrency,
  formatSignedPercentage,
} from "@/lib/formatters";

type CompanyDetailsPanelProps = {
  ticker: string;
  companyData: DetailedCompanyResponse | null;
  isLoading: boolean;
  error: string | null;
};

function getChangeTone(value: number) {
  if (value > 0) return "text-emerald-700 dark:text-emerald-400";
  if (value < 0) return "text-red-700 dark:text-red-400";
  return "text-muted-foreground";
}

export function CompanyDetailsPanel({ ticker, companyData: companyDataResponse, isLoading, error }: CompanyDetailsPanelProps) {
  const [isDescriptionOpen, setIsDescriptionOpen] = useState(false);

  if (isLoading) {
    return (
      <section aria-busy="true" aria-live="polite" className="mt-10 px-5 pt-10">
        <p className="text-sm text-muted-foreground">Loading company information…</p>
      </section>
    );
  }

  if (error || !companyDataResponse?.financials || !companyDataResponse.profile) {
    return (
      <section aria-live="polite" className="mt-10 px-5 pt-10" role="alert">
        <p className="text-sm text-destructive">
          {error ?? "Company information is not available."}
        </p>
      </section>
    );
  }

  const profile = companyDataResponse.profile;

  return (
    <section aria-labelledby="company-details-title" className="flex flex-col items-center mt-10 px-5">
      <header className="">
        <div className="flex gap-5">
          <CompanyLogo
            companyName={profile.companyName}
            image={profile.image}
            symbol={profile.symbol}
          />
          <div className="min-w-0">
            <h2
              className="text-nowrap text-xl sm:text-3xl font-semibold tracking-tight text-foreground md:text-4xl lg:text-5xl"
              id="company-details-title"
            >
              {displayValue(profile.companyName)}
            </h2>
            <p className="text-sm font-light text-muted-foreground">
              {displayValue(profile.exchange)} : {displayValue(profile.symbol)}
            </p>
            <p className="text-sm font-light text-muted-foreground">
              {displayValue(profile.currency)}
            </p>
          </div>
        </div>
      </header>

      <div className="mb-4 flex w-full flex-wrap items-end justify-center gap-x-2 ">
        <div>
          <p className="mt-1 text-xl md:text-2xl xl:text-3xl font-semibold tracking-tight text-foreground">
            {formatCurrency(String(profile.price), profile.currency)}
          </p>
        </div>

        <div>
          <p className={`mt-1 text-lg font-medium ${getChangeTone(profile.change)}`}>
            {formatSignedCurrency(profile.change, profile.currency)}
          </p>
        </div>

        <div>
          <p className={`mt-1 text-lg font-medium ${getChangeTone(profile.changePercentage)}`}>
            ({formatSignedPercentage(profile.changePercentage)})
          </p>
        </div>
      </div>
      <nav
        aria-label="Company analysis sections"
        className="mt-2 w-full flex flex-row justify-center gap-x-4 flex-wrap"
      >
        {[
          ["Overview", "overview"],
          ["Financials", "financials"],
          ["Valuation", "valuation"],
          ["Dividends", "dividends"],
          ["Analysts", "analysts"],
          ["DCF", "dcf"],
        ].map(([label, path]) => (
          <NavLink
            className={({ isActive }) =>
              `border-b-2 px-4 py-2 text-sm lg:text-base font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring ${isActive
                ? "text-primary border-b-4 border-b-primary!"
                : "text-muted-foreground hover:text-foreground hover:border-b-4 hover:border-b-foreground/25!"
              }`
            }
            key={path}
            to={`/search/${encodeURIComponent(ticker)}/${path}`}
          >
            {label}
          </NavLink>
        ))}
      </nav>

      {isDescriptionOpen ? (
        <CompanyDescriptionDialog
          description={displayValue(profile.description)}
          onClose={() => setIsDescriptionOpen(false)}
        />
      ) : null}
    </section>
  );
}
