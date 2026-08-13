import { useOutletContext } from "react-router-dom";

import { DcfForm } from "@/components/features/DcfForm";
import type { DetailedCompanyResponse } from "@/lib/company";

export function ValuationPage() {
  const { companyData, isLoading, error } = useOutletContext<{
    companyData: DetailedCompanyResponse | null;
    isLoading: boolean;
    error: string | null;
  }>();

  return (
    <section aria-labelledby=" valuation-title" className="w-full flex flex-row flex-nowrap">
      <div>
        <h1 className="text-2xl font-semibold text-foreground" id="valuation-title">DCF valuation</h1>
        <p className="mt-1 text-sm text-muted-foreground">Adjust the assumptions to prepare a discounted cash flow model.</p>
        {isLoading ? <p aria-live="polite" className="mt-6 text-sm text-muted-foreground">Loading valuation inputs…</p> : null}
        {error ? <p aria-live="polite" className="mt-6 text-sm text-destructive" role="alert">{error}</p> : null}
        {!isLoading && !error && companyData ? <div className="mt-8 lg:max-w-1/2"><DcfForm companyData={companyData} /></div> : null}
      </div>
    </section>
  );
}
