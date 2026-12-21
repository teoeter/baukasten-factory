import { useState } from "react";
import type { FactoryStep, Run } from "../api/types";
import { keyOf, walk } from "../api/types";
import { useCosts, useFactory, useLimits, useLiveRun, useNotificationRules } from "../api/useLive";
import { FactoryMap, type LoopNote, type Mark } from "../map/FactoryMap";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { count } from "../ui/format";
import { AllRuns } from "./AllRuns";
import { BudgetForm } from "./BudgetForm";
import { barsOf, dearestOf, headOf, labelOf, loopOf, sessionsOf, shareOf } from "./words";

interface CostsProps {
  /** The id of the run on the map. Without one it is the newest run. */
  runId?: string;
}

/**
 * The costs: one run on the map with what the agent sessions of each step
 * cost, and beside it what all runs spent and the three cost limits.
 */
export function Costs({ runId }: CostsProps) {
  // Saved limits change the limit of every run: everything is asked again.
  const [again, setAgain] = useState(0);
  const costs = useCosts(again);
  const limits = useLimits(again);
  const rules = useNotificationRules(again);
  const shown = runId ?? (costs.state === "ready" ? (costs.value.runs[0]?.id ?? "") : "");

  return (
    <>
      <RunCosts key={`${runId ?? "latest"} ${again}`} runId={runId} />
      <aside className="side" aria-label="All runs and the budget">
        {costs.state === "loading" && <p className="lead">Loading what the runs spent.</p>}
        {(costs.state === "failed" || costs.state === "missing") && (
          <p className="problem" role="alert">
            {costs.message}
          </p>
        )}
        {costs.state === "ready" && <AllRuns costs={costs.value} shown={shown} />}
        {limits.state === "ready" && (
          <BudgetForm
            limits={limits.value}
            warnAt={rules.state === "ready" ? rules.value.warn_at_percent : undefined}
            onSaved={() => setAgain((n) => n + 1)}
          />
        )}
        {(limits.state === "failed" || limits.state === "missing") && (
          <div className="budget">
            <div className="h3">Budget</div>
            <p className="problem" role="alert">
              {limits.message}
            </p>
          </div>
        )}
      </aside>
    </>
  );
}

/** One run on the map, with the cost of each step. */
function RunCosts({ runId }: { runId?: string }) {
  const factory = useFactory();
  const { run } = useLiveRun(runId ?? "latest");

  if (factory.state === "loading" || run.state === "loading") {
    return <Note title="Loading the costs" text="The web UI asks the web API for the factory and the run." />;
  }
  if (factory.state !== "ready") {
    return <Note bad title="The web API did not answer" text={`${factory.message} Start it with \`factory-api --workspace <folder>\`.`} />;
  }
  if (run.state === "missing") {
    return (
      <Note
        title={runId ? "No such run" : "No run was recorded yet"}
        text={runId ? `The workspace has no run ${runId}.` : "The costs of a run show here as soon as one starts. The budget beside this can be set before."}
      />
    );
  }
  if (run.state !== "ready") {
    return <Note bad title="The web API did not answer" text={run.message} />;
  }
  return <OnMap run={run.value} steps={factory.value.valid ? factory.value.steps : undefined} chosen={runId !== undefined} />;
}

/** steps is undefined when the factory of the workspace is not valid. chosen says the address names the run. */
function OnMap({ run, steps, chosen }: { run: Run; steps: FactoryStep[] | undefined; chosen: boolean }) {
  const share = shareOf(run);
  const sessions = sessionsOf(run);
  const marks: Record<string, Mark> = {};
  const notes: Record<string, LoopNote> = {};
  for (const step of steps ? walk(steps) : []) {
    const at = run.steps.find((s) => keyOf(s) === keyOf(step));
    marks[keyOf(step)] = { state: at?.state ?? "todo", label: labelOf(step, run) };
    if (step.runs_loop) {
      notes[keyOf(step)] = { title: `${step.runs_loop} loop`, detail: loopOf(step, run) };
    }
  }
  const dearest = steps ? dearestOf(steps, run) : "";

  return (
    <main className="stage stg">
      <div className="col head">
        <div className="eyebrow">{chosen ? <Link to="/costs">‹ Costs</Link> : "Costs"} · this run</div>
        <h1 className="title">{headOf(run)}</h1>
        <div className="chips">
          <Chip tone="rest">
            <Link to={`/runs/${run.id}`}>{run.title || run.id}</Link>
          </Chip>{" "}
          {share && (
            <>
              <Chip tone={run.limit_usd > 0 && run.cost_usd >= run.limit_usd ? "bad" : "ok"}>{share}</Chip>{" "}
            </>
          )}
          <Chip tone="rest">{count(sessions, "agent session")}</Chip>
        </div>
      </div>
      <div className="map-area">
        {steps ? (
          <FactoryMap steps={steps} marks={marks} notes={notes} bars={barsOf(run)} />
        ) : (
          <p className="what col">The factory of this workspace is not valid, so the map cannot be drawn. The costs of the runs are beside this.</p>
        )}
      </div>
      <div className="col now">
        <span>
          {dearest && (
            <>
              <strong>Dearest step</strong>
              {"  "}
              {dearest}{" "}
            </>
          )}
          The calls of the judges are not in these numbers.
        </span>
        <span className="legend">
          <span className="legend-box" style={{ background: "var(--pri)" }} />
          Share of the cost of the run
        </span>
      </div>
    </main>
  );
}

function Note({ title, text, bad }: { title: string; text: string; bad?: boolean }) {
  return (
    <main className="stage stg">
      <div className={`pn notice${bad ? " notice-bad" : ""}`} role={bad ? "alert" : "status"}>
        <h2>{title}</h2>
        <p>{text}</p>
      </div>
    </main>
  );
}
