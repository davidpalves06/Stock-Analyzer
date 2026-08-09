import { useState } from "react";
import { Route, Routes } from "react-router-dom";

import { Sidebar } from "@/components/features/Sidebar";
import { NotFoundPage } from "@/pages/NotFoundPage";
import { PlaceholderPage } from "@/pages/PlaceholderPage";

export default function App() {
  const [logoutMessage, setLogoutMessage] = useState<string | null>(null);

  function handleLogout() {
    setLogoutMessage("Logout will be connected when authentication is added.");
  }

  return (
    <div className="flex min-h-svh flex-col bg-background md:flex-row">
      <Sidebar onLogout={handleLogout} />

      <main className="flex min-w-0 flex-1 flex-col px-6 py-10 sm:px-10 md:px-12 md:py-14">
        <div className="mx-auto flex w-full max-w-5xl flex-1 flex-col">
          <Routes>
            <Route element={<PlaceholderPage title="Home" />} path="/" />
            <Route element={<PlaceholderPage title="Search" />} path="/search/*" />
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
