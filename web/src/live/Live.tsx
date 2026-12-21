import { useState } from "react";
import { ApiError, continueRun } from "../api/client";
import type { Factory, FactoryStep, Run, RunSummary } from "../api/types";
import { keyOf, walk } from "../api/types";
import { useConsole, useFactory, useLiveRun } from "../api/useLive";
import { FactoryMap, type LoopNote, type Mark } from "../map/FactoryMap";
import { StepLine } from "../map/StepLine";
import { SetUp } from "../setup/SetUp";
import { Chip } from "../ui/Chip";
import { navigate } from "../ui/Link";
import { long, money } from "../ui/format";
import { phone, useMedia } from "../ui/useMedia";
import { EventLine } from "./EventLine";
import { RunSwitch } from "./RunSwitch";
import { SessionSheet } from "./SessionSheet";
import { StartSheet } from "./StartSheet";
import { StepPanel } from "./StepPanel";
import { StepSheet } from "./StepSheet";
import { StopSheet } from "./StopSheet";
import { labelOf, nowOf, statusOf, stepThatMatters } from "./words";

/** A sheet that lies over the map. The address of the web UI names it. */
export type LiveSheet = { kind: "start" } | { kind: "session"; seq: number } | { kind: "stop"; now: boolean };

interface LiveProps {
  /** The id of a run, or "latest" for the newest. */
  runId: string;
  sheet?: LiveSheet;
  /** The name of the person of this browser. Empty when nobody is named. */
  person?: string;
  /** The runs at work of the workspace: the row above the map moves between them. */
  atWork?: RunSummary[];
}

// One empty list for every view without runs at work, so that the row sees no new list on each render.
const noRuns: RunSummary[] = [];

/**
 * The live view: the factory as one map with a run on it, the panel of one
 * step beside it, and over it the sheet that the address names.
 */
export function Live({ runId, sheet, person = "", atWork = noRuns }: LiveProps) {
  // A set up changes the factory: it is asked for again.
  const [again, setAgain] = useState(0);
  const factory = useFactory(again);
  const { run, working } = useLiveRun(runId);
  const [problem, setProblem] = useState("");
  // The console of the step in the panel. The hook is asked before the
  // factory is known, so it gets the step by its name.
  const [shown, setShown] = useState({ run: "", seq: 0, stamp: "" });
  const console = useConsole(shown.run, shown.seq, shown.stamp, working.seq === shown.seq ? working.lines : 0);
  // The step that the person picked, by run. Before a pick the view shows
  // the step that matters now.
  const [picked, setPicked] = useState<{ run: string; key: string } | undefined>();
  // A phone held upright has no room for the map: it shows the steps as one
  // line, and the step as a sheet at the bottom.
  const narrow = useMedia(phone);

  if (factory.state === "loading") {
    return <Note title="Loading the factory" text="The web UI asks the web API for the factory of the workspace." />;
  }
  if (factory.state !== "ready") {
    return (
      <Note
        bad
        title="The web API did not answer"
        text={`${factory.message} Start it with \`factory-api --workspace <folder>\`.`}
      />
    );
  }
  if (!factory.value.valid) {
    // A workspace without a factory is asked to be set up (UC-0710).
    return (
      <main className="stage stg">
        <SetUp errors={factory.value.errors} person={person} onDone={() => setAgain((n) => n + 1)} />
      </main>
    );
  }

  const steps = walk(factory.value.steps);
  const current = run.state === "ready" ? run.value : undefined;
  const picks = picked && picked.run === (current?.id ?? "") ? picked.key : undefined;
  const selected = steps.find((s) => keyOf(s) === picks) ?? stepThatMatters(steps, current);
  const move = (by: number) => {
    const i = steps.indexOf(selected);
    setPicked({ run: current?.id ?? "", key: keyOf(steps[(i + by + steps.length) % steps.length]) });
  };
  const at = current?.steps.find((s) => keyOf(s) === keyOf(selected));
  const want = { run: current?.id ?? "", seq: at?.last_attempt ?? 0, stamp: current?.updated_at ?? "" };
  if (want.run !== shown.run || want.seq !== shown.seq || want.stamp !== shown.stamp) {
    setShown(want);
  }
  // Back to the map, at the address of the run that the map shows.
  const back = () => navigate(runId === "latest" ? "/" : `/runs/${runId}`);
  const resumable = current && (current.status === "stopped" || current.status === "failed");
  const resume = () => {
    setProblem("");
    continueRun(current?.id ?? "").catch((error: unknown) => {
      setProblem(error instanceof ApiError ? error.message : `The web API did not answer: ${String(error)}`);
    });
  };
  // The step whose newest session the sheet shows. A sheet of an older
  // session opens with the step of the panel.
  const sessionStep = sheet?.kind === "session" ? steps.find((s) => current?.steps.some((r) => keyOf(r) === keyOf(s) && r.last_attempt === sheet.seq)) : undefined;

  const sheets = (
    <>
      {sheet?.kind === "start" && <StartSheet factory={factory.value} person={person} onClose={back} onStarted={() => navigate("/")} />}
      {sheet?.kind === "stop" && current && <StopSheet run={current} steps={steps} now={sheet.now} person={person} onClose={back} />}
      {sheet?.kind === "session" && current && (
        <SessionSheet run={current} step={sessionStep ?? selected} seq={sheet.seq} working={working} onClose={back} />
      )}
    </>
  );

  if (narrow) {
    return (
      <>
        <main className="stage stg">
          <RunSwitch runs={atWork} current={current?.id ?? ""} />
          <div className="head">
            {current ? (
              <>
                <div className="eyebrow">
                  {current.status === "running" ? "Live run" : runId === "latest" ? "Newest run" : "Run"} · {current.limit_usd > 0 ? `${money(current.cost_usd)} of ${money(current.limit_usd)}` : money(current.cost_usd)}
                </div>
                <h1 className="title">{current.title || current.id}</h1>
              </>
            ) : (
              <NoRun factory={factory.value} loading={run.state === "loading"} wanted={runId} message={run.state === "missing" || run.state === "failed" ? run.message : ""} />
            )}
          </div>
          <StepLine
            steps={factory.value.steps}
            marks={marksOf(steps, current)}
            notes={notesOf(factory.value.steps, current)}
            selected={keyOf(selected)}
            onSelect={(key) => setPicked({ run: current?.id ?? "", key })}
          />
        </main>
        <StepSheet key={keyOf(selected)} step={selected} at={at} run={current} onContinue={resumable ? resume : undefined} problem={problem} />
        {sheets}
      </>
    );
  }

  return (
    <>
      <main className="stage stg">
        <RunSwitch runs={atWork} current={current?.id ?? ""} />
        <div className="col head">
          {current ? (
            <RunHead run={current} latest={runId === "latest"} />
          ) : (
            <NoRun factory={factory.value} loading={run.state === "loading"} wanted={runId} message={run.state === "missing" || run.state === "failed" ? run.message : ""} />
          )}
        </div>
        <div className="map-area">
          <FactoryMap
            steps={factory.value.steps}
            marks={marksOf(steps, current)}
            notes={notesOf(factory.value.steps, current)}
            selected={keyOf(selected)}
            onSelect={(key) => setPicked({ run: current?.id ?? "", key })}
          />
        </div>
        {current && (
          <div className="col now">
            <span>
              <strong>Now</strong>
              {"  "}
              {nowOf(current, steps)}
            </span>
            <Legend />
          </div>
        )}
        {current && <EventLine events={current.events} />}
      </main>
      <StepPanel
        key={keyOf(selected)}
        step={selected}
        at={at}
        above={walk(factory.value.steps).find((s) => s.steps.includes(selected))}
        run={current}
        console={want.seq > 0 ? console : undefined}
        onContinue={resumable ? resume : undefined}
        problem={problem}
        onBefore={() => move(-1)}
        onNext={() => move(1)}
      />
      {sheets}
    </>
  );
}

function marksOf(steps: FactoryStep[], run: Run | undefined): Record<string, Mark> {
  const marks: Record<string, Mark> = {};
  for (const step of steps) {
    const state = run?.steps.find((s) => keyOf(s) === keyOf(step))?.state ?? "todo";
    marks[keyOf(step)] = { state, label: labelOf(state, step, run) };
  }
  return marks;
}

function notesOf(steps: FactoryStep[], run: Run | undefined): Record<string, LoopNote> {
  const notes: Record<string, LoopNote> = {};
  for (const step of steps) {
    if (!step.runs_loop) {
      continue;
    }
    const task = run?.task?.step === keyOf(step) ? run.task : undefined;
    notes[keyOf(step)] = {
      title: `${step.runs_loop} loop`,
      detail: task ? `Task ${task.index} of ${task.total} · ${task.title}` : undefined,
      short: task ? `Task ${task.index} of ${task.total}` : undefined,
    };
  }
  return notes;
}

function RunHead({ run, latest }: { run: Run; latest: boolean }) {
  const status = statusOf(run);
  const kind = run.status === "running" ? "Live run" : latest ? "Newest run" : "Run";
  return (
    <>
      <div className="eyebrow">{kind}</div>
      <h1 className="title">{run.title || run.id}</h1>
      <div className="chips">
        <Chip tone={status.tone}>{status.text}</Chip>
        <Chip tone={run.steps_passed === run.steps_total ? "ok" : run.steps_passed > 0 ? "ok" : "rest"}>
          {run.steps_passed} of {run.steps_total} steps passed
        </Chip>
        <Chip tone="rest">{run.limit_usd > 0 ? `${money(run.cost_usd)} of ${money(run.limit_usd)}` : money(run.cost_usd)}</Chip>
        <Chip tone="rest">{long(run.duration_ms)}</Chip>
      </div>
    </>
  );
}

function NoRun({ factory, loading, wanted, message }: { factory: Factory; loading: boolean; wanted: string; message: string }) {
  return (
    <>
      <div className="eyebrow">Factory {factory.name}</div>
      <h1 className="title">{loading ? "Loading the run" : wanted === "latest" ? "No run yet" : "No such run"}</h1>
      {!loading && <p className="what">{message}</p>}
    </>
  );
}

function Legend() {
  return (
    <>
      <span className="legend">
        <svg width="10" height="22" viewBox="0 0 10 22" aria-hidden="true">
          <rect x="1" y="0" width="8" height="8" rx="4" fill="var(--ok)" />
          <rect x="1" y="14" width="8" height="8" rx="4" fill="var(--ok)" />
        </svg>
        Gate passed
      </span>
      <span className="legend">
        <svg width="10" height="22" viewBox="0 0 10 22" aria-hidden="true">
          <rect x="1" y="0" width="8" height="22" rx="4" fill="var(--dis)" />
        </svg>
        Gate not reached
      </span>
      <span className="legend">
        <span className="legend-change" />
        The change, moving
      </span>
    </>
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
