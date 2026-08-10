import { useEffect, useRef, useState } from "react";
import { AlertCircle, Search as SearchIcon } from "lucide-react";
import { useNavigate, useParams } from "react-router-dom";

import { CompanyDetailsPanel } from "@/components/features/CompanyDetailsPanel";
type Company = {
  symbol: string;
  name: string;
  exchange: string;
  assetType: string;
};

const TRADABLE_COMPANIES_ENDPOINT =
  "http://localhost:8080/tradable-companies";

function isCompany(value: unknown): value is Company {
  if (!value || typeof value !== "object") {
    return false;
  }

  const company = value as Record<string, unknown>;

  return (
    typeof company.symbol === "string" &&
    typeof company.name === "string" &&
    typeof company.exchange === "string" &&
    typeof company.assetType === "string"
  );
}

export function SearchPage() {
  const navigate = useNavigate();
  const { ticker } = useParams<{ ticker?: string }>();
  const [query, setQuery] = useState("");
  const [companies, setCompanies] = useState<Company[]>([]);
  const [selectedCompany, setSelectedCompany] = useState<Company | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [isOpen, setIsOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const inputId = "company-search";
  const listboxId = "company-search-results";
  const searchRequestId = useRef(0);

  useEffect(() => {
    setQuery(ticker ?? "");
    setSelectedCompany(null);
    setCompanies([]);
    setIsOpen(false);
  }, [ticker]);

  useEffect(() => {
    const searchText = query.trim();

    if (ticker || !searchText || selectedCompany?.symbol === searchText) {
      setCompanies([]);
      setError(null);
      setIsLoading(false);
      return;
    }

    const requestId = ++searchRequestId.current;
    const controller = new AbortController();
    const timeout = window.setTimeout(async () => {
      setIsLoading(true);
      setError(null);

      const params = new URLSearchParams({
        ticker: searchText,
        maxResults: "5",
      });

      try {
        const response = await fetch(
          `${TRADABLE_COMPANIES_ENDPOINT}?${params.toString()}`,
          { signal: controller.signal },
        );

        if (!response.ok) {
          throw new Error("Unable to search tradable companies.");
        }

        const data: unknown = await response.json();

        if (!Array.isArray(data)) {
          throw new Error("The company search returned an invalid response.");
        }

        if (requestId === searchRequestId.current) {
          setCompanies(data.filter(isCompany));
          setIsOpen(true);
        }
      } catch (requestError) {
        if (requestError instanceof DOMException && requestError.name === "AbortError") {
          return;
        }

        if (requestId === searchRequestId.current) {
          setCompanies([]);
          setError(
            requestError instanceof Error
              ? requestError.message
              : "Unable to search tradable companies.",
          );
          setIsOpen(true);
        }
      } finally {
        if (requestId === searchRequestId.current) {
          setIsLoading(false);
        }
      }
    }, 250);

    return () => {
      window.clearTimeout(timeout);
      controller.abort();
    };
  }, [query, selectedCompany, ticker]);

  function handleSelect(company: Company) {
    navigate(`/search/${encodeURIComponent(company.symbol)}`);
  }

  return (
    <>
      <section
        aria-labelledby="company-search-heading"
        className="flex w-full items-center justify-center border-b border-border py-8"
      >
        <h2 className="sr-only" id="company-search-heading">
          Search for a company
        </h2>

        <div className="relative w-sm max-w-2xl">
          <label
            className="sr-only"
            htmlFor={inputId}
          >
            Find a company
          </label>
          <div className="relative">
            <SearchIcon
              aria-hidden="true"
              className="pointer-events-none absolute left-3 top-1/2 size-5 -translate-y-1/2 text-muted-foreground"
            />
            <input
              aria-autocomplete="list"
              aria-controls={listboxId}
              aria-expanded={isOpen}
              aria-label="Search companies by ticker or name"
              autoComplete="off"
              className="min-h-12 w-full rounded-lg border border-input bg-card pl-10 pr-2 text-base text-foreground shadow-sm outline-none transition-colors placeholder:text-muted-foreground focus:border-primary focus:ring-2 focus:ring-primary/20"
              id={inputId}
              onChange={(event) => {
                if (ticker) {
                  navigate("/search", { replace: true });
                }

                setQuery(event.target.value);
                setSelectedCompany(null);
                setIsOpen(Boolean(event.target.value.trim()));
              }}
              onFocus={() => {
                if (query.trim() && (companies.length > 0 || error)) {
                  setIsOpen(true);
                }
              }}
              placeholder="Search by ticker or company name"
              role="combobox"
              type="search"
              value={query}
            />
          </div>

          {isOpen ? (
            <div
              className="absolute z-10 mt-2 w-full overflow-hidden rounded-lg border border-border bg-card shadow-lg"
              id={listboxId}
              role="listbox"
            >
              {error ? (
                <p
                  className="flex items-center gap-2 p-4 text-sm text-muted-foreground"
                  role="alert"
                >
                  <AlertCircle
                    aria-hidden="true"
                    className="size-4 shrink-0 text-destructive"
                  />
                  {error}
                </p>
              ) : isLoading ? (
                <p className="p-4 text-sm text-muted-foreground" role="status">
                  Searching companies…
                </p>
              ) : companies.length > 0 ? (
                <ul>
                  {companies.map((company) => (
                    <li key={`${company.symbol}-${company.exchange}`}>
                      <button
                        aria-label={`${company.symbol}, ${company.name}, ${company.exchange}`}
                        className="flex min-h-16 w-full items-center gap-3 px-4 py-3 text-left transition-colors hover:bg-muted focus-visible:bg-muted focus-visible:outline-none"
                        onClick={() => handleSelect(company)}
                        role="option"
                        type="button"
                      >
                        <span className="min-w-16 rounded-md bg-primary/10 px-2 py-1 text-center text-sm font-semibold text-primary">
                          {company.symbol}
                        </span>
                        <span className="min-w-0 flex-1">
                          <span className="block truncate text-sm font-medium text-foreground">
                            {company.name}
                          </span>
                          <span className="block text-xs text-muted-foreground">
                            {company.exchange} · {company.assetType}
                          </span>
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="p-4 text-sm text-muted-foreground" role="status">
                  No companies found.
                </p>
              )}
            </div>
          ) : null}
        </div>
      </section>

      {ticker ? (
        <CompanyDetailsPanel ticker={ticker} />
      ) : (
        <div className="flex flex-1 items-center justify-center rounded-xl bg-card/50 p-8 text-center">
          <p className="text-sm text-muted-foreground">
            Select a company to start exploring its information.
          </p>
        </div>
      )}
    </>
  );
}
