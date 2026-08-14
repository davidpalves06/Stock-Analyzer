import { useEffect, useRef } from "react";
import { X } from "lucide-react";

type CompanyDescriptionDialogProps = {
  description: string;
  onClose: () => void;
};

export function CompanyDescriptionDialog({
  description,
  onClose,
}: CompanyDescriptionDialogProps) {
  const closeButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    closeButtonRef.current?.focus();
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        onClose();
      }
    }

    window.addEventListener("keydown", handleKeyDown);

    return () => {
      document.body.style.overflow = previousOverflow;
      window.removeEventListener("keydown", handleKeyDown);
    };
  }, [onClose]);

  return (
    <div
      aria-labelledby="company-description-title"
      aria-modal="true"
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/50 p-4"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) {
          onClose();
        }
      }}
      role="dialog"
    >
      <div className="w-full md:max-w-2/3 overflow-y-auto rounded-xl border border-border bg-card p-6 shadow-xl sm:p-8">
        <div className="flex items-start justify-between gap-4">
          <h2
            className="text-xl font-semibold text-foreground"
            id="company-description-title"
          >
            Company description
          </h2>
          <button
            aria-label="Close company description"
            className="flex size-11 cursor-pointer shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            onClick={onClose}
            ref={closeButtonRef}
            type="button"
          >
            <X aria-hidden="true" className="size-5" />
          </button>
        </div>
        <p className="mt-6 whitespace-pre-line text-base leading-7 text-muted-foreground">
          {description}
        </p>
      </div>
    </div>
  );
}
