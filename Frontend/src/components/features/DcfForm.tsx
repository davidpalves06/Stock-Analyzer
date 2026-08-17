import { useMemo, useState } from "react";

import type { DCFResponse, DetailedCompanyResponse } from "@/lib/company";
import { displayValue, formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";

const projectionOptions = [5, 10, 15];
const VALUATION_ENDPOINT = "http://localhost:8080/valuation-models/dcf";

function numericValue(value: string | number | undefined) {
  const parsed = Number(String(value ?? "").replaceAll(",", ""));
  return Number.isFinite(parsed) ? parsed : null;
}

function resultTone(value: number) {
  if (value > 0) return "text-emerald-700 dark:text-emerald-400";
  if (value < 0) return "text-red-700 dark:text-red-400";
  return "text-muted-foreground";
}

type EditableFieldProps = {
  label: string;
  value: string;
  onChange: (value: string) => void;
  editable: boolean;
};

function EditableField({ label, value, onChange, editable }: EditableFieldProps) {
  return (
    <div>
      <label className="text-sm font-medium text-foreground" htmlFor={`dcf-${label.toLowerCase().replaceAll(" ", "-")}`}>{label}</label>
      <input
        className={`mt-2 min-h-11 w-full rounded-lg border px-3 text-sm text-foreground outline-none ${editable ? "border-input bg-card focus:border-primary focus:ring-2 focus:ring-primary/20" : "border-border bg-muted/50"}`}
        id={`dcf-${label.toLowerCase().replaceAll(" ", "-")}`}
        onChange={(event) => onChange(event.target.value)}
        readOnly={!editable}
        step="any"
        type={editable ? "number" : "text"}
        value={value}
      />
    </div>
  );
}

export function DcfForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [sharesGrowth, setSharesGrowth] = useState("0");
  const [priceInput, setPriceInput] = useState(String(companyData.profile.price));
  const [revenueInput, setRevenueInput] = useState(String(companyData.financials.Revenue));
  const [sharesOutstandingInput, setSharesOutstandingInput] = useState(String(companyData.financials.SharesOutstanding));
  const [netCashInput, setNetCashInput] = useState(String(companyData.financials.NetCash));
  const [freeCashFlowInput, setFreeCashFlowInput] = useState(String(companyData.financials.FCF));
  const [currentFcfMarginInput, setCurrentFcfMarginInput] = useState(String(companyData.financials.FCFMargin));
  const [years, setYears] = useState(5);
  const [revenueGrowth, setRevenueGrowth] = useState<string[]>(() => Array.from({ length: 20 }, () => "5"));
  const [fcfMarginPrediction, setFcfMarginPrediction] = useState("10");
  const [discountRate, setDiscountRate] = useState("10");
  const [terminalGrowthRate, setTerminalGrowthRate] = useState("2.5");
  const [isGrowthModalOpen, setIsGrowthModalOpen] = useState(false);
  const [result, setResult] = useState<DCFResponse | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const profile = companyData.profile;
  const financials = companyData.financials;
  const revenue = numericValue(revenueInput);
  const averageRevenueGrowth = numericValue(financials.AverageRevenueGrowthYoY);
  const freeCashFlow = numericValue(freeCashFlowInput);
  const visibleGrowth = revenueGrowth.slice(0, years);
  const sharesOutstanding = numericValue(sharesOutstandingInput);
  const netCash = numericValue(netCashInput);
  const currentPrice = numericValue(priceInput);
  const isReady = currentPrice !== null && revenue !== null && sharesOutstanding !== null && netCash !== null;

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Revenue", isEditingCurrentValues ? revenueInput : formatLargeNumbers(revenueInput)],
    ["Revenue Growth (5 Years CAGR)", averageRevenueGrowth === null ? "N/A" : formatSignedPercentage(averageRevenueGrowth)],
    ["Shares outstanding", isEditingCurrentValues ? sharesOutstandingInput : formatLargeNumbers(sharesOutstandingInput)],
    ["Net cash", isEditingCurrentValues ? netCashInput : formatLargeNumbers(netCashInput)],
    ["Free cash flow", isEditingCurrentValues ? freeCashFlowInput : formatLargeNumbers(freeCashFlowInput)],
    ["FCF margin", isEditingCurrentValues ? currentFcfMarginInput : `${numericValue(currentFcfMarginInput)?.toFixed(2) ?? "N/A"}%`],
  ], [averageRevenueGrowth, currentFcfMarginInput, freeCashFlowInput, isEditingCurrentValues, netCashInput, priceInput, profile.currency, revenueInput, sharesOutstandingInput]);

  function updateGrowth(index: number, value: string) {
    setRevenueGrowth((current) => current.map((growth, growthIndex) => growthIndex === index ? value : growth));
  }

  async function calculateDcf() {
    if (!isReady || revenue === null || sharesOutstanding === null || netCash === null) return;

    setIsCalculating(true);
    setError(null);
    setResult(null);

    try {
      const response = await fetch(VALUATION_ENDPOINT, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          price: currentPrice,
          sharesOutstanding,
          revenue,
          netCash,
          expectedShareDilution: numericValue(sharesGrowth) ?? 0,
          yearsToProject: years,
          fcfMarginPrediction: numericValue(fcfMarginPrediction) ?? 0,
          expectedRevenueGrowthPerYear: visibleGrowth.map((growth) => numericValue(growth) ?? 0),
          discountRate: numericValue(discountRate) ?? 0,
          terminalGrowthRate: numericValue(terminalGrowthRate) ?? 0,
        }),
      });

      if (!response.ok) throw new Error("Unable to calculate the DCF valuation.");
      setResult((await response.json()) as DCFResponse);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to calculate the DCF valuation.");
    } finally {
      setIsCalculating(false);
    }
  }

  function formatResult(value: unknown) {
    return typeof value === "number" && Number.isFinite(value)
      ? value.toLocaleString("en-US", { maximumFractionDigits: 2 })
      : "N/A";
  }

  return (
    <form
      className="space-y-8 grid grid-cols-1 xl:grid-cols-2 gap-x-4"
      onSubmit={(event) => {
        event.preventDefault();
        void calculateDcf();
      }}
    >
      <div className="">

        <section aria-labelledby="dcf-current-values-title">
          <h2 className="text-lg font-semibold text-foreground" id="dcf-current-values-title">Current values</h2>
          <div className="mt-3 flex items-center gap-3">
            <input
              checked={isEditingCurrentValues}
              className="size-4 accent-primary"
              id="edit-current-values"
              onChange={(event) => setIsEditingCurrentValues(event.target.checked)}
              type="checkbox"
            />
            <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values">
              Edit current values
            </label>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">
            Values are locked by default and come from the company data.
          </p>
          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
            <EditableField editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
            <EditableField editable={isEditingCurrentValues} label="Revenue" onChange={setRevenueInput} value={lockedFields[1][1]} />
            <EditableField editable={false} label="Revenue Growth (5 Year CAGR)" onChange={setRevenueInput} value={lockedFields[2][1]} />
            <EditableField editable={isEditingCurrentValues} label="Shares outstanding" onChange={setSharesOutstandingInput} value={lockedFields[3][1]} />
            <EditableField editable={isEditingCurrentValues} label="Net cash" onChange={setNetCashInput} value={lockedFields[4][1]} />
            <EditableField editable={isEditingCurrentValues} label="Free cash flow" onChange={setFreeCashFlowInput} value={lockedFields[5][1]} />
            <EditableField editable={isEditingCurrentValues} label="FCF margin" onChange={setCurrentFcfMarginInput} value={lockedFields[6][1]} />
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
              <label className="text-sm font-medium text-foreground" htmlFor="discount-rate">Discount rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="discount-rate" min="0" onChange={(event) => setDiscountRate(event.target.value)} step="0.1" type="number" value={discountRate} />
            </div>

            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="terminal-growth-rate">Terminal growth rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="terminal-growth-rate" onChange={(event) => setTerminalGrowthRate(event.target.value)} step="0.1" type="number" value={terminalGrowthRate} />
            </div>

            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="projection-years">Years to project</label>
              <select className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="projection-years" onChange={(event) => setYears(Number(event.target.value))} value={years}>
                {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
              </select>
            </div>

            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="fcf-margin">FCF margin prediction (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="fcf-margin" min="-100" onChange={(event) => setFcfMarginPrediction(event.target.value)} step="0.1" type="number" value={fcfMarginPrediction} />
            </div>

            <div className="flex items-end">
              <button className="min-h-11 w-full rounded-lg border border-primary px-4 text-sm font-medium text-primary transition-colors hover:bg-primary/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2" onClick={() => setIsGrowthModalOpen(true)} type="button">
                Set revenue growth by year
              </button>
            </div>
          </div>
          <p className="mt-3 text-sm text-muted-foreground">{visibleGrowth.map((growth, index) => `Year ${index + 1}: ${growth || "0"}%`).join(" · ")}</p>
        </section>

        <button className="min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
          {isCalculating ? "Calculating…" : "Calculate DCF"}
        </button>
      </div>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price, revenue, shares outstanding, and net cash.</p> : null}
      {error ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{error}</p> : null}

      {result ? (
        <section aria-labelledby="dcf-results-title" className="space-y-5 rounded-lg border border-border bg-card p-5">
          <div>
            <h2 className="text-lg font-semibold text-foreground" id="dcf-results-title">DCF result</h2>
            <p className="mt-1 text-sm text-muted-foreground">Projected values from the backend model.</p>
          </div>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {[
              ["Current price", formatCurrency(String(result.currentPrice), profile.currency)],
              ["Projected share price", formatCurrency(String(result.projectedSharePrice), profile.currency)],
              ["Upside / downside", formatSignedPercentage(result.upsideDownsidePercentage)],
              ["Projected equity value", formatLargeNumbers(String(result.projectedEquityValue))],
            ].map(([label, value]) => (
              <div className="rounded-md bg-muted/50 p-4" key={label}>
                <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{label}</p>
                <p className={`mt-2 text-xl font-semibold ${label === "Upside / downside" ? resultTone(result.upsideDownsidePercentage) : "text-foreground"}`}>{value}</p>
              </div>
            ))}
          </div>
          <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            {[
              ["Projected revenue", formatLargeNumbers(String(result.projectedRevenue))],
              ["Projected FCF", formatLargeNumbers(String(result.projectedFCF))],
              ["Projected shares outstanding", formatLargeNumbers(String(result.projectedSharesOutstanding))],
              ["Present value of forecast", formatLargeNumbers(String(result.presentValueOfForecast))],
              ["Terminal value", formatLargeNumbers(String(result.terminalValue))],
              ["Present value of terminal", formatLargeNumbers(String(result.presentValueOfTerminal))],
            ].map(([label, value]) => (
              <div className="flex justify-between gap-4 border-b border-border pb-2" key={label as string}>
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="font-medium text-foreground">{value}</dd>
              </div>
            ))}
          </dl>
          {result.projections.length > 0 ? (
            <details>
              <summary className="cursor-pointer text-sm font-medium text-primary">View yearly projections</summary>
              <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-[42rem] text-left text-sm">
                  <thead>
                    <tr>
                      {[
                        "Year",
                        "Revenue",
                        "Free cash flow",
                        "Shares outstanding",
                        "Present value of cash flow",
                      ].map((heading) => (
                        <th className="border-b border-border px-3 py-2 font-semibold text-foreground" key={heading}>
                          {heading}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {result.projections.map((projection) => (
                      <tr key={projection.year}>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{projection.year}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(projection.revenue))}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(projection.freeCashFlow))}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(projection.sharesOutstanding))}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(projection.presentValueOfCashFlow))}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </details>
          ) : null}
        </section>
      ) : null}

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
