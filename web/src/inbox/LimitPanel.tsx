import { useState } from "react";
import { ApiError, continueRun, leaveRun, setLimits } from "../api/client";
import type { Wait } from "../api/types";
import { useLimits } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { dollars, money } from "../ui/format";
import { count, kindOf, questionOf, waited } from "./words";

interface LimitPanelProps {
  wait: Wait;
  now: Date;
  before: string;
  next: string;
  /** Hears that the run went on or was left. */
  onDone: () => void;
}

/**
 * The panel of a run at its cost limit: what it spent, where it stopped, and
 * the two ways on. A person gives a new limit of a run: the web API writes
 * it to the runner settings of the workspace, and the run continues. The
 * limit holds for every later run too.
 */
export function LimitPanel({ wait, now, before, next, onDone }: LimitPanelProps) {
  const [done, setDone] = useState<"left" | "continued" | undefined>();
  const [pending, setPending] = useState(false);
  const [problem, setProblem] = useState("");
  // What the person wrote into the field. Undefined until they write.
  const [typed, setTyped] = useState<string | undefined>();
  const loaded = useLimits();
  const limits = loaded.state === "ready" ? loaded.value : undefined;
  const kind = kindOf(wait);

  // The limit of this run is the limit of one run and what its tasks add.
  const base = limits?.run_usd ?? 0;
  const tasks = limits ? Math.max(wait.limit_usd - base, 0) : 0;
  // The limit of the workspace is above what the run spent already: a
  // person raised it since the run stopped.
  const raised = wait.limit_usd === 0 || wait.limit_usd > wait.cost_usd;
  // Half as much again is what the field offers first.
  const offered = raised ? base : Math.max(Math.ceil(base * 1.5), Math.floor(wait.cost_usd - tasks) + 1);
  const text = typed ?? (limits ? String(offered) : "");
  const value = text.trim() === "" ? NaN : Number(text);
  const more = value + tasks - wait.cost_usd;
  const valid = Number.isFinite(value) && more > 0;
  const same = limits !== undefined && value === base;

  const fail = (error: unknown) => {
    setPending(false);
    setProblem(error instanceof ApiError ? error.message : `The web API did not answer: ${String(error)}`);
  };
  const leave = () => {
    setPending(true);
    setProblem("");
    leaveRun(wait.id).then(() => {
      setPending(false);
      setDone("left");
      onDone();
    }, fail);
  };
  const go = () => {
    setPending(true);
    setProblem("");
    // The limit is written first. A run continues only under a limit that
    // is above what it spent.
    const written = same || !limits ? Promise.resolve() : setLimits({ run_usd: value, task_usd: limits.task_usd, session_usd: limits.session_usd }).then(() => undefined);
    written
      .then(() => continueRun(wait.id))
      .then(() => {
        setPending(false);
        setDone("continued");
        onDone();
      }, fail);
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
      <p className="lead">
        The run stopped before a session of {wait.step}. A run that continues starts {wait.step} with its work again.
      </p>
      <div>
        <div className="rw">
          <span className="mu">Spent</span>{" "}
          <strong>
            {money(wait.cost_usd)} in {count(wait.sessions, "session")}
          </strong>
        </div>
        <div className="rw">
          <span className="mu">Stopped at</span>{" "}
          <strong>
            {wait.step}, in the {wait.loop} loop
          </strong>
        </div>
        <div className="rw">
          <span className="mu">Steps left</span>{" "}
          <strong>
            {wait.steps_total - wait.steps_passed} of {wait.steps_total}
          </strong>
        </div>
      </div>
      <div className="limit">
        <label htmlFor="lim" style={{ fontSize: 15, fontWeight: 700 }}>
          New limit of a run, in dollars
        </label>
        <input id="lim" className="f" inputMode="decimal" value={text} disabled={!limits || pending || done !== undefined} onChange={(event) => setTyped(event.target.value)} aria-describedby="lim-says" />
        <p className="mu" id="lim-says">
          {loaded.state === "loading" && "Loading the limits of the runner settings."}
          {(loaded.state === "failed" || loaded.state === "missing") && `${loaded.message} Repair the runner settings, then raise the limit here.`}
          {limits && (
            <>
              {valid
                ? `Up to ${money(more)} more may be spent on this run.`
                : `The limit must be above what the run spent: more than ${money(Math.max(wait.cost_usd - tasks, 0))}.`}
              {tasks > 0 ? ` The tasks of this run add ${money(tasks)} to it.` : ""} The limit is a runner setting, so it holds for every later run too.
            </>
          )}
        </p>
      </div>
      <div className="act">
        {problem && (
          <p className="problem" role="alert">
            {problem}
          </p>
        )}
        {done === undefined ? (
          <div className="pair rev">
            <button type="button" className="b b2" onClick={leave} disabled={pending}>
              Leave it stopped
            </button>
            <button type="button" className="b b1 main" onClick={go} disabled={pending || (limits ? !valid : !raised)}>
              {same || !limits || !valid ? "Continue the run" : `Raise to ${dollars(value)} and continue`}
            </button>
          </div>
        ) : (
          <div role="status" className="done">
            <div className="said-ok">{done === "left" ? "The run stays stopped. Nothing more is spent." : `The run continues at ${wait.step}.`}</div>
            <div className="pair">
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
