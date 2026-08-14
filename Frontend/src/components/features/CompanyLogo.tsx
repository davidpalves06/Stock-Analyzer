import { useEffect, useState } from "react";

type CompanyLogoProps = {
  companyName: string;
  image: string;
  symbol: string;
};

export function CompanyLogo({ companyName, image, symbol }: CompanyLogoProps) {
  const [hasImageError, setHasImageError] = useState(false);

  useEffect(() => {
    setHasImageError(false);
  }, [image]);

  if (!image.trim() || hasImageError) {
    return (
      <div
        aria-label={`${companyName} logo unavailable`}
        className="flex size-20 shrink-0 items-center justify-center rounded-2xl bg-primary/10 text-lg font-semibold text-primary ring-1 ring-primary/20"
        role="img"
      >
        {symbol.slice(0, 4)}
      </div>
    );
  }

  return (
    <img
      alt={`${companyName} logo`}
      className="size-20 lg:size-24 shrink-0 rounded-2xl object-contain bg-card p-2 ring-1 ring-primary/20"
      onError={() => setHasImageError(true)}
      src={image}
    />
  );
}
