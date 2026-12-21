import { useEffect, useRef, type ReactNode } from "react";

interface SheetProps {
  /** What a screen reader calls the sheet. */
  label: string;
  /** The small line above the title. */
  eyebrow: string;
  title: string;
  /** What stands beside the title, such as a chip. */
  beside?: ReactNode;
  /** A sheet for one question is narrow. */
  narrow?: boolean;
  /** A sheet with a table or with files is wider than a sheet with text. */
  size?: "mid" | "wide";
  /** A sheet that is as high as the view: what is inside it scrolls, and its foot stays in sight. */
  fill?: boolean;
  onClose: () => void;
  children: ReactNode;
}

/** A sheet over the view below it: a dialog that the Escape key and a click beside it close. */
export function Sheet({ label, eyebrow, title, beside, narrow, size, fill, onClose, children }: SheetProps) {
  const dialog = useRef<HTMLElement>(null);
  useEffect(() => {
    dialog.current?.focus();
  }, []);
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        onClose();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <div
      className="veil"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) {
          onClose();
        }
      }}
    >
      <section ref={dialog} role="dialog" aria-modal="true" aria-label={label} tabIndex={-1} className={`pn sheet${narrow ? " sheet-narrow" : ""}${size ? ` sheet-${size}` : ""}${fill ? " sheet-fill" : ""}`}>
        <div className="sheet-head">
          <div>
            <div className="eyebrow">{eyebrow}</div>
            <h2>{title}</h2>
          </div>
          {beside}
          <button type="button" className="round" aria-label="Close" onClick={onClose}>
            <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <path d="M3 3l10 10m0-10L3 13" />
            </svg>
          </button>
        </div>
        {children}
      </section>
    </div>
  );
}
