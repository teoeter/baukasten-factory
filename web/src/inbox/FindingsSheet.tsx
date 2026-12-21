import { useState } from "react";
import type { Findings, SeenFinding, Wait } from "../api/types";
import { Link } from "../ui/Link";
import { Sheet } from "../ui/Sheet";
import { money } from "../ui/format";
import { checkName, count, countWord, score, times, word } from "./words";

interface FindingsSheetProps {
  wait: Wait;
  findings: Findings;
  onClose: () => void;
}

type Filter = "all" | "every" | "new";

/** Where a finding stands: its file and line, then its rule or criterion. */
function placeOf(f: SeenFinding): string {
  const place = f.artifact ? `${f.artifact}${f.line > 0 ? `, line ${f.line}` : ""}` : "";
  const about = f.criterion || f.rule;
  return [place, about, `${f.package}/${f.check}`].filter(Boolean).join(" · ");
}

/**
 * The findings of a run that failed its gate: the score of the judge that
 * fails attempt by attempt, and the findings of the last attempt with the
 * attempts that each came up in.
 */
export function FindingsSheet({ wait, findings, onClose }: FindingsSheetProps) {
  const [filter, setFilter] = useState<Filter>("all");
  const attempts = findings.attempts;
  const last = attempts[attempts.length - 1];
  const judge = findings.judge;
  const scores = judge
    ? attempts.map((a) => a.checks.find((c) => c.package === judge.package && c.check === judge.check)?.score ?? null)
    : [];
  const every = findings.findings.filter((f) => f.attempts.length === attempts.length && attempts.length > 1);
  const fresh = findings.findings.filter((f) => f.attempts.length === 1 && last && f.attempts[0] === last.attempt && attempts.length > 1);
  const shown = filter === "every" ? every : filter === "new" ? fresh : findings.findings;
  const need = judge?.threshold ?? null;
  const rises = scores.length > 1 && scores.every((s, i) => i === 0 || (s !== null && scores[i - 1] !== null && s > (scores[i - 1] as number)));
  const height = (value: number) => Math.round(value * 120);

  return (
    <Sheet label={`The findings of ${wait.step}`} eyebrow={`${wait.step} · ${wait.title || wait.id}`} title={`Why ${wait.step} failed ${times(Math.max(attempts.length, 1))}`} size="mid" fill onClose={onClose}>
      <div className="findings">
        <div className="findings-side">
          {judge && (
            <>
              <div className="h3">The judge {judge.check}, attempt by attempt</div>
              <div
                className="bars"
                role="img"
                aria-label={`The score of ${judge.check} was ${scores.map((s) => (s === null ? "not given" : score(s))).join(", ")} in ${count(attempts.length, "attempt")}.${need !== null ? ` It needs ${score(need)}.` : ""}`}
              >
                <div className="bars-plot">
                  {need !== null && (
                    <span className="bars-need" aria-hidden="true" style={{ bottom: height(need) }}>
                      <span>needs {score(need)}</span>
                    </span>
                  )}
                  {scores.map((s, i) => (
                    <div key={i} className="bar-col">
                      <strong>{s === null ? "none" : score(s)}</strong>
                      <span className={s !== null && need !== null && s >= need ? "ok" : ""} style={{ height: height(s ?? 0) }} />
                    </div>
                  ))}
                </div>
                <div className="bars-legend">
                  {attempts.map((a) => (
                    <div key={a.seq}>
                      <span>Attempt {a.attempt}</span> <span className="mu">{count(a.findings, "finding")}</span> <span className="mu">{money(a.cost_usd)}</span>{" "}
                    </div>
                  ))}
                </div>
              </div>
            </>
          )}
          {!judge && (
            <div>
              {attempts.map((a) => (
                <div key={a.seq} className="rw">
                  <span className="mu">Attempt {a.attempt}</span>{" "}
                  <strong>
                    {count(a.findings, "finding")} · {money(a.cost_usd)}
                  </strong>
                </div>
              ))}
            </div>
          )}
          {attempts.length > 1 && (
            <div className="warned">
              <strong>{judge ? (rises ? "The score rises." : "The score does not rise.") : `The gate failed ${times(attempts.length)}.`}</strong>{" "}
              {every.length > 0 ? `${countWord(every.length, "finding")} came back in every attempt.` : "No finding came back in every attempt."}
              {wait.agent ? " New attempts cost money and may end the same way." : ""}
            </div>
          )}
          <div>
            {findings.others.total > 0 && (
              <div className="rw">
                <span className="mu">Other checks of the gate</span>{" "}
                <strong>
                  {findings.others.passed} of {findings.others.total} pass
                </strong>
              </div>
            )}
            <div className="rw">
              <span className="mu">Spent at {wait.step}</span>{" "}
              <strong>
                {money(findings.cost_usd)} in {count(findings.sessions, "session")}
              </strong>
            </div>
            {judge && need !== null && (
              <div className="rw">
                <span className="mu">Blocking</span>{" "}
                <strong>yes, below {score(need)}</strong>
              </div>
            )}
          </div>
        </div>
        <div className="findings-main">
          <div className="findings-head">
            <div>Findings of the last attempt</div>
            <div className="seg" role="group" aria-label="Which findings to show">
              <button type="button" className={`sg${filter === "all" ? " sgo" : ""}`} aria-pressed={filter === "all"} onClick={() => setFilter("all")}>
                All {findings.findings.length}
              </button>
              <button type="button" className={`sg${filter === "every" ? " sgo" : ""}`} aria-pressed={filter === "every"} onClick={() => setFilter("every")}>
                Came back every time {every.length}
              </button>
              <button type="button" className={`sg${filter === "new" ? " sgo" : ""}`} aria-pressed={filter === "new"} onClick={() => setFilter("new")}>
                New in attempt {last?.attempt ?? 1} · {fresh.length}
              </button>
            </div>
          </div>
          {shown.length === 0 && <p className="mu small">No finding of the last attempt is of this kind.</p>}
          {shown.map((f, i) => (
            <div key={`${f.check} ${f.artifact} ${f.line} ${i}`} className="found">
              <span>
                <span>{f.message}</span>
                <span className="mu">{placeOf(f)}</span>
              </span>
              <span className="dots" role="img" aria-label={`Came up in attempt ${f.attempts.join(", ")}`}>
                {attempts.map((a) => (
                  <span key={a.seq} className={f.attempts.includes(a.attempt) ? "on" : ""} />
                ))}
              </span>
            </div>
          ))}
          <div className="dots-key">
            <span className="dots" aria-hidden="true" style={{ marginTop: 0 }}>
              <span className="on" />
              <span />
            </span>
            The {word(attempts.length)} {attempts.length === 1 ? "block shows" : "blocks show"} in which attempts a finding came up. A finding counts as the same when its check, its place and its text are the same.
          </div>
        </div>
      </div>
      <div className="sheet-foot">
        <div className="mu" style={{ fontSize: 14 }}>
          {wait.agent
            ? `Repair the files yourself, give the agent of ${wait.step} new attempts with these findings, or leave the run failed.`
            : `No agent works at ${wait.step}. Repair the files yourself, or leave the run failed.`}
          {judge ? ` The judge is ${judge.package}/${checkName(judge.check)}.` : ""}
        </div>
        <Link to={`/inbox/${wait.id}`} className="b b1">
          Choose what to do
        </Link>
      </div>
    </Sheet>
  );
}
