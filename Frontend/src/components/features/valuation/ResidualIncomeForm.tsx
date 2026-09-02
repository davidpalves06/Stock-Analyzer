import { useEffect, useMemo, useState } from "react";

import { Loader2 } from "lucide-react";

import type { DetailedCompanyResponse, ResidualIncomeResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";
import { useAuth } from "@/lib/auth-context";
import { EditableField, numericValue, projectionOptions, resultTone, SCENARIOS, VALUATION_BASE, type Scenario } from "./shared";
import { loadPersisted, loadPersistedWithBackend, savePersisted, valuationStorageKey } from "@/lib/storage";
import { ScenarioColumnHeader, ScenarioError } from "./ScenarioLayout";
import { useScenarioValuation } from "./useScenarioValuation";

type RimAssumption = {
  returnOnEquity: string;
};

export function ResidualIncomeForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const profile = companyData.profile;
  const financials = companyData.financials;

  const defaultBvps = (() => {
    const bv = numericValue(financials.BookValue);
    if (bv !== null && Number.isFinite(bv)) return String(bv.toFixed(2));
    return "10";
  })();
  const defaultRoe = (() => {
    const v = numericValue(financials.ReturnOnEquityTTM);
    if (v !== null && Number.isFinite(v)) {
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
  const defaultPayoutVal = (() => {
    const v = numericValue(defaultPayout);
    return v !== null && Number.isFinite(v) ? v : 30;
  })();

  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(profile.price));
  const [bvpsInput, setBvpsInput] = useState(defaultBvps);
  const [years, setYears] = useState(5);
  const [costOfEquity, setCostOfEquity] = useState("10");
  const [terminalGrowthRate, setTerminalGrowthRate] = useState("2.5");
  const [dividendPayoutRatio, setDividendPayoutRatio] = useState(defaultPayout);
  const [assumptions, setAssumptions] = useState<Record<Scenario, RimAssumption>>({
    bear: { returnOnEquity: String((Number(defaultRoe) - 3).toFixed(2)) },
    base: { returnOnEquity: defaultRoe },
    bull: { returnOnEquity: String((Number(defaultRoe) + 3).toFixed(2)) },
  });
  const ticker = companyData.profile.symbol.toUpperCase();
  const storageKey = valuationStorageKey(ticker, "residual-income");
  const [hasHydrated, setHasHydrated] = useState(false);
  const { status } = useAuth();
  const isAuthed = status === "authenticated";

  useEffect(() => {
    let cancelled = false;
    async function hydrate() {
      let persisted = null as ReturnType<typeof loadPersisted>;
      if (isAuthed) {
        persisted = await loadPersistedWithBackend(storageKey, ticker, "residual-income");
      }
      if (!persisted) persisted = loadPersisted(storageKey);
    if (!persisted || !persisted.shared || !persisted.assumptions) return;
    try {
      const shared = persisted.shared as Record<string, unknown>;
      if (shared.years !== undefined) { const y = Number(shared.years); if ((projectionOptions as readonly number[]).includes(y)) setYears(y); }
      if (shared.costOfEquity !== undefined) setCostOfEquity(String(shared.costOfEquity));
      if (shared.terminalGrowthRate !== undefined) setTerminalGrowthRate(String(shared.terminalGrowthRate));
      if (shared.dividendPayoutRatio !== undefined) setDividendPayoutRatio(String(shared.dividendPayoutRatio));
      const a = persisted.assumptions as Record<Scenario, any>;
      if (a.bear && a.base && a.bull && a.bear.returnOnEquity !== undefined) {
        const toStr = (v: unknown) => String(v);
        setAssumptions({
          bear: { returnOnEquity: toStr(a.bear.returnOnEquity) },
          base: { returnOnEquity: toStr(a.base.returnOnEquity) },
          bull: { returnOnEquity: toStr(a.bull.returnOnEquity) },
        });
      }
      if (!cancelled) setHasHydrated(true);
    } catch {}
    }
    void hydrate();
    return () => { cancelled = true; };
  }, [storageKey, isAuthed, ticker]);

  const currentPrice = numericValue(priceInput);
  const bookValuePerShare = numericValue(bvpsInput);
  const isReady = currentPrice !== null && bookValuePerShare !== null;

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Book value per share", isEditingCurrentValues ? bvpsInput : formatLargeNumbers(bvpsInput)],
    ["Book value", formatLargeNumbers(financials.BookValue)],
    ["Dividend per share", formatLargeNumbers(financials.DividendPerShare)],
    ["EPS", formatLargeNumbers(financials.EPS)],
    ["ROE", `${defaultRoe}%`],
  ], [bvpsInput, defaultRoe, financials.BookValue, financials.DividendPerShare, financials.EPS, isEditingCurrentValues, priceInput, profile.currency]);

  const { results, errors, globalError, isCalculating, calculate, reset } = useScenarioValuation<ResidualIncomeResponse>();
  const hasResult = results.bear || results.base || results.bull;

  function updateAssumption(scenario: Scenario, field: keyof RimAssumption, value: string) {
    setAssumptions((prev) => ({ ...prev, [scenario]: { ...prev[scenario], [field]: value } }));
  }

  async function calculateScenarios() {
    if (!isReady || currentPrice === null || bookValuePerShare === null) return;
    reset();
    const sharedCostOfEquity = numericValue(costOfEquity) ?? 0;
    const sharedTerminalGrowthRate = numericValue(terminalGrowthRate) ?? 0;
    const sharedDividendPayoutRatio = numericValue(dividendPayoutRatio) ?? 0;
    const build = (a: RimAssumption) => ({
      price: currentPrice,
      bookValuePerShare,
      returnOnEquity: numericValue(a.returnOnEquity) ?? 0,
      dividendPayoutRatio: sharedDividendPayoutRatio,
      costOfEquity: sharedCostOfEquity,
      yearsToProject: years,
      terminalGrowthRate: sharedTerminalGrowthRate,
    });
    const data = await calculate(`${VALUATION_BASE}/residual-income/scenarios?ticker=${encodeURIComponent(ticker)}`, {
      bear: build(assumptions.bear),
      base: build(assumptions.base),
      bull: build(assumptions.bull),
    });
    if (data && (data.bear || data.base || data.bull)) {
      savePersisted(storageKey, {
        v: 1,
        updatedAt: new Date().toISOString(),
        ticker,
        model: "residual-income",
        shared: { years, costOfEquity, terminalGrowthRate, dividendPayoutRatio },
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
      <section aria-labelledby="rim-current-values-title">
        <h2 className="text-lg font-semibold text-foreground" id="rim-current-values-title">Current values</h2>
        <div className="mt-3 flex items-center gap-3">
          <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-rim" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
          <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-rim">Edit current values</label>
        </div>
        <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data. Shared across all scenarios.</p>
        <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
          <EditableField disabled={isCalculating} editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
          <EditableField disabled={isCalculating} editable={isEditingCurrentValues} label="Book value per share" onChange={setBvpsInput} value={lockedFields[1][1]} />
          <EditableField editable={false} label="Book value" onChange={() => {}} value={lockedFields[2][1]} />
          <EditableField editable={false} label="Dividend per share" onChange={() => {}} value={lockedFields[3][1]} />
          <EditableField editable={false} label="EPS" onChange={() => {}} value={lockedFields[4][1]} />
          <EditableField editable={false} label="ROE" onChange={() => {}} value={lockedFields[5][1]} />
        </div>
      </section>

      <section aria-labelledby="rim-assumptions-title">
        <h2 className="text-lg font-semibold text-foreground" id="rim-assumptions-title">Projection assumptions — Bear / Base / Bull</h2>
        <div className="mt-4 grid gap-4 sm:grid-cols-4 max-w-3xl items-end">
          <div>
            <label className="text-sm font-medium text-foreground flex min-h-10 items-end leading-tight" htmlFor="projection-years-rim">Years to project (shared)</label>
            <select disabled={isCalculating} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="projection-years-rim" onChange={(event) => setYears(Number(event.target.value))} value={years}>
              {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
            </select>
          </div>
          <div>
            <label className="text-sm font-medium text-foreground flex min-h-10 items-end leading-tight" htmlFor="cost-of-equity">Cost of equity (%) (shared)</label>
            <input disabled={isCalculating} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="cost-of-equity" onChange={(event) => setCostOfEquity(event.target.value)} step="0.01" type="number" value={costOfEquity} />
          </div>
          <div>
            <label className="text-sm font-medium text-foreground flex min-h-10 items-end leading-tight" htmlFor="terminal-growth-rate-rim">Terminal growth rate (%) (shared)</label>
            <input disabled={isCalculating} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="terminal-growth-rate-rim" onChange={(event) => setTerminalGrowthRate(event.target.value)} step="0.01" type="number" value={terminalGrowthRate} />
          </div>
          <div>
            <label className="text-sm font-medium text-foreground flex min-h-10 items-end leading-tight" htmlFor="payout-ratio-rim">Dividend payout ratio (%) (shared)</label>
            <input disabled={isCalculating} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="payout-ratio-rim" max="100" min="0" onChange={(event) => setDividendPayoutRatio(event.target.value)} step="0.01" type="number" value={dividendPayoutRatio} />
          </div>
        </div>
        <div className="mt-6 grid gap-6 md:grid-cols-3">
          {SCENARIOS.map((scenario) => (
            <div key={scenario} className="space-y-4 rounded-lg border border-border bg-card p-4">
              <ScenarioColumnHeader scenario={scenario} />
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`rim-${scenario}-roe`}>Return on equity (%)</label>
                <input disabled={isCalculating} id={`rim-${scenario}-roe`} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" onChange={(e) => updateAssumption(scenario, "returnOnEquity", e.target.value)} step="0.01" type="number" value={assumptions[scenario].returnOnEquity} />
              </div>
              <ScenarioError message={errors[scenario]} />
            </div>
          ))}
        </div>
        <p className="mt-3 text-xs text-muted-foreground">Residual income = (ROE − ke) × BVPS; intrinsic value = BVPS + PV(residuals) + PV(terminal).</p>
      </section>

      <button className="min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
        {isCalculating ? "Calculating…" : "Calculate All Scenarios"}
      </button>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price and book value per share.</p> : null}
      {globalError ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{globalError}</p> : null}

      {(hasResult || isCalculating) ? (
        <section aria-busy={isCalculating} aria-labelledby="rim-results-title" className={`relative space-y-5 rounded-lg border border-border bg-card p-5 min-h-[360px] transition-opacity duration-200 ${isCalculating && hasResult ? "opacity-60" : "opacity-100"}`}>          {isCalculating && hasResult ? (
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
            <h2 className="text-lg font-semibold text-foreground" id="rim-results-title">Residual Income — Bear / Base / Bull</h2>
            <p className="mt-1 text-sm text-muted-foreground">Bank-focused book value model — intrinsic value includes retained earnings.</p>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {SCENARIOS.map((scenario) => {
              const r = results[scenario];
              if (!r) return <div key={scenario} className="rounded-md bg-muted/50 p-4"><ScenarioColumnHeader scenario={scenario} /><p className="mt-2 text-sm text-muted-foreground">{errors[scenario] ?? "No result"}</p></div>;
              return (
                <div key={scenario} className="space-y-3 rounded-md bg-muted/50 p-4">
                  <ScenarioColumnHeader scenario={scenario} />
                  <div className="space-y-2 text-sm">
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Intrinsic value</span><span className="font-semibold text-foreground">{formatCurrency(String(r.intrinsicValue), profile.currency)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Upside</span><span className={`font-semibold ${resultTone(r.upsideDownsidePercentage)}`}>{formatSignedPercentage(r.upsideDownsidePercentage)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">CAGR</span><span className={`font-semibold ${resultTone(r.priceTargetCAGR)}`}>{formatSignedPercentage(r.priceTargetCAGR)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Future price</span><span className="font-medium text-foreground">{formatCurrency(String(r.futurePriceTarget), profile.currency)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Future BVPS</span><span className="font-medium text-foreground">{formatLargeNumbers(String(r.futureBookValuePerShare))}</span></div>
                  </div>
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
