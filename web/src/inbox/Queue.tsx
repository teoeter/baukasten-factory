import { Fragment } from "react";
import type { Decision, FactoryStep, Wait } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { Strip } from "../ui/Strip";
import { clock } from "../ui/format";
import { canOf, costOf, count, decisionOf, headOf, kindOf, kindsOf, longestOf, questionOf, rowsOf, waited, whereOf, whyOf } from "./words";

interface QueueProps {
  waits: Wait[];
  /** The id of the run whose summary stands beside the list. */
  selected: string;
  onSelect: (id: string) => void;
  /** The decisions of today, the newest first. */
  today: Decision[];
  /** Which steps a loop runs that a step of the entry loop starts, as innerOf gives it. */
  inner?: boolean[];
  now: Date;
}

/**
 * Says for each step of the factory, in the order the factory reaches its
 * gates, whether a loop runs it that another step starts.
 */
export function innerOf(steps: FactoryStep[], below = false): boolean[] {
  return steps.flatMap((s) => [...innerOf(s.steps, true), below]);
}

/**
 * The inbox: every run that waits for a person, and beside the list what the
 * chosen run asks and what a person can do about it.
 */
export function Queue({ waits, selected, onSelect, today, inner, now }: QueueProps) {
  const at = Math.max(
    0,
    waits.findIndex((w) => w.id === selected),
  );
  const cur = waits[at];
  const move = (by: number) => onSelect(waits[(at + by + waits.length) % waits.length].id);

  return (
    <>
      <main className="stage stg">
        <div className="col head">
          <div className="eyebrow">Inbox</div>
          <h1 className="title">{headOf(waits.length)}</h1>
          <div className="chips">
            {kindsOf(waits).map((k) => (
              <Fragment key={k.text}>
                <Chip tone={k.tone}>{k.text}</Chip>{" "}
              </Fragment>
            ))}
            {waits.length > 0 && <Chip tone="rest">Longest wait {longestOf(waits, now)}</Chip>}
          </div>
          {waits.length === 0 && <p className="what">No gate waits for an approval, no run failed its gate after the last attempt, and no run stopped at its cost limit.</p>}
        </div>
        <div className="col queue" role="group" aria-label="What waits for you">
          {waits.map((w) => {
            const kind = kindOf(w);
            return (
              <button key={w.id} type="button" className={`ch${w.id === cur?.id ? " cho" : ""}`} aria-pressed={w.id === cur?.id} onClick={() => onSelect(w.id)}>
                <span className="q-top">
                  <Chip tone={kind.tone}>{kind.text}</Chip>{" "}
                  <span className="mu">
                    waits {waited(w.since, now)} · at {w.step}
                  </span>{" "}
                  <span className="mu">{costOf(w)}</span>
                </span>{" "}
                <strong>{questionOf(w)}</strong>{" "}
                <span className="q-foot">
                  <span className="mu">{w.title || w.id}</span>
                  <Strip states={w.states} label={whereOf(w)} inner={inner} />
                </span>
              </button>
            );
          })}
        </div>
        <div className="col decided">
          <div className="decided-head">
            <div className="eyebrow">Decided today</div>
            <Link to="/inbox/record">The record of decisions</Link>
          </div>
          <div className="pn">
            {today.length === 0 && (
              <div className="rw">
                <span className="mu">No decision was recorded today.</span>
              </div>
            )}
            {today.map((d) => {
              const said = decisionOf(d);
              return (
                <div key={`${d.at} ${d.check} ${d.run}`} className="rw">
                  <span>
                    <Chip tone={said.tone}>{said.text}</Chip> {d.title || d.run || "No run"} · {d.step} · {d.reason ? `“${d.reason}”` : count(d.files, "file")}
                  </span>{" "}
                  <span className="mu">
                    {d.by} · {clock(d.at)}
                  </span>
                </div>
              );
            })}
          </div>
        </div>
      </main>
      {cur && (
        <aside className="side" aria-label="The run that is chosen">
          <div className="side-top">
            <Chip tone={kindOf(cur).tone}>
              {kindOf(cur).text} · waits {waited(cur.since, now)}
            </Chip>
            <div className="side-nav">
              <button type="button" className="round" aria-label="The decision before" onClick={() => move(-1)}>
                ‹
              </button>
              <button type="button" className="round" aria-label="The next decision" onClick={() => move(1)}>
                ›
              </button>
            </div>
          </div>
          <h2 className="ask">{questionOf(cur)}</h2>
          <p className="lead">{whyOf(cur)}</p>
          <div>
            {rowsOf(cur, now).map(([name, value]) => (
              <div key={name} className="rw">
                <span className="mu">{name}</span>{" "}
                <strong>{value}</strong>
              </div>
            ))}
          </div>
          <div className="can">
            <div>You can</div>
            {canOf(cur).map((text) => (
              <div key={text} className="can-row">
                <span>{text} </span>
              </div>
            ))}
          </div>
          <div className="act">
            <Link to={`/inbox/${cur.id}`} className="b b1">
              Open this decision
            </Link>
            <p className="mu">Only a signed-in person can answer. An agent cannot approve, and a notification cannot either.</p>
          </div>
        </aside>
      )}
    </>
  );
}
