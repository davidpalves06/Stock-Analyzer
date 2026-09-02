export const projectionOptions = [5, 10, 20];
export const VALUATION_BASE = "http://localhost:8080/valuation-models";

// Valuation tiers:
// Tier 1 — Scenario models (bear/base/bull, batch): DCF, DDM, DNI, Mean P/S, Mean P/E, Mean P/B, Residual Income
// Tier 2 — Point-estimate only (single call): Graham Number
export type Scenario = "bear" | "base" | "bull";
export const SCENARIOS: Scenario[] = ["bear", "base", "bull"];
export const SCENARIO_LABELS: Record<Scenario, string> = { bear: "Bear", base: "Base", bull: "Bull" };

export function numericValue(value: string | number | undefined) {
  const parsed = Number(String(value ?? "").replaceAll(",", ""));
  return Number.isFinite(parsed) ? parsed : null;
}

export function resultTone(value: number) {
  if (value > 0) return "text-emerald-700 dark:text-emerald-400";
  if (value < 0) return "text-red-700 dark:text-red-400";
  return "text-muted-foreground";
}

export type EditableFieldProps = {
  label: string;
  value: string;
  onChange: (value: string) => void;
  editable: boolean;
};

export function EditableField({ label, value, onChange, editable, disabled }: EditableFieldProps & { disabled?: boolean }) {
  return (
    <div>
      <label className="text-sm font-medium text-foreground" htmlFor={`valuation-${label.toLowerCase().replaceAll(" ", "-")}`}>{label}</label>
      <input
        className={`mt-2 min-h-11 w-full rounded-lg border px-3 text-sm text-foreground outline-none ${editable ? "border-input bg-card focus:border-primary focus:ring-2 focus:ring-primary/20" : "border-border bg-muted/50"} disabled:opacity-60`}
        id={`valuation-${label.toLowerCase().replaceAll(" ", "-")}`}
        onChange={(event) => onChange(event.target.value)}
        readOnly={!editable}
        disabled={disabled}
        step="any"
        type={editable ? "number" : "text"}
        value={value}
      />
    </div>
  );
}
