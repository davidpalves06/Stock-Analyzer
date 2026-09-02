import { Loader2 } from "lucide-react";

import { useEffect, useMemo, useState } from "react";

import type { DDMResponse, DetailedCompanyResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatPercentage, formatSignedPercentage } from "@/lib/formatters";
import { useAuth } from "@/lib/auth-context";
import { EditableField, numericValue, resultTone, SCENARIOS, VALUATION_BASE, type Scenario } from "./shared";
import { loadPersisted, loadPersistedWithBackend, savePersisted, valuationStorageKey } from "@/lib/storage";
import { ScenarioColumnHeader, ScenarioError } from "./ScenarioLayout";
import { useScenarioValuation } from "./useScenarioValuation";

type DdmAssumption = { dividendGrowthRate: string };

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
  const [discountRate, setDiscountRate] = useState("10");
  const [assumptions, setAssumptions] = useState<Record<Scenario, DdmAssumption>>({
    bear: { dividendGrowthRate: "2" },
    base: { dividendGrowthRate: "5" },
    bull: { dividendGrowthRate: "7" },
  });
  const ticker = companyData.profile.symbol.toUpperCase();
  const storageKey = valuationStorageKey(ticker, "ddm");
  const [hasHydrated, setHasHydrated] = useState(false);
  const { status } = useAuth();
  const isAuthed = status === "authenticated";

  useEffect(() => {
    let cancelled = false;
    async function hydrate() {
      let persisted = null as ReturnType<typeof loadPersisted>;
      if (isAuthed) {
        persisted = await loadPersistedWithBackend(storageKey, ticker, "ddm");
      }
      if (!persisted) persisted = loadPersisted(storageKey);
    if (!persisted || !persisted.shared || !persisted.assumptions) return;
    try {
      const shared = persisted.shared as Record<string, unknown>;
      if (shared.discountRate !== undefined) setDiscountRate(String(shared.discountRate));
      const a = persisted.assumptions as Record<Scenario, any>;
      if (a.bear && a.base && a.bull && a.bear.dividendGrowthRate !== undefined) {
        const toStr = (v: unknown) => String(v);
        setAssumptions({
          bear: { dividendGrowthRate: toStr(a.bear.dividendGrowthRate) },
          base: { dividendGrowthRate: toStr(a.base.dividendGrowthRate) },
          bull: { dividendGrowthRate: toStr(a.bull.dividendGrowthRate) },
        });
      }
      if (!cancelled) setHasHydrated(true);
    } catch {}
    }
    void hydrate();
    return () => { cancelled = true; };
  }, [storageKey, isAuthed, ticker]);

  const currentPrice = numericValue(priceInput);
  const dividendPerShare = numericValue(dividendInput);
  const isReady = currentPrice !== null && dividendPerShare !== null;

  const lockedFields = useMemo(() => [
    ["Price", isEditingCurrentValues ? priceInput : formatCurrency(priceInput, profile.currency)],
    ["Dividend per share", isEditingCurrentValues ? dividendInput : formatLargeNumbers(dividendInput)],
    ["Dividend yield", formatPercentage(financials.DividendYield)],
  ], [dividendInput, financials.DividendYield, isEditingCurrentValues, priceInput, profile.currency]);

  const { results, errors, globalError, isCalculating, calculate, reset } = useScenarioValuation<DDMResponse>();
  const hasResult = results.bear || results.base || results.bull;

  function updateAssumption(scenario: Scenario, field: keyof DdmAssumption, value: string) {
    setAssumptions((prev) => ({ ...prev, [scenario]: { ...prev[scenario], [field]: value } }));
  }

  async function calculateScenarios() {
    if (!isReady || currentPrice === null || dividendPerShare === null) return;
    reset();
    const sharedDiscountRate = numericValue(discountRate) ?? 0;
    const build = (a: DdmAssumption) => ({
      price: currentPrice,
      dividendPerShare,
      dividendGrowthRate: numericValue(a.dividendGrowthRate) ?? 0,
      discountRate: sharedDiscountRate,
    });
    const data = await calculate(`${VALUATION_BASE}/ddm/scenarios?ticker=${encodeURIComponent(ticker)}`, { bear: build(assumptions.bear), base: build(assumptions.base), bull: build(assumptions.bull) });
    if (data && (data.bear || data.base || data.bull)) {
      savePersisted(storageKey, {
        v: 1,
        updatedAt: new Date().toISOString(),
        ticker,
        model: "ddm",
        shared: { discountRate },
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
      <section aria-labelledby="ddm-current-values-title">
        <h2 className="text-lg font-semibold text-foreground" id="ddm-current-values-title">Current values</h2>
        <div className="mt-3 flex items-center gap-3">
          <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-ddm" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
          <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-ddm">Edit current values</label>
        </div>
        <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data. Shared across all scenarios.</p>
        <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
          <EditableField disabled={isCalculating} editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
          <EditableField disabled={isCalculating} editable={isEditingCurrentValues} label="Dividend per share" onChange={setDividendInput} value={lockedFields[1][1]} />
          <EditableField editable={false} label="Dividend yield" onChange={() => {}} value={lockedFields[2][1]} />
        </div>
      </section>

      <section aria-labelledby="ddm-assumptions-title">
        <h2 className="text-lg font-semibold text-foreground" id="ddm-assumptions-title">Projection assumptions — Bear / Base / Bull</h2>
        <div className="mt-4 max-w-xs">
          <label className="text-sm font-medium text-foreground" htmlFor="discount-rate-ddm">Discount rate (%) (shared)</label>
          <input disabled={isCalculating} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="discount-rate-ddm" onChange={(event) => setDiscountRate(event.target.value)} step="0.01" type="number" value={discountRate} />
        </div>
        <div className="mt-6 grid gap-6 md:grid-cols-3">
          {SCENARIOS.map((scenario) => (
            <div key={scenario} className="space-y-4 rounded-lg border border-border bg-card p-4">
              <ScenarioColumnHeader scenario={scenario} />
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`ddm-${scenario}-div-growth`}>Dividend growth rate (%)</label>
                <input disabled={isCalculating} id={`ddm-${scenario}-div-growth`} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" onChange={(e) => updateAssumption(scenario, "dividendGrowthRate", e.target.value)} step="0.01" type="number" value={assumptions[scenario].dividendGrowthRate} />
              </div>
              <ScenarioError message={errors[scenario]} />
            </div>
          ))}
        </div>
        <p className="mt-3 text-xs text-muted-foreground">Single-stage Gordon growth: fair value = D1 / (r − g).</p>
      </section>

      <button className="min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
        {isCalculating ? "Calculating…" : "Calculate All Scenarios"}
      </button>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price and dividend per share.</p> : null}
      {globalError ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{globalError}</p> : null}

      {(hasResult || isCalculating) ? (
        <section aria-busy={isCalculating} aria-labelledby="ddm-results-title" className={`relative space-y-5 rounded-lg border border-border bg-card p-5 min-h-[360px] transition-opacity duration-200 ${isCalculating && hasResult ? "opacity-60" : "opacity-100"}`}>          {isCalculating && hasResult ? (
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
            <h2 className="text-lg font-semibold text-foreground" id="ddm-results-title">DDM — Bear / Base / Bull</h2>
            <p className="mt-1 text-sm text-muted-foreground">Single-stage dividend discount model.</p>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {SCENARIOS.map((scenario) => {
              const r = results[scenario];
              if (!r) return <div key={scenario} className="rounded-md bg-muted/50 p-4"><ScenarioColumnHeader scenario={scenario} /><p className="mt-2 text-sm text-muted-foreground">{errors[scenario] ?? "No result"}</p></div>;
              return (
                <div key={scenario} className="space-y-3 rounded-md bg-muted/50 p-4">
                  <ScenarioColumnHeader scenario={scenario} />
                  <div className="space-y-2 text-sm">
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Fair value</span><span className="font-semibold text-foreground">{formatCurrency(String(r.fairValuePerShare), profile.currency)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Upside</span><span className={`font-semibold ${resultTone(r.upsideDownsidePercentage)}`}>{formatSignedPercentage(r.upsideDownsidePercentage)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Projected dividend</span><span className="font-medium text-foreground">{formatLargeNumbers(String(r.projectedDividend))}</span></div>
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
