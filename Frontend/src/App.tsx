import { useState } from "react";
import { Route, Routes } from "react-router-dom";

import { Sidebar } from "@/components/features/Sidebar";
import { NotFoundPage } from "@/pages/NotFoundPage";
import { PlaceholderPage } from "@/pages/PlaceholderPage";
import { SearchPage } from "@/pages/SearchPage";
import { AnalystsPage } from "@/pages/company/AnalystsPage";
import { DcfPage } from "@/pages/company/DcfPage";
import { DividendsPage } from "@/pages/company/DividendsPage";
import { FinancialsPage } from "@/pages/company/FinancialsPage";
import { OverviewPage } from "@/pages/company/OverviewPage";
import { ValuationPage } from "@/pages/company/ValuationPage";

export default function App() {
  const [logoutMessage, setLogoutMessage] = useState<string | null>(null);

  function handleLogout() {
    setLogoutMessage("Logout will be connected when authentication is added.");
  }

  return (
    <div className="flex min-h-svh flex-col bg-background md:flex-row">
      <Sidebar onLogout={handleLogout} />

      <main className="flex min-w-0 flex-1 flex-col">
        <div className="flex w-full flex-1 flex-col">
          <Routes>
            <Route element={<PlaceholderPage title="Home" />} path="/" />
            <Route element={<SearchPage />} path="/search/:ticker/*">
              <Route element={<OverviewPage />} path="overview" />
              <Route element={<FinancialsPage />} path="financials" />
              <Route element={<ValuationPage />} path="valuation" />
              <Route element={<DividendsPage />} path="dividends" />
              <Route element={<AnalystsPage />} path="analysts" />
              <Route element={<DcfPage />} path="dcf" />
            </Route>
            <Route element={<SearchPage />} path="/search/*" />
            <Route
              element={<PlaceholderPage title="Portfolio" />}
              path="/portfolio/*"
            />
            <Route
              element={<PlaceholderPage title="Credit Simulator" />}
              path="/credit-simulator/*"
            />
            <Route element={<NotFoundPage />} path="*" />
          </Routes>

          {logoutMessage ? (
            <p aria-live="polite" className="mt-4 text-sm text-muted-foreground">
              {logoutMessage}
            </p>
          ) : null}
        </div>
      </main>
    </div>
  );
}
