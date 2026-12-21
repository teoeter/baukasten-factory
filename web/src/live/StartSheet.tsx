import { useEffect, useState } from "react";
import { ApiError, checkIntent, draftIntent, interviewIntent, reviewIntent, startRun } from "../api/client";
import type { Factory, Intent, IntentCheck, IntentReview, InterviewTurn, Workspace } from "../api/types";
import { keyOf, walk } from "../api/types";
import { useWorkspace } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { Sheet } from "../ui/Sheet";
import { money } from "../ui/format";

interface StartSheetProps {
  factory: Factory;
  /** The name of the person: the author of the intent. */
  person: string;
  onClose: () => void;
  /** Called with the id of the run when it started. */
  onStarted: (id: string) => void;
}

type Way = "intent" | "ticket" | "interview" | "sentence";

const ways: { way: Way; name: string }[] = [
  { way: "intent", name: "Write an intent" },
  { way: "ticket", name: "From a ticket" },
  { way: "interview", name: "Ask me questions" },
  { way: "sentence", name: "Just a sentence" },
];

// How long the web UI waits after the last key before it asks for the check.
const checkAfter = 400;

function said(error: unknown): string {
  if (error instanceof ApiError) {
    return [error.message, ...error.errors].join(" ");
  }
  return `The web API did not answer: ${error instanceof Error ? error.message : String(error)}`;
}

/** The sheet to start a run: say what the factory builds, in one of four ways, and start. */
export function StartSheet({ factory, person, onClose, onStarted }: StartSheetProps) {
  const workspace = useWorkspace();
  const [way, setWay] = useState<Way>("intent");
  const [title, setTitle] = useState("");
  const [texts, setTexts] = useState<Record<string, string>>({});
  const [check, setCheck] = useState<IntentCheck | undefined>();
  const [review, setReview] = useState<IntentReview | undefined>();
  const [sentence, setSentence] = useState("");
  const [ticket, setTicket] = useState("");
  const [turns, setTurns] = useState<InterviewTurn[]>([]);
  const [question, setQuestion] = useState("");
  const [answer, setAnswer] = useState("");
  const [from, setFrom] = useState("");
  const [until, setUntil] = useState("");
  // A new run gets a folder of its own unless the person says otherwise (UC-0709).
  const [own, setOwn] = useState(true);
  const [busy, setBusy] = useState("");
  const [problem, setProblem] = useState("");

  const ws = workspace.state === "ready" ? workspace.value : undefined;
  const sections = ws?.sections ?? [];
  const names = sections.map((s) => s.name).join("|");
  const intent: Intent = { title, author: person, sections: sections.map((s) => ({ name: s.name, text: texts[s.name] ?? "" })) };
  const written = JSON.stringify(intent);

  // The rules are checked while the person writes. They cost nothing.
  useEffect(() => {
    if (!names || way !== "intent") {
      return;
    }
    let alive = true;
    const timer = setTimeout(() => {
      checkIntent(JSON.parse(written) as Intent).then(
        (got) => alive && setCheck(got),
        () => alive && setCheck(undefined),
      );
    }, checkAfter);
    return () => {
      alive = false;
      clearTimeout(timer);
    };
  }, [written, names, way]);

  const take = (got: Intent) => {
    setTitle(got.title);
    setTexts(Object.fromEntries(got.sections.map((s) => [s.name, s.text])));
    setReview(undefined);
    setWay("intent");
  };
  const act = (what: string, work: () => Promise<void>) => {
    setBusy(what);
    setProblem("");
    work().then(
      () => setBusy(""),
      (error: unknown) => {
        setBusy("");
        setProblem(said(error));
      },
    );
  };

  const narrow = { ...(from ? { from } : {}), ...(until ? { until } : {}), ...(own ? { run_workspace: true } : {}) };
  const start = () =>
    act("start", async () => {
      if (way === "sentence") {
        onStarted(await startRun({ request: sentence, ...narrow }));
        return;
      }
      // One request saves the intent and starts the run. A start that is refused saves nothing.
      onStarted(await startRun({ new_intent: intent, ...narrow }));
    });
  const draft = () => act("draft", async () => take((await draftIntent(ticket)).intent));
  const ask = (finish: boolean) =>
    act(finish ? "finish" : "ask", async () => {
      const asked = [...turns, { question: question || ws?.opening || "", answer }];
      const reply = await interviewIntent(asked, finish);
      if (reply.intent) {
        take(reply.intent);
        return;
      }
      setTurns(asked);
      setQuestion(reply.question);
      setAnswer(reply.suggestion);
    });

  // A run workspace starts from the last commit, so the changes of the
  // workspace that are not committed do not hold its run back.
  const dirty = ws ? ws.changed.length > 0 && !own : false;
  const ready = way === "sentence" ? sentence.trim() !== "" : way === "intent" && check?.pass === true;
  const entry = factory.steps;
  const asks = walk(factory.steps).find((s) => s.checks.some((c) => c.type === "approval"));
  const approval = asks?.checks.find((c) => c.type === "approval");

  return (
    <Sheet label="Start a run" eyebrow="New run" title="Say what the factory builds" onClose={onClose}>
      <div className="tabs" role="group" aria-label="How you say it">
        {ways.map((w) => (
          <button key={w.way} type="button" className={`sg${way === w.way ? " sgo" : ""}`} aria-pressed={way === w.way} onClick={() => setWay(w.way)}>
            {w.name}
          </button>
        ))}
      </div>
      {workspace.state === "loading" && <p className="lead">Loading the workspace.</p>}
      {(workspace.state === "failed" || workspace.state === "missing") && (
        <p className="lead" role="alert">
          {workspace.message}
        </p>
      )}
      {ws && (
        <div className="sheet-cols">
          <div className="sheet-main fields">
            {way === "intent" && (
              <>
                <Field id="intent-title" label="Title" finding={findingOf(check, "")} written={title.trim() !== ""}>
                  <input id="intent-title" className="f strong" type="text" value={title} onChange={(e) => setTitle(e.target.value)} />
                </Field>
                {sections.map((s, i) => (
                  <Field key={s.name} id={`intent-${i}`} label={s.name} finding={findingOf(check, s.name)} checked={check !== undefined} written={(texts[s.name] ?? "").trim() !== ""}>
                    <textarea
                      id={`intent-${i}`}
                      className="f"
                      rows={i < 2 ? 2 : 1}
                      placeholder={s.guide}
                      value={texts[s.name] ?? ""}
                      onChange={(e) => setTexts({ ...texts, [s.name]: e.target.value })}
                    />
                  </Field>
                ))}
              </>
            )}
            {way === "ticket" && (
              <>
                <Field id="ticket" label="The text of the ticket">
                  <textarea id="ticket" className="f" rows={10} placeholder="Paste the ticket here. The model sorts it into the sections of an intent and makes nothing up." value={ticket} onChange={(e) => setTicket(e.target.value)} />
                </Field>
                <button type="button" className="b b2 start" disabled={ticket.trim() === "" || busy !== ""} onClick={draft}>
                  {busy === "draft" ? "The model writes the intent" : "Draft the intent · one call"}
                </button>
              </>
            )}
            {way === "interview" && (
              <>
                {turns.map((t, i) => (
                  <div className="kv" key={i}>
                    <span>{t.question}</span>
                    <span>{t.answer}</span>
                  </div>
                ))}
                <Field id="answer" label={question || ws.opening}>
                  <textarea id="answer" className="f" rows={3} value={answer} onChange={(e) => setAnswer(e.target.value)} />
                </Field>
                <div className="pair">
                  <button type="button" className="b b2" disabled={answer.trim() === "" || busy !== ""} onClick={() => ask(false)}>
                    {busy === "ask" ? "The model thinks" : "Next question · one call"}
                  </button>
                  <button type="button" className="b b2" disabled={(answer.trim() === "" && turns.length === 0) || busy !== ""} onClick={() => ask(true)}>
                    {busy === "finish" ? "The model writes the intent" : "Write the intent now · one call"}
                  </button>
                </div>
              </>
            )}
            {way === "sentence" && (
              <Field id="sentence" label="What should the factory build?">
                <textarea id="sentence" className="f" rows={4} placeholder="Customers can cancel an order until it is dispatched." value={sentence} onChange={(e) => setSentence(e.target.value)} />
              </Field>
            )}
          </div>
          <div className="sheet-side">
            <div className="rows">
              <div className="rw">
                <span className="mu">Author</span>
                <strong>{person || "Nobody is named"}</strong>
              </div>
              <div className="rw">
                <span className="mu">Saved in</span>
                <strong>{way === "sentence" ? "Not saved: the record keeps it" : `${ws.intents}/`}</strong>
              </div>
              <div className="rw">
                <span className="mu">Limit of the run</span>
                <strong>{limitOf(ws)}</strong>
              </div>
              <div className="rw">
                <span className="mu">Workspace</span>
                <strong className={dirty ? "bad" : undefined}>{dirty ? `${ws.changed.length} uncommitted ${ws.changed.length === 1 ? "change" : "changes"}` : "No uncommitted changes"}</strong>
              </div>
            </div>
            <div className="two">
              <div className="field">
                <label htmlFor="from">Start at</label>
                <select id="from" className="f" value={from} onChange={(e) => setFrom(e.target.value)}>
                  {entry.map((s, i) => (
                    <option key={keyOf(s)} value={i === 0 ? "" : keyOf(s)}>
                      {s.step}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label htmlFor="until">Stop after</label>
                <select id="until" className="f" value={until} onChange={(e) => setUntil(e.target.value)}>
                  <option value="">The last step</option>
                  {entry.map((s) => (
                    <option key={keyOf(s)} value={keyOf(s)}>
                      {s.step}
                    </option>
                  ))}
                </select>
              </div>
            </div>
            <div className="field">
              <label htmlFor="own">
                <input id="own" type="checkbox" checked={own} onChange={(e) => setOwn(e.target.checked)} /> Give the run a run workspace
              </label>
              <span className="mu small">
                {own
                  ? "The run works in a worktree of its own, at the last commit. This workspace stays as it is, and other runs can work at the same time, up to the limit of the runs at once."
                  : "The run works in this workspace, which holds one run at work."}
              </span>
            </div>
            <p className="mu small">
              No agent can change the intent.
              {asks && approval ? ` The run stops at ${asks.step} and asks a person, because ${approval.package} is on that step.` : ""}
              {dirty ? ` A run does not start while files have changes that are not committed: ${ws.changed.slice(0, 3).join(", ")}${ws.changed.length > 3 ? " and more" : ""}.` : ""}
            </p>
            {way === "intent" && (
              <button type="button" className="b b2 start" disabled={check?.pass !== true || busy !== ""} onClick={() => act("review", async () => setReview(await reviewIntent(intent)))}>
                {busy === "review" ? "Claude reviews it" : "Let Claude review it first · one call"}
              </button>
            )}
            {review && (
              <div className="done" role="status">
                <strong>
                  Review: {review.score.toFixed(2)}, {review.pass ? "passes" : "below"} {review.pass_score.toFixed(2)}
                </strong>
                {review.findings.map((f, i) => (
                  <span className="mu" key={i}>
                    {f.criterion}: {f.message}
                  </span>
                ))}
              </div>
            )}
            {problem && (
              <p className="problem" role="alert">
                {problem}
              </p>
            )}
            <button type="button" className="b b1 big" disabled={!ready || dirty || busy !== "" || !person} onClick={start}>
              {busy === "start" ? "Starting the run" : "Start the run"}
            </button>
          </div>
        </div>
      )}
    </Sheet>
  );
}

function limitOf(ws: Workspace): string {
  if (ws.limit_usd <= 0) {
    return "No limit";
  }
  const whole = (usd: number) => (Number.isInteger(usd) ? `$${usd}` : money(usd));
  return ws.limit_usd_per_task > 0 ? `${whole(ws.limit_usd)}, and ${whole(ws.limit_usd_per_task)} for each task` : whole(ws.limit_usd);
}

// What the rules say about one part of the intent. Undefined when they find nothing.
function findingOf(check: IntentCheck | undefined, section: string): string | undefined {
  return check?.findings.find((f) => f.section === section)?.message;
}

interface FieldProps {
  id: string;
  label: string;
  /** What the rules found in this field. */
  finding?: string;
  /** The rules were checked, so a field without a finding meets them. */
  checked?: boolean;
  /** The person wrote something here. An empty field shows its guide, not what the rules say. */
  written?: boolean;
  children: React.ReactNode;
}

function Field({ id, label, finding, checked, written, children }: FieldProps) {
  return (
    <div className="field">
      <div className="field-head">
        <label htmlFor={id}>{label}</label>
        {finding ? <Chip tone="wait">Not yet</Chip> : checked ? <Chip tone="ok">Meets the rules</Chip> : null}
      </div>
      {children}
      {finding && written && <p className="mu small">{finding}</p>}
    </div>
  );
}
