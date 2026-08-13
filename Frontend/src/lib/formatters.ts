export function displayValue(value: string | null | undefined) {
  if (
    value === null ||
    value === undefined ||
    value.trim() === "" ||
    value.trim() === "None"
  ) {
    return "N/A";
  }
  return value?.trim();
}

export function formatLargeNumbers(value: string | undefined) {
  const rawValue = value?.trim();
  const numericValue = rawValue
    ? Number(rawValue.replaceAll(",", ""))
    : Number.NaN;

  if (!rawValue || !Number.isFinite(numericValue)) {
    return displayValue(value);
  }

  if (Math.abs(numericValue) >= 1_000_000_000_000) {
    const trillions = numericValue / 1_000_000_000_000;
    return `${trillions.toFixed(trillions >= 100 ? 0 : trillions >= 10 ? 1 : 2).replace(/\.0+$|(?<=\.\d)0+$/, "")}T`;
  }

  if (Math.abs(numericValue) >= 1_000_000_000) {
    const billions = numericValue / 1_000_000_000;
    return `${billions.toFixed(billions >= 100 ? 0 : billions >= 10 ? 1 : 2).replace(/\.0+$|(?<=\.\d)0+$/, "")}B`;
  }

  if (Math.abs(numericValue) >= 1_000_000) {
    const millions = numericValue / 1_000_000;
    return `${millions.toFixed(millions >= 100 ? 0 : millions >= 10 ? 1 : 2).replace(/\.0+$|(?<=\.\d)0+$/, "")}M`;
  }

  return numericValue.toLocaleString("en-US");
}

export function formatCapitalizeText(value: string | undefined) {
  const text = displayValue(value);

  return text.replace(
    /[A-Za-zÀ-ÖØ-öø-ÿ]+/g,
    (word) => word.charAt(0).toUpperCase() + word.slice(1).toLowerCase(),
  );
}

export function formatCurrency(value: string | undefined, currency: string) {
  const rawValue = value?.trim();
  const numericValue = rawValue
    ? Number(rawValue.replaceAll(",", ""))
    : Number.NaN;
  if (numericValue === Number.NaN || !Number.isFinite(numericValue)) {
    return displayValue(null);
  }

  return numericValue.toLocaleString("en-US", {
    style: "currency",
    currency: currency,
  });
}

export function formatPercentage(
  value: string | undefined,
  calculated = false,
) {
  const rawValue = value?.trim();
  const numericValue = rawValue
    ? Number(rawValue.replaceAll(",", ""))
    : Number.NaN;
  if (numericValue === Number.NaN || !Number.isFinite(numericValue)) {
    return displayValue(null);
  }
  if (calculated) {
    return numericValue.toFixed(2).concat(" %");
  }
  return (numericValue * 100).toFixed(2).concat(" %");
}

export function formatSignedCurrency(value: number, currency: string) {
  if (!Number.isFinite(value)) return "N/A";

  const sign = value > 0 ? "+" : value < 0 ? "−" : "";
  return `${sign}${Math.abs(value).toLocaleString("en-US", {
    style: "currency",
    currency: currency,
  })}`;
}

export function formatSignedPercentage(value: number | null) {
  if (!Number.isFinite(value) || value === null) return "N/A";

  const sign = value > 0 ? "+" : value < 0 ? "−" : "";
  return `${sign}${Math.abs(value).toFixed(2)}%`;
}
