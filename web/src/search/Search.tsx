import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { useSearch } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { navigate } from "../ui/Link";
import { groupsOf } from "./words";

interface SearchProps {
  onClose: () => void;
}

/**
 * The search over any view: what a person can do now, and the runs, steps
 * and modules that match what they type. The arrow keys move, the enter key
 * opens, and the escape key closes.
 */
export function Search({ onClose }: SearchProps) {
  const [text, setText] = useState("");
  const [at, setAt] = useState(0);
  const found = useSearch(text.trim());
  const field = useRef<HTMLInputElement>(null);
  useEffect(() => {
    field.current?.focus();
  }, []);

  const groups = found.state === "ready" ? groupsOf(found.value) : [];
  const all = groups.flatMap((g) => g.results);
  const marked = Math.min(at, Math.max(all.length - 1, 0));
  const open = (to: string) => {
    onClose();
    navigate(to);
  };
  const onKey = (event: KeyboardEvent) => {
    if (event.key === "Escape") {
      onClose();
    } else if (event.key === "ArrowDown") {
      event.preventDefault();
      setAt(Math.min(marked + 1, all.length - 1));
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      setAt(Math.max(marked - 1, 0));
    } else if (event.key === "Enter" && all[marked]) {
      event.preventDefault();
      open(all[marked].to);
    }
  };

  let n = 0;
  return (
    <div
      className="veil find-veil"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) {
          onClose();
        }
      }}
    >
      <section className="pn find-box" role="dialog" aria-modal="true" aria-label="Find or do anything" onKeyDown={onKey}>
        <div className="find-top">
          <svg width="18" height="18" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
            <circle cx="7" cy="7" r="4.5" />
            <path d="M10.5 10.5L14 14" />
          </svg>
          <input
            ref={field}
            role="combobox"
            aria-expanded="true"
            aria-controls="find-results"
            aria-activedescendant={all[marked] ? `find-${marked}` : undefined}
            aria-label="Find a run, a step, a module, or do something"
            placeholder="Find a run, a step, a module, or do something"
            value={text}
            onChange={(event) => {
              setText(event.target.value);
              setAt(0);
            }}
          />
          <button type="button" className="round" aria-label="Close" onClick={onClose}>
            <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <path d="M3 3l10 10m0-10L3 13" />
            </svg>
          </button>
        </div>
        <div className="find-list" id="find-results" role="listbox" aria-label="What was found">
          {found.state === "loading" && <p className="lead">Looking.</p>}
          {(found.state === "failed" || found.state === "missing") && (
            <p className="problem" role="alert">
              {found.message}
            </p>
          )}
          {found.state === "ready" && all.length === 0 && <p className="lead">Nothing matches “{found.value.q}”. Try a word of a request, the name of a step or of a module.</p>}
          {groups.map((group) => (
            <div key={group.title} role="group" aria-label={group.title}>
              <div className="eyebrow">{group.title}</div>
              {group.results.map((r) => {
                const i = n++;
                return (
                  <div key={r.key} id={`find-${i}`} role="option" aria-selected={i === marked} className={`find-row${i === marked ? " on" : ""}`} onMouseEnter={() => setAt(i)} onClick={() => open(r.to)}>
                    <strong>{r.text}</strong> {r.chip && <Chip tone={r.chip.tone}>{r.chip.text}</Chip>} <span className="mu">{r.hint}</span>
                  </div>
                );
              })}
            </div>
          ))}
        </div>
        <div className="find-foot mu">
          <span>↑ ↓ to move</span>
          <span>Enter to open</span>
          <span>Esc to close</span>
        </div>
      </section>
    </div>
  );
}
