import { useEffect, useRef, useState, type ReactNode } from "react";
import { ApiError, promptSession, runCommand } from "../api/client";
import type { FactoryCommand, FactoryStep, Run } from "../api/types";
import { keyOf, walk } from "../api/types";
import { useConsole, useFactory, useLiveRun } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { money, short } from "../ui/format";
import { ConsoleLines } from "./ConsoleLines";
import { lineOf, stateOf, stepThatMatters, type LineGroup, type ShownLine } from "./words";

interface FullConsoleProps {
  /** The id of a run, or "latest" for the newest. */
  runId: string;
  /** The step whose console shows first, as loop/step. Empty means the step that matters now. */
  step: string;
  /** The name of the person, before a command that the person runs. */
  person: string;
  dark: boolean;
  onToggleTheme: () => void;
  timeZone?: string;
}

type Filter = "all" | LineGroup;

const filters: { filter: Filter; name: string }[] = [
  { filter: "all", name: "All" },
  { filter: "files", name: "Files" },
  { filter: "shell", name: "Shell" },
  { filter: "yours", name: "Yours" },
];

const commands: FactoryCommand[] = ["status", "findings", "gate", "stop", "resume"];

// What a person often asks an agent that works.
const prompts = ["Explain what you did so far", "What is left to do?", "Why did you do the last step?"];

/** The console of one step in full screen: every line with its output, filters, and the factory commands. */
export function FullConsole({ runId, step, person, dark, onToggleTheme, timeZone }: FullConsoleProps) {
  const factory = useFactory();
  const { run, working } = useLiveRun(runId);
  const [picked, setPicked] = useState(step);
  const [filter, setFilter] = useState<Filter>("all");
  const [find, setFind] = useState("");
  const [open, setOpen] = useState("");
  const [follow, setFollow] = useState(true);
  const [typed, setTyped] = useState("");
  const [busy, setBusy] = useState(false);
  // What the person types into: a prompt for the agent, or a factory command. Empty until the person chose.
  const [chosen, setChosen] = useState<"" | "prompt" | "command">("");
  // What became of the last prompt: sent, or why it was refused.
  const [sent, setSent] = useState<{ step: string; text: string; bad: boolean } | undefined>(undefined);
  // What the person asked the factory and what it answered, by step.
  const [said, setSaid] = useState<{ step: string; line: ShownLine }[]>([]);
  const [copied, setCopied] = useState(false);
  const log = useRef<HTMLDivElement>(null);

  const steps = factory.state === "ready" ? walk(factory.value.steps) : [];
  const current = run.state === "ready" ? run.value : undefined;
  const selected = steps.find((s) => keyOf(s) === picked) ?? (steps.length > 0 ? stepThatMatters(steps, current) : undefined);
  const key = selected ? keyOf(selected) : "";
  const at = current?.steps.find((s) => keyOf(s) === key);
  const seq = at?.last_attempt ?? 0;
  const console = useConsole(current?.id ?? "", seq, current?.updated_at ?? "", working.seq === seq ? working.lines : 0);

  // A prompt of the person who reads is theirs, as the commands they ran are.
  const recorded = console.lines.map(lineOf).map((l): ShownLine => (l.by && l.by === person ? { ...l, kind: "You", group: "yours" } : l));
  const all: ShownLine[] = [...recorded, ...said.filter((s) => s.step === key).map((s) => s.line)];
  const count = (f: Filter) => all.filter((l) => f === "all" || l.group === f).length;
  const needle = find.trim().toLowerCase();
  const shown = all.filter((l) => (filter === "all" || l.group === filter) && (!needle || `${l.kind} ${l.text}`.toLowerCase().includes(needle)));
  const live = console.live && current?.status === "running";

  const lines = shown.length;
  useEffect(() => {
    if (follow && log.current) {
      log.current.scrollTop = log.current.scrollHeight;
    }
  }, [follow, lines, key]);

  if (factory.state === "loading" || run.state === "loading") {
    return <Whole>Loading the console.</Whole>;
  }
  if (factory.state !== "ready" || !selected) {
    return <Whole bad>{factory.state === "ready" ? "The factory of this workspace has no step." : factory.message}</Whole>;
  }
  if (!current) {
    return <Whole bad>{run.state === "ready" ? "" : run.message}</Whole>;
  }

  const send = (command: string) => {
    const word = command.trim().replace(/^factory\s+/, "") as FactoryCommand;
    if (!word || busy) {
      return;
    }
    const now = new Date().toISOString();
    const add = (kind: string, text: string, output = "") =>
      setSaid((old) => [...old, { step: key, line: { key: `said-${old.length}`, at: now, kind, text, output, group: "yours" } }]);
    add("You", `factory ${word}`);
    setTyped("");
    setBusy(true);
    runCommand(current.id, word, word === "gate" ? key : undefined).then(
      (output) => {
        setBusy(false);
        const [first, ...rest] = output.split("\n");
        add("Factory", rest.length > 0 ? `${first} …` : first, rest.length > 0 ? output : "");
      },
      (error: unknown) => {
        setBusy(false);
        add("Factory", error instanceof ApiError ? error.message : `The web API did not answer: ${String(error)}`);
      },
    );
  };
  const ask = (text: string) => {
    const prompt = text.trim();
    if (!prompt || busy) {
      return;
    }
    setBusy(true);
    promptSession(current.id, seq, prompt).then(
      () => {
        setBusy(false);
        setTyped("");
        setSent({ step: key, text: "Sent. The agent gets it after the tool call that runs, and the console shows it then.", bad: false });
      },
      (error: unknown) => {
        setBusy(false);
        setSent({ step: key, text: error instanceof ApiError ? error.message : `The web API did not answer: ${String(error)}`, bad: true });
      },
    );
  };
  const copy = () => {
    const text = shown.map((l) => [l.at, l.kind, l.text].filter(Boolean).join("  ") + (l.output ? `\n${l.output}` : "")).join("\n");
    void navigator.clipboard?.writeText(text).then(() => setCopied(true));
  };

  const state = stateOf(at?.state ?? "todo", selected);
  const empty = !selected.agent && seq === 0 ? "No agent at this step" : seq === 0 ? "Not started" : console.kept ? (live ? "No tool call has ended yet" : "The session made no tool call") : "The record of this session has no console";
  const offered = commands.filter((c) => (c === "stop" ? current.status === "running" : c === "resume" ? current.status === "stopped" || current.status === "failed" : true));
  // Only a session whose agent works takes a prompt.
  const takes = console.prompts && current.status === "running";
  const mode = chosen === "prompt" && takes ? "prompt" : chosen === "command" || !takes ? "command" : "prompt";
  const choose = (next: "prompt" | "command") => {
    setChosen(next);
    setTyped("");
  };
  const told = sent && sent.step === key ? sent : undefined;

  return (
    <div className="full">
      <header className="header">
        <Link className="b b2" to={runId === "latest" ? "/" : `/runs/${current.id}`}>
          ‹ Back to the map
        </Link>
        <div className="full-title">
          <h1>Console of {selected.step}</h1>
          <Chip tone={state.tone}>{state.text}</Chip>
          <span className="mu">{factsOf(selected, at)}</span>
        </div>
        {current.status === "running" && (
          <>
            <Link className="b b2" to={`/runs/${current.id}/stop`}>
              Stop after this step
            </Link>
            <Link className="b b-bad" to={`/runs/${current.id}/stop?now=1`}>
              Stop the run now
            </Link>
          </>
        )}
        <button type="button" className="b b2" style={{ padding: "0 14px" }} onClick={onToggleTheme} aria-pressed={dark} aria-label="Switch between the light and the dark theme">
          {dark ? "Light" : "Dark"}
        </button>
      </header>
      <div className="bx full-steps">
        <div role="group" aria-label="Choose the step whose console you see">
          <StepRow steps={factory.value.steps} run={current} selected={key} onPick={(k) => { setPicked(k); setOpen(""); }} />
        </div>
      </div>
      <div className="full-tools">
        <div className="tabs" role="group" aria-label="Which lines to show">
          {filters.map((f) => (
            <button key={f.filter} type="button" className={`sg${filter === f.filter ? " sgo" : ""}`} aria-pressed={filter === f.filter} onClick={() => { setFilter(f.filter); setOpen(""); }}>
              {f.name} <span className="n">{count(f.filter)}</span>
            </button>
          ))}
        </div>
        <label htmlFor="find" className="sr">
          Find in the console
        </label>
        <input id="find" className="f find-in" type="search" value={find} onChange={(e) => setFind(e.target.value)} placeholder="Find in the console" />
        <label className="follow">
          <input type="checkbox" checked={follow} onChange={(e) => setFollow(e.target.checked)} />
          Follow the newest line
        </label>
        <button type="button" className="b b2" onClick={copy}>
          {copied ? "Copied" : "Copy all"}
        </button>
      </div>
      <div ref={log} className="full-log" role="log" aria-label="Console of the agent">
        <ConsoleLines lines={shown} live={live} empty={all.length === 0 ? empty : "No line matches"} open={open} onToggle={(k) => setOpen(open === k ? "" : k)} timeZone={timeZone} />
      </div>
      <div className="full-foot">
        <div className="tabs">
          <div className="tabs" role="group" aria-label="What you type">
            <button
              type="button"
              className={`sg${mode === "prompt" ? " sgo" : ""}`}
              aria-pressed={mode === "prompt"}
              disabled={!takes}
              title={takes ? undefined : "No agent works at this step now. Only a session that runs takes a prompt."}
              onClick={() => choose("prompt")}
            >
              Prompt the agent
            </button>
            <button type="button" className={`sg${mode === "command" ? " sgo" : ""}`} aria-pressed={mode === "command"} onClick={() => choose("command")}>
              Factory command
            </button>
          </div>
          {mode === "prompt"
            ? prompts.map((p) => (
                <button key={p} type="button" className="sg hint" onClick={() => setTyped(p)}>
                  {p}
                </button>
              ))
            : offered.map((c) => (
                <button key={c} type="button" className="sg hint" onClick={() => setTyped(c)}>
                  {c}
                </button>
              ))}
        </div>
        {mode === "prompt" ? (
          <>
            <form
              className="bar"
              onSubmit={(e) => {
                e.preventDefault();
                ask(typed);
              }}
            >
              <span aria-hidden="true">{person || "you"} ›</span>
              <label htmlFor="prompt" className="sr">
                Prompt the agent of {selected.step}
              </label>
              <input id="prompt" type="text" value={typed} maxLength={4000} onChange={(e) => setTyped(e.target.value)} placeholder={`Prompt the agent of ${selected.step}`} autoComplete="off" />
              <button type="submit" className="b b1" disabled={busy || typed.trim() === ""}>
                Send to the agent
              </button>
            </form>
            {told && (
              <p className={told.bad ? "small bad-text" : "mu small"} role={told.bad ? "alert" : "status"}>
                {told.text}
              </p>
            )}
            <p className="mu small">
              Your prompt goes into the session of the agent and is kept in the record of the run{person ? " under your name" : ""}. It counts against the limit of the step, the step keeps its protected files, and its gate still decides.
            </p>
          </>
        ) : (
          <>
            <form
              className="bar"
              onSubmit={(e) => {
                e.preventDefault();
                send(typed);
              }}
            >
              <span aria-hidden="true">factory ›</span>
              <label htmlFor="command" className="sr">
                A factory command
              </label>
              <input id="command" type="text" value={typed} onChange={(e) => setTyped(e.target.value)} placeholder={offered.join(", ")} autoComplete="off" />
              <button type="submit" className="b b1" disabled={busy || typed.trim() === ""}>
                Run
              </button>
            </form>
            {told && (
              <p className={told.bad ? "small bad-text" : "mu small"} role={told.bad ? "alert" : "status"}>
                {told.text}
              </p>
            )}
            <p className="mu small">
              Runs a command of the factory on this run{person ? `, as ${person}` : ""}. Click a line above to see its output.
            </p>
          </>
        )}
      </div>
    </div>
  );
}

function factsOf(step: FactoryStep, at: Run["steps"][number] | undefined): string {
  const attempt = step.agent ? `attempt ${at?.attempts ?? 0} of ${step.max_attempts}` : "no agent";
  const loop = step.loop.charAt(0).toUpperCase() + step.loop.slice(1);
  return `${loop} loop · ${attempt} · ${money(at?.cost_usd ?? 0)} · ${short(at?.duration_ms ?? 0)}`;
}

// The steps as small buttons, in the order of the factory. The steps of a
// loop stand in a group after the step that runs it.
function StepRow({ steps, run, selected, onPick }: { steps: FactoryStep[]; run: Run; selected: string; onPick: (key: string) => void }) {
  return (
    <>
      {steps.map((step, i) => {
        const key = keyOf(step);
        const state = run.steps.find((s) => keyOf(s) === key)?.state ?? "todo";
        const tone = state === "passed" ? "s-p" : state === "works" || state === "loop" ? "s-r" : state === "failed" ? "s-f" : state === "awaiting-approval" ? "s-w" : "s-o";
        return (
          <span className="step-group" key={key}>
            <button type="button" className={`mb ${tone}${selected === key ? " sel" : ""}`} aria-pressed={selected === key} onClick={() => onPick(key)}>
              {state !== "todo" && state !== "skipped" && <span className={`dot ${state === "passed" ? "dot-ok" : "dot-on"}`} />}
              {step.step}
            </button>
            {step.steps.length > 0 && (
              <span className="loop-group">
                <span className="mu">LOOP</span>
                <StepRow steps={step.steps} run={run} selected={selected} onPick={onPick} />
              </span>
            )}
            {i < steps.length - 1 && <span aria-hidden="true" className={state === "passed" ? "gate-ok" : "gate-no"} />}
          </span>
        );
      })}
    </>
  );
}

function Whole({ children, bad }: { children: ReactNode; bad?: boolean }) {
  return (
    <div className="full">
      <header className="header">
        <Link className="b b2" to="/">
          ‹ Back to the map
        </Link>
      </header>
      <div className={`pn notice${bad ? " notice-bad" : ""}`} role={bad ? "alert" : "status"} style={{ margin: 24 }}>
        <p>{children}</p>
      </div>
    </div>
  );
}
