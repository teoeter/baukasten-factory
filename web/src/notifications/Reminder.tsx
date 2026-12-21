import { useState } from "react";
import { putAside } from "../api/client";
import type { Notifications } from "../api/types";
import { Link } from "../ui/Link";
import { Strip } from "../ui/Strip";
import { waited } from "../ui/format";
import { aboutOf, headOf, isAside } from "./words";

interface ReminderProps {
  notes: Notifications;
  /** The run whose decision the person has open. Its reminder is not shown. */
  open?: string;
  now: Date;
  /** Hears that the person put the reminder aside. */
  onChanged: () => void;
}

/**
 * The bar under the header: the run that waits longest for the person and
 * that they did not put aside. `Later` puts it aside for one hour. The run
 * keeps waiting and stays in the inbox.
 */
export function Reminder({ notes, open, now, onChanged }: ReminderProps) {
  const [problem, setProblem] = useState("");
  const waiting = notes.needs.filter((n) => !isAside(n, now) && n.run !== open);
  // The one that waits longest comes first.
  const note = [...waiting].sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime())[0];
  if (!note) {
    return null;
  }
  const later = () => {
    setProblem("");
    putAside(note.id, true).then(onChanged, (error: unknown) => setProblem(error instanceof Error ? error.message : String(error)));
  };
  return (
    <aside className="reminder" role="status" aria-label="A run waits for you">
      <span className="reminder-mark" aria-hidden="true" />
      <div className="reminder-text">
        <div className="eyebrow">{headOf(notes.needs.length, waited(note.at, now))}</div>
        <strong>{note.text}</strong>
        {problem && <div className="problem">{problem}</div>}
      </div>
      {note.wait && <Strip states={note.wait.states} label={`${note.wait.steps_passed} of ${note.wait.steps_total} steps passed`} />}
      <span className="reminder-about">{aboutOf(note)}</span>
      <Link to={`/inbox/${encodeURIComponent(note.run)}`} className="b reminder-decide">
        Decide
      </Link>
      <button type="button" className="b reminder-later" title="Puts the reminder aside for one hour. The run keeps waiting." onClick={later}>
        Later
      </button>
    </aside>
  );
}
