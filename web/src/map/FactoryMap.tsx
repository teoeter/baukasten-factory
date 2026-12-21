import type { FactoryStep, StepState } from "../api/types";
import { layout, type Room } from "./layout";

/** What a view puts on one step of the map. */
export interface Mark {
  state: StepState;
  /** The words below the name of the step. */
  label: string;
  /** A step of the design: it is no step of a run, so it shows no state. */
  plain?: boolean;
}

/** The name of a package above a step: a view puts it there to show what extends the step. */
export interface Brick {
  name: string;
  /** on marks the package that the view is about, dim the others beside it. */
  tone?: "on" | "dim";
}

// How high one brick is with the space below it.
const brickPitch = 21;

/** The room that the bricks of a factory need on the map. */
export function roomFor(steps: FactoryStep[], bricks: Record<string, Brick[]>): Room {
  const most = (list: FactoryStep[]) => Math.max(0, ...list.map((s) => bricks[`${s.loop}/${s.step}`]?.length ?? 0));
  const top = most(steps);
  const inner = most(steps.flatMap((s) => s.steps));
  // 28 is free between the row and a step on the loop below it, and 58
  // between the name of a loop and the step at its bottom.
  return {
    above: top > 0 ? top * brickPitch + 4 : 0,
    between: Math.max(0, inner * brickPitch + 8 - 28),
    inside: Math.max(0, inner * brickPitch + 8 - 58),
  };
}

/** What a view writes into the loop that a step runs. */
export interface LoopNote {
  title: string;
  detail?: string;
  /** The detail for a narrow screen. Without it the detail is written in full. */
  short?: string;
}

interface FactoryMapProps {
  /** The steps of the entry loop, as the factory nests them. */
  steps: FactoryStep[];
  /** The state of each step, by loop/step. A step without a mark is to do. */
  marks: Record<string, Mark>;
  /** What to write into the loop of a step, by the loop/step that runs it. */
  notes?: Record<string, LoopNote>;
  /**
   * A bar under a step, by loop/step: a share from 0 to 1, such as the cost
   * of the step against the dearest step. A step without one has no bar.
   */
  bars?: Record<string, number>;
  /** The packages above a step, by loop/step, the first one at the top. */
  bricks?: Record<string, Brick[]>;
  /** Hears a click on a brick. Without it a brick is text. */
  onBrick?: (name: string) => void;
  selected?: string;
  onSelect?: (key: string) => void;
}

const boxClass: Record<StepState, string> = {
  todo: "s-o",
  skipped: "s-o",
  works: "s-r",
  loop: "s-r",
  passed: "s-p",
  failed: "s-f",
  "awaiting-approval": "s-w",
};

const none: Mark = { state: "todo", label: "to do" };

/**
 * The factory as a map: the steps of the entry loop in a row with a gate
 * between two of them, and below a step the loop that it runs. The map knows
 * no run and no address: a view gives it the marks and hears the clicks.
 */
export function FactoryMap({ steps, marks, notes = {}, bars = {}, bricks = {}, onBrick, selected, onSelect }: FactoryMapProps) {
  const l = layout(steps, roomFor(steps, bricks));
  const mark = (key: string) => marks[key] ?? none;
  const says = l.boxes.map((b) => `${b.step} ${mark(b.key).label}`).join(", ");

  return (
    <div className="bx">
      <div className="map" style={{ width: l.width, height: l.height }}>
        <svg
          viewBox={`0 0 ${l.width} ${l.height}`}
          width={l.width}
          height={l.height}
          role="img"
          aria-label={`The steps of the factory as a graph: ${says}.`}
        >
          {l.joins.map((j) => {
            const gate = mark(j.from).state;
            const next = mark(j.to).state;
            const d = `M${j.x1} ${j.y}H${j.x2}`;
            const middle = (j.x1 + j.x2) / 2;
            const open = gate === "passed" || gate === "skipped";
            const moving = open && (next === "works" || next === "loop");
            // The change stands before a step whose gate asks a person.
            const asks = open && next === "awaiting-approval";
            // The change did not get past the step that failed.
            const stuck = open && next === "failed";
            return (
              <g key={j.to} data-gate={j.from} data-open={open}>
                <path d={d} stroke="var(--line2)" strokeWidth="6" strokeLinecap="round" />
                {moving || asks ? (
                  <path className="fl" d={d} stroke={asks ? "var(--warn)" : "var(--pri)"} strokeWidth="6" strokeLinecap="round" />
                ) : (
                  open && <path d={d} stroke={stuck ? "var(--bad)" : "var(--ok)"} strokeWidth="6" strokeLinecap="round" />
                )}
                {open ? (
                  <>
                    <rect x={middle - 4} y={j.y - 22} width="8" height="12" rx="4" fill="var(--ok)" />
                    <rect x={middle - 4} y={j.y + 10} width="8" height="12" rx="4" fill="var(--ok)" />
                  </>
                ) : (
                  <>
                    {gate === "awaiting-approval" && <circle className="pu" cx={middle} cy={j.y} r="16" fill="var(--warn)" opacity=".45" />}
                    <rect x={middle - 4} y={j.y - 20} width="8" height="40" rx="4" fill={gateFill(gate)} />
                  </>
                )}
              </g>
            );
          })}
          {l.loops.map((loop) => {
            const state = mark(loop.parent).state;
            const line = state === "passed" ? "var(--ok)" : state === "failed" ? "var(--bad)" : "var(--line2)";
            return (
              <g key={loop.parent} data-loop={loop.parent}>
                <path d={loop.stem} fill="none" stroke={line} strokeWidth="6" strokeLinecap="round" />
                <path d={loop.path} fill="none" stroke={line} strokeWidth="6" />
                {state === "loop" && (
                  <>
                    <path className="fl" d={loop.stem} fill="none" stroke="var(--pri)" strokeWidth="6" strokeLinecap="round" />
                    <path className="fl" d={loop.path} fill="none" stroke="var(--pri)" strokeWidth="6" strokeLinecap="round" />
                    <path
                      className="cm"
                      d={loop.path}
                      pathLength="100"
                      fill="none"
                      stroke="var(--acc)"
                      strokeWidth="10"
                      strokeLinecap="round"
                    />
                  </>
                )}
              </g>
            );
          })}
        </svg>
        {l.loops.map((loop) => {
          const note = notes[loop.parent] ?? { title: `${loop.name} loop` };
          return (
            <div
              key={loop.parent}
              className="map-loop"
              style={{ left: loop.label.x, top: loop.label.y, width: loop.label.width }}
            >
              <div className="map-loop-name">{note.title.toUpperCase()}</div>
              {note.detail && <div className="map-loop-detail">{note.detail}</div>}
            </div>
          );
        })}
        {l.boxes.map((b) => {
          const share = bars[b.key];
          if (share === undefined) {
            return null;
          }
          // The label of the step says the number: the bar only shows it.
          return (
            <div key={`bar ${b.key}`} className="map-bar" data-bar={b.key} aria-hidden="true" style={{ left: b.x, top: b.y + b.height + 8, width: b.width }}>
              <div style={{ width: `${Math.round(Math.min(Math.max(share, 0), 1) * 100)}%` }} />
            </div>
          );
        })}
        {l.boxes.map((b) => {
          const list = bricks[b.key] ?? [];
          if (list.length === 0) {
            return null;
          }
          return (
            <div key={`bricks ${b.key}`} className="map-bricks" data-bricks={b.key} style={{ left: b.x, top: b.y - list.length * brickPitch - 6, width: b.width }}>
              {list.map((brick) => {
                const tone = brick.tone ? ` brick-${brick.tone}` : "";
                return onBrick ? (
                  <button key={brick.name} type="button" className={`brick${tone}`} title={`${brick.name} on ${b.step}`} aria-label={`${brick.name} on ${b.step}`} onClick={() => onBrick(brick.name)}>
                    {brick.name}
                  </button>
                ) : (
                  <span key={brick.name} className={`brick${tone}`} title={brick.name}>
                    {brick.name}
                  </span>
                );
              })}
            </div>
          );
        })}
        {l.boxes.map((b) => {
          const m = mark(b.key);
          const on = selected === b.key;
          return (
            <button
              key={b.key}
              type="button"
              className={`st ${m.plain ? "s-d" : boxClass[m.state]}${b.inner ? " st-in" : ""}${on ? " sel" : ""}`}
              style={{ left: b.x, top: b.y }}
              aria-pressed={on}
              aria-label={`${b.step}, ${m.label}`}
              title={b.key}
              onClick={() => onSelect?.(b.key)}
            >
              <b>{b.step}</b>
              <i>{m.label}</i>
              <Badge state={m.state} />
            </button>
          );
        })}
      </div>
    </div>
  );
}

// The gate of a step that did not pass: closed, in the color of why.
function gateFill(state: StepState): string {
  if (state === "failed") {
    return "var(--bad)";
  }
  if (state === "awaiting-approval") {
    return "var(--warn)";
  }
  return "var(--dis)";
}

function Badge({ state }: { state: StepState }) {
  if (state === "passed") {
    return (
      <span className="bd" style={{ background: "var(--ok)" }}>
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M2.5 6.3l2.3 2.3 4.7-5.2" />
        </svg>
      </span>
    );
  }
  if (state === "failed") {
    return (
      <span className="bd" style={{ background: "var(--badfill)" }}>
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="#ffffff" strokeWidth="2.2" strokeLinecap="round" aria-hidden="true">
          <path d="M3 3l6 6M9 3l-6 6" />
        </svg>
      </span>
    );
  }
  if (state === "works" || state === "loop") {
    return <span className="bd" style={{ background: "var(--acc)" }} />;
  }
  if (state === "awaiting-approval") {
    // A person: the gate of this step asks one.
    return (
      <span className="bd" style={{ background: "#b12e02" }}>
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
          <circle cx="6" cy="3.8" r="2" />
          <path d="M2 10.5c0-2.3 1.8-3.3 4-3.3s4 1 4 3.3" />
        </svg>
      </span>
    );
  }
  return null;
}
