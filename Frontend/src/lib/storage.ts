export const STORAGE_VERSION = 1;
export const STORAGE_TTL_MS = 30 * 24 * 60 * 60 * 1000; // 30 days

export function valuationStorageKey(ticker: string, model: string): string {
  return `valuation:${ticker.toUpperCase()}:${model}`;
}

export type PersistedTier1 = {
  v: number;
  updatedAt: string;
  ticker: string;
  model: string;
  shared: Record<string, unknown>;
  assumptions: Record<string, Record<string, string>>;
};

export function loadPersisted(key: string): PersistedTier1 | null {
  try {
    const raw = window.sessionStorage.getItem(key) ?? window.localStorage.getItem(key);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as PersistedTier1;
    if (parsed.v !== STORAGE_VERSION) {
      window.sessionStorage.removeItem(key);
      window.localStorage.removeItem(key);
      return null;
    }
    if (!parsed.updatedAt || !parsed.ticker || !parsed.model) {
      window.sessionStorage.removeItem(key);
      return null;
    }
    const age = Date.now() - new Date(parsed.updatedAt).getTime();
    if (!Number.isFinite(age) || age > STORAGE_TTL_MS) {
      window.sessionStorage.removeItem(key);
      window.localStorage.removeItem(key);
      return null;
    }
    return parsed;
  } catch {
    try {
      window.sessionStorage.removeItem(key);
      window.localStorage.removeItem(key);
    } catch {}
    return null;
  }
}

export function savePersisted(key: string, data: PersistedTier1): void {
  try {
    window.sessionStorage.setItem(key, JSON.stringify(data));
    // Keep localStorage in sync for migration, but primary is sessionStorage
    window.localStorage.removeItem(key);
  } catch (e) {
    console.warn("Failed to persist valuation inputs", e);
  }
}

export async function loadPersistedWithBackend(key: string, ticker: string, model: string): Promise<PersistedTier1 | null> {
  // Try backend first if authenticated (has access_token cookie, will be sent via credentials:include)
  try {
    const response = await fetch(`http://localhost:8080/valuations?ticker=${encodeURIComponent(ticker)}`, {
      credentials: "include",
    });
    if (response.ok) {
      const data = (await response.json()) as Record<string, { shared: Record<string, unknown>; assumptions: Record<string, Record<string, string>>; updatedAt: string }>;
      const entry = data[model];
      if (entry && entry.shared && entry.assumptions) {
        return {
          v: STORAGE_VERSION,
          updatedAt: entry.updatedAt,
          ticker: ticker.toUpperCase(),
          model,
          shared: entry.shared,
          assumptions: entry.assumptions,
        };
      }
    }
  } catch {}
  // Fallback to sessionStorage
  return loadPersisted(key);
}
