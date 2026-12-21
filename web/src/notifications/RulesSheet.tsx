import { useState } from "react";
import { ApiError, setNotificationRules, testChat } from "../api/client";
import type { NotificationRules, SavedNotificationRules, Tested } from "../api/types";
import { useNotificationRules } from "../api/useLive";
import { Sheet } from "../ui/Sheet";
import { nobodyOf, tellOf, whenOf } from "./words";

interface RulesSheetProps {
  /** Hears that the rules were saved. */
  onSaved: () => void;
  onClose: () => void;
}

/** The sheet of the rules: who is told about which event, by which channel, and the quiet hours. */
export function RulesSheet({ onSaved, onClose }: RulesSheetProps) {
  const [again, setAgain] = useState(0);
  const rules = useNotificationRules(again);
  // What the last save said. It stays while the form is made again from the saved rules.
  const [saved, setSaved] = useState<SavedNotificationRules | undefined>();
  return (
    <Sheet label="Who is told, and how" eyebrow="Notifications" title="Who is told, and how" size="mid" onClose={onClose}>
      <p className="lead">A notification only tells. The decision itself is recorded by a signed-in person here, never by a reply to a message and never by an agent.</p>
      {rules.state === "loading" && <p className="lead">Loading the rules.</p>}
      {(rules.state === "failed" || rules.state === "missing") && (
        <p className="problem" role="alert">
          {rules.message}
        </p>
      )}
      {rules.state === "ready" && (
        <Form
          key={again}
          rules={rules.value}
          saved={saved}
          onSaving={() => setSaved(undefined)}
          onSaved={(done) => {
            setSaved(done);
            setAgain((n) => n + 1);
            onSaved();
          }}
        />
      )}
    </Sheet>
  );
}

function problemsOf(error: unknown): string[] {
  if (error instanceof ApiError) {
    return error.errors.length > 0 ? error.errors : [error.message];
  }
  return [`The web API did not answer: ${error instanceof Error ? error.message : String(error)}`];
}

interface FormProps {
  rules: NotificationRules;
  /** What the last save said. */
  saved: SavedNotificationRules | undefined;
  onSaving: () => void;
  onSaved: (done: SavedNotificationRules) => void;
}

function Form({ rules, saved, onSaving, onSaved }: FormProps) {
  const [chat, setChat] = useState<Record<string, boolean>>(() => Object.fromEntries(rules.rules.map((r) => [r.event, r.chat])));
  const [from, setFrom] = useState(rules.quiet?.from ?? "");
  const [to, setTo] = useState(rules.quiet?.to ?? "");
  const [pending, setPending] = useState(false);
  const [problems, setProblems] = useState<string[]>([]);
  const [tested, setTested] = useState<Tested | undefined>();

  const save = () => {
    const turned = Object.fromEntries(rules.rules.filter((r) => chat[r.event] !== r.chat).map((r) => [r.event, chat[r.event]]));
    const quiet = from === "" && to === "" ? { no_quiet: true } : { quiet: { from, to } };
    setPending(true);
    setProblems([]);
    onSaving();
    setNotificationRules({ ...quiet, chat: turned }).then(
      (done) => {
        setPending(false);
        onSaved(done);
      },
      (error: unknown) => {
        setPending(false);
        setProblems(problemsOf(error));
      },
    );
  };
  const test = () => {
    setTested(undefined);
    testChat().then(setTested, (error: unknown) => setTested({ ok: false, message: problemsOf(error).join(" ") }));
  };

  return (
    <>
      {rules.problems.length > 0 && (
        <ul className="problem" role="alert">
          {rules.problems.map((p) => (
            <li key={p}>{p}</li>
          ))}
          <li>
            {rules.file} is not valid, so the rules that the factory starts with hold. Repair the file by hand.
          </li>
        </ul>
      )}
      <div className="rules-table">
        <table className="t">
          <thead>
            <tr>
              <th scope="col">When</th>
              <th scope="col">Tell</th>
              <th scope="col">Console</th>
              <th scope="col">Push</th>
              <th scope="col">Email</th>
              <th scope="col">Chat</th>
              <th scope="col">If nobody answers</th>
            </tr>
          </thead>
          <tbody>
            {rules.rules.map((rule) => {
              const tell = tellOf(rule, rules);
              const when = whenOf(rule, rules.warn_at_percent);
              return (
                <tr key={rule.event} className={rule.needs ? "needs" : undefined}>
                  <th scope="row">
                    {when}
                    <div className={rule.needs ? "rule-needs" : "mu"}>{rule.detail}</div>
                  </th>
                  <td>
                    {tell.who}
                    <div className="mu">{tell.names}</div>
                  </td>
                  <td>
                    <input type="checkbox" checked disabled aria-label={`${when}: the web UI, always on`} title="Every notification is kept in the web UI. It cannot be turned off." />
                  </td>
                  <td>
                    <input type="checkbox" disabled aria-label={`${when}: push`} title="Not built yet: phase 7 of the roadmap." />
                  </td>
                  <td>
                    <input type="checkbox" disabled aria-label={`${when}: email`} title="Not built yet: phase 7 of the roadmap." />
                  </td>
                  <td>
                    <input type="checkbox" checked={chat[rule.event]} aria-label={`${when}: chat channel`} onChange={(event) => setChat({ ...chat, [rule.event]: event.target.checked })} />
                  </td>
                  <td>{nobodyOf(rule)}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <div className="sheet-cols">
        <div className="sheet-main">
          <div className="h3">Channels</div>
          <div className="rows">
            <div className="rw">
              <span className="mu">Console inbox</span> <strong>Always on</strong>
            </div>
            <div className="rw">
              <span className="mu">Push to the phone</span> <strong>Not built yet</strong>
            </div>
            <div className="rw">
              <span className="mu">Email</span> <strong>Not built yet</strong>
            </div>
            <div className="rw">
              <span className="mu">Chat channel</span> <strong>{rules.chat ? "An address is set" : "No address: start the web API with --chat-webhook"}</strong>
            </div>
          </div>
          <div className="h3" style={{ marginTop: 18 }}>
            People
          </div>
          <div className="rows">
            <div className="rw">
              <span className="mu">The approvers of a gate</span> <strong>{rules.groups.approvers.join(", ") || "everyone"}</strong>
            </div>
            <div className="rw">
              <span className="mu">The factory operators</span> <strong>{rules.groups.operators.join(", ") || "everyone"}</strong>
            </div>
          </div>
          <p className="small mu" style={{ marginTop: 10 }}>
            The people of a group and the times of a rule are set in {rules.file} of the workspace. Save that file with `factory save {rules.file}`.
          </p>
          <div className="pair" style={{ marginTop: 14 }}>
            <button type="button" className="b b2" disabled={!rules.chat} onClick={test}>
              Send a test to the chat channel
            </button>
          </div>
          {tested && (
            <p className={tested.ok ? "said-ok small" : "problem"} role="status">
              {tested.message}
            </p>
          )}
        </div>
        <div className="sheet-side">
          <div className="h3">Quiet hours</div>
          <div className="quiet">
            <label htmlFor="quiet-from">No push and no chat from</label>
            <input id="quiet-from" className="f" type="time" value={from} onChange={(event) => setFrom(event.target.value)} />
            <label htmlFor="quiet-to">to</label>
            <input id="quiet-to" className="f" type="time" value={to} onChange={(event) => setTo(event.target.value)} />
          </div>
          <p className="small mu">Nothing is lost: a run that waits keeps waiting, and what arrived in the quiet hours is in the notifications. Leave both times empty for no quiet hours.</p>
        </div>
      </div>
      <div className="sheet-foot">
        <div>
          {problems.length > 0 && (
            <ul className="problem" role="alert" style={{ margin: 0, paddingLeft: 18 }}>
              {problems.map((p) => (
                <li key={p}>{p}</li>
              ))}
            </ul>
          )}
          {saved && (
            <p className="said-ok small" role="status" style={{ margin: 0 }}>
              {saved.commit ? `Saved. Commit ${saved.commit.slice(0, 7)} holds ${saved.file} alone.` : `Saved in ${saved.file}. No commit was made.`}
            </p>
          )}
          {!saved && problems.length === 0 && <span className="mu">{rules.exists ? `The rules are in ${rules.file} of the workspace.` : `The workspace has no ${rules.file} yet: these are the rules that the factory starts with.`}</span>}
        </div>
        <button type="button" className="b b1" disabled={pending} onClick={save}>
          {pending ? "Saving" : "Save the rules"}
        </button>
      </div>
    </>
  );
}
