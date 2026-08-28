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
    const raw = window.localStorage.getItem(key);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as PersistedTier1;
    if (parsed.v !== STORAGE_VERSION) {
      window.localStorage.removeItem(key);
      return null;
    }
    if (!parsed.updatedAt || !parsed.ticker || !parsed.model) {
      window.localStorage.removeItem(key);
      return null;
    }
    const age = Date.now() - new Date(parsed.updatedAt).getTime();
    if (!Number.isFinite(age) || age > STORAGE_TTL_MS) {
      window.localStorage.removeItem(key);
      return null;
    }
    return parsed;
  } catch {
    try {
      window.localStorage.removeItem(key);
    } catch {}
    return null;
  }
}

export function savePersisted(key: string, data: PersistedTier1): void {
  try {
    window.localStorage.setItem(key, JSON.stringify(data));
  } catch (e) {
    // QuotaExceededError or private mode — silently ignore
    console.warn("Failed to persist valuation inputs", e);
  }
}
