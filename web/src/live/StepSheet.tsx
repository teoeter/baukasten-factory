import type { FactoryStep, Run, RunStep } from "../api/types";
import { keyOf } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { money, short } from "../ui/format";
import { stateOf, whatOf } from "./words";

interface StepSheetProps {
  step: FactoryStep;
  /** Where the step stands in the run. Undefined when there is no run. */
  at?: RunStep;
  /** The run on the line. Undefined when there is none. */
  run?: Run;
  /** Continues the run. Undefined when the run cannot be continued. */
  onContinue?: () => void;
  /** Why the run could not be continued. */
  problem?: string;
}

/**
 * The step of a narrow screen, as a sheet at the bottom: where it stands, what
 * it cost, and the two things a person does there. The console opens in full
 * screen.
 */
export function StepSheet({ step, at, run, onContinue, problem }: StepSheetProps) {
  const state = stateOf(at?.state ?? "todo", step);
  const atWork = run?.status === "running";
  const attempts = step.agent ? `Attempt ${at?.attempts ?? 0} of ${step.max_attempts}` : "No agent";

  return (
    <aside className="step-sheet" aria-label={`The step ${step.step}`}>
      <div className="grip" aria-hidden="true" />
      <div className="step-sheet-head">
        <div>
          <div className="eyebrow">{step.loop} loop</div>
          <h2>{step.step}</h2>
        </div>
        <Chip tone={state.tone}>{state.text}</Chip>
      </div>
      <p className="what">{whatOf(step)}</p>
      <p className="mu small">
        {attempts} · {money(at?.cost_usd ?? 0)} · {short(at?.duration_ms ?? 0)}
      </p>
      {problem && (
        <p className="problem" role="alert">
          {problem}
        </p>
      )}
      {run && atWork && run.stop && (
        <p className="mu small" role="status">
          {run.stop.by || "A person"} asked the run to stop {run.stop.now ? "now" : "after its current step"}.
        </p>
      )}
      {run && (
        <div className="step-sheet-foot">
          <Link className="b b2" to={`/runs/${run.id}/console?step=${keyOf(step)}`}>
            Console
          </Link>
          {atWork && !run.stop && (
            <Link className="b b2" to={`/runs/${run.id}/stop`}>
              Stop after it
            </Link>
          )}
          {onContinue && (
            <button type="button" className="b b1" onClick={onContinue}>
              Continue the run
            </button>
          )}
        </div>
      )}
    </aside>
  );
}
