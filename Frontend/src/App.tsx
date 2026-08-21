import { useState } from "react";
import { Route, Routes } from "react-router-dom";

import { Sidebar } from "@/components/features/Sidebar";
import { LoginPage } from "@/pages/LoginPage";
import { NotFoundPage } from "@/pages/NotFoundPage";
import { PlaceholderPage } from "@/pages/PlaceholderPage";
import { RegisterPage } from "@/pages/RegisterPage";
import { SearchPage } from "@/pages/SearchPage";
import { AnalystsPage } from "@/pages/company/AnalystsPage";
import { ValuationPage } from "@/pages/company/ValuationPage";
import { OverviewPage } from "@/pages/company/OverviewPage";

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
              <Route element={<AnalystsPage />} path="analysts" />
              <Route element={<ValuationPage />} path="valuation" />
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
            <Route element={<LoginPage />} path="/login" />
            <Route element={<RegisterPage />} path="/register" />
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
