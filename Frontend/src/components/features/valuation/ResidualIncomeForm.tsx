import { useMemo, useState } from "react";

import type { DetailedCompanyResponse, ResidualIncomeResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";
import { EditableField, numericValue, projectionOptions, resultTone, VALUATION_BASE } from "./shared";

export function ResidualIncomeForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const profile = companyData.profile;
  const financials = companyData.financials;

  const defaultRoe = (() => {
    const v = numericValue(financials.ReturnOnEquityTTM);
    if (v !== null && Number.isFinite(v)) {
      // AV returns ROE as decimal (0.15) or already percent; if |v|<1 treat as decimal
      const pct = Math.abs(v) < 1 ? v * 100 : v;
      return String(pct.toFixed(2));
    }
    return "12";
  })();
  const defaultPayout = (() => {
    const div = numericValue(financials.DividendPerShare);
    const eps = numericValue(financials.EPS);
    if (div !== null && eps !== null && Number.isFinite(div) && Number.isFinite(eps) && eps !== 0 && div >= 0) {
      const payout = (div / eps) * 100;
      if (Number.isFinite(payout) && payout >= 0 && payout <= 100) return String(payout.toFixed(2));
    }
    return "30";
  })();

  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(profile.price));
  const [bvpsInput, setBvpsInput] = useState(financials.BookValue);
  const [roeInput, setRoeInput] = useState(defaultRoe);
  const [payoutInput, setPayoutInput] = useState(defaultPayout);
  const [costOfEquity, setCostOfEquity] = useState("10");
  const [terminalGrowthRate, setTerminalGrowthRate] = useState("2.5");
  const [years, setYears] = useState(5);
  const [result, setResult] = useState<ResidualIncomeResponse | null>(null);
  const [isCalculating, setIsCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const currentPrice = numericValue(priceInput);
  const bookValuePerShare = numericValue(bvpsInput);
  const returnOnEquity = numericValue(roeInput);
  const dividendPayoutRatio = numericValue(payoutInput);
  const isReady = currentPrice !== null && bookValuePerShare !== null && returnOnEquity !== null && dividendPayoutRatio !== null;

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Book value per share", isEditingCurrentValues ? bvpsInput : formatLargeNumbers(bvpsInput)],
    ["ROE", isEditingCurrentValues ? roeInput : `${numericValue(roeInput)?.toFixed(2) ?? "N/A"}%`],
    ["Dividend per share", formatLargeNumbers(financials.DividendPerShare)],
    ["EPS", formatLargeNumbers(financials.EPS)],
  ], [bvpsInput, financials.BookValue, financials.DividendPerShare, financials.EPS, isEditingCurrentValues, priceInput, profile.currency, roeInput]);

  async function calculate() {
    if (!isReady || currentPrice === null || bookValuePerShare === null || returnOnEquity === null || dividendPayoutRatio === null) return;
    setIsCalculating(true);
    setError(null);
    setResult(null);
    try {
      const response = await fetch(`${VALUATION_BASE}/residual-income`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          price: currentPrice,
          bookValuePerShare,
          returnOnEquity,
          dividendPayoutRatio,
          costOfEquity: numericValue(costOfEquity) ?? 0,
          yearsToProject: years,
          terminalGrowthRate: numericValue(terminalGrowthRate) ?? 0,
        }),
      });
      if (!response.ok) {
        const text = await response.text();
        throw new Error(text || "Unable to calculate the residual income valuation.");
      }
      setResult((await response.json()) as ResidualIncomeResponse);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Unable to calculate the residual income valuation.");
    } finally {
      setIsCalculating(false);
    }
  }

  return (
    <form className="space-y-8 grid grid-cols-1 xl:grid-cols-2 gap-x-4" onSubmit={(event) => { event.preventDefault(); void calculate(); }}>
      <div>
        <section aria-labelledby="rim-current-values-title">
          <h2 className="text-lg font-semibold text-foreground" id="rim-current-values-title">Current values</h2>
          <div className="mt-3 flex items-center gap-3">
            <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-rim" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
            <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-rim">Edit current values</label>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data.</p>
          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
            <EditableField editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
            <EditableField editable={isEditingCurrentValues} label="Book value per share" onChange={setBvpsInput} value={lockedFields[1][1]} />
            <EditableField editable={isEditingCurrentValues} label="ROE" onChange={setRoeInput} value={lockedFields[2][1]} />
            <EditableField editable={false} label="Dividend per share" onChange={() => { }} value={lockedFields[3][1]} />
            <EditableField editable={false} label="EPS" onChange={() => { }} value={lockedFields[4][1]} />
          </div>
        </section>

        <section aria-labelledby="rim-assumptions-title">
          <h2 className="text-lg font-semibold text-foreground" id="rim-assumptions-title">Projection assumptions</h2>
          <div className="mt-5 grid gap-5 sm:grid-cols-2">
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="payout-ratio">Dividend payout ratio (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="payout-ratio" max="100" min="0" onChange={(event) => setPayoutInput(event.target.value)} step="0.1" type="number" value={payoutInput} />
              <p className="mt-1 text-xs text-muted-foreground">Portion of earnings paid as dividends; remainder retained in book value.</p>
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="cost-of-equity">Cost of equity (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="cost-of-equity" onChange={(event) => setCostOfEquity(event.target.value)} step="0.1" type="number" value={costOfEquity} />
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="terminal-growth-rate-rim">Terminal growth rate (%)</label>
              <input className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="terminal-growth-rate-rim" onChange={(event) => setTerminalGrowthRate(event.target.value)} step="0.1" type="number" value={terminalGrowthRate} />
            </div>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="projection-years-rim">Years to project</label>
              <select className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="projection-years-rim" onChange={(event) => setYears(Number(event.target.value))} value={years}>
                {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
              </select>
            </div>
          </div>
          <p className="mt-3 text-xs text-muted-foreground">Residual income = (ROE − ke) × BVPS; intrinsic value = BVPS + PV(residuals) + PV(terminal).</p>
        </section>

        <button className="mt-6 min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
          {isCalculating ? "Calculating…" : "Calculate Residual Income"}
        </button>
      </div>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price, book value per share, ROE, and payout ratio.</p> : null}
      {error ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{error}</p> : null}

      {result ? (
        <section aria-labelledby="rim-results-title" className="space-y-5 rounded-lg border border-border bg-card p-5">
          <div>
            <h2 className="text-lg font-semibold text-foreground" id="rim-results-title">Residual Income result</h2>
            <p className="mt-1 text-sm text-muted-foreground">Bank-focused book value model — intrinsic value includes retained earnings.</p>
          </div>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {[
              ["Current price", formatCurrency(String(result.currentPrice), profile.currency)],
              ["Intrinsic value", formatCurrency(String(result.intrinsicValue), profile.currency)],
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
              ["Current BVPS", formatLargeNumbers(String(result.currentBookValuePerShare))],
              ["Future BVPS", formatLargeNumbers(String(result.futureBookValuePerShare))],
              ["Future price target", formatCurrency(String(result.futurePriceTarget), profile.currency)],
              ["Terminal value", formatLargeNumbers(String(result.terminalValue))],
              ["PV of residuals", formatLargeNumbers(String(result.presentValueOfResiduals))],
              ["PV of terminal", formatLargeNumbers(String(result.presentValueOfTerminal))],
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
                <table className="w-full min-w-[40rem] text-left text-sm">
                  <thead>
                    <tr>
                      {["Year", "BVPS", "EPS", "Residual income", "PV of residual"].map((heading) => (
                        <th className="border-b border-border px-3 py-2 font-semibold text-foreground" key={heading}>{heading}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {result.projections.map((p) => (
                      <tr key={p.year}>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{p.year}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(p.bookValuePerShare))}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(p.eps))}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(p.residualIncome))}</td>
                        <td className="border-b border-border px-3 py-2 text-muted-foreground">{formatLargeNumbers(String(p.presentValueOfResidual))}</td>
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
