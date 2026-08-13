import { useState, type ReactNode } from "react";
import { ChevronDown, ChevronUp } from "lucide-react";
import { NavLink } from "react-router-dom";

import { CompanyDescriptionDialog } from "@/components/features/CompanyDescriptionDialog";
import type { DetailedCompanyResponse } from "@/lib/company";
import {
  displayValue,
  formatCapitalizeText,
  formatDollars,
  formatLargeNumbers,
  formatPercentage,
} from "@/lib/formatters";

type CompanyDetailsPanelProps = {
  ticker: string;
  companyData: DetailedCompanyResponse | null;
  isLoading: boolean;
  error: string | null;
};

type DetailItem = readonly [label: string, value: string];

function DetailGrid({ items }: { items: readonly DetailItem[] }) {
  return (
    <dl className="flex flex-col gap-2 w-full">
      {items.map(([label, value]) => (
        <div
          className="flex flex-row justify-between items-center flex-nowrap gap-x-2 w-full"
          key={label}
        >
          <dt className="text-nowrap text-xs font-medium  text-muted-foreground">
            {label}:
          </dt>
          <dd className="text-end text-xs md:text-base font-semibold text-foreground ">
            {displayValue(value)}
          </dd>
        </div>
      ))}
    </dl>
  );
}

function DetailSection({
  children,
  title,
}: {
  children: ReactNode;
  title: string;
}) {
  const [isExpanded, setIsExpanded] = useState(false);
  const titleId = `${title.toLowerCase().replaceAll(" ", "-")}-title`;
  const contentId = `${title.toLowerCase().replaceAll(" ", "-")}-content`;

  return (
    <section
      aria-labelledby={titleId}
      className="w-full max-w-58"
    >
      <div className="flex items-center justify-between gap-3 lg:block">
        <h3 className="text-lg font-semibold text-foreground lg:mb-5" id={titleId}>
          {title}
        </h3>
        <button
          aria-controls={contentId}
          aria-expanded={isExpanded}
          aria-label={`${isExpanded ? "Hide" : "Show"} ${title} details`}
          className="flex size-11 shrink-0 items-center justify-center rounded-lg text-primary transition-colors hover:bg-primary/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 lg:hidden"
          onClick={() => setIsExpanded((expanded) => !expanded)}
          type="button"
        >
          {isExpanded ? (
            <ChevronUp aria-hidden="true" className="size-5" />
          ) : (
            <ChevronDown aria-hidden="true" className="size-5" />
          )}
        </button>
      </div>
      <div className={isExpanded ? "block" : "hidden lg:block"} id={contentId}>
        {children}
      </div>
    </section>
  );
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

  const companyData = companyDataResponse.financials;
  const profile = companyDataResponse.profile;

  return (
    <section aria-labelledby="company-details-title" className="flex flex-col items-center mt-10 px-5">
      <header className="pb-8">
        <div className="flex gap-5">
          <div
            aria-hidden="true"
            className="flex rounded-2xl shrink-0 self-start bg-primary/10 text-primary ring-1 ring-primary/20"
          >
            <svg viewBox="0 0 256 256" xmlns="http://www.w3.org/2000/svg" width="80" height="80" preserveAspectRatio="xMidYMid">
              <path fill="#F1511B" d="M121.666 121.666H0V0h121.666z" />
              <path fill="#80CC28" d="M256 121.666H134.335V0H256z" />
              <path fill="#00ADEF" d="M121.663 256.002H0V134.336h121.663z" />
              <path fill="#FBBC09" d="M256 256.002H134.335V134.336H256z" />
            </svg>
          </div>
          <div className="min-w-0">
            <h2
              className="text-nowrap text-3xl font-semibold tracking-tight text-foreground sm:text-4xl"
              id="company-details-title"
            >
              {displayValue(profile.companyName)}
            </h2>
            <p className="mt-2 text-base font-medium text-muted-foreground">
              {displayValue(profile.symbol)}
            </p>
            <button
              className="mt-5 min-h-11 cursor-pointer rounded-lg border border-primary/30 px-4 text-sm font-medium text-primary transition-colors hover:bg-primary/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              onClick={() => setIsDescriptionOpen(true)}
              type="button"
            >
              View company description
            </button>
          </div>
        </div>
      </header>

      <div className="w-full flex flex-row flex-wrap gap-y-10 gap-x-2 items-baseline justify-around border-b border-b-border pb-10">
        <DetailSection title="General Information">
          <DetailGrid
            items={[
              ["Sector", formatCapitalizeText(profile.sector)],
              ["Industry", formatCapitalizeText(profile.industry)],
              ["Exchange", profile.exchange],
              ["Currency", profile.currency],
            ]}
          />
        </DetailSection>

        <DetailSection title="Valuation">
          <DetailGrid
            items={[
              ["Market Cap", formatLargeNumbers(String(profile.marketCap))],
              ["Book Value", formatDollars(companyData.BookValue)],
              ["P/E", companyData.PERatio],
              ["P/E (Forward)", companyData.ForwardPE],
              ["P/EG", companyData.PEGRatio],
              ["P/S", companyData.PriceToSalesRatioTTM],
              ["P/Book", companyData.PriceToBookRatio],
            ]}
          />
        </DetailSection>

        <DetailSection title="Dividends">
          <DetailGrid
            items={[
              ["Dividend Per Share", formatDollars(companyData.DividendPerShare)],
              ["Dividend Yield", formatPercentage(companyData.DividendYield)],
              ["Dividend Date", companyData.DividendDate],
            ]}
          />
        </DetailSection>

        <DetailSection title="Profitability">
          <DetailGrid
            items={[
              ["Profit Margin", formatPercentage(companyData.ProfitMargin)],
              ["Operating Margin", formatPercentage(companyData.OperatingMarginTTM)],
              ["Return on Assets", formatPercentage(companyData.ReturnOnAssetsTTM)],
              ["Return on Equity", formatPercentage(companyData.ReturnOnEquityTTM)],
            ]}
          />
        </DetailSection>

        <DetailSection title="Price Performance">
          <DetailGrid
            items={[
              ["Beta", String(profile.beta)],
              ["Range", profile.range],
              ["52 Week High", formatDollars(companyData.Week52High)],
              ["52 Week Low", formatDollars(companyData.Week52Low)],
              ["200 DMA", formatDollars(companyData.MovingAverage200Day)],
            ]}
          />
        </DetailSection>

      </div>

      <nav
        aria-label="Company analysis sections"
        className="mt-2 w-full flex flex-row justify-center gap-x-4 flex-wrap"
      >
        {[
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
