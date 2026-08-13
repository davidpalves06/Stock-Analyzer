import { useState, type ReactNode } from "react";
import { ChevronDown, ChevronUp } from "lucide-react";

import type { DetailedCompanyResponse } from "@/lib/company";
import {
  displayValue,
  formatCapitalizeText,
  formatCurrency,
  formatLargeNumbers,
  formatPercentage,
} from "@/lib/formatters";

type DetailItem = readonly [label: string, value: string];

function DetailGrid({ items }: { items: readonly DetailItem[] }) {
  return (
    <dl className="flex w-full flex-col gap-2">
      {items.map(([label, value]) => (
        <div className="flex w-full flex-nowrap items-center justify-between gap-x-2" key={label}>
          <dt className="text-nowrap text-xs font-medium text-muted-foreground">{label}:</dt>
          <dd className="text-end text-xs font-semibold text-foreground md:text-base">
            {displayValue(value)}
          </dd>
        </div>
      ))}
    </dl>
  );
}

function DetailSection({ children, title }: { children: ReactNode; title: string }) {
  const [isExpanded, setIsExpanded] = useState(false);
  const id = title.toLowerCase().replaceAll(" ", "-");
  const titleId = `${id}-title`;
  const contentId = `${id}-content`;

  return (
    <section aria-labelledby={titleId} className="w-full max-w-58">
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
          {isExpanded ? <ChevronUp aria-hidden="true" className="size-5" /> : <ChevronDown aria-hidden="true" className="size-5" />}
        </button>
      </div>
      <div className={isExpanded ? "block" : "hidden lg:block"} id={contentId}>
        {children}
      </div>
    </section>
  );
}

export function CompanyOverviewDetails({ companyData }: { companyData: DetailedCompanyResponse }) {
  const financials = companyData.financials;
  const profile = companyData.profile;

  if (!financials || !profile) return null;

  return (
    <div className="flex w-full flex-row flex-wrap items-baseline justify-around gap-x-2 gap-y-10 border-b border-border pb-10">
      <DetailSection title="General Information">
        <DetailGrid items={[
          ["Sector", formatCapitalizeText(profile.sector)],
          ["Industry", formatCapitalizeText(profile.industry)],
          ["Exchange", profile.exchange],
          ["Currency", profile.currency],
        ]} />
      </DetailSection>

      <DetailSection title="Valuation">
        <DetailGrid items={[
          ["Market Cap", formatLargeNumbers(String(profile.marketCap))],
          ["Book Value", formatCurrency(financials.BookValue, profile.currency)],
          ["P/E", financials.PERatio],
          ["P/E (Forward)", financials.ForwardPE],
          ["P/EG", financials.PEGRatio],
          ["P/S", financials.PriceToSalesRatioTTM],
          ["P/Book", financials.PriceToBookRatio],
        ]} />
      </DetailSection>

      <DetailSection title="Dividends">
        <DetailGrid items={[
          ["Dividend Per Share", formatCurrency(financials.DividendPerShare, profile.currency)],
          ["Dividend Yield", formatPercentage(financials.DividendYield)],
          ["Dividend Date", financials.DividendDate],
          ["Ex-Dividend Date", financials.ExDividendDate],
        ]} />
      </DetailSection>

      <DetailSection title="Profitability">
        <DetailGrid items={[
          ["Profit Margin", formatPercentage(financials.ProfitMargin)],
          ["Operating Margin", formatPercentage(financials.OperatingMarginTTM)],
          ["Return on Assets", formatPercentage(financials.ReturnOnAssetsTTM)],
          ["Return on Equity", formatPercentage(financials.ReturnOnEquityTTM)],
          ["EPS", financials.EPS],
        ]} />
      </DetailSection>

      <DetailSection title="Price Performance">
        <DetailGrid items={[
          ["Beta", String(profile.beta)],
          ["Range", profile.range],
          ["52 Week High", formatCurrency(financials.Week52High, profile.currency)],
          ["52 Week Low", formatCurrency(financials.Week52Low, profile.currency)],
          ["50 DMA", formatCurrency(financials.MovingAverage50Day, profile.currency)],
          ["200 DMA", formatCurrency(financials.MovingAverage200Day, profile.currency)],
        ]} />
      </DetailSection>
    </div>
  );
}
