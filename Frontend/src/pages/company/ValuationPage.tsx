import { useState } from "react";
import { useOutletContext } from "react-router-dom";

import { DcfForm } from "@/components/features/DcfForm";
import { DdmForm } from "@/components/features/valuation/DdmForm";
import { DniForm } from "@/components/features/valuation/DniForm";
import { GrahamForm } from "@/components/features/valuation/GrahamForm";
import { MeanPbForm } from "@/components/features/valuation/MeanPbForm";
import { MeanPeForm } from "@/components/features/valuation/MeanPeForm";
import { MeanPsForm } from "@/components/features/valuation/MeanPsForm";
import { ResidualIncomeForm } from "@/components/features/valuation/ResidualIncomeForm";
import type { DetailedCompanyResponse } from "@/lib/company";

// Valuation tiers:
// Tier 1 — Scenario models (bear/base/bull, batch POST .../scenarios):
//   DCF, DDM, DNI, Mean P/S, Mean P/E, Mean P/B, Residual Income
// Tier 2 — Point-estimate only (single POST, no scenarios):
//   Graham Number
const valuationModels = [
  { value: "dcf", label: "Discounted Free Cash Flow" },
  { value: "ddm", label: "Dividend Discount Model" },
  { value: "dni", label: "Discounted Net Income" },
  { value: "mean-ps", label: "Mean Price to Sales" },
  { value: "mean-pe", label: "Mean Price to Earnings" },
  { value: "mean-pb", label: "Mean Price to Book" },
  { value: "residual-income", label: "Residual Income" },
  { value: "graham", label: "Graham Number" },
] as const;

type ValuationModel = (typeof valuationModels)[number]["value"];

export function ValuationPage() {
  const { companyData, isLoading, error } = useOutletContext<{
    companyData: DetailedCompanyResponse | null;
    isLoading: boolean;
    error: string | null;
  }>();
  const [model, setModel] = useState<ValuationModel>("dcf");

  return (
    <section aria-labelledby="valuation-title">
      <div>
        <h1 className="text-2xl font-semibold text-foreground" id="valuation-title">Valuation</h1>
        <p className="mt-1 text-sm text-muted-foreground">Choose a model and adjust the assumptions to estimate intrinsic value.</p>

        <div className="mt-6 max-w-xs">
          <label className="text-sm font-medium text-foreground" htmlFor="valuation-model">Valuation model</label>
          <select
            className="mt-2 min-h-11 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            id="valuation-model"
            onChange={(event) => setModel(event.target.value as ValuationModel)}
            value={model}
          >
            {valuationModels.map((m) => (
              <option key={m.value} value={m.value}>{m.label}</option>
            ))}
          </select>
        </div>

        {isLoading ? <p aria-live="polite" className="mt-6 text-sm text-muted-foreground">Loading valuation inputs…</p> : null}
        {error ? <p aria-live="polite" className="mt-6 text-sm text-destructive" role="alert">{error}</p> : null}
        {!isLoading && !error && companyData ? (
          <div className="mt-8" key={companyData.profile.symbol}>
            {model === "dcf" ? <DcfForm key={`${companyData.profile.symbol}-dcf`} companyData={companyData} /> : null}
            {model === "ddm" ? <DdmForm key={`${companyData.profile.symbol}-ddm`} companyData={companyData} /> : null}
            {model === "dni" ? <DniForm key={`${companyData.profile.symbol}-dni`} companyData={companyData} /> : null}
            {model === "mean-ps" ? <MeanPsForm key={`${companyData.profile.symbol}-mean-ps`} companyData={companyData} /> : null}
            {model === "mean-pe" ? <MeanPeForm key={`${companyData.profile.symbol}-mean-pe`} companyData={companyData} /> : null}
            {model === "mean-pb" ? <MeanPbForm key={`${companyData.profile.symbol}-mean-pb`} companyData={companyData} /> : null}
            {model === "residual-income" ? <ResidualIncomeForm key={`${companyData.profile.symbol}-residual-income`} companyData={companyData} /> : null}
            {model === "graham" ? <GrahamForm key={`${companyData.profile.symbol}-graham`} companyData={companyData} /> : null}
          </div>
        ) : null}
      </div>
    </section>
  );
}
