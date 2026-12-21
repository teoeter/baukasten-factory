import { useState, type FormEvent } from "react";
import { ApiError, setLimits, setNotificationRules } from "../api/client";
import type { Limits, SavedLimits } from "../api/types";
import { amountOf, fieldOf, fromOf } from "./words";

interface BudgetFormProps {
  limits: Limits;
  /**
   * The share of its cost limit at which a run is told to its requester, as
   * the rules of the notifications have it. Undefined while it is not known:
   * the field cannot be used then.
   */
  warnAt?: number;
  /** Hears that the limits were saved. */
  onSaved: (saved: SavedLimits) => void;
}

type Field = "run" | "task" | "session";

const fields: { name: Field; label: string; what: string }[] = [
  { name: "run", label: "One run, $", what: "The limit of one run" },
  { name: "task", label: "More for each task, $", what: "What each task adds" },
  { name: "session", label: "One agent session, $", what: "The limit of one agent session" },
];

/**
 * The three cost limits of the runner settings. An empty field means no
 * limit. Saving sends them to the web API: the engine writes the runner
 * settings of the workspace and commits that file alone.
 */
export function BudgetForm({ limits, warnAt, onSaved }: BudgetFormProps) {
  // Undefined until the person types: the field then shows what the rules say.
  const [typed, setTyped] = useState<string | undefined>();
  const warn = typed ?? (warnAt ? String(warnAt) : "");
  const [text, setText] = useState<Record<Field, string>>({
    run: fieldOf(limits.run_usd),
    task: fieldOf(limits.task_usd),
    session: fieldOf(limits.session_usd),
  });
  const [pending, setPending] = useState(false);
  const [problems, setProblems] = useState<string[]>([]);
  const [saved, setSaved] = useState<SavedLimits | undefined>();

  const save = (event: FormEvent) => {
    event.preventDefault();
    const value = { run: amountOf(text.run), task: amountOf(text.task), session: amountOf(text.session) };
    // What is no number is not sent: the web API checks the rest.
    const wrong = fields.filter((f) => value[f.name] === undefined).map((f) => `${f.what} is not a number of dollars. Leave the field empty for no limit.`);
    // An empty field means no warning.
    const share = warn.trim() === "" ? 0 : Number(warn);
    if (warnAt !== undefined && !(Number.isInteger(share) && share >= 0 && share <= 100)) {
      wrong.push("The share to warn at is a whole number from 0 to 100. Leave the field empty for no warning.");
    }
    setSaved(undefined);
    setProblems(wrong);
    if (wrong.length > 0) {
      return;
    }
    setPending(true);
    // The share is a rule of the notifications: it is saved to their file.
    const rules = warnAt !== undefined && share !== warnAt ? setNotificationRules({ warn_at_percent: share }) : Promise.resolve(undefined);
    rules.then(() => setLimits({ run_usd: value.run ?? 0, task_usd: value.task ?? 0, session_usd: value.session ?? 0 })).then(
      (done) => {
        setPending(false);
        setSaved(done);
        onSaved(done);
      },
      (error: unknown) => {
        setPending(false);
        if (error instanceof ApiError) {
          setProblems(error.errors.length > 0 ? error.errors : [error.message]);
        } else {
          setProblems([`The web API did not answer: ${String(error)}`]);
        }
      },
    );
  };

  return (
    <form className="budget" aria-label="Budget" onSubmit={save} noValidate>
      <div className="h3">Budget</div>
      <div className="budget-grid">
        {fields.map((f) => (
          <div key={f.name}>
            <label htmlFor={`budget-${f.name}`}>{f.label}</label>
            <input
              id={`budget-${f.name}`}
              className="f"
              inputMode="decimal"
              placeholder="no limit"
              value={text[f.name]}
              onChange={(event) => setText({ ...text, [f.name]: event.target.value })}
            />
          </div>
        ))}
        <div>
          <label htmlFor="budget-warn">Warn the requester at, %</label>
          <input
            id="budget-warn"
            className="f"
            inputMode="numeric"
            placeholder="no warning"
            disabled={warnAt === undefined}
            title="A rule of the notifications: the requester of a run is told when the run reaches this share of its cost limit."
            value={warn}
            onChange={(event) => setTyped(event.target.value)}
          />
        </div>
      </div>
      {problems.length > 0 && (
        <ul className="problem" role="alert">
          {problems.map((p) => (
            <li key={p}>{p}</li>
          ))}
        </ul>
      )}
      {saved && (
        <p className="said" role="status">
          {saved.commit ? `Saved. Commit ${saved.commit.slice(0, 7)} holds ${saved.file} alone.` : `Saved in ${saved.file}. No commit was made.`}
        </p>
      )}
      <div className="budget-foot">
        <button type="submit" className="b b1" disabled={pending}>
          Save the budget
        </button>{" "}
        <span className="mu">Holds for every later run</span>
      </div>
      <p className="mu">{fromOf(saved ?? limits)}</p>
    </form>
  );
}
