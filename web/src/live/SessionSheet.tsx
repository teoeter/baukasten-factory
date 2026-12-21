import { useState, type ReactNode } from "react";
import type { Attempt, FactoryStep, Run, Working } from "../api/types";
import { keyOf } from "../api/types";
import { useAttempt, useConsole } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { Sheet } from "../ui/Sheet";
import { money, short, span } from "../ui/format";
import { ConsoleLines } from "./ConsoleLines";
import { callsOf, lineOf, mayOf, partsOf, sessionOf } from "./words";

interface SessionSheetProps {
  run: Run;
  step: FactoryStep;
  /** The number of the attempt whose session the sheet shows. */
  seq: number;
  working: Working;
  onClose: () => void;
  timeZone?: string;
}

type Tab = "console" | "brief" | "task" | "report" | "gate";

const tabs: { tab: Tab; name: string }[] = [
  { tab: "console", name: "Console" },
  { tab: "brief", name: "Brief" },
  { tab: "task", name: "Task" },
  { tab: "report", name: "Report" },
  { tab: "gate", name: "Its gate" },
];

/** The sheet of one agent session: its console, what it was given, what it reported and its gate. */
export function SessionSheet({ run, step, seq, working, onClose, timeZone }: SessionSheetProps) {
  const [tab, setTab] = useState<Tab>("console");
  const attempt = useAttempt(run.id, seq, run.updated_at);
  const console = useConsole(run.id, seq, run.updated_at, working.seq === seq ? working.lines : 0);
  const got = attempt.state === "ready" ? attempt.value : undefined;

  const eyebrow = [
    `${step.loop} loop`,
    got?.task ? `task ${got.task.index} of ${got.task.total}` : "",
    got ? `attempt ${got.attempt} of ${got.max_attempts}` : "",
  ]
    .filter(Boolean)
    .join(" · ");
  const word = got ? sessionOf(got) : undefined;

  return (
    <Sheet
      label={`The agent of ${step.step}`}
      eyebrow={eyebrow}
      title={`The agent of ${step.step}`}
      beside={word && <Chip tone={word.tone}>{word.text}</Chip>}
      onClose={onClose}
    >
      <div className="tabs" role="group" aria-label="What to show">
        {tabs.map((t) => (
          <button key={t.tab} type="button" className={`sg${tab === t.tab ? " sgo" : ""}`} aria-pressed={tab === t.tab} onClick={() => setTab(t.tab)}>
            {t.name}
          </button>
        ))}
      </div>
      {attempt.state === "loading" && <p className="lead">Loading the session.</p>}
      {(attempt.state === "missing" || attempt.state === "failed") && (
        <p className="lead" role="alert">
          {attempt.message}
        </p>
      )}
      {got && (
        <div className="sheet-cols">
          <div className="sheet-main">
            {tab === "console" &&
              (console.state === "ready" && !console.kept ? (
                <Rows lead="The record of this session has no console. The session ran before the factory kept it.">
                  <Row name="Report">{got.report || "The session wrote no report."}</Row>
                </Rows>
              ) : (
                <div className="console tall" role="log" aria-label="Console of the agent">
                  <ConsoleLines
                    lines={console.lines.map(lineOf)}
                    live={got.live && !got.session}
                    empty={console.state === "loading" ? "Loading the console" : got.live ? "No tool call has ended yet" : "The session made no tool call"}
                    timeZone={timeZone}
                  />
                </div>
              ))}
            {tab === "brief" && (
              <Rows lead="What the agent was given before it started. It does not see CLAUDE.md or the skills copied to .claude/.">
                {partsOf(got.brief).map((p) => (
                  <Row key={p.name} name={p.name || "Step"}>
                    {p.text}
                  </Row>
                ))}
              </Rows>
            )}
            {tab === "task" && (
              <Rows lead="The task of this attempt. The engine writes it; no agent marks a task as done.">
                {partsOf(got.prompt).map((p) => (
                  <Row key={p.name} name={p.name || "Task"}>
                    {p.text}
                  </Row>
                ))}
              </Rows>
            )}
            {tab === "report" && (
              <Rows lead={`The report is the last message of the agent.${got.session ? "" : " This session has not ended yet."}`}>
                <Row name="Report">{got.report || "Not written yet"}</Row>
                {got.session?.error && <Row name="Why it failed">{got.session.error}</Row>}
              </Rows>
            )}
            {tab === "gate" && <GateRows attempt={got} step={step} />}
          </div>
          <div className="sheet-side">
            <div className="rows">
              <div className="rw">
                <span className="mu">Cost of its limit</span>
                <strong>{costOf(got)}</strong>
              </div>
              <div className="rw">
                <span className="mu">Time of its limit</span>
                <strong>{timeOf(got)}</strong>
              </div>
              <div className="rw">
                <span className="mu">Turns</span>
                <strong>{got.session ? got.session.turns : "Not known yet"}</strong>
              </div>
              <div className="rw">
                <span className="mu">Model</span>
                <strong>{got.session?.model || got.limits.model || "The default"}</strong>
              </div>
              <div className="rw">
                <span className="mu">Tool calls</span>
                <strong>{callsOf(got)}</strong>
              </div>
            </div>
            <p className="mu small">{mayOf(got.limits)}</p>
            <Link className="b b1 start" to={`/runs/${run.id}/console?step=${keyOf(step)}`}>
              Open in full screen
            </Link>
            {run.status === "running" && (
              <div className="pair">
                <Link className="b b2" to={`/runs/${run.id}/stop`}>
                  Stop after this step
                </Link>
                <Link className="b b-bad" to={`/runs/${run.id}/stop?now=1`}>
                  Stop the run now
                </Link>
              </div>
            )}
          </div>
        </div>
      )}
    </Sheet>
  );
}

function costOf(attempt: Attempt): string {
  const limit = attempt.limits.budget_usd;
  if (!attempt.session) {
    return limit > 0 ? `Not known yet, of ${money(limit)}` : "Not known yet";
  }
  return limit > 0 ? `${money(attempt.session.cost_usd)} of ${money(limit)}` : `${money(attempt.session.cost_usd)}, no limit`;
}

function timeOf(attempt: Attempt): string {
  const limit = attempt.limits.timeout_ms;
  let took = attempt.session?.duration_ms;
  if (took === undefined && attempt.started_at) {
    took = Math.max(0, Date.now() - new Date(attempt.started_at).getTime());
  }
  const spent = took === undefined ? "Not known" : short(took);
  return limit > 0 ? `${spent} of ${span(limit)}` : spent;
}

function Rows({ lead, children }: { lead: string; children: ReactNode }) {
  return (
    <div className="kvs">
      <p className="lead">{lead}</p>
      {children}
    </div>
  );
}

function Row({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="kv">
      <span>{name}</span>
      <span>{children}</span>
    </div>
  );
}

// The gate of the attempt, with what each check found. Before the gate ran,
// the checks that the factory plans for the step.
function GateRows({ attempt, step }: { attempt: Attempt; step: FactoryStep }) {
  if (!attempt.gate) {
    return (
      <Rows lead="The gate runs when the session ends. Validators run first; a failed check sends its findings back to this step.">
        {step.checks.length === 0 && <Row name="Checks">No check is attached</Row>}
        {step.checks.map((c) => (
          <Row key={`${c.package}/${c.check}`} name={`${c.package} / ${c.check}`}>
            {c.type} · {c.on_fail === "warn" ? "warns" : "blocks"}
          </Row>
        ))}
      </Rows>
    );
  }
  const lead =
    attempt.gate.status === "pass"
      ? "The gate passed."
      : attempt.gate.status === "pending"
        ? "The gate waits for a person."
        : "The gate failed. Its findings went back to this step.";
  return (
    <Rows lead={lead}>
      {attempt.gate.checks.length === 0 && <Row name="Checks">No check is attached</Row>}
      {attempt.gate.checks.map((c) => (
        <Row key={`${c.package}/${c.check}`} name={`${c.package} / ${c.check}`}>
          {c.type} · {c.status}
          {c.error && <span className="finding">{c.error}</span>}
          {c.findings.map((f, i) => (
            <span className="finding" key={i}>
              {f.artifact ? `${f.artifact}${f.line > 0 ? `:${f.line}` : ""}: ` : ""}
              {f.message}
            </span>
          ))}
        </Row>
      ))}
    </Rows>
  );
}
