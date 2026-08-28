import type { Scenario } from "./shared";
import { SCENARIO_LABELS } from "./shared";

export function ScenarioColumnHeader({ scenario }: { scenario: Scenario }) {
  const tone = scenario === "bear" ? "text-red-700 dark:text-red-400" : scenario === "bull" ? "text-emerald-700 dark:text-emerald-400" : "text-primary";
  return <h3 className={`text-sm font-semibold uppercase tracking-wide ${tone}`}>{SCENARIO_LABELS[scenario]}</h3>;
}

export function ScenarioError({ message }: { message: string | null }) {
  if (!message) return null;
  return <p className="mt-2 text-xs text-destructive" role="alert">{message}</p>;
}
