import { useState } from "react";
import type { Scenario } from "./shared";

type ScenarioMap<T> = Record<Scenario, T | null>;
type ScenarioErrors = Record<Scenario, string | null>;

export function useScenarioValuation<TR>() {
  const [results, setResults] = useState<ScenarioMap<TR>>({ bear: null, base: null, bull: null });
  const [errors, setErrors] = useState<ScenarioErrors>({ bear: null, base: null, bull: null });
  const [isCalculating, setIsCalculating] = useState(false);
  const [globalError, setGlobalError] = useState<string | null>(null);

  async function calculate(endpoint: string, payload: unknown): Promise<(ScenarioMap<TR> & { errors?: Record<string, string> }) | null> {
    setIsCalculating(true);
    setGlobalError(null);
    setErrors({ bear: null, base: null, bull: null });
    try {
      const response = await fetch(endpoint, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
        credentials: "include",
      });
      if (!response.ok) {
        const text = await response.text();
        try {
          const json = JSON.parse(text) as { errors?: Record<string, string> };
          if (json.errors) {
            const nextErrors: ScenarioErrors = { bear: json.errors.bear ?? null, base: json.errors.base ?? null, bull: json.errors.bull ?? null };
            const batch = json as unknown as ScenarioMap<TR> & { errors?: Record<string, string> };
            setResults({ bear: (batch as Record<string, unknown>).bear as TR ?? null, base: (batch as Record<string, unknown>).base as TR ?? null, bull: (batch as Record<string, unknown>).bull as TR ?? null });
            setErrors(nextErrors);
            if (!batch.bear && !batch.base && !batch.bull) throw new Error(text || "Unable to calculate scenarios.");
            return batch as ScenarioMap<TR> & { errors?: Record<string, string> };
          }
        } catch {
          // not JSON errors map, fall through
        }
        throw new Error(text || "Unable to calculate scenarios.");
      }
      const data = (await response.json()) as ScenarioMap<TR> & { errors?: Record<string, string> };
      setResults({ bear: data.bear ?? null, base: data.base ?? null, bull: data.bull ?? null });
      setErrors({ bear: data.errors?.bear ?? null, base: data.errors?.base ?? null, bull: data.errors?.bull ?? null });
      return data;
    } catch (e) {
      const msg = e instanceof Error ? e.message : "Unable to calculate scenarios.";
      setGlobalError(msg);
      return null;
    } finally {
      setIsCalculating(false);
    }
  }

  function reset() {
    setErrors({ bear: null, base: null, bull: null });
    setGlobalError(null);
  }

  function clearResults() {
    setResults({ bear: null, base: null, bull: null });
    setErrors({ bear: null, base: null, bull: null });
    setGlobalError(null);
  }

  return { results, errors, globalError, isCalculating, calculate, reset, clearResults, setResults, setErrors };
}
