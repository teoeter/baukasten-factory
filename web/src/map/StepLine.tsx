import type { FactoryStep } from "../api/types";
import type { LoopNote, Mark } from "./FactoryMap";

interface StepLineProps {
  /** The steps of the entry loop, as the factory nests them. */
  steps: FactoryStep[];
  /** The state of each step, by loop/step. A step without a mark is to do. */
  marks: Record<string, Mark>;
  /** What to write above the loop of a step, by the loop/step that runs it. */
  notes?: Record<string, LoopNote>;
  selected?: string;
  onSelect?: (key: string) => void;
}

/**
 * The steps of the factory as one line from top to bottom, for a screen that
 * is too narrow for the map. The steps of a loop stand below the step that
 * runs it, moved in.
 */
export function StepLine({ steps, marks, notes = {}, selected, onSelect }: StepLineProps) {
  return (
    <nav className="line" aria-label="The steps of the factory, from the first to the last">
      <Rows steps={steps} marks={marks} notes={notes} selected={selected} onSelect={onSelect} />
    </nav>
  );
}

function Rows({ steps, marks, notes, selected, onSelect }: Required<Pick<StepLineProps, "steps" | "marks" | "notes">> & Pick<StepLineProps, "selected" | "onSelect">) {
  return (
    <ol className="line-rows">
      {steps.map((step) => {
        const key = `${step.loop}/${step.step}`;
        const mark = marks[key] ?? { state: "todo", label: "to do" };
        const note = notes[key];
        const on = selected === key;
        return (
          <li key={key} className={`line-at s-${mark.state}`}>
            <button type="button" className={`line-step${on ? " sel" : ""}`} aria-pressed={on} aria-label={`${step.step}, ${mark.label}`} onClick={() => onSelect?.(key)}>
              <strong>{step.step}</strong>
              <span className="line-label">{mark.label}</span>
              <span className="line-mark" aria-hidden="true">
                {mark.state === "passed" && (
                  <svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="#ffffff" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M2.5 6.5L5 9L9.5 3.5" />
                  </svg>
                )}
              </span>
            </button>
            {step.steps.length > 0 && (
              <div className="line-loop">
                <div className="eyebrow">{note ? [note.title, note.short ?? note.detail].filter(Boolean).join(" · ") : `${step.runs_loop} loop`}</div>
                <Rows steps={step.steps} marks={marks} notes={notes} selected={selected} onSelect={onSelect} />
              </div>
            )}
          </li>
        );
      })}
    </ol>
  );
}
