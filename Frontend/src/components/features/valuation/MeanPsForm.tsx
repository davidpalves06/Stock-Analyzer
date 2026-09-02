import { useEffect, useMemo, useState } from "react";

import { Loader2 } from "lucide-react";

import type { DetailedCompanyResponse, MeanPsResponse } from "@/lib/company";
import { formatCurrency, formatLargeNumbers, formatSignedPercentage } from "@/lib/formatters";
import { useAuth } from "@/lib/auth-context";
import { EditableField, numericValue, projectionOptions, resultTone, SCENARIOS, VALUATION_BASE, type Scenario } from "./shared";
import { loadPersisted, loadPersistedWithBackend, savePersisted, valuationStorageKey } from "@/lib/storage";
import { ScenarioColumnHeader, ScenarioError } from "./ScenarioLayout";
import { useScenarioValuation } from "./useScenarioValuation";

type MeanPsAssumption = { revenueGrowthRate: string; expectedPsMultiple: string; sharesGrowth: string };

export function MeanPsForm({ companyData }: { companyData: DetailedCompanyResponse }) {
  const profile = companyData.profile;
  const financials = companyData.financials;
  const defaultPsMultiple = (() => {
    const v = numericValue(financials.PriceToSalesRatioTTM);
    return v !== null && Number.isFinite(v) && v > 0 ? String(v.toFixed(2)) : "2";
  })();
  const defaultRevenueGrowthVal = (() => {
    const v = numericValue(financials.AverageRevenueGrowthYoY);
    return v !== null && Number.isFinite(v) ? v : 5;
  })();

  const [isEditingCurrentValues, setIsEditingCurrentValues] = useState(false);
  const [priceInput, setPriceInput] = useState(String(profile.price));
  const [revenueInput, setRevenueInput] = useState(String(financials.Revenue));
  const [sharesOutstandingInput, setSharesOutstandingInput] = useState(String(financials.SharesOutstanding));
  const [years, setYears] = useState(5);

  const [assumptions, setAssumptions] = useState<Record<Scenario, MeanPsAssumption>>({
    bear: { revenueGrowthRate: (defaultRevenueGrowthVal - 2).toFixed(2), expectedPsMultiple: String(Math.max(0.5, Number(defaultPsMultiple) - 0.5).toFixed(2)), sharesGrowth: "0" },
    base: { revenueGrowthRate: defaultRevenueGrowthVal.toFixed(2), expectedPsMultiple: defaultPsMultiple, sharesGrowth: "0" },
    bull: { revenueGrowthRate: (defaultRevenueGrowthVal + 2).toFixed(2), expectedPsMultiple: String((Number(defaultPsMultiple) + 1).toFixed(2)), sharesGrowth: "0" },
  });
  const ticker = companyData.profile.symbol.toUpperCase();
  const storageKey = valuationStorageKey(ticker, "mean-ps");
  const [hasHydrated, setHasHydrated] = useState(false);
  const { status } = useAuth();
  const isAuthed = status === "authenticated";

  useEffect(() => {
    let cancelled = false;
    async function hydrate() {
      let persisted = null as ReturnType<typeof loadPersisted>;
      if (isAuthed) {
        persisted = await loadPersistedWithBackend(storageKey, ticker, "mean-ps");
      }
      if (!persisted) persisted = loadPersisted(storageKey);
    if (!persisted || !persisted.shared || !persisted.assumptions) return;
    try {
      const shared = persisted.shared as Record<string, unknown>;
      if (shared.years !== undefined) { const y = Number(shared.years); if ((projectionOptions as readonly number[]).includes(y)) setYears(y); }
      const a = persisted.assumptions as Record<Scenario, any>;
      if (a.bear && a.base && a.bull && a.bear.revenueGrowthRate !== undefined) {
        const toStr = (v: unknown) => String(v);
        setAssumptions({
          bear: { revenueGrowthRate: toStr(a.bear.revenueGrowthRate), expectedPsMultiple: toStr(a.bear.expectedPsMultiple), sharesGrowth: toStr(a.bear.sharesGrowth) },
          base: { revenueGrowthRate: toStr(a.base.revenueGrowthRate), expectedPsMultiple: toStr(a.base.expectedPsMultiple), sharesGrowth: toStr(a.base.sharesGrowth) },
          bull: { revenueGrowthRate: toStr(a.bull.revenueGrowthRate), expectedPsMultiple: toStr(a.bull.expectedPsMultiple), sharesGrowth: toStr(a.bull.sharesGrowth) },
        });
      }
      if (!cancelled) setHasHydrated(true);
    } catch {}
    }
    void hydrate();
    return () => { cancelled = true; };
  }, [storageKey, isAuthed, ticker]);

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

  const { results, errors, globalError, isCalculating, calculate, reset } = useScenarioValuation<MeanPsResponse>();
  const hasResult = results.bear || results.base || results.bull;

  function updateAssumption(scenario: Scenario, field: keyof MeanPsAssumption, value: string) {
    setAssumptions((prev) => ({ ...prev, [scenario]: { ...prev[scenario], [field]: value } }));
  }

  async function calculateScenarios() {
    if (!isReady || currentPrice === null || revenue === null || sharesOutstanding === null) return;
    reset();
    const build = (a: MeanPsAssumption) => ({
      price: currentPrice,
      sharesOutstanding,
      revenue,
      expectedRevenueGrowthRate: numericValue(a.revenueGrowthRate) ?? 0,
      yearsToProject: years,
      expectedShareDilution: numericValue(a.sharesGrowth) ?? 0,
      expectedPsMultiple: numericValue(a.expectedPsMultiple) ?? 0,
    });
    const data = await calculate(`${VALUATION_BASE}/mean-ps/scenarios?ticker=${encodeURIComponent(ticker)}`, { bear: build(assumptions.bear), base: build(assumptions.base), bull: build(assumptions.bull) });
    if (data && (data.bear || data.base || data.bull)) {
      savePersisted(storageKey, {
        v: 1,
        updatedAt: new Date().toISOString(),
        ticker,
        model: "mean-ps",
        shared: { years },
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
      <section aria-labelledby="meanps-current-values-title">
        <h2 className="text-lg font-semibold text-foreground" id="meanps-current-values-title">Current values</h2>
        <div className="mt-3 flex items-center gap-3">
          <input checked={isEditingCurrentValues} className="size-4 accent-primary" id="edit-current-values-meanps" onChange={(event) => setIsEditingCurrentValues(event.target.checked)} type="checkbox" />
          <label className="text-sm font-medium text-foreground" htmlFor="edit-current-values-meanps">Edit current values</label>
        </div>
        <p className="mt-1 text-sm text-muted-foreground">Values are locked by default and come from the company data. Shared across all scenarios.</p>
        <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 items-end">
          <EditableField disabled={isCalculating} editable={isEditingCurrentValues} label="Price" onChange={setPriceInput} value={lockedFields[0][1]} />
          <EditableField disabled={isCalculating} editable={isEditingCurrentValues} label="Revenue" onChange={setRevenueInput} value={lockedFields[1][1]} />
          <EditableField disabled={isCalculating} editable={isEditingCurrentValues} label="Shares outstanding" onChange={setSharesOutstandingInput} value={lockedFields[2][1]} />
          <EditableField editable={false} label="Current P/S" onChange={() => {}} value={lockedFields[3][1]} />
        </div>
      </section>

      <section aria-labelledby="meanps-assumptions-title">
        <h2 className="text-lg font-semibold text-foreground" id="meanps-assumptions-title">Projection assumptions — Bear / Base / Bull</h2>
        <div className="mt-4 max-w-xs">
          <label className="text-sm font-medium text-foreground" htmlFor="projection-years-meanps">Years to project (shared)</label>
          <select disabled={isCalculating} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" id="projection-years-meanps" onChange={(event) => setYears(Number(event.target.value))} value={years}>
            {projectionOptions.map((option) => <option key={option} value={option}>{option} years</option>)}
          </select>
        </div>
        <div className="mt-6 grid gap-6 md:grid-cols-3">
          {SCENARIOS.map((scenario) => (
            <div key={scenario} className="space-y-4 rounded-lg border border-border bg-card p-4">
              <ScenarioColumnHeader scenario={scenario} />
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`meanps-${scenario}-growth`}>Revenue growth rate (%)</label>
                <input disabled={isCalculating} id={`meanps-${scenario}-growth`} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" onChange={(e) => updateAssumption(scenario, "revenueGrowthRate", e.target.value)} step="0.01" type="number" value={assumptions[scenario].revenueGrowthRate} />
              </div>
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`meanps-${scenario}-multiple`}>Expected P/S multiple</label>
                <input disabled={isCalculating} id={`meanps-${scenario}-multiple`} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" onChange={(e) => updateAssumption(scenario, "expectedPsMultiple", e.target.value)} step="0.01" type="number" value={assumptions[scenario].expectedPsMultiple} />
              </div>
              <div>
                <label className="text-sm font-medium text-foreground" htmlFor={`meanps-${scenario}-shares`}>Number of shares growth (%)</label>
                <input disabled={isCalculating} id={`meanps-${scenario}-shares`} className="disabled:opacity-60 mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20" onChange={(e) => updateAssumption(scenario, "sharesGrowth", e.target.value)} step="0.01" type="number" value={assumptions[scenario].sharesGrowth} />
              </div>
              <ScenarioError message={errors[scenario]} />
            </div>
          ))}
        </div>
        <p className="mt-3 text-xs text-muted-foreground">Undiscounted exit multiple: future price = future revenue × P/S / future shares.</p>
      </section>

      <button className="min-h-11 rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60" disabled={isCalculating} type="submit">
        {isCalculating ? "Calculating…" : "Calculate All Scenarios"}
      </button>

      {!isReady ? <p className="text-sm text-muted-foreground" role="status">Calculation requires price, revenue, and shares outstanding.</p> : null}
      {globalError ? <p aria-live="polite" className="text-sm text-destructive" role="alert">{globalError}</p> : null}

      {(hasResult || isCalculating) ? (
        <section aria-busy={isCalculating} aria-labelledby="meanps-results-title" className={`relative space-y-5 rounded-lg border border-border bg-card p-5 min-h-[360px] transition-opacity duration-200 ${isCalculating && hasResult ? "opacity-60" : "opacity-100"}`}>          {isCalculating && hasResult ? (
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
            <h2 className="text-lg font-semibold text-foreground" id="meanps-results-title">Mean P/S — Bear / Base / Bull</h2>
            <p className="mt-1 text-sm text-muted-foreground">Undiscounted exit-multiple valuation on sales.</p>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {SCENARIOS.map((scenario) => {
              const r = results[scenario];
              if (!r) return <div key={scenario} className="rounded-md bg-muted/50 p-4"><ScenarioColumnHeader scenario={scenario} /><p className="mt-2 text-sm text-muted-foreground">{errors[scenario] ?? "No result"}</p></div>;
              return (
                <div key={scenario} className="space-y-3 rounded-md bg-muted/50 p-4">
                  <ScenarioColumnHeader scenario={scenario} />
                  <div className="space-y-2 text-sm">
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Future price</span><span className="font-semibold text-foreground">{formatCurrency(String(r.futurePriceTarget), profile.currency)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">Upside</span><span className={`font-semibold ${resultTone(r.upsideDownsidePercentage)}`}>{formatSignedPercentage(r.upsideDownsidePercentage)}</span></div>
                    <div className="flex justify-between gap-2"><span className="text-muted-foreground">CAGR</span><span className={`font-semibold ${resultTone(r.priceTargetCAGR)}`}>{formatSignedPercentage(r.priceTargetCAGR)}</span></div>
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
