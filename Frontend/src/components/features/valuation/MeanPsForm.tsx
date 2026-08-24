import { useMemo, useState } from "react";

import type { DetailedCompanyResponse, MeanPsResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";
import { EditableField, numericValue, projectionOptions, resultTone, VALUATION_BASE } from "./shared";

export function MeanPsForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const profile = companyData.profile;
  const financials = companyData.financials;

  const defaultPsMultiple = (() => {
    const v = numericValue(financials.PriceToSalesRatioTTM);
    return v !== null && Number.isFinite(v) && v > 0 ? String(v.toFixed(2)) : "2";
  })();

  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(profile.price));
  const [revenueInput, setRevenueInput] = useState(String(financials.Revenue));
  const [sharesOutstandingInput, setSharesOutstandingInput] = useState(String(financials.SharesOutstanding));
  const [years, setYears] = useState(5);
  const [revenueGrowthRate, setRevenueGrowthRate] = useState("5");
  const [sharesGrowth, setSharesGrowth] = useState("0");
  const [expectedPsMultiple, setExpectedPsMultiple] = useState(defaultPsMultiple);
  const [result, setResult] = useState<MeanPsResponse | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const currentPrice = numericValue(priceInput);
  const revenue = numericValue(revenueInput);
  const sharesOutstanding = numericValue(sharesOutstandingInput);
  const isReady = currentPrice !== null && revenue !== null && sharesOutstanding !== null;

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Revenue", isEditingCurrentValues ? revenueInput : formatLargeNumbers(revenueInput)],
    ["Shares outstanding", isEditingCurrentValues ? sharesOutstandingInput : formatLargeNumbers(sharesOutstandingInput)],
    ["Current P/S", formatLargeNumbers(financials.PriceToSalesRatioTTM)],
  ], [financials.PriceToSalesRatioTTM, isEditingCurrentValues, priceInput, profile.currency, revenueInput, sharesOutstandingInput]);

  async function calculate() {
    if (!isReady || currentPrice === null || revenue === null || sharesOutstanding === null) return;
    setIsCalculating(true);
    setError(null);
    setResult(null);
    try {
      const response = await fetch(`${VALUATION_BASE}/mean-ps`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          price: currentPrice,
          sharesOutstanding,
          revenue,
          expectedRevenueGrowthRate: numericValue(revenueGrowthRate) ?? 0,
          yearsToProject: years,
          expectedShareDilution: numericValue(sharesGrowth) ?? 0,
          expectedPsMultiple: numericValue(expectedPsMultiple) ?? 0,
        }),
      });
      if (!response.ok) {
        const text = await response.text();
        throw new Error(text || "Unable to calculate the mean P/S valuation.");
      }
      setResult((await response.json()) as MeanPsResponse);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to calculate the mean P/S valuation.");
    } finally {
      setIsCalculating(false);
    }
  }

  return (
    <form className="space-y-8 grid grid-cols-1 xl:grid-cols-2 gap-x-4" onSubmit={(event) => { event.preventDefault(); void calculate(); }}>
      <div>
        <section aria-labelledby="meanps-current-values-title">
          <h2 className="text-lg font-semibold text-foreground" id="meanps-current-values-title">Current values</h2>
          <div className="mt-3 flex items-center gap-3">
            <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-meanps" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
            <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-meanps">Edit current values</label>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data.</p>
          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
            <EditableField editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
            <EditableField editable={isEditingCurrentValues} label="Revenue" onChange={setRevenueInput} value={lockedFields[1][1]} />
            <EditableField editable={isEditingCurrentValues} label="Shares outstanding" onChange={setSharesOutstandingInput} value={lockedFields[2][1]} />
            <EditableField editable={false} label="Current P/S" onChange={() => {}} value={lockedFields[3][1]} />
          </div>
        </section>

        <section aria-labelledby="meanps-assumptions-title">
          <h2 className="text-lg font-semibold text-foreground" id="meanps-assumptions-title">Projection assumptions</h2>
          <div className="mt-5 grid gap-5 sm:grid-cols-2">
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="revenue-growth-rate-meanps">Revenue growth rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="revenue-growth-rate-meanps" onChange={(event) => setRevenueGrowthRate(event.target.value)} step="0.1" type="number" value={revenueGrowthRate} />
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="projection-years-meanps">Years to project</label>
              <select className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="projection-years-meanps" onChange={(event) => setYears(Number(event.target.value))} value={years}>
                {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
              </select>
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="shares-growth-meanps">Number of shares growth (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="shares-growth-meanps" onChange={(event) => setSharesGrowth(event.target.value)} step="0.1" type="number" value={sharesGrowth} />
              <p className="mt-1 text-xs text-muted-foreground">Use a negative value when you expect buybacks.</p>
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="expected-ps-multiple">Expected P/S multiple</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="expected-ps-multiple" onChange={(event) => setExpectedPsMultiple(event.target.value)} step="0.1" type="number" value={expectedPsMultiple} />
            </div>
          </div>
          <p className="mt-3 text-xs text-muted-foreground">Undiscounted exit multiple: future price = future revenue × P/S / future shares.</p>
        </section>

        <button className="mt-6 min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
          {isCalculating ? "Calculating…" : "Calculate P/S"}
        </button>
      </div>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price, revenue, and shares outstanding.</p> : null}
      {error ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{error}</p> : null}

      {result ? (
        <section aria-labelledby="meanps-results-title" className="space-y-5 rounded-lg border border-border bg-card p-5">
          <div>
            <h2 className="text-lg font-semibold text-foreground" id="meanps-results-title">Mean P/S result</h2>
            <p className="mt-1 text-sm text-muted-foreground">Undiscounted exit-multiple valuation on sales.</p>
          </div>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {[
              ["Current price", formatCurrency(String(result.currentPrice), profile.currency)],
              ["Future price target", formatCurrency(String(result.futurePriceTarget), profile.currency)],
              ["Upside / downside", formatSignedPercentage(result.upsideDownsidePercentage)],
              ["Price target CAGR", formatSignedPercentage(result.priceTargetCAGR)],
            ].map(([label, value]) => (
              <div className="rounded-md bg-muted/50 p-4" key={label}>
                <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{label}</p>
                <p className={`mt-2 text-xl font-semibold ${label === "Upside / downside" ? resultTone(result.upsideDownsidePercentage) : label === "Price target CAGR" ? resultTone(result.priceTargetCAGR) : "text-foreground"}`}>{value}</p>
              </div>
            ))}
          </div>
          <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            {[
              ["Future revenue", formatLargeNumbers(String(result.futureRevenue))],
              ["Future shares outstanding", formatLargeNumbers(String(result.futureSharesOutstanding))],
              ["Future equity value", formatLargeNumbers(String(result.futureEquityValue))],
            ].map(([label, value]) => (
              <div className="flex justify-between gap-4 border-b border-border pb-2" key={label as string}>
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="font-medium text-foreground">{value}</dd>
              </div>
            ))}
          </dl>
        </section>
      ) : null}
    </form>
  );
}
