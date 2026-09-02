import { useMemo, useState } from "react";

import { Loader2 } from "lucide-react";

import type { DetailedCompanyResponse, GrahamResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";
import { EditableField, numericValue, resultTone, VALUATION_BASE } from "./shared";

export function GrahamForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const profile = companyData.profile;
  const financials = companyData.financials;

  const defaultEps = (() => {
    const v = numericValue(financials.EPS);
    return v !== null && Number.isFinite(v) ? String(v) : "0";
  })();
  const defaultBvps = (() => {
    const bv = numericValue(financials.BookValue);
    if (bv !== null && Number.isFinite(bv)) return String(bv.toFixed(2));
    return "0";
  })();

  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(profile.price));
  const [epsInput, setEpsInput] = useState(defaultEps);
  const [bvpsInput, setBvpsInput] = useState(defaultBvps);
  const [result, setResult] = useState<GrahamResponse | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const currentPrice = numericValue(priceInput);
  const eps = numericValue(epsInput);
  const bookValuePerShare = numericValue(bvpsInput);
  const isReady = currentPrice !== null && eps !== null && bookValuePerShare !== null;

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["EPS", isEditingCurrentValues ? epsInput : formatLargeNumbers(epsInput)],
    ["Book value per share", isEditingCurrentValues ? bvpsInput : formatLargeNumbers(bvpsInput)],
  ], [bvpsInput, epsInput, financials.BookValue, isEditingCurrentValues, priceInput, profile.currency]);

  async function calculate() {
    if (!isReady || currentPrice === null || eps === null || bookValuePerShare === null) return;
    setIsCalculating(true);
    setError(null);
    try {
      const response = await fetch(`${VALUATION_BASE}/graham`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          price: currentPrice,
          eps,
          bookValuePerShare,
        }),
      });
      if (!response.ok) {
        const text = await response.text();
        throw new Error(text || "Unable to calculate the Graham Number.");
      }
      setResult((await response.json()) as GrahamResponse);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to calculate the Graham Number.");
    } finally {
      setIsCalculating(false);
    }
  }

  return (
    <form className="space-y-8 grid grid-cols-1 xl:grid-cols-2 gap-x-4" onSubmit={(event) => { event.preventDefault(); void calculate(); }}>
      <div>
        <section aria-labelledby="graham-current-values-title">
          <h2 className="text-lg font-semibold text-foreground" id="graham-current-values-title">Current values</h2>
          <div className="mt-3 flex items-center gap-3">
            <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-graham" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
            <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-graham">Edit current values</label>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data.</p>
          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
            <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
            <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="EPS" onChange={setEpsInput} value={lockedFields[1][1]} />
            <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="Book value per share" onChange={setBvpsInput} value={lockedFields[2][1]} />
          </div>
        </section>

        <section aria-labelledby="graham-info-title">
          <h2 className="text-lg font-semibold text-foreground" id="graham-info-title">About Graham Number</h2>
          <p className="mt-2 text-sm text-muted-foreground">Graham Number = √(22.5 × EPS × Book Value per Share). No growth or discount assumptions — a classic Benjamin Graham intrinsic value.</p>
        </section>

        <button className="mt-6 min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
          {isCalculating ? "Calculating…" : "Calculate Graham Number"}
        </button>
      </div>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price, EPS, and book value per share.</p> : null}
      {error ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{error}</p> : null}

      {(result || isCalculating) ? (
        <section aria-busy={isCalculating} aria-labelledby="graham-results-title" className={`relative space-y-5 rounded-lg border border-border bg-card p-5 min-h-[260px] transition-opacity duration-200 ${isCalculating && result ? "opacity-60" : "opacity-100"}`}>
          {isCalculating && result ? (
            <div className="absolute inset-0 z-10 flex items-center justify-center bg-card/60 backdrop-blur-[1px] rounded-lg">
              <div className="flex items-center gap-2 text-sm font-medium text-foreground">
                <Loader2 className="h-5 w-5 animate-spin text-primary" />
                Calculating…
              </div>
            </div>
          ) : null}
          {!result && isCalculating ? (
            <div className="space-y-4 animate-pulse">
              <div className="h-6 bg-muted rounded w-1/3" />
              <div className="h-4 bg-muted rounded w-1/2" />
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <div className="h-20 bg-muted rounded" />
                <div className="h-20 bg-muted rounded" />
                <div className="h-20 bg-muted rounded" />
              </div>
            </div>
          ) : result ? (
            <>
              <div>
                <h2 className="text-lg font-semibold text-foreground" id="graham-results-title">Graham Number result</h2>
                <p className="mt-1 text-sm text-muted-foreground">Intrinsic value per Benjamin Graham.</p>
              </div>
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {[
                  ["Current price", formatCurrency(String(result.currentPrice), profile.currency)],
                  ["Graham Number", formatCurrency(String(result.grahamNumber), profile.currency)],
                  ["Upside / downside", formatSignedPercentage(result.upsideDownsidePercentage)],
                ].map(([label, value]) => (
                  <div className="rounded-md bg-muted/50 p-4" key={label}>
                    <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{label}</p>
                    <p className={`mt-2 text-xl font-semibold ${label === "Upside / downside" ? resultTone(result.upsideDownsidePercentage) : "text-foreground"}`}>{value}</p>
                  </div>
                ))}
              </div>
              <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
                {[
                  ["EPS", formatLargeNumbers(String(result.eps))],
                  ["Book value per share", formatLargeNumbers(String(result.bookValuePerShare))],
                ].map(([label, value]) => (
                  <div className="flex justify-between gap-4 border-b border-border pb-2" key={label as string}>
                    <dt className="text-muted-foreground">{label}</dt>
                    <dd className="font-medium text-foreground">{value}</dd>
                  </div>
                ))}
              </dl>
            </>
          ) : null}
        </section>
      ) : null}
    </form>
  );
}
