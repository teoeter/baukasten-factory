import { useEffect, useRef, useState } from "react";
import { putAside, readNotifications } from "../api/client";
import type { Notification, Notifications } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { Strip } from "../ui/Strip";
import { clock, waited } from "../ui/format";
import { aboutOf, hasTime, isAside, kindOf, ofFactory, quietOf, toneOf } from "./words";

interface NotesProps {
  notes: Notifications;
  now: Date;
  /** Hears that the person read something or put it aside: the notifications are asked for again. */
  onChanged: () => void;
  onClose: () => void;
}

type Filter = "all" | "needs" | "runs" | "factory";

/** The list of the notifications, below the bell: first what needs the person, then what happened. */
export function Notes({ notes, now, onChanged, onClose }: NotesProps) {
  const [filter, setFilter] = useState<Filter>("all");
  const [problem, setProblem] = useState("");
  const panel = useRef<HTMLElement>(null);
  useEffect(() => {
    panel.current?.focus();
  }, []);
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        onClose();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const act = (request: Promise<unknown>) => {
    setProblem("");
    request.then(onChanged, (error: unknown) => setProblem(error instanceof Error ? error.message : String(error)));
  };
  const runs = notes.happened.filter((n) => !ofFactory(n));
  const factory = notes.happened.filter(ofFactory);
  const needs = filter === "all" || filter === "needs" ? notes.needs : [];
  const happened = filter === "all" ? notes.happened : filter === "runs" ? runs : filter === "factory" ? factory : [];
  const all = notes.needs.length + notes.happened.length;

  return (
    <div
      className="notes-veil"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) {
          onClose();
        }
      }}
    >
      <section ref={panel} className="pn notes" role="dialog" aria-label="Notifications" tabIndex={-1}>
        <div className="notes-head">
          <h2>Notifications</h2>
          {notes.new > 0 && <Chip tone="rest">{notes.new} new</Chip>}
          <button type="button" className="notes-link" disabled={notes.new === 0} onClick={() => act(readNotifications())}>
            Mark all as read
          </button>
        </div>
        <div className="notes-tabs">
          {(
            [
              ["all", "All", all],
              ["needs", "Needs you", notes.needs.length],
              ["runs", "Runs", runs.length],
              ["factory", "Factory", factory.length],
            ] as const
          ).map(([key, label, n]) => (
            <button key={key} type="button" className={`sg${filter === key ? " sgo" : ""}`} aria-pressed={filter === key} onClick={() => setFilter(key)}>
              {label} {n}
            </button>
          ))}
        </div>
        <div className="notes-body">
          {problem && (
            <p className="problem" role="alert">
              {problem}
            </p>
          )}
          {all === 0 && <p className="lead">Nothing needs you, and nothing happened in the last day.</p>}
          {needs.length > 0 && (
            <>
              <div className="eyebrow">Needs you · {needs.length}</div>
              {needs.map((n) => (
                <Need key={n.id} note={n} now={now} onAside={(aside) => act(putAside(n.id, aside))} />
              ))}
            </>
          )}
          {happened.length > 0 && (
            <>
              <div className="eyebrow">In the last day, for your information</div>
              {happened.map((n) => (
                <div key={n.id} className="note-row">
                  <span className={`note-mark ${toneOf(n)}`} aria-hidden="true" />
                  <div>
                    <strong>{n.text}</strong>
                    <div className="mu">{aboutOf(n)}</div>
                  </div>
                  {hasTime(n.at) && <time dateTime={n.at}>{clock(n.at)}</time>}
                  {n.new && <span className="note-new" role="img" aria-label="New" />}
                </div>
              ))}
            </>
          )}
        </div>
        <div className="notes-foot">
          <span className="mu">{quietOf(notes.quiet, notes.chat)}</span>
          <Link to="/notifications/rules">Who is told, and how</Link>
        </div>
      </section>
    </div>
  );
}

/** One thing that needs the person: the question, the run, and the two ways on. */
function Need({ note, now, onAside }: { note: Notification; now: Date; onAside: (aside: boolean) => void }) {
  const kind = kindOf(note);
  const aside = isAside(note, now);
  return (
    <article className="note-card" aria-label={note.text}>
      <div className="note-top">
        <Chip tone={kind.tone}>{kind.text}</Chip> <span className="mu">waits {waited(note.at, now)}</span>
        {note.told > 1 && <span className="mu"> · told {note.told} times</span>}
        {note.new && <span className="note-new" role="img" aria-label="New" />}
      </div>
      <strong>{note.text}</strong>
      <div className="mu">{aboutOf(note)}</div>
      <div className="note-acts">
        <Link to={`/inbox/${encodeURIComponent(note.run)}`} className="b b1">
          Decide
        </Link>
        {aside ? (
          <>
            <span className="mu">Put aside until {clock(note.aside_until)}. It keeps waiting.</span>
            <button type="button" className="b b2" onClick={() => onAside(false)}>
              Show again
            </button>
          </>
        ) : (
          <button type="button" className="b b2" title="Puts the reminder aside for one hour. The run keeps waiting." onClick={() => onAside(true)}>
            Later
          </button>
        )}
        {note.wait && !aside && <Strip states={note.wait.states} label={`${note.wait.steps_passed} of ${note.wait.steps_total} steps passed`} />}
      </div>
    </article>
  );
}
