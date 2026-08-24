import { useMemo, useState } from "react";

import type { DetailedCompanyResponse, DNIResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";
import { EditableField, numericValue, projectionOptions, resultTone, VALUATION_BASE } from "./shared";

export function DniForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const profile = companyData.profile;
  const financials = companyData.financials;

  const defaultNetMargin = (() => {
    const v = numericValue(financials.ProfitMargin);
    // ProfitMargin from AV is a string like "0.15" (15%) or "None". Use as-is if finite.
    // If unavailable, fallback to 10.
    if (v !== null && Number.isFinite(v)) return String((v * 100).toFixed(2));
    return "10";
  })();

  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(profile.price));
  const [revenueInput, setRevenueInput] = useState(String(financials.Revenue));
  const [sharesOutstandingInput, setSharesOutstandingInput] = useState(String(financials.SharesOutstanding));
  const [netCashInput, setNetCashInput] = useState(String(financials.NetCash));
  const [netMarginInput, setNetMarginInput] = useState(defaultNetMargin);
  const [years, setYears] = useState(5);
  const [revenueGrowthRate, setRevenueGrowthRate] = useState("5");
  const [expectedNetMargin, setExpectedNetMargin] = useState(defaultNetMargin);
  const [sharesGrowth, setSharesGrowth] = useState("0");
  const [discountRate, setDiscountRate] = useState("10");
  const [terminalGrowthRate, setTerminalGrowthRate] = useState("2.5");
  const [result, setResult] = useState<DNIResponse | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const revenue = numericValue(revenueInput);
  const sharesOutstanding = numericValue(sharesOutstandingInput);
  const netCash = numericValue(netCashInput);
  const currentPrice = numericValue(priceInput);
  const isReady = currentPrice !== null && revenue !== null && sharesOutstanding !== null && netCash !== null;
  const averageRevenueGrowth = numericValue(financials.AverageRevenueGrowthYoY);

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Revenue", isEditingCurrentValues ? revenueInput : formatLargeNumbers(revenueInput)],
    ["Revenue Growth (5 Years CAGR)", averageRevenueGrowth === null ? "N/A" : formatSignedPercentage(averageRevenueGrowth)],
    ["Shares outstanding", isEditingCurrentValues ? sharesOutstandingInput : formatLargeNumbers(sharesOutstandingInput)],
    ["Net cash", isEditingCurrentValues ? netCashInput : formatLargeNumbers(netCashInput)],
    ["Net margin", isEditingCurrentValues ? netMarginInput : `${numericValue(netMarginInput)?.toFixed(2) ?? "N/A"}%`],
  ], [averageRevenueGrowth, isEditingCurrentValues, netCashInput, netMarginInput, priceInput, profile.currency, revenueInput, sharesOutstandingInput]);

  async function calculate() {
    if (!isReady || revenue === null || sharesOutstanding === null || netCash === null || currentPrice === null) return;
    setIsCalculating(true);
    setError(null);
    setResult(null);
    try {
      const response = await fetch(`${VALUATION_BASE}/dni`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          price: currentPrice,
          sharesOutstanding,
          revenue,
          netCash,
          expectedShareDilution: numericValue(sharesGrowth) ?? 0,
          yearsToProject: years,
          expectedNetMargin: numericValue(expectedNetMargin) ?? 0,
          expectedRevenueGrowthRate: numericValue(revenueGrowthRate) ?? 0,
          discountRate: numericValue(discountRate) ?? 0,
          terminalGrowthRate: numericValue(terminalGrowthRate) ?? 0,
        }),
      });
      if (!response.ok) {
        const text = await response.text();
        throw new Error(text || "Unable to calculate the DNI valuation.");
      }
      setResult((await response.json()) as DNIResponse);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to calculate the DNI valuation.");
    } finally {
      setIsCalculating(false);
    }
  }

  return (
    <form className="space-y-8 grid grid-cols-1 xl:grid-cols-2 gap-x-4" onSubmit={(event) => { event.preventDefault(); void calculate(); }}>
      <div>
        <section aria-labelledby="dni-current-values-title">
          <h2 className="text-lg font-semibold text-foreground" id="dni-current-values-title">Current values</h2>
          <div className="mt-3 flex items-center gap-3">
            <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-dni" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
            <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-dni">Edit current values</label>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data.</p>
          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
            <EditableField editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
            <EditableField editable={isEditingCurrentValues} label="Revenue" onChange={setRevenueInput} value={lockedFields[1][1]} />
            <EditableField editable={false} label="Revenue Growth (5 Year CAGR)" onChange={() => {}} value={lockedFields[2][1]} />
            <EditableField editable={isEditingCurrentValues} label="Shares outstanding" onChange={setSharesOutstandingInput} value={lockedFields[3][1]} />
            <EditableField editable={isEditingCurrentValues} label="Net cash" onChange={setNetCashInput} value={lockedFields[4][1]} />
            <EditableField editable={isEditingCurrentValues} label="Net margin" onChange={setNetMarginInput} value={lockedFields[5][1]} />
          </div>
        </section>

        <section aria-labelledby="dni-assumptions-title">
          <h2 className="text-lg font-semibold text-foreground" id="dni-assumptions-title">Projection assumptions</h2>
          <div className="mt-5 grid gap-5 sm:grid-cols-2">
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="shares-growth-dni">Number of shares growth (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="shares-growth-dni" onChange={(event) => setSharesGrowth(event.target.value)} step="0.1" type="number" value={sharesGrowth} />
              <p className="mt-1 text-xs text-muted-foreground">Use a negative value when you expect buybacks.</p>
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="discount-rate-dni">Discount rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="discount-rate-dni" onChange={(event) => setDiscountRate(event.target.value)} step="0.1" type="number" value={discountRate} />
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="terminal-growth-rate-dni">Terminal growth rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="terminal-growth-rate-dni" onChange={(event) => setTerminalGrowthRate(event.target.value)} step="0.1" type="number" value={terminalGrowthRate} />
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="projection-years-dni">Years to project</label>
              <select className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="projection-years-dni" onChange={(event) => setYears(Number(event.target.value))} value={years}>
                {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
              </select>
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="net-margin-prediction">Net margin prediction (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="net-margin-prediction" onChange={(event) => setExpectedNetMargin(event.target.value)} step="0.1" type="number" value={expectedNetMargin} />
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="revenue-growth-rate-dni">Revenue growth rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="revenue-growth-rate-dni" onChange={(event) => setRevenueGrowthRate(event.target.value)} step="0.1" type="number" value={revenueGrowthRate} />
              <p className="mt-1 text-xs text-muted-foreground">Expected yearly revenue growth applied to every projected year.</p>
            </div>
          </div>
        </section>

        <button className="mt-6 min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
          {isCalculating ? "Calculating…" : "Calculate DNI"}
        </button>
      </div>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price, revenue, shares outstanding, and net cash.</p> : null}
      {error ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{error}</p> : null}

      {result ? (
        <section aria-labelledby="dni-results-title" className="space-y-5 rounded-lg border border-border bg-card p-5">
          <div>
            <h2 className="text-lg font-semibold text-foreground" id="dni-results-title">Discounted Net Income result</h2>
            <p className="mt-1 text-sm text-muted-foreground">Projected values from the backend model.</p>
          </div>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {[
              ["Current price", formatCurrency(String(result.currentPrice), profile.currency)],
              ["Projected share price", formatCurrency(String(result.projectedSharePrice), profile.currency)],
              ["Upside / downside", formatSignedPercentage(result.upsideDownsidePercentage)],
              ["Price target CAGR", formatSignedPercentage(result.priceTargetCAGR)],
              ["Projected equity value", formatLargeNumbers(String(result.projectedEquityValue))],
            ].map(([label, value]) => (
              <div className="rounded-md bg-muted/50 p-4" key={label}>
                <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{label}</p>
                <p className={`mt-2 text-xl font-semibold ${label === "Upside / downside" ? resultTone(result.upsideDownsidePercentage) : label === "Price target CAGR" ? resultTone(result.priceTargetCAGR) : "text-foreground"}`}>{value}</p>
              </div>
            ))}
          </div>
          <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            {[
              ["Projected revenue", formatLargeNumbers(String(result.projectedRevenue))],
              ["Projected net income", formatLargeNumbers(String(result.projectedNetIncome))],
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
                      {["Year", "Revenue", "Net income", "Shares outstanding", "Present value of cash flow"].map((heading) => (
                        <th className="border-b border-border px-3 py-2 font-semibold text-foreground" key={heading}>{heading}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {result.projections.map((projection) => (
                      <tr key={projection.year}>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{projection.year}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(projection.revenue))}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(projection.netIncome))}</td>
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
    </form>
  );
}
