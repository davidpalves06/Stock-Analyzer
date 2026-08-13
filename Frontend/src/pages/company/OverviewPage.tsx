import { useOutletContext } from "react-router-dom";

import { CompanyOverviewDetails } from "@/components/features/CompanyOverviewDetails";
import type { DetailedCompanyResponse } from "@/lib/company";

export function OverviewPage() {
  const { companyData, isLoading, error } = useOutletContext<{
    companyData: DetailedCompanyResponse | null;
    isLoading: boolean;
    error: string | null;
  }>();

  if (isLoading) {
    return <p aria-live="polite" className="text-sm text-muted-foreground">Loading company overview…</p>;
  }

  if (error || !companyData) {
    return <p aria-live="polite" className="text-sm text-destructive" role="alert">{error ?? "Company overview is not available."}</p>;
  }

  return <CompanyOverviewDetails companyData={companyData} />;
}
