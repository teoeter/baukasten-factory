import type { StepState } from "../api/types";

const stripClass: Record<StepState, string> = {
  todo: "s-o",
  skipped: "s-o",
  works: "s-r",
  loop: "s-r",
  passed: "s-p",
  failed: "s-f",
  "awaiting-approval": "s-w",
};

/** The steps of a run as a row of small blocks, one for each step. */
export function Strip({ states, label, inner }: { states: StepState[]; label: string; inner?: boolean[] }) {
  // A run of a factory that changed since has other steps: then every brick has one height.
  const known = inner?.length === states.length ? inner : [];
  return (
    <span className="strip" role="img" aria-label={label}>
      {states.map((state, i) => (
        <span key={i} className={known[i] ? `${stripClass[state]} s-in` : stripClass[state]} />
      ))}
    </span>
  );
}
