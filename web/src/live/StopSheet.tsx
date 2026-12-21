import { useState } from "react";
import { ApiError, stopRun } from "../api/client";
import type { FactoryStep, Run } from "../api/types";
import { keyOf } from "../api/types";
import { Sheet } from "../ui/Sheet";
import { money } from "../ui/format";

interface StopSheetProps {
  run: Run;
  /** Every step of the factory, in the order the factory reaches its gates. */
  steps: FactoryStep[];
  /** The way to stop that is chosen when the sheet opens. */
  now: boolean;
  /** The name of the person, for the sentence on the record. */
  person: string;
  onClose: () => void;
}

/** The sheet that asks how to stop a run: after its current step, or now. */
export function StopSheet({ run, steps, now: startsNow, person, onClose }: StopSheetProps) {
  const [now, setNow] = useState(startsNow);
  const [asked, setAsked] = useState<"no" | "sending" | "yes">("no");
  const [problem, setProblem] = useState("");

  const at = run.steps.find((s) => s.state === "works");
  const name = at?.step ?? "this step";
  const index = at ? steps.findIndex((s) => keyOf(s) === keyOf(at)) : -1;
  const next = index >= 0 ? steps[index + 1] : undefined;
  const agent = index >= 0 && steps[index].agent;

  const send = () => {
    setAsked("sending");
    setProblem("");
    stopRun(run.id, now).then(
      () => setAsked("yes"),
      (error: unknown) => {
        setAsked("no");
        setProblem(error instanceof ApiError ? error.message : `The web API did not answer: ${String(error)}`);
      },
    );
  };

  if (run.status !== "running" && asked !== "yes") {
    return (
      <Sheet label="Stop the run" eyebrow="Run" title="This run is not at work" narrow onClose={onClose}>
        <p className="lead">{run.title || run.id}. Only a run at work can be stopped.</p>
        <div className="pair">
          <button type="button" className="b b1" onClick={onClose}>
            Back to the map
          </button>
        </div>
      </Sheet>
    );
  }

  return (
    <Sheet label="Stop the run" eyebrow={`Live run · works now at ${name}`} title="Stop this run?" narrow onClose={onClose}>
      <p className="lead">
        {run.title || run.id}. {run.steps_passed} of {run.steps_total} steps passed, {money(run.cost_usd)} spent. Nothing that passed is lost: a run that
        continues does not do those steps again.
      </p>
      <div className="choices" role="group" aria-label="How to stop">
        <button type="button" className={`ch${now ? "" : " cho"}`} aria-pressed={!now} onClick={() => setNow(false)} disabled={asked !== "no"}>
          <strong>Stop after this step</strong>
          <span className="mu">
            {agent ? `The agent of ${name} finishes and its gate runs.` : `The gate of ${name} runs.`} Then the run stops.
            {next ? ` It continues at ${next.step}.` : ""}
          </span>
        </button>
        <button type="button" className={`ch${now ? " cho" : ""}`} aria-pressed={now} onClick={() => setNow(true)} disabled={asked !== "no"}>
          <strong>Stop now</strong>
          <span className="mu">
            {agent ? `The session of ${name} ends at once.` : `The gate of ${name} ends at once.`} What it cost so far is spent. A run that continues starts{" "}
            {name} with its work again.
          </span>
        </button>
      </div>
      {problem && (
        <p className="problem" role="alert">
          {problem}
        </p>
      )}
      {asked !== "yes" ? (
        <div className="pair wide">
          <button type="button" className="b b2" onClick={onClose}>
            Keep it running
          </button>
          <button type="button" className={`b ${now ? "b-stop" : "b-bad"}`} onClick={send} disabled={asked === "sending"}>
            {now ? "Stop the run now" : `Stop after ${name}`}
          </button>
        </div>
      ) : (
        <div className="done" role="status">
          <strong>{now ? `The run was asked to stop now. The session of ${name} ends within a second.` : `The run stops when ${name} has passed its gate.`}</strong>
          <span className="mu">
            Continue it from the map at any time. The record of the run says that {person || "you"} stopped it.
          </span>
          <div className="pair">
            <button type="button" className="b b1" onClick={onClose}>
              Back to the map
            </button>
          </div>
        </div>
      )}
    </Sheet>
  );
}
