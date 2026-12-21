import { useState } from "react";
import type { ConsoleState } from "../api/useLive";
import type { FactoryStep, Run, RunStep } from "../api/types";
import { keyOf } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { money, short } from "../ui/format";
import { ConsoleLines } from "./ConsoleLines";
import { attemptsOf, lineOf, passesOf, resultOf, stateOf, whatOf } from "./words";

interface StepPanelProps {
  step: FactoryStep;
  /** Where the step stands in the run. Undefined when there is no run. */
  at?: RunStep;
  /** The step that runs the loop of this step. */
  above?: FactoryStep;
  /** The run on the map. Undefined when there is none. */
  run?: Run;
  /** The console of the newest session of the step. */
  console?: ConsoleState;
  /** Continues the run. Undefined when the run cannot be continued. */
  onContinue?: () => void;
  /** Why the run could not be continued. */
  problem?: string;
  onBefore: () => void;
  onNext: () => void;
  timeZone?: string;
}

type Tab = "console" | "gate";

// How many lines of a session the panel shows. The sheet of the session and
// the console in full screen show them all.
const shownLines = 8;

/** The panel of one step beside the map: where it stands, what it cost, its console and its gate. */
export function StepPanel({ step, at, above, run, console, onContinue, problem, onBefore, onNext, timeZone }: StepPanelProps) {
  const [tab, setTab] = useState<Tab>("console");
  const state = stateOf(at?.state ?? "todo", step);
  const atWork = run?.status === "running";
  const seq = at?.last_attempt ?? 0;

  return (
    <aside className="side step" aria-label={`The step ${step.step}`}>
      <div className="side-head">
        <div>
          <div className="eyebrow">{step.loop} loop</div>
          <h2>{step.step}</h2>
        </div>
        <div className="side-nav">
          <button type="button" className="round" aria-label="The step before" onClick={onBefore}>
            ‹
          </button>
          <button type="button" className="round" aria-label="The next step" onClick={onNext}>
            ›
          </button>
        </div>
      </div>
      <div>
        <Chip tone={state.tone}>{state.text}</Chip>
      </div>
      <p className="what">{whatOf(step)}</p>
      <div className="rows">
        <div className="rw">
          <span className="mu">Attempts</span>
          <strong>{attemptsOf(step, at)}</strong>
        </div>
        <div className="rw">
          <span className="mu">Passes of the loop</span>
          <strong>{passesOf(step, at, above)}</strong>
        </div>
        <div className="rw">
          <span className="mu">Cost · time</span>
          <strong>
            {money(at?.cost_usd ?? 0)} · {short(at?.duration_ms ?? 0)}
          </strong>
        </div>
      </div>
      <div className="tabs" role="group" aria-label="What to show">
        <button type="button" className={`sg${tab === "console" ? " sgo" : ""}`} aria-pressed={tab === "console"} onClick={() => setTab("console")}>
          Console
        </button>
        <button type="button" className={`sg${tab === "gate" ? " sgo" : ""}`} aria-pressed={tab === "gate"} onClick={() => setTab("gate")}>
          Its gate
        </button>
        {run && (
          <Link className="sg push" to={`/runs/${run.id}/console?step=${keyOf(step)}`}>
            <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M8.5 1.5H12.5V5.5M5.5 12.5H1.5V8.5M12.5 1.5L8 6M1.5 12.5L6 8" />
            </svg>
            Full screen
          </Link>
        )}
      </div>
      {tab === "gate" ? (
        <Gate step={step} at={at} />
      ) : console && console.state === "ready" && console.kept ? (
        <div className="console" role="log" aria-label="Console">
          {console.lines.length > shownLines && <div className="ln-plain at">… {console.lines.length - shownLines} lines before these</div>}
          <ConsoleLines
            lines={console.lines.slice(-shownLines).map(lineOf)}
            live={console.live && at?.state === "works"}
            empty={console.live ? "No tool call has ended yet" : "The session made no tool call"}
            timeZone={timeZone}
          />
        </div>
      ) : (
        <Console step={step} at={at} />
      )}
      {run && seq > 0 && (
        <Link className="more" to={`/runs/${run.id}/sessions/${seq}`}>
          The session: its brief, task, report and gate ›
        </Link>
      )}
      {problem && (
        <p className="problem" role="alert">
          {problem}
        </p>
      )}
      {run && atWork && run.stop && (
        <p className="mu small side-foot" role="status">
          {run.stop.by || "A person"} asked the run to stop {run.stop.now ? "now" : "after its current step"}.
        </p>
      )}
      {run && atWork && !run.stop && (
        <div className="side-foot">
          <Link className="b b2" to={`/runs/${run.id}/stop`}>
            Stop after this step
          </Link>
          <Link className="b b-bad" to={`/runs/${run.id}/stop?now=1`}>
            Stop the run now
          </Link>
        </div>
      )}
      {onContinue && (
        <div className="side-foot">
          <button type="button" className="b b1" onClick={onContinue}>
            Continue the run
          </button>
        </div>
      )}
    </aside>
  );
}

// A step whose newest session has no console: the record still keeps the
// sessions of the step, what was refused and the last report.
function Console({ step, at }: { step: FactoryStep; at?: RunStep }) {
  const sessions = at?.sessions ?? 0;
  return (
    <div className="console" role="log" aria-label="Console">
      {!step.agent && sessions === 0 ? (
        <Line k="–" t="No agent at this step" />
      ) : sessions === 0 ? (
        <Line k="–" t={at?.state === "works" ? "The session goes on" : "Not started"} />
      ) : (
        <>
          <Line k="Sessions" t={`${sessions}, with ${at?.turns ?? 0} turns`} />
          {at?.refused.map((tool) => <Line key={tool} k="Refused" t={`${tool}  denied by the runner settings`} />)}
          {at?.state === "works" && <Line k="…" t="the session goes on" />}
          {at?.report && <div className="report">{at.report}</div>}
        </>
      )}
    </div>
  );
}

function Line({ k, t }: { k: string; t: string }) {
  return (
    <div>
      <span className="k">{k}</span>
      {"  "}
      {t}
    </div>
  );
}

function Gate({ step, at }: { step: FactoryStep; at?: RunStep }) {
  // The run knows the result of each check. Without a run the factory knows
  // which checks there are.
  const checks = at?.checks ?? step.checks.map((c) => ({ ...c, status: "" }));
  if (checks.length === 0) {
    return (
      <div className="rows checks">
        <div className="rw">
          <span>No check is attached</span>
        </div>
      </div>
    );
  }
  return (
    <div className="rows checks">
      {checks.map((c) => {
        const result = resultOf(c.status, at?.state);
        return (
          <div className="rw" key={`${c.package}/${c.check}`}>
            <span>
              {c.package} / {c.check}
            </span>
            <span className="mu">{c.type}</span>
            <span className={result.tone}>{result.text}</span>
          </div>
        );
      })}
    </div>
  );
}
