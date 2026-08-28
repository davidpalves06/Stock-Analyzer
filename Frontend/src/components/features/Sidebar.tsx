import { useEffect, useState } from "react";
import {
  BarChart3,
  BriefcaseBusiness,
  Calculator,
  ChevronDown,
  Home,
  LogOut,
  Menu,
  Moon,
  Search,
  Sun,
  UserRound,
  X,
} from "lucide-react";
import { Link, NavLink } from "react-router-dom";

import { useAuth } from "@/lib/auth-context";
import { cn } from "@/lib/utils";

export const navigationItems = [
  { label: "Home", path: "/", icon: Home },
  { label: "Search", path: "/search", icon: Search },
  { label: "Portfolio", path: "/portfolio", icon: BriefcaseBusiness },
  {
    label: "Credit Simulator",
    path: "/credit-simulator",
    icon: Calculator,
  },
] as const;

export type NavigationItem = (typeof navigationItems)[number]["label"];

type Theme = "light" | "dark";

function getInitialTheme(): Theme {
  const savedTheme = window.localStorage.getItem("theme");

  if (savedTheme === "light" || savedTheme === "dark") {
    return savedTheme;
  }

  return window.matchMedia("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";
}

export function Sidebar() {
  const { status, user, signOut } = useAuth();
  const [isProfileMenuOpen, setIsProfileMenuOpen] = useState(false);
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const [theme, setTheme] = useState<Theme>(getInitialTheme);

  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    window.localStorage.setItem("theme", theme);
  }, [theme]);

  useEffect(() => {
    function handleEscape(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setIsMobileMenuOpen(false);
        setIsProfileMenuOpen(false);
      }
    }

    if (isMobileMenuOpen) {
      document.body.style.overflow = "hidden";
      window.addEventListener("keydown", handleEscape);
    }

    return () => {
      document.body.style.overflow = "";
      window.removeEventListener("keydown", handleEscape);
    };
  }, [isMobileMenuOpen]);

  return (
    <aside
      className={cn(
        "relative flex w-full shrink-0 flex-col border-b border-border bg-card md:w-64 md:border-b-0 md:border-r",
        isMobileMenuOpen
          ? "fixed inset-0 z-50 min-h-svh overflow-y-auto"
          : "h-20 md:sticky md:top-0 md:h-svh md:max-h-svh md:overflow-hidden",
      )}
    >
      <div className="flex items-center justify-between gap-3 px-5 py-5 md:px-6 md:py-7">
        <div className="flex items-center gap-3">
          <div
            aria-hidden="true"
            className="flex size-12 items-center justify-center rounded-xl bg-primary text-primary-foreground shadow-sm md:size-10"
          >
            <BarChart3 className="size-6 md:size-5" strokeWidth={2.25} />
          </div>
          <div>
            <p className="text-base font-semibold tracking-tight text-foreground md:text-sm">
              Stock-Analyzer
            </p>
            <p className="text-sm text-muted-foreground md:text-xs">Market insights</p>
          </div>
        </div>

        <button
          aria-expanded={isMobileMenuOpen}
          aria-label={
            isMobileMenuOpen ? "Close navigation menu" : "Open navigation menu"
          }
          className="flex size-11 items-center justify-center rounded-lg text-foreground transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 md:hidden"
          onClick={() => setIsMobileMenuOpen((isOpen) => !isOpen)}
          type="button"
        >
          {isMobileMenuOpen ? (
            <X aria-hidden="true" className="size-5" />
          ) : (
            <Menu aria-hidden="true" className="size-5" />
          )}
        </button>
      </div>

      <div
        className={cn(
          "flex flex-1 flex-col min-h-0 md:overflow-y-auto",
          !isMobileMenuOpen && "hidden md:flex",
        )}
      >
        <nav aria-label="Main navigation" className="px-3 md:px-4">
          <p className="mb-2 px-3 text-[0.6875rem] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
            Workspace
          </p>
          <ul className="space-y-1.5">
            {navigationItems.map(({ label, path, icon: Icon }) => (
              <li key={label}>
                <NavLink
                  className={({ isActive }) =>
                    cn(
                      "flex min-h-14 w-full items-center gap-3 rounded-lg px-4 text-left text-base font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 md:min-h-11 md:px-3 md:text-sm",
                      isActive
                        ? "bg-primary/10 text-primary"
                        : "text-muted-foreground hover:bg-muted hover:text-foreground",
                    )
                  }
                  end={path === "/"}
                  onClick={() => setIsMobileMenuOpen(false)}
                  to={path}
                >
                  <Icon aria-hidden="true" className="size-5 shrink-0 md:size-4.5" />
                  <span>{label}</span>
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>

        <div className="relative mt-auto border-t border-border p-3 pt-6 md:p-4 md:pt-4">
          <div className="mb-3 flex items-center justify-between gap-3 px-2">
            <span className="flex items-center gap-2 text-sm font-medium text-foreground">
              {theme === "dark" ? (
                <Moon aria-hidden="true" className="size-4 text-primary" />
              ) : (
                <Sun aria-hidden="true" className="size-4 text-primary" />
              )}
              Dark mode
            </span>
            <button
              aria-checked={theme === "dark"}
              aria-label={`Switch to ${theme === "dark" ? "light" : "dark"} mode`}
              className="relative inline-flex h-6 w-11 shrink-0 items-center rounded-full bg-muted transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 data-[checked=true]:bg-primary"
              data-checked={theme === "dark"}
              onClick={() =>
                setTheme((currentTheme) =>
                  currentTheme === "dark" ? "light" : "dark",
                )
              }
              role="switch"
              type="button"
            >
              <span
                aria-hidden="true"
                className="pointer-events-none block size-5 translate-x-0.5 rounded-full bg-white shadow-sm ring-1 ring-black/5 transition-transform data-[checked=true]:translate-x-[1.375rem]"
                data-checked={theme === "dark"}
              />
            </button>
          </div>

          {status === "authenticated" ? (
            <>
              {isProfileMenuOpen ? (
                <div
                  className="absolute inset-x-3 bottom-[calc(100%-0.5rem)] rounded-lg border border-border bg-card p-1.5 shadow-lg md:inset-x-4"
                  id="profile-menu"
                  role="menu"
                >
                  <button
                    className="flex min-h-11 w-full items-center gap-3 rounded-md px-3 text-sm font-medium text-foreground transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    onClick={() => {
                      setIsProfileMenuOpen(false);
                      setIsMobileMenuOpen(false);
                      void signOut();
                    }}
                    role="menuitem"
                    type="button"
                  >
                    <LogOut
                      aria-hidden="true"
                      className="size-4 text-muted-foreground"
                    />
                    Log out
                  </button>
                </div>
              ) : null}

              <button
                aria-controls="profile-menu"
                aria-expanded={isProfileMenuOpen}
                aria-haspopup="menu"
                className="flex min-h-12 w-full items-center gap-3 rounded-lg px-2 py-1.5 text-left transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                onClick={() => setIsProfileMenuOpen((isOpen) => !isOpen)}
                type="button"
              >
                <span
                  aria-hidden="true"
                  className="flex size-9 shrink-0 items-center justify-center rounded-full bg-secondary text-primary ring-1 ring-primary/20"
                >
                  <UserRound className="size-4.5" />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium text-foreground">
                    {user?.username}
                  </span>
                  <span className="block truncate text-xs text-muted-foreground">
                    {user?.email}
                  </span>
                </span>
                <ChevronDown
                  aria-hidden="true"
                  className={cn(
                    "size-4 text-muted-foreground transition-transform",
                    isProfileMenuOpen && "rotate-180",
                  )}
                />
              </button>
            </>
          ) : status === "guest" ? (
            <div className="grid grid-cols-2 gap-2">
              <Link
                className="flex min-h-11 items-center justify-center rounded-lg bg-primary px-3 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                onClick={() => setIsMobileMenuOpen(false)}
                to="/login"
              >
                Log in
              </Link>
              <Link
                className="flex min-h-11 items-center justify-center rounded-lg border border-border bg-card px-3 text-sm font-medium text-foreground transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                onClick={() => setIsMobileMenuOpen(false)}
                to="/register"
              >
                Register
              </Link>
            </div>
          ) : null}
        </div>
      </div>
    </aside>
  );
}
