import { useMemo, useState } from "react";

import type { DetailedCompanyResponse } from "@/lib/company";
import { displayValue, formatCurrency, formatLargeNumbers, formatPercentage, formatSignedPercentage } from "@/lib/formatters";

const projectionOptions = [5, 10, 15];

function numericValue(value: string | number | undefined) {
  const parsed = Number(String(value ?? "").replaceAll(",", ""));
  return Number.isFinite(parsed) ? parsed : null;
}

function formatInputValue(value: string | number | undefined) {
  return value === undefined || value === "" ? "" : String(value);
}

type LockedFieldProps = {
  label: string;
  value: string;
};

function LockedField({ label, value }: LockedFieldProps) {
  return (
    <div>
      <label className="text-sm font-medium text-muted-foreground">{label}</label>
      <input
        className="mt-2 min-h-11 w-full rounded-lg border border-border bg-muted/50 px-3 text-sm text-foreground outline-none"
        readOnly
        value={value}
      />
    </div>
  );
}

export function DcfForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const [sharesGrowth, setSharesGrowth] = useState("0");
  const [years, setYears] = useState(5);
  const [revenueGrowth, setRevenueGrowth] = useState<string[]>(() => Array.from({ length: 20 }, () => "5"));
  const [fcfMargin, setFcfMargin] = useState("10");
  const [isGrowthModalOpen, setIsGrowthModalOpen] = useState(false);
  const [hasCalculated, setHasCalculated] = useState(false);

  const profile = companyData.profile;
  const financials = companyData.financials;
  const revenue = numericValue(financials.Revenue);
  const averageRevenueGrowth = numericValue(financials.AverageRevenueGrowthYoY);
  const freeCashFlow = numericValue(financials.FCF);
  const currentFcfMargin = financials.FCFMargin;
  const visibleGrowth = revenueGrowth.slice(0, years);
  const isReady = numericValue(profile.price) !== null && revenue !== null && freeCashFlow !== null;

  const lockedFields = useMemo(() => [
    ["Price", formatCurrency(String(profile.price), profile.currency)],
    ["Revenue", revenue === null ? "N/A" : formatLargeNumbers(String(revenue))],
    ["Revenue Growth (5 Years CAGR)", averageRevenueGrowth === null ? "N/A" : formatSignedPercentage(averageRevenueGrowth)],
    ["Shares outstanding", formatLargeNumbers(financials.SharesOutstanding)],
    ["Net debt", numericValue(financials.NetDebt) === null ? "N/A" : formatLargeNumbers(String(financials.NetDebt))],
    ["Free cash flow", freeCashFlow === null ? "N/A" : formatLargeNumbers(String(freeCashFlow))],
    ["FCF margin", currentFcfMargin === null ? "N/A" : `${currentFcfMargin.toFixed(2)}%`],
  ], [currentFcfMargin, financials, freeCashFlow, profile, revenue]);

  function updateGrowth(index: number, value: string) {
    setRevenueGrowth((current) => current.map((growth, growthIndex) => growthIndex === index ? value : growth));
  }

  return (
    <form
      className="space-y-8"
      onSubmit={(event) => {
        event.preventDefault();
        setHasCalculated(true);
      }}
    >
      <section aria-labelledby="dcf-current-values-title">
        <h2 className="text-lg font-semibold text-foreground" id="dcf-current-values-title">Current values</h2>
        <p className="mt-1 text-sm text-muted-foreground">These values come from the company data and cannot be edited.</p>
        <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
          {lockedFields.map(([label, value]) => <LockedField key={label} label={label} value={value} />)}
        </div>
      </section>

      <section aria-labelledby="dcf-assumptions-title">
        <h2 className="text-lg font-semibold text-foreground" id="dcf-assumptions-title">Projection assumptions</h2>
        <div className="mt-5 grid gap-5 sm:grid-cols-2">
          <div>
            <label className="text-sm font-medium text-foreground" htmlFor="shares-growth">Number of shares growth (%)</label>
            <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="shares-growth" onChange={(event) => setSharesGrowth(event.target.value)} step="0.1" type="number" value={sharesGrowth} />
            <p className="mt-1 text-xs text-muted-foreground">Use a negative value when you expect buybacks.</p>
          </div>

          <div>
            <label className="text-sm font-medium text-foreground" htmlFor="projection-years">Years to project</label>
            <select className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="projection-years" onChange={(event) => setYears(Number(event.target.value))} value={years}>
              {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
            </select>
          </div>

          <div>
            <label className="text-sm font-medium text-foreground" htmlFor="fcf-margin">FCF margin prediction (%)</label>
            <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="fcf-margin" min="-100" onChange={(event) => setFcfMargin(event.target.value)} step="0.1" type="number" value={fcfMargin} />
          </div>

          <div className="flex items-end">
            <button className="min-h-11 w-full rounded-lg border border-primary px-4 text-sm font-medium text-primary transition-colors hover:bg-primary/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2" onClick={() => setIsGrowthModalOpen(true)} type="button">
              Set revenue growth by year
            </button>
          </div>
        </div>
        <p className="mt-3 text-sm text-muted-foreground">{visibleGrowth.map((growth, index) => `Year ${index + 1}: ${growth || "0"}%`).join(" · ")}</p>
      </section>

      <button className="min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2" type="submit">
        Calculate DCF
      </button>
      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Some DCF inputs are unavailable until revenue, net debt, and free cash flow are provided.</p> : null}
      {hasCalculated ? <p aria-live="polite" className="text-sm text-muted-foreground" role="status">DCF assumptions ready for calculation.</p> : null}

      {isGrowthModalOpen ? (
        <div aria-labelledby="revenue-growth-title" aria-modal="true" className="fixed inset-0 z-20 flex items-center justify-center overflow-y-auto bg-foreground/40 p-4 sm:p-5" role="dialog">
          <div className="my-auto flex max-h-[calc(100svh-2rem)] w-full max-w-md flex-col overflow-hidden rounded-lg border border-border bg-card shadow-lg sm:max-h-[calc(100svh-2.5rem)]">
            <div className="flex shrink-0 items-start justify-between gap-4 border-b border-border p-6">
              <div>
                <h2 className="text-lg font-semibold text-foreground" id="revenue-growth-title">Revenue growth projection</h2>
                <p className="mt-1 text-sm text-muted-foreground">Set the expected growth for each projected year.</p>
              </div>
              <button aria-label="Close revenue growth dialog" className="min-h-11 min-w-11 rounded-lg text-muted-foreground hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" onClick={() => setIsGrowthModalOpen(false)} type="button">×</button>
            </div>
            <div className="min-h-0 flex-1 overflow-y-auto p-6">
              <div className="grid gap-4 sm:grid-cols-2">
              {Array.from({ length: years }, (_, index) => index + 1).map((year) => (
                <div key={year}>
                  <label className="text-sm font-medium text-foreground" htmlFor={`revenue-growth-${year}`}>Year {year}</label>
                  <div className="mt-2 flex items-center gap-2">
                    <input className="min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id={`revenue-growth-${year}`} onChange={(event) => updateGrowth(year - 1, event.target.value)} step="0.1" type="number" value={revenueGrowth[year - 1]} />
                    <span className="text-sm text-muted-foreground">%</span>
                  </div>
                </div>
              ))}
              </div>
            </div>
            <div className="flex shrink-0 justify-end border-t border-border p-6">
              <button className="min-h-11 rounded-lg bg-primary px-4 text-sm font-semibold text-primary-foreground hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" onClick={() => setIsGrowthModalOpen(false)} type="button">Save projections</button>
            </div>
          </div>
        </div>
      ) : null}
    </form>
  );
}
