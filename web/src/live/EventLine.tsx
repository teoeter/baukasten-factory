import type { RunEvent } from "../api/types";
import { clock } from "../ui/format";
import { eventOf } from "./words";

// How many events fit in one line below the map.
const shown = 4;

/** What happened last in a run: the time and one sentence for each event, the newest first. */
export function EventLine({ events, timeZone }: { events: RunEvent[]; timeZone?: string }) {
  if (events.length === 0) {
    return null;
  }
  return (
    <ol className="col events" aria-label="What happened last">
      {events.slice(0, shown).map((e, i) => (
        <li key={`${e.at}-${e.kind}-${i}`}>
          <time dateTime={e.at}>{clock(e.at, timeZone)}</time>
          <p>{eventOf(e)}</p>
        </li>
      ))}
    </ol>
  );
}
