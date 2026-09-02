import { useEffect, useMemo, useState } from "react";

import { Loader2 } from "lucide-react";

import type { DCFResponse, DetailedCompanyResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";
import { useAuth } from "@/lib/auth-context";
import { EditableField, numericValue, projectionOptions, resultTone, SCENARIOS, VALUATION_BASE, type Scenario } from "./valuation/shared";
import { ScenarioColumnHeader, ScenarioError } from "./valuation/ScenarioLayout";
import { useScenarioValuation } from "./valuation/useScenarioValuation";
import { loadPersisted, loadPersistedWithBackend, savePersisted, valuationStorageKey } from "@/lib/storage";

type DcfAssumption = {
  revenueGrowthRate: string;
  fcfMargin: string;
  sharesGrowth: string;
};

export function DcfForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(companyData.profile.price));
  const [revenueInput, setRevenueInput] = useState(String(companyData.financials.Revenue));
  const [sharesOutstandingInput, setSharesOutstandingInput] = useState(String(companyData.financials.SharesOutstanding));
  const [netCashInput, setNetCashInput] = useState(String(companyData.financials.NetCash));
  const [freeCashFlowInput, setFreeCashFlowInput] = useState(String(companyData.financials.FCF));
  const [currentFcfMarginInput, setCurrentFcfMarginInput] = useState(String(companyData.financials.FCFMargin));
  const [years, setYears] = useState(5);
  const [discountRate, setDiscountRate] = useState("10");
  const [terminalGrowthRate, setTerminalGrowthRate] = useState("2.5");

  const profile = companyData.profile;
  const financials = companyData.financials;
  const averageRevenueGrowth = numericValue(financials.AverageRevenueGrowthYoY);
  const revenue = numericValue(revenueInput);
  const sharesOutstanding = numericValue(sharesOutstandingInput);
  const netCash = numericValue(netCashInput);
  const currentPrice = numericValue(priceInput);
  const isReady = currentPrice !== null && revenue !== null && sharesOutstanding !== null && netCash !== null;

  const defaultRevenueGrowthVal = averageRevenueGrowth !== null && Number.isFinite(averageRevenueGrowth) ? averageRevenueGrowth : 5;
  const defaultFcfMarginVal = (() => {
    const v = numericValue(financials.FCFMargin);
    return v !== null && Number.isFinite(v) ? v : 10;
  })();

  const [assumptions, setAssumptions] = useState<Record<Scenario, DcfAssumption>>({
    bear: { revenueGrowthRate: (defaultRevenueGrowthVal - 2).toFixed(2), fcfMargin: (defaultFcfMarginVal - 2).toFixed(2), sharesGrowth: "0" },
    base: { revenueGrowthRate: defaultRevenueGrowthVal.toFixed(2), fcfMargin: defaultFcfMarginVal.toFixed(2), sharesGrowth: "0" },
    bull: { revenueGrowthRate: (defaultRevenueGrowthVal + 2).toFixed(2), fcfMargin: (defaultFcfMarginVal + 2).toFixed(2), sharesGrowth: "0" },
  });

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Revenue", isEditingCurrentValues ? revenueInput : formatLargeNumbers(revenueInput)],
    ["Revenue Growth (5 Years CAGR)", averageRevenueGrowth === null ? "N/A" : formatSignedPercentage(averageRevenueGrowth)],
    ["Shares outstanding", isEditingCurrentValues ? sharesOutstandingInput : formatLargeNumbers(sharesOutstandingInput)],
    ["Net cash", isEditingCurrentValues ? netCashInput : formatLargeNumbers(netCashInput)],
    ["Free cash flow", isEditingCurrentValues ? freeCashFlowInput : formatLargeNumbers(freeCashFlowInput)],
    ["FCF margin", isEditingCurrentValues ? currentFcfMarginInput : `${numericValue(currentFcfMarginInput)?.toFixed(2) ?? "N/A"}%`],
  ], [averageRevenueGrowth, currentFcfMarginInput, freeCashFlowInput, isEditingCurrentValues, netCashInput, priceInput, profile.currency, revenueInput, sharesOutstandingInput]);

  const { results, errors, globalError, isCalculating, calculate, reset } = useScenarioValuation<DCFResponse>();
  const hasResult = results.bear || results.base || results.bull;

  const ticker = companyData.profile.symbol.toUpperCase();
  const storageKey = valuationStorageKey(ticker, "dcf");
  const [hasHydrated, setHasHydrated] = useState(false);
  const { status } = useAuth();
  const isAuthed = status === "authenticated";

  useEffect(() => {
    let cancelled = false;
    async function hydrate() {
      let persisted = null as ReturnType<typeof loadPersisted>;
      if (isAuthed) {
        persisted = await loadPersistedWithBackend(storageKey, ticker, "dcf");
      }
      if (!persisted) persisted = loadPersisted(storageKey);
    if (!persisted || !persisted.shared || !persisted.assumptions) return;
    try {
      const shared = persisted.shared as Record<string, unknown>;
      if (shared.years !== undefined) { const y = Number(shared.years); if ((projectionOptions as readonly number[]).includes(y)) setYears(y); }
      if (shared.discountRate !== undefined) setDiscountRate(String(shared.discountRate));
      if (shared.terminalGrowthRate !== undefined) setTerminalGrowthRate(String(shared.terminalGrowthRate));
      const a = persisted.assumptions as Record<Scenario, any>;
      if (a.bear && a.base && a.bull && a.bear.revenueGrowthRate !== undefined) {
        const toStr = (v: unknown) => String(v);
        setAssumptions({
          bear: { revenueGrowthRate: toStr(a.bear.revenueGrowthRate), fcfMargin: toStr(a.bear.fcfMargin), sharesGrowth: toStr(a.bear.sharesGrowth) },
          base: { revenueGrowthRate: toStr(a.base.revenueGrowthRate), fcfMargin: toStr(a.base.fcfMargin), sharesGrowth: toStr(a.base.sharesGrowth) },
          bull: { revenueGrowthRate: toStr(a.bull.revenueGrowthRate), fcfMargin: toStr(a.bull.fcfMargin), sharesGrowth: toStr(a.bull.sharesGrowth) },
        });
      }
      if (!cancelled) setHasHydrated(true);
    } catch {}
    }
    void hydrate();
    return () => { cancelled = true; };
  }, [storageKey, isAuthed, ticker]);

  function updateAssumption(scenario: Scenario, field: keyof DcfAssumption, value: string) {
    setAssumptions((prev) => ({ ...prev, [scenario]: { ...prev[scenario], [field]: value } }));
  }

  async function calculateScenarios() {
    if (!isReady || revenue === null || sharesOutstanding === null || netCash === null || currentPrice === null) return;
    reset();
    const sharedDiscountRate = numericValue(discountRate) ?? 0;
    const sharedTerminalGrowthRate = numericValue(terminalGrowthRate) ?? 0;
    const build = (a: DcfAssumption) => ({
      price: currentPrice,
      sharesOutstanding,
      revenue,
      netCash,
      expectedShareDilution: numericValue(a.sharesGrowth) ?? 0,
      yearsToProject: years,
      fcfMarginPrediction: numericValue(a.fcfMargin) ?? 0,
      expectedRevenueGrowthRate: numericValue(a.revenueGrowthRate) ?? 0,
      discountRate: sharedDiscountRate,
      terminalGrowthRate: sharedTerminalGrowthRate,
    });
    const data = await calculate(`${VALUATION_BASE}/dcf/scenarios?ticker=${encodeURIComponent(ticker)}`, {
      bear: build(assumptions.bear),
      base: build(assumptions.base),
      bull: build(assumptions.bull),
    });
    if (data && (data.bear || data.base || data.bull)) {
      savePersisted(storageKey, {
        v: 1,
        updatedAt: new Date().toISOString(),
        ticker,
        model: "dcf",
        shared: { years, discountRate, terminalGrowthRate },
        assumptions,
      });
    }
  }

  useEffect(() => {
    if (!hasHydrated || !isReady || isCalculating) return;
    void calculateScenarios();
    setHasHydrated(false);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [hasHydrated, isReady]);

  return (
    <form className="space-y-8" onSubmit={(event) => { event.preventDefault(); void calculateScenarios(); }}>
      <section aria-labelledby="dcf-current-values-title">
        <h2 className="text-lg font-semibold text-foreground" id="dcf-current-values-title">Current values</h2>
        <div className="mt-3 flex items-center gap-3">
          <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
          <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values">Edit current values</label>
        </div>
        <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data. Shared across all scenarios.</p>
        <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
          <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
          <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="Revenue" onChange={setRevenueInput} value={lockedFields[1][1]} />
          <EditableField editable={false} label="Revenue Growth (5 Year CAGR)" onChange={() => {}} value={lockedFields[2][1]} />
          <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="Shares outstanding" onChange={setSharesOutstandingInput} value={lockedFields[3][1]} />
          <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="Net cash" onChange={setNetCashInput} value={lockedFields[4][1]} />
          <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="Free cash flow" onChange={setFreeCashFlowInput} value={lockedFields[5][1]} />
          <EditableField editable={isEditingCurrentValues} disabled={isCalculating} label="FCF margin" onChange={setCurrentFcfMarginInput} value={lockedFields[6][1]} />
        </div>
      </section>

      <section aria-labelledby="dcf-assumptions-title">
        <h2 className="text-lg font-semibold text-foreground" id="dcf-assumptions-title">Projection assumptions — Bear / Base / Bull</h2>
        <div className="mt-4 grid gap-4 sm:grid-cols-3 max-w-2xl items-end">
          <div>
            <label className="text-sm font-medium text-foreground flex min-h-10 items-end leading-tight" htmlFor="projection-years">Years to project (shared)</label>
            <select disabled={isCalculating} className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:opacity-60" id="projection-years" onChange={(event) => setYears(Number(event.target.value))} value={years}>
              {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
            </select>
          </div>
          <div>
            <label className="text-sm font-medium text-foreground flex min-h-10 items-end leading-tight" htmlFor="discount-rate">Discount rate (%) (shared)</label>
            <input disabled={isCalculating} className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:opacity-60" id="discount-rate" onChange={(event) => setDiscountRate(event.target.value)} step="0.01" type="number" value={discountRate} />
          </div>
          <div>
            <label className="text-sm font-medium text-foreground flex min-h-10 items-end leading-tight" htmlFor="terminal-growth-rate">Terminal growth rate (%) (shared)</label>
            <input disabled={isCalculating} className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:opacity-60" id="terminal-growth-rate" onChange={(event) => setTerminalGrowthRate(event.target.value)} step="0.01" type="number" value={terminalGrowthRate} />
          </div>
        </div>

        <div className="mt-6 grid gap-6 md:grid-cols-3">
          {SCENARIOS.map((scenario) => (
            <div key={scenario} className="space-y-4 rounded-lg border border-border bg-card p-4">
              <ScenarioColumnHeader scenario={scenario} />
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`dcf-${scenario}-revenue-growth`}>Revenue growth rate (%)</label>
                <input disabled={isCalculating} id={`dcf-${scenario}-revenue-growth`} className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:opacity-60" onChange={(e) => updateAssumption(scenario, "revenueGrowthRate", e.target.value)} step="0.01" type="number" value={assumptions[scenario].revenueGrowthRate} />
              </div>
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`dcf-${scenario}-fcf-margin`}>FCF margin prediction (%)</label>
                <input disabled={isCalculating} id={`dcf-${scenario}-fcf-margin`} className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:opacity-60" onChange={(e) => updateAssumption(scenario, "fcfMargin", e.target.value)} step="0.01" type="number" value={assumptions[scenario].fcfMargin} />
              </div>
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`dcf-${scenario}-shares`}>Number of shares growth (%)</label>
                <input disabled={isCalculating} id={`dcf-${scenario}-shares`} className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:opacity-60" onChange={(e) => updateAssumption(scenario, "sharesGrowth", e.target.value)} step="0.01" type="number" value={assumptions[scenario].sharesGrowth} />
              </div>
              <ScenarioError message={errors[scenario]} />
            </div>
          ))}
        </div>
      </section>

      <button className="min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
        {isCalculating ? "Calculating…" : "Calculate All Scenarios"}
      </button>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price, revenue, shares outstanding, and net cash.</p> : null}
      {globalError ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{globalError}</p> : null}

      {(hasResult || isCalculating) ? (
        <section aria-busy={isCalculating} aria-labelledby="dcf-results-title" className={`relative space-y-5 rounded-lg border border-border bg-card p-5 min-h-[360px] transition-opacity duration-200 ${isCalculating && hasResult ? "opacity-60" : "opacity-100"}`}>
          {isCalculating && hasResult ? (
            <div className="absolute inset-0 z-10 flex items-center justify-center bg-card/60 backdrop-blur-[1px] rounded-lg">
              <div className="flex items-center gap-2 text-sm font-medium text-foreground">
                <Loader2 className="h-5 w-5 animate-spin text-primary" />
                Calculating…
              </div>
            </div>
          ) : null}
          {!hasResult && isCalculating ? (
            <div className="space-y-4 animate-pulse">
              <div className="h-6 bg-muted rounded w-1/3" />
              <div className="h-4 bg-muted rounded w-1/2" />
              <div className="grid gap-4 md:grid-cols-3">
                {SCENARIOS.map((s) => (
                  <div key={s} className="rounded-md bg-muted/50 p-4 space-y-3">
                    <div className="h-4 bg-muted rounded w-1/3" />
                    <div className="h-5 bg-muted rounded w-2/3" />
                    <div className="h-4 bg-muted rounded w-1/2" />
                    <div className="h-4 bg-muted rounded w-3/4" />
                  </div>
                ))}
              </div>
            </div>
          ) : (
            <>
              <div>
                <h2 className="text-lg font-semibold text-foreground" id="dcf-results-title">DCF result — Bear / Base / Bull</h2>
                <p className="mt-1 text-sm text-muted-foreground">Side-by-side intrinsic value comparison. Shared facts, independent assumptions.</p>
              </div>
              <div className="grid gap-4 md:grid-cols-3">
                {SCENARIOS.map((scenario) => {
                  const r = results[scenario];
                  if (!r) return (
                    <div key={scenario} className="rounded-md bg-muted/50 p-4">
                      <ScenarioColumnHeader scenario={scenario} />
                      <p className="mt-2 text-sm text-muted-foreground">{errors[scenario] ?? "No result"}</p>
                    </div>
                  );
                  return (
                    <div key={scenario} className="space-y-3 rounded-md bg-muted/50 p-4">
                      <ScenarioColumnHeader scenario={scenario} />
                      <div className="space-y-2 text-sm">
                        <div className="flex justify-between gap-2"><span className="text-muted-foreground">Fair value</span><span className="font-semibold text-foreground">{formatCurrency(String(r.projectedSharePrice), profile.currency)}</span></div>
                        <div className="flex justify-between gap-2"><span className="text-muted-foreground">Upside</span><span className={`font-semibold ${resultTone(r.upsideDownsidePercentage)}`}>{formatSignedPercentage(r.upsideDownsidePercentage)}</span></div>
                        <div className="flex justify-between gap-2"><span className="text-muted-foreground">CAGR</span><span className={`font-semibold ${resultTone(r.priceTargetCAGR)}`}>{formatSignedPercentage(r.priceTargetCAGR)}</span></div>
                        <div className="flex justify-between gap-2"><span className="text-muted-foreground">Future price</span><span className="font-medium text-foreground">{formatCurrency(String(r.finalFuturePriceTarget), profile.currency)}</span></div>
                        <div className="flex justify-between gap-2"><span className="text-muted-foreground">Equity value</span><span className="font-medium text-foreground">{formatLargeNumbers(String(r.projectedEquityValue))}</span></div>
                      </div>
                      {r.projections.length > 0 ? (
                        <details>
                          <summary className="cursor-pointer text-xs font-medium text-primary">Yearly projections</summary>
                          <div className="mt-2 overflow-x-auto">
                            <table className="w-full text-left text-xs">
                              <thead><tr><th className="px-2 py-1 font-semibold">Y</th><th className="px-2 py-1 font-semibold">FCF</th><th className="px-2 py-1 font-semibold">PV</th></tr></thead>
                              <tbody>{r.projections.map((p) => <tr key={p.year}><td className="px-2 py-1 text-muted-foreground">{p.year}</td><td className="px-2 py-1 text-muted-foreground">{formatLargeNumbers(String(p.freeCashFlow))}</td><td className="px-2 py-1 text-muted-foreground">{formatLargeNumbers(String(p.presentValueOfCashFlow))}</td></tr>)}</tbody>
                            </table>
                          </div>
                        </details>
                      ) : null}
                    </div>
                  );
                })}
              </div>
            </>
          )}
        </section>
      ) : null}
    </form>
  );
}
