import { useEffect, useRef, useState } from "react";
import type { Approvals, Factory, FactoryStep, Run, Wait } from "../api/types";
import { keyOf, walk } from "../api/types";
import { useApprovals, useDecisions, useFactory, useFile, useFindings, useLiveRun, useWaiting } from "../api/useLive";
import { FactoryMap, type LoopNote, type Mark } from "../map/FactoryMap";
import { Chip } from "../ui/Chip";
import { Link, navigate } from "../ui/Link";
import { Strip } from "../ui/Strip";
import { money } from "../ui/format";
import { phone, useMedia } from "../ui/useMedia";
import { ApprovalPanel, filesOf } from "./ApprovalPanel";
import { EscalationPanel } from "./EscalationPanel";
import { FilesSheet } from "./FilesSheet";
import { FindingsSheet } from "./FindingsSheet";
import { LimitPanel } from "./LimitPanel";
import { Queue, innerOf } from "./Queue";
import { RecordSheet } from "./RecordSheet";
import { useDecide } from "./useDecide";
import { costOf, count, isToday, stoppedOf } from "./words";

interface InboxProps {
  /** The run whose decision is shown. Without one the view shows the list. */
  runId?: string;
  /** The sheet that lies over the view. */
  sheet?: "record" | "files" | "findings";
  /** The file that the sheet of the files shows first. */
  file?: string;
  /** The name of the person of this browser. Empty when nobody is named. */
  person?: string;
  /** The moment the view counts the waits from. A test gives it. */
  at?: Date;
}

/** The time of the browser, read again every half minute. */
function useNow(fixed: Date | undefined): Date {
  const [now, setNow] = useState(() => fixed ?? new Date());
  useEffect(() => {
    if (fixed) {
      return;
    }
    const timer = setInterval(() => setNow(new Date()), 30000);
    return () => clearInterval(timer);
  }, [fixed]);
  return fixed ?? now;
}

/**
 * The inbox: every run that waits for a person, and one decision beside the
 * map. The address names the run and the sheet over it.
 */
export function Inbox({ runId, sheet, file, person = "", at }: InboxProps) {
  const now = useNow(at);
  const [again, setAgain] = useState(0);
  const waits = useWaiting(again);
  const decisions = useDecisions(again);
  const factory = useFactory();
  const [picked, setPicked] = useState("");
  // A run that was decided no longer waits. The view keeps what it knew of
  // it, so that the answer stays on the screen.
  const known = useRef(new Map<string, Wait>());
  const changed = () => setAgain((n) => n + 1);

  if (waits.state === "loading") {
    return <Note title="Loading the inbox" text="The web UI asks the web API which runs wait for a person." />;
  }
  if (waits.state !== "ready") {
    return <Note bad title="The web API did not answer" text={`${waits.message} Start it with \`factory-api --workspace <folder>\`.`} />;
  }
  for (const wait of waits.value) {
    known.current.set(wait.id, wait);
  }

  if (!runId) {
    const log = decisions.state === "ready" ? decisions.value : undefined;
    return (
      <>
        <Queue waits={waits.value} selected={picked} onSelect={setPicked} today={(log?.decisions ?? []).filter((d) => isToday(d.at, now)).slice(0, 3)} inner={factory.state === "ready" ? innerOf(factory.value.steps) : undefined} now={now} />
        {sheet === "record" && log && <RecordSheet log={log} now={now} onClose={() => navigate("/inbox")} />}
      </>
    );
  }

  const wait = known.current.get(runId);
  if (!wait) {
    return (
      <Note title="This run does not wait for a person" text={`Run ${runId} waits for no approval, did not fail its gate after the last attempt, and did not stop at its cost limit. It may have been decided already.`}>
        <Link to="/inbox" className="b b2">
          Back to the inbox
        </Link>
        <Link to={`/runs/${runId}`} className="b b1">
          See the run on the map
        </Link>
      </Note>
    );
  }
  const ids = waits.value.map((w) => w.id);
  const index = ids.indexOf(runId);
  // The neighbours in the list. A run that was decided has left the list:
  // the next one is then the first that still waits.
  const others = ids.filter((id) => id !== runId);
  const next = others.length === 0 ? "" : `/inbox/${index >= 0 ? ids[(index + 1) % ids.length] : others[0]}`;
  const before = others.length === 0 ? "" : `/inbox/${index >= 0 ? ids[(index - 1 + ids.length) % ids.length] : others[others.length - 1]}`;

  return <One key={runId} wait={wait} place={index >= 0 ? `${index + 1} of ${ids.length}` : "decided"} sheet={sheet} file={file} person={person} now={now} before={before} next={next} onChanged={changed} />;
}

interface OneProps {
  wait: Wait;
  /** Where the run stands in the list: 1 of 3. */
  place: string;
  sheet?: "record" | "files" | "findings";
  file?: string;
  person: string;
  now: Date;
  before: string;
  next: string;
  onChanged: () => void;
}

/** One run that waits, on the map, with the panel of its decision. */
function One({ wait, place, sheet, file, person, now, before, next, onChanged }: OneProps) {
  const factory = useFactory();
  const { run } = useLiveRun(wait.id);
  const current = run.state === "ready" ? run.value : undefined;
  const steps = factory.state === "ready" ? walk(factory.value.steps) : [];
  // A decision that the web API refused because a file changed asks for the
  // files again. A run that waits for no approval asks for none.
  const [fresh, setFresh] = useState(0);
  const loaded = useApprovals(wait.kind === "approval" ? wait.id : "", String(fresh));
  // The files stay on the screen after the decision, when the run no longer
  // waits and the web API gives them no more.
  const [kept, setKept] = useState(loaded.state === "ready" ? loaded.value : undefined);
  if (loaded.state === "ready" && loaded.value !== kept) {
    setKept(loaded.value);
  }
  const files = filesOf(kept);
  const changed = files.filter((f) => f.changed_since).length;
  const asked = kept?.checks.find((c) => c.decided && !c.decided.holds)?.decided;
  const why = stoppedOf(wait, changed);
  // A phone held upright has no room for the map: the steps are a strip
  // above the decision, which fills the page.
  const narrow = useMedia(phone);
  const panel = (
    <>
      {wait.kind === "approval" && (
        <Approval wait={wait} approvals={kept} onStale={() => setFresh((n) => n + 1)} fresh={fresh} sheet={sheet} file={file} person={person} now={now} before={before} next={next} onChanged={onChanged} />
      )}
      {wait.kind === "gate" && <Escalation wait={wait} sheet={sheet} now={now} before={before} next={next} onChanged={onChanged} />}
      {wait.kind === "budget" && <LimitPanel wait={wait} now={now} before={before} next={next} onDone={onChanged} />}
    </>
  );
  if (narrow) {
    return (
      <>
        <main className="stage stg">
          <div className="head">
            <div className="eyebrow">
              <Link to="/inbox">‹ Inbox</Link> · {wait.asks_again ? "Asked again" : place}
            </div>
            <h1 className="title">{wait.title || wait.id}</h1>
            <Strip states={wait.states} label={`${wait.steps_passed} of ${wait.steps_total} steps passed. ${why.label} ${why.text}`} />
          </div>
        </main>
        {panel}
      </>
    );
  }

  return (
    <>
      <main className="stage stg">
        <div className="col head">
          <div className="eyebrow">
            <Link to="/inbox">‹ Inbox</Link> · {wait.asks_again ? "Asked again" : place}
          </div>
          <h1 className="title">{wait.title || wait.id}</h1>
          <div className="chips">
            {wait.kind === "approval" && <Chip tone="wait">{wait.asks_again ? `Asks again at ${wait.step}` : `Waits for a person at ${wait.step}`}</Chip>}
            {wait.kind === "gate" && <Chip tone="bad">Failed at {wait.step}</Chip>}
            {wait.kind === "budget" && <Chip tone="bad">Stopped at its cost limit</Chip>}
            {asked && changed > 0 ? (
              <Chip tone="rest">
                {changed} of {count(files.length, "file")} changed since {asked.by === person ? "your approval" : `the approval of ${asked.by}`}
              </Chip>
            ) : (
              <Chip tone={wait.steps_passed > 0 ? "ok" : "rest"}>
                {wait.steps_passed} of {wait.steps_total} steps passed
              </Chip>
            )}
            <Chip tone={wait.kind === "budget" ? "bad" : "rest"}>{costOf(wait)}</Chip>
          </div>
        </div>
        <div className="map-area">
          {factory.state === "ready" && factory.value.valid ? (
            <FactoryMap steps={factory.value.steps} marks={marksOf(steps, current, wait)} notes={notesOf(factory.value, wait)} />
          ) : (
            <p className="what col">{factory.state === "loading" ? "Loading the factory." : "The factory of this workspace cannot be drawn. The decision does not need it."}</p>
          )}
        </div>
        <div className="col now">
          <span>
            <strong>{why.label}</strong>
            {"  "}
            {why.text}
          </span>
          <span className="legend">
            <svg width="10" height="22" viewBox="0 0 10 22" aria-hidden="true">
              <rect x="1" y="0" width="8" height="8" rx="4" fill="var(--ok)" />
              <rect x="1" y="14" width="8" height="8" rx="4" fill="var(--ok)" />
            </svg>
            Gate passed
          </span>
          <span className="legend">
            <span className="legend-box" style={{ background: wait.kind === "approval" ? "var(--warn)" : "var(--bad)" }} />
            {wait.kind === "approval" ? "Gate waits for a person" : wait.kind === "gate" ? "Gate failed" : "Stopped here"}
          </span>
        </div>
      </main>
      {panel}
    </>
  );
}

type PartProps = Omit<OneProps, "place">;

interface ApprovalProps extends PartProps {
  /** What the web API gave last. Undefined until it answers. */
  approvals: Approvals | undefined;
  /** The web API refused a decision because a file changed: ask for the files again. */
  onStale: () => void;
  /** Counts how often the files were asked for again. */
  fresh: number;
}

/** The approval of one run: its panel, and over it the sheet of its files. */
function Approval({ wait, approvals: kept, onStale, fresh, sheet, file, person, now, before, next, onChanged }: ApprovalProps) {
  const deciding = useDecide(kept, onChanged, onStale);
  const [opened, setOpened] = useState<string[]>([]);
  const files = filesOf(kept);
  const selected = file && files.some((f) => f.path === file) ? file : (files[0]?.path ?? "");
  const showing = sheet === "files" && kept !== undefined;
  const shown = useFile(wait.id, showing ? selected : "", String(fresh));
  // The file that the sheet shows counts as opened.
  useEffect(() => {
    if (showing && selected) {
      setOpened((old) => (old.includes(selected) ? old : [...old, selected]));
    }
  }, [showing, selected]);

  return (
    <>
      <ApprovalPanel wait={wait} approvals={kept} deciding={deciding} person={person} now={now} before={before} next={next} />
      {showing && (
        <FilesSheet
          wait={wait}
          approvals={kept}
          deciding={deciding}
          person={person}
          selected={selected}
          opened={opened}
          onOpen={(path) => navigate(`/inbox/${wait.id}/files?path=${encodeURIComponent(path)}`)}
          file={shown}
          next={next}
          onClose={() => navigate(`/inbox/${wait.id}`)}
        />
      )}
    </>
  );
}

/** The failed gate of one run: its panel, and over it the sheet of its findings. */
function Escalation({ wait, sheet, now, before, next, onChanged }: Omit<PartProps, "file" | "person">) {
  const loaded = useFindings(wait.id, "");
  const findings = loaded.state === "ready" ? loaded.value : undefined;
  return (
    <>
      <EscalationPanel wait={wait} findings={findings} now={now} before={before} next={next} onDone={onChanged} />
      {sheet === "findings" && findings && <FindingsSheet wait={wait} findings={findings} onClose={() => navigate(`/inbox/${wait.id}`)} />}
    </>
  );
}

/** What the map says on each step of a run that waits. */
export function marksOf(steps: FactoryStep[], run: Run | undefined, wait: Wait): Record<string, Mark> {
  const marks: Record<string, Mark> = {};
  const here = `${wait.loop}/${wait.step}`;
  steps.forEach((step, i) => {
    const at = run?.steps.find((s) => keyOf(s) === keyOf(step));
    let state = at?.state ?? wait.states[i] ?? "todo";
    // A step whose loop holds the step that failed or stopped did not get
    // through either.
    const holds = wait.kind !== "approval" && walk(step.steps).some((s) => keyOf(s) === here);
    if (holds) {
      state = "failed";
    }
    let label = state === "passed" ? "passed" : state === "skipped" ? "skipped" : state === "works" || state === "loop" ? "at work" : "to do";
    if (state === "awaiting-approval") {
      label = wait.asks_again ? "asks again" : "your turn";
    }
    if (state === "failed") {
      label = wait.kind === "gate" && !holds ? `failed ${at?.attempts ?? wait.attempts} of ${at?.max_attempts ?? wait.max_attempts}` : wait.kind === "gate" ? "failed" : "stopped";
    }
    // A run at its cost limit shows what each step spent.
    if (wait.kind === "budget" && !holds && at && at.cost_usd > 0) {
      label = money(at.cost_usd);
    }
    marks[keyOf(step)] = { state, label };
  });
  return marks;
}

function notesOf(factory: Factory, wait: Wait): Record<string, LoopNote> {
  const notes: Record<string, LoopNote> = {};
  for (const step of walk(factory.steps)) {
    if (step.runs_loop) {
      notes[keyOf(step)] = { title: `${step.runs_loop} loop`, detail: wait.kind === "budget" && step.runs_loop === wait.loop ? `Stopped: ${costOf(wait)}` : undefined };
    }
  }
  return notes;
}

function Note({ title, text, bad, children }: { title: string; text: string; bad?: boolean; children?: React.ReactNode }) {
  return (
    <main className="stage stg">
      <div className={`pn notice${bad ? " notice-bad" : ""}`} role={bad ? "alert" : "status"}>
        <h2>{title}</h2>
        <p>{text}</p>
        {children && (
          <div className="pair" style={{ marginTop: 14 }}>
            {children}
          </div>
        )}
      </div>
    </main>
  );
}
