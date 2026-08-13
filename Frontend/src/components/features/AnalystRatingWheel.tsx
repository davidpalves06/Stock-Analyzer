import { useState, type MouseEvent } from "react";
import type { CompanyFinancials, DetailedCompanyResponse } from "@/lib/company";

const ratingLabels = [
  ["Strong Buy", "AnalystRatingStrongBuy", "var(--color-rating-strong-buy)", 5],
  ["Buy", "AnalystRatingBuy", "var(--color-rating-buy)", 4],
  ["Hold", "AnalystRatingHold", "var(--color-rating-hold)", 3],
  ["Sell", "AnalystRatingSell", "var(--color-rating-sell)", 2],
  ["Strong Sell", "AnalystRatingStrongSell", "var(--color-rating-strong-sell)", 1],
] as const;

const chartRadius = 76;
const chartCircumference = 2 * Math.PI * chartRadius;

function getRatingCount(value: string) {
  const count = Number(value.replaceAll(",", ""));

  return Number.isFinite(count) && count > 0 ? count : 0;
}

function getSentimentLabel(score: number) {
  if (score >= 4.5) return "Strong Buy";
  if (score >= 3.5) return "Buy";
  if (score >= 2.5) return "Hold";
  if (score >= 1.5) return "Sell";
  return "Strong Sell";
}

function getHoveredRating(
  event: MouseEvent<HTMLDivElement>,
  ratings: { label: string; count: number }[],
  total: number,
) {
  const bounds = event.currentTarget.getBoundingClientRect();
  const x = ((event.clientX - bounds.left) / bounds.width) * 200;
  const y = ((event.clientY - bounds.top) / bounds.height) * 200;
  const distance = Math.hypot(x - 100, y - 100);

  if (distance < 55 || distance > 98 || total === 0) {
    return null;
  }

  const screenAngle = (Math.atan2(y - 100, x - 100) * 180) / Math.PI;
  const chartAngle = (screenAngle + 90 + 360) % 360;
  const circumferencePosition = (chartAngle / 360) * chartCircumference;
  let offset = 0;

  for (const rating of ratings) {
    const length = (rating.count / total) * chartCircumference;

    if (circumferencePosition >= offset && circumferencePosition <= offset + length) {
      return rating.label;
    }

    offset += length;
  }

  return null;
}

export function AnalystRatingWheel({ companyData }: { companyData: DetailedCompanyResponse }) {
  let financials = companyData.financials;
  const [activeRating, setActiveRating] = useState<string | null>(null);
  const ratings = ratingLabels.map(([label, key, color, weight]) => ({
    label,
    count: getRatingCount(financials[key]),
    color,
    weight,
  }));
  const total = ratings.reduce((sum, rating) => sum + rating.count, 0);
  const average = total
    ? ratings.reduce((sum, rating) => sum + rating.count * rating.weight, 0) / total
    : null;
  let offset = 0;

  return (
    <div className="flex flex-col sm:flex-row items-center gap-6 ">
      <div
        aria-label="Analyst rating distribution"
        className="relative size-56 shrink-0"
        onMouseLeave={() => setActiveRating(null)}
        onMouseMove={(event) => {
          const nextRating = getHoveredRating(event, ratings, total);
          setActiveRating((currentRating) => currentRating === nextRating ? currentRating : nextRating);
        }}
        role="group"
      >
        {activeRating ? (
          <div
            aria-live="polite"
            className="pointer-events-none absolute left-1/2 top-20 z-10 -translate-x-1/2 rounded-md border border-border bg-card px-3 py-2 text-center text-xs shadow-md"
            role="status"
          >
            <strong className="block font-semibold text-foreground">{activeRating}</strong>
            <span className="text-muted-foreground">
              {ratings.find((rating) => rating.label === activeRating)?.count ?? 0} analyst ratings
            </span>
          </div>
        ) : null}
        <svg aria-hidden="true" className="pointer-events-none size-full -rotate-90" viewBox="0 0 200 200">
          <circle cx="100" cy="100" fill="none" r={chartRadius} stroke="var(--color-muted)" strokeWidth="28" />
          {total > 0
            ? ratings.map((rating) => {
              const length = (rating.count / total) * chartCircumference;
              const isActive = activeRating === rating.label;
              const segment = (
                <g
                  key={rating.label}
                  transform={isActive ? "translate(100 100) scale(1.06) translate(-100 -100)" : undefined}
                >
                  <circle
                    aria-label={`${rating.label}: ${rating.count} analyst ratings`}
                    cx="100"
                    cy="100"
                    fill="none"
                    pointerEvents="stroke"
                    r={chartRadius}
                    role="img"
                    stroke="transparent"
                    strokeDasharray={`${length} ${chartCircumference - length}`}
                    strokeDashoffset={-offset}
                    strokeWidth="42"
                    tabIndex={0}
                  />
                  <circle
                    cx="100"
                    cy="100"
                    fill="none"
                    pointerEvents="none"
                    r={chartRadius}
                    stroke={rating.color}
                    strokeDasharray={`${length} ${chartCircumference - length}`}
                    strokeDashoffset={-offset}
                    strokeWidth={isActive ? "30" : "28"}
                  />
                </g>
              );
              offset += length;
              return segment;
            })
            : null}
        </svg>
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center text-center">
          <span className="text-xs text-muted-foreground">Average sentiment</span>
          <strong className="mt-1 text-2xl font-semibold text-foreground">
            {average ? `${average.toFixed(1)} / 5` : "N/A"}
          </strong>
          <span className="text-sm font-medium text-foreground">
            {average ? getSentimentLabel(average) : "No ratings"}
          </span>
        </div>
      </div>

      <dl className="grid w-full gap-3 sm:max-w-48">
        {ratings.map((rating) => (
          <div className="flex items-center justify-between gap-4" key={rating.label}>
            <dt className="flex items-center gap-2 text-sm text-muted-foreground">
              <span aria-hidden="true" className="size-3 rounded-full" style={{ backgroundColor: rating.color }} />
              {rating.label}
            </dt>
            <dd className="text-sm font-semibold text-foreground">{rating.count}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
