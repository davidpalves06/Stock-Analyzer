import { useMemo, useState } from "react";

import type { DDMResponse, DetailedCompanyResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatPercentage, formatSignedPercentage } from "@/lib/formatters";
import { EditableField, numericValue, resultTone, VALUATION_BASE } from "./shared";

export function DdmForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const profile = companyData.profile;
  const financials = companyData.financials;

  const defaultDividend = (() => {
    const v = numericValue(financials.DividendPerShare);
    return v !== null && Number.isFinite(v) ? String(v) : "0";
  })();

  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(profile.price));
  const [dividendInput, setDividendInput] = useState(defaultDividend);
  const [dividendGrowthRate, setDividendGrowthRate] = useState("5");
  const [discountRate, setDiscountRate] = useState("10");
  const [result, setResult] = useState<DDMResponse | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const currentPrice = numericValue(priceInput);
  const dividendPerShare = numericValue(dividendInput);
  const isReady = currentPrice !== null && dividendPerShare !== null;

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Dividend per share", isEditingCurrentValues ? dividendInput : formatLargeNumbers(dividendInput)],
    ["Dividend yield", formatPercentage(financials.DividendYield)],
  ], [dividendInput, financials.DividendYield, isEditingCurrentValues, priceInput, profile.currency]);

  async function calculate() {
    if (!isReady || currentPrice === null || dividendPerShare === null) return;
    setIsCalculating(true);
    setError(null);
    setResult(null);
    try {
      const response = await fetch(`${VALUATION_BASE}/ddm`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          price: currentPrice,
          dividendPerShare,
          dividendGrowthRate: numericValue(dividendGrowthRate) ?? 0,
          discountRate: numericValue(discountRate) ?? 0,
        }),
      });
      if (!response.ok) {
        const text = await response.text();
        throw new Error(text || "Unable to calculate the DDM valuation.");
      }
      setResult((await response.json()) as DDMResponse);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to calculate the DDM valuation.");
    } finally {
      setIsCalculating(false);
    }
  }

  return (
    <form className="space-y-8 grid grid-cols-1 xl:grid-cols-2 gap-x-4" onSubmit={(event) => { event.preventDefault(); void calculate(); }}>
      <div>
        <section aria-labelledby="ddm-current-values-title">
          <h2 className="text-lg font-semibold text-foreground" id="ddm-current-values-title">Current values</h2>
          <div className="mt-3 flex items-center gap-3">
            <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-ddm" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
            <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-ddm">Edit current values</label>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data.</p>
          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
            <EditableField editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
            <EditableField editable={isEditingCurrentValues} label="Dividend per share" onChange={setDividendInput} value={lockedFields[1][1]} />
            <EditableField editable={false} label="Dividend yield" onChange={() => { }} value={lockedFields[2][1]} />
          </div>
        </section>

        <section aria-labelledby="ddm-assumptions-title">
          <h2 className="text-lg font-semibold text-foreground" id="ddm-assumptions-title">Projection assumptions</h2>
          <div className="mt-5 grid gap-5 sm:grid-cols-2">
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="dividend-growth-rate">Dividend growth rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="dividend-growth-rate" onChange={(event) => setDividendGrowthRate(event.target.value)} step="0.1" type="number" value={dividendGrowthRate} />
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="discount-rate-ddm">Discount rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="discount-rate-ddm" onChange={(event) => setDiscountRate(event.target.value)} step="0.1" type="number" value={discountRate} />
            </div>
          </div>
          <p className="mt-3 text-xs text-muted-foreground">Single-stage Gordon growth: fair value = D1 / (r − g).</p>
        </section>

        <button className="mt-6 min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
          {isCalculating ? "Calculating…" : "Calculate DDM"}
        </button>
      </div>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price and dividend per share.</p> : null}
      {error ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{error}</p> : null}

      {result ? (
        <section aria-labelledby="ddm-results-title" className="space-y-5 rounded-lg border border-border bg-card p-5">
          <div>
            <h2 className="text-lg font-semibold text-foreground" id="ddm-results-title">DDM result</h2>
            <p className="mt-1 text-sm text-muted-foreground">Single-stage dividend discount model.</p>
          </div>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {[
              ["Current price", formatCurrency(String(result.currentPrice), profile.currency)],
              ["Fair value", formatCurrency(String(result.fairValuePerShare), profile.currency)],
              ["Upside / downside", formatSignedPercentage(result.upsideDownsidePercentage)],
            ].map(([label, value]) => (
              <div className="rounded-md bg-muted/50 p-4" key={label}>
                <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{label}</p>
                <p className={`mt-2 text-xl font-semibold ${label === "Upside / downside" ? resultTone(result.upsideDownsidePercentage) : "text-foreground"}`}>{value}</p>
              </div>
            ))}
          </div>
          <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            <div className="flex justify-between gap-4 border-b border-border pb-2">
              <dt className="text-muted-foreground">Projected dividend (D1)</dt>
              <dd className="font-medium text-foreground">{formatLargeNumbers(String(result.projectedDividend))}</dd>
            </div>
          </dl>
        </section>
      ) : null}
    </form>
  );
}
