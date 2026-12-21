import { useState } from "react";
import { ApiError, continueRun, leaveRun } from "../api/client";
import type { Findings, Wait } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { checkName, count, kindOf, questionOf, score, waited } from "./words";

interface EscalationPanelProps {
  wait: Wait;
  /** Undefined while the web API is asked for the findings. */
  findings: Findings | undefined;
  now: Date;
  before: string;
  next: string;
  /** Hears that the run went on or was left. */
  onDone: () => void;
}

type Way = "repair" | "again" | "leave";

/**
 * The panel of a run that failed its gate: which check fails, one of its
 * findings, and the three ways on. The run continues at its gate after a
 * repair by hand, the agent gets new attempts, or the run is left failed.
 */
export function EscalationPanel({ wait, findings, now, before, next, onDone }: EscalationPanelProps) {
  const [way, setWay] = useState<Way>("repair");
  const [done, setDone] = useState<Way | undefined>();
  const [pending, setPending] = useState(false);
  const [problem, setProblem] = useState("");
  const kind = kindOf(wait);
  const first = findings?.findings[0];
  const attempts = wait.max_attempts;

  const go = () => {
    setPending(true);
    setProblem("");
    const asked = way === "leave" ? leaveRun(wait.id) : continueRun(wait.id, way === "again");
    asked.then(
      () => {
        setPending(false);
        setDone(way);
        onDone();
      },
      (error: unknown) => {
        setPending(false);
        setProblem(error instanceof ApiError ? error.message : `The web API did not answer: ${String(error)}`);
      },
    );
  };

  const labels: Record<Way, [string, string]> = {
    repair: [`Run the gate of ${wait.step} again`, `The gate of ${wait.step} runs again on your repaired files.`],
    again: [`Start the agent of ${wait.step} again`, `The agent of ${wait.step} started again, attempt 1 of ${attempts}.`],
    leave: ["Leave it failed", "The run stays failed. Nothing more is spent."],
  };

  return (
    <aside className="side" aria-label="The decision">
      <div className="side-top">
        <Chip tone={kind.tone}>
          {kind.text} · waits {waited(wait.since, now)}
        </Chip>
        {before && (
          <Link to={before} className="round" label="The decision before">
            ‹
          </Link>
        )}
        {next && (
          <Link to={next} className="round" label="The next decision">
            ›
          </Link>
        )}
      </div>
      <h2 className="ask">{questionOf(wait)}</h2>
      <p className="lead">{leadOf(wait, findings)}</p>
      {first && (
        <div className="quote">
          {first.message}
          <div className="mu">
            {first.artifact}
            {first.line > 0 ? `, line ${first.line}` : ""} · 1 of {count(findings.findings.length, "finding")} · <Link to={`/inbox/${wait.id}/findings`}>Read all</Link>
          </div>
        </div>
      )}
      <div className="choices" role="group" aria-label="What to do">
        <button type="button" className={`ch${way === "repair" ? " cho" : ""}`} aria-pressed={way === "repair"} onClick={() => setWay("repair")}>
          <strong>I repaired the files</strong>
          <span className="mu">The run continues at the gate of {wait.step}, without a new agent session.</span>
        </button>
        {wait.agent && (
          <button type="button" className={`ch${way === "again" ? " cho" : ""}`} aria-pressed={way === "again"} onClick={() => setWay("again")}>
            <strong>
              Give the agent {count(attempts, "new attempt")}
            </strong>
            <span className="mu">
              The agent of {wait.step} starts again with the {count(findings?.findings.length ?? wait.findings, "finding")}. No check runs first.
            </span>
          </button>
        )}
        <button type="button" className={`ch${way === "leave" ? " cho" : ""}`} aria-pressed={way === "leave"} onClick={() => setWay("leave")}>
          <strong>Leave the run failed</strong>
          <span className="mu">Nothing more is spent. The record stays for the summary.</span>
        </button>
      </div>
      <div className="act">
        {problem && (
          <p className="problem" role="alert">
            {problem}
          </p>
        )}
        {done === undefined ? (
          <button type="button" className="b b1" onClick={go} disabled={pending}>
            {labels[way][0]}
          </button>
        ) : (
          <div role="status" className="done">
            <div className="said-ok">{labels[done][1]}</div>
            <div className="pair">
              {done !== "leave" && (
                <Link to={`/runs/${wait.id}`} className="b b2">
                  Watch the run
                </Link>
              )}
              {next ? (
                <Link to={next} className="b b1">
                  Next decision
                </Link>
              ) : (
                <Link to="/inbox" className="b b1">
                  Back to the inbox
                </Link>
              )}
            </div>
          </div>
        )}
      </div>
    </aside>
  );
}

/** The sentence under the question: which check keeps the gate from passing. */
export function leadOf(wait: Wait, findings: Findings | undefined): string {
  if (!wait.check) {
    return `The gate of ${wait.step} does not pass.`;
  }
  const name = checkName(wait.check);
  const rest = findings ? (findings.others.total === 0 ? "" : findings.others.passed === findings.others.total ? " The other checks of the gate pass." : ` ${findings.others.passed} of ${findings.others.total} other checks of the gate pass.`) : "";
  if (wait.score !== null && wait.threshold !== null) {
    return `One judge keeps failing: ${name} scored ${score(wait.score)} and needs ${score(wait.threshold)}.${rest}`;
  }
  return `The check ${name} fails.${rest}`;
}
