// Where each step of a factory sits on the map. The numbers are those of the
// artboard "Live: the factory as one map": a step is 96 wide, the steps of
// the entry loop stand in one row, and the loop that a step runs hangs below
// it as a rounded line with its steps on it (ADR-0046).
//
// The map draws the entry loop and the loops that its steps run. A loop that
// a step of such a loop runs is not drawn.
import type { FactoryStep } from "../api/types";
import { keyOf } from "../api/types";

export const stepWidth = 96;
export const stepHeight = 72;
export const innerHeight = 60;

const margin = 24;
const gap = 40;
const firstRow = 36;
// From the top of the row down to the top of the first loop.
const rowToLoop = 130;
const baseLoopHeight = 140;
const loopWidth = 440;
const radius = 40;
// From the top of one loop to the top of the next, when two steps run a loop.
const basePitch = 190;

export interface Box {
  key: string;
  loop: string;
  step: string;
  x: number;
  y: number;
  width: number;
  height: number;
  /** The step is on the loop that another step runs. */
  inner: boolean;
}

/** The line between two steps of the entry loop. The gate of `from` stands on it. */
export interface Join {
  from: string;
  to: string;
  x1: number;
  x2: number;
  y: number;
}

/** The loop that a step runs, as a line below it. */
export interface LoopLine {
  /** The step that runs the loop. */
  parent: string;
  name: string;
  /** From the step down to the loop. */
  stem: string;
  /** The loop itself, from its top centre round and back. */
  path: string;
  /** Where the name of the loop goes. */
  label: { x: number; y: number; width: number };
}

export interface Layout {
  width: number;
  height: number;
  boxes: Box[];
  joins: Join[];
  loops: LoopLine[];
}

interface Point {
  x: number;
  y: number;
}

/**
 * The point at the share t of the way round a rounded box, from its top
 * centre to the left and on round. t goes from 0 to 1.
 */
export function onLoop(left: number, top: number, width: number, height: number, r: number, t: number): Point {
  const flat = width - 2 * r;
  const side = height - 2 * r;
  const arc = (Math.PI * r) / 2;
  const right = left + width;
  const bottom = top + height;
  let d = t * (2 * flat + 2 * side + 4 * arc);

  // Each part of the way: how long it is and where a point at d of it is.
  const parts: [number, (d: number) => Point][] = [
    [flat / 2, (d) => ({ x: left + width / 2 - d, y: top })],
    [arc, (d) => ({ x: left + r - r * Math.sin(d / r), y: top + r - r * Math.cos(d / r) })],
    [side, (d) => ({ x: left, y: top + r + d })],
    [arc, (d) => ({ x: left + r - r * Math.cos(d / r), y: bottom - r + r * Math.sin(d / r) })],
    [flat, (d) => ({ x: left + r + d, y: bottom })],
    [arc, (d) => ({ x: right - r + r * Math.sin(d / r), y: bottom - r + r * Math.cos(d / r) })],
    [side, (d) => ({ x: right, y: bottom - r - d })],
    [arc, (d) => ({ x: right - r + r * Math.cos(d / r), y: top + r - r * Math.sin(d / r) })],
    [flat / 2, (d) => ({ x: right - r - d, y: top })],
  ];
  for (const [length, at] of parts) {
    if (d <= length) {
      return at(d);
    }
    d -= length;
  }
  return { x: left + width / 2, y: top };
}

/** Room that a view asks for on the map, for what it puts above the steps. */
export interface Room {
  /** Above the row of the entry loop. */
  above: number;
  /** More between that row and the loops below it. */
  between: number;
  /** More height inside a loop, between its name and the step at its bottom. */
  inside: number;
}

/** Lays out the steps of the entry loop and the loops they run. */
export function layout(steps: FactoryStep[], room: Room = { above: 0, between: 0, inside: 0 }): Layout {
  const rowTop = firstRow + room.above;
  const loopTop = rowTop + rowToLoop + room.between;
  const loopHeight = baseLoopHeight + room.inside;
  const loopPitch = basePitch + room.between + room.inside;
  const row = steps.length * stepWidth + Math.max(0, steps.length - 1) * gap + 2 * margin;
  const widest = Math.max(0, ...steps.map((s) => widthOfLoop(s.steps.length)));
  // A loop needs room for the steps that stand half outside its line.
  const width = Math.max(row, widest > 0 ? widest + stepWidth + 2 * margin : 0);
  const shift = (width - row) / 2;

  const boxes: Box[] = [];
  const joins: Join[] = [];
  const loops: LoopLine[] = [];
  const centreY = rowTop + stepHeight / 2;

  steps.forEach((s, i) => {
    const x = shift + margin + i * (stepWidth + gap);
    const key = keyOf(s);
    if (i > 0) {
      joins.push({ from: keyOf(steps[i - 1]), to: key, x1: x - gap + 4, x2: x - 4, y: centreY });
    }
    if (s.steps.length > 0) {
      const w = widthOfLoop(s.steps.length);
      const top = loopTop + loops.length * loopPitch;
      const centre = x + stepWidth / 2;
      const least = margin + stepWidth / 2 + w / 2;
      const middle = Math.min(Math.max(centre, least), Math.max(least, width - least));
      const left = middle - w / 2;
      // The stem meets the flat part of the top of the loop.
      const meet = Math.min(Math.max(centre, left + radius), left + w - radius);
      const bend = top - 27;
      loops.push({
        parent: key,
        name: s.runs_loop,
        stem:
          meet === centre
            ? `M${centre} ${rowTop + stepHeight + 4}V${top}`
            : `M${centre} ${rowTop + stepHeight + 4}V${bend}H${meet}V${top}`,
        path: loopPath(left, top, w, loopHeight, radius),
        label: { x: middle - 150, y: top + 12, width: 300 },
      });
      s.steps.forEach((child, n) => {
        const p = onLoop(left, top, w, loopHeight, radius, (n + 1) / (s.steps.length + 1));
        boxes.push({
          key: keyOf(child),
          loop: child.loop,
          step: child.step,
          x: Math.round(p.x - stepWidth / 2),
          y: Math.round(p.y - innerHeight / 2),
          width: stepWidth,
          height: innerHeight,
          inner: true,
        });
      });
    }
    boxes.push({ key, loop: s.loop, step: s.step, x, y: rowTop, width: stepWidth, height: stepHeight, inner: false });
  });

  const height =
    loops.length === 0
      ? rowTop + stepHeight + 12
      : loopTop + (loops.length - 1) * loopPitch + loopHeight + innerHeight / 2 + 20;
  return { width, height, boxes, joins, loops };
}

// A loop is as wide as the artboard draws it for up to three steps, and
// wider by one step for each step more.
function widthOfLoop(steps: number): number {
  return steps === 0 ? 0 : loopWidth + Math.max(0, steps - 3) * (stepWidth + gap);
}

function loopPath(left: number, top: number, width: number, height: number, r: number): string {
  const middle = left + width / 2;
  const side = height - 2 * r;
  return (
    `M${middle} ${top}H${left + r}a${r} ${r} 0 0 0-${r} ${r}v${side}a${r} ${r} 0 0 0 ${r} ${r}` +
    `H${left + width - r}a${r} ${r} 0 0 0 ${r}-${r}v-${side}a${r} ${r} 0 0 0-${r}-${r}H${middle}`
  );
}
