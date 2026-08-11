import { useEffect, useState, type ReactNode } from "react";
import { Building2 } from "lucide-react";
import { NavLink } from "react-router-dom";

import { CompanyDescriptionDialog } from "@/components/features/CompanyDescriptionDialog";
import {
  displayValue,
  formatCapitalizeText,
  formatDollars,
  formatLargeNumbers,
  formatPercentage,
} from "@/lib/formatters";

type CompanyOverview = {
  Symbol: string;
  Name: string;
  Description: string;
  Exchange: string;
  Currency: string;
  Sector: string;
  Industry: string;
  MarketCapitalization: string;
  BookValue: string;
  PERatio: string;
  ForwardPE: string;
  PEGRatio: string;
  PriceToSalesRatioTTM: string;
  PriceToBookRatio: string;
  DividendYield: string;
  DividendPerShare: string;
  DividendDate: string;
  ProfitMargin: string;
  OperatingMarginTTM: string;
  ReturnOnAssetsTTM: string;
  ReturnOnEquityTTM: string;
  SharesOutstanding: string;
  PercentInsiders: string;
  PercentInstitutions: string;
  Beta: string;
  "52WeekHigh": string;
  "52WeekLow": string;
  "200DayMovingAverage": string;
  AnalystRatingStrongBuy: string;
  AnalystRatingBuy: string;
  AnalystRatingHold: string;
  AnalystRatingSell: string;
  AnalystRatingStrongSell: string;
};

type DetailedCompanyResponse = {
  overview: CompanyOverview | null;
};

const COMPANY_DETAILS_ENDPOINT = "http://localhost:8080/company";

type CompanyDetailsPanelProps = {
  ticker: string;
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
          <dt className="text-nowrap text-xs font-mono font-medium  text-muted-foreground">
            {label}:
          </dt>
          <dd className="text-end text-xs font-mono md:text-base font-semibold text-foreground ">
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
  const titleId = `${title.toLowerCase().replaceAll(" ", "-")}-title`;

  return (
    <section
      aria-labelledby={titleId}
      className="w-58"
    >
      <h3 className="mb-5 text-lg font-semibold text-foreground" id={titleId}>
        {title}
      </h3>
      {children}
    </section>
  );
}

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
      <section aria-busy="true" aria-live="polite" className="mt-10 px-5 pt-10">
        <p className="text-sm text-muted-foreground">Loading company information…</p>
      </section>
    );
  }

  if (error || !overview) {
    return (
      <section aria-live="polite" className="mt-10 px-5 pt-10" role="alert">
        <p className="text-sm text-destructive">
          {error ?? "Company information is not available."}
        </p>
      </section>
    );
  }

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
              {displayValue(overview.Name)}
            </h2>
            <p className="mt-2 text-base font-medium text-muted-foreground">
              {displayValue(overview.Symbol)}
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
              ["Sector", formatCapitalizeText(overview.Sector)],
              ["Industry", formatCapitalizeText(overview.Industry)],
              ["Exchange", overview.Exchange],
              ["Currency", overview.Currency],
            ]}
          />
        </DetailSection>

        <DetailSection title="Valuation">
          <DetailGrid
            items={[
              ["Market Cap", formatLargeNumbers(overview.MarketCapitalization)],
              ["Book Value", formatDollars(overview.BookValue)],
              ["P/E", overview.PERatio],
              ["P/E (Forward)", overview.ForwardPE],
              ["P/EG", overview.PEGRatio],
              ["P/S", overview.PriceToSalesRatioTTM],
              ["P/Book", overview.PriceToBookRatio],
            ]}
          />
        </DetailSection>

        <DetailSection title="Dividends">
          <DetailGrid
            items={[
              ["Dividend Per Share", formatDollars(overview.DividendPerShare)],
              ["Dividend Yield", formatPercentage(overview.DividendYield)],
              ["Dividend Date", overview.DividendDate],
            ]}
          />
        </DetailSection>

        <DetailSection title="Profitability">
          <DetailGrid
            items={[
              ["Profit Margin", formatPercentage(overview.ProfitMargin)],
              ["Operating Margin", formatPercentage(overview.OperatingMarginTTM)],
              ["Return on Assets", formatPercentage(overview.ReturnOnAssetsTTM)],
              ["Return on Equity", formatPercentage(overview.ReturnOnEquityTTM)],
            ]}
          />
        </DetailSection>

        <DetailSection title="Share Ownership">
          <DetailGrid
            items={[
              ["Shares Outstanding", formatLargeNumbers(overview.SharesOutstanding)],
              ["Percent Insiders", formatPercentage(overview.PercentInsiders, true)],
              ["Percent Institutions", formatPercentage(overview.PercentInstitutions, true)],
            ]}
          />
        </DetailSection>

        <DetailSection title="Price Performance">
          <DetailGrid
            items={[
              ["Beta", overview.Beta],
              ["52 Week High", formatDollars(overview["52WeekHigh"])],
              ["52 Week Low", formatDollars(overview["52WeekLow"])],
              ["200 DMA", formatDollars(overview["200DayMovingAverage"])],
            ]}
          />
        </DetailSection>

        <DetailSection title="Analyst Ratings">
          <DetailGrid
            items={[
              ["Strong Buy", overview.AnalystRatingStrongBuy],
              ["Buy", overview.AnalystRatingBuy],
              ["Hold", overview.AnalystRatingHold],
              ["Sell", overview.AnalystRatingSell],
              ["Strong Sell", overview.AnalystRatingStrongSell],
            ]}
          />
        </DetailSection>
      </div>

      <nav
        aria-label="Company analysis sections"
        className="mt-2 w-full flex flex-row justify-center flex-wrap"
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
              `min-h-11 shrink-0 border-b-2 px-4 py-2 text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 ${isActive
                ? "border-b-red-100 text-primary"
                : "border-b-red-100 text-muted-foreground hover:border-b-red-600 hover:text-foreground"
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
          description={displayValue(overview.Description)}
          onClose={() => setIsDescriptionOpen(false)}
        />
      ) : null}
    </section>
  );
}
