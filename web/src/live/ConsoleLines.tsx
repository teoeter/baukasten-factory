import { second } from "../ui/format";
import { colourOf, type ShownLine } from "./words";

interface ConsoleLinesProps {
  lines: ShownLine[];
  /** The session still runs: a cursor stands below the last line. */
  live?: boolean;
  /** What to say when there is no line. */
  empty?: string;
  /** With onToggle a line opens to show its output. open is the key of the open line. */
  open?: string;
  onToggle?: (key: string) => void;
  timeZone?: string;
}

/** The lines of a console: the time, the tool and what the agent asked for. */
export function ConsoleLines({ lines, live, empty, open, onToggle, timeZone }: ConsoleLinesProps) {
  return (
    <>
      {lines.length === 0 && empty && (
        <div className="ln-plain">
          <span className="at" />
          <span className="k">–</span>
          {"  "}
          {empty}
        </div>
      )}
      {lines.map((line) => {
        const at = line.at ? second(line.at, timeZone) : "";
        if (!onToggle) {
          return (
            <div className="ln-plain" key={line.key}>
              <span className="at">{at}</span>
              {"  "}
              <span style={{ color: colourOf(line.kind) }}>{line.kind}</span>
              {"  "}
              {line.text}
            </div>
          );
        }
        const isOpen = open === line.key;
        return (
          <div key={line.key}>
            <button type="button" className={`ln${isOpen ? " lno" : ""}`} aria-expanded={isOpen} onClick={() => onToggle(line.key)}>
              <span className="at">{at}</span>{" "}
              <span className="kind" style={{ color: colourOf(line.kind) }}>
                {line.kind}
              </span>{" "}
              <span className="text">{line.text}</span>
              <span className="at" aria-hidden="true">
                {isOpen ? "−" : "+"}
              </span>
            </button>
            {isOpen && <pre className="out">{line.output || "No output for this line."}</pre>}
          </div>
        );
      })}
      {live && (
        <div className="ln-plain cursor" aria-hidden="true">
          ▍
        </div>
      )}
    </>
  );
}
