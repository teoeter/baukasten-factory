import { stateText, type LoopNode, type Node, type Phase, type State, type StepNode, type Workflow } from "./model";

// The graph of a run as one SVG: a row of phases, and below the phase that
// has them the steps of the factory. It is drawn from the model and from
// nothing else. The colours come from the style sheet of the panel, by the
// class of each state. Every state also has an icon and a text (ADR-0059).

const ns = "http://www.w3.org/2000/svg";

type Attrs = Record<string, string | number>;

function el<K extends keyof SVGElementTagNameMap>(name: K, attrs: Attrs = {}, text = ""): SVGElementTagNameMap[K] {
  const node = document.createElementNS(ns, name);
  for (const [key, value] of Object.entries(attrs)) {
    node.setAttribute(key, String(value));
  }
  if (text !== "") {
    node.textContent = text;
  }
  return node;
}

/** The width of a text in the font of the graph, near enough to lay out a row. */
function widthOf(text: string, size: number): number {
  return Math.ceil(text.length * size * 0.56);
}

/** The icon of a state, in a circle of radius r around (cx, cy). */
function icon(state: State, cx: number, cy: number, r: number): SVGGElement {
  const g = el("g", { class: "icon" });
  g.append(el("circle", { class: "icon-bg", cx, cy, r }));
  const u = r / 10;
  const line = { class: "icon-mark", fill: "none", "stroke-width": Math.max(1.6, 2 * u), "stroke-linecap": "round", "stroke-linejoin": "round" };
  if (state === "passed") {
    g.append(el("path", { ...line, d: `M${cx - 4.5 * u} ${cy + 0.2 * u} l${3 * u} ${3.2 * u} l${6 * u} ${-6.6 * u}` }));
  } else if (state === "failed") {
    g.append(el("path", { ...line, d: `M${cx - 3.6 * u} ${cy - 3.6 * u} l${7.2 * u} ${7.2 * u} M${cx + 3.6 * u} ${cy - 3.6 * u} l${-7.2 * u} ${7.2 * u}` }));
  } else if (state === "working") {
    // Three quarters of a ring that turns. Without motion it stays a ring with a gap.
    const ring = r - 3.2 * u;
    g.append(el("path", { ...line, class: "icon-mark spin", d: `M${cx} ${cy - ring} a${ring} ${ring} 0 1 1 ${-ring} ${ring}` }));
  } else if (state === "skipped") {
    g.append(el("path", { ...line, d: `M${cx - 4 * u} ${cy} h${8 * u}` }));
  } else {
    g.append(el("circle", { class: "icon-dot", cx, cy, r: 2.4 * u }));
  }
  return g;
}

/** Something with a size that can be drawn at a place. */
interface Box {
  w: number;
  h: number;
  draw(x: number, y: number): SVGElement;
}

const chip = { h: 26, gap: 16, pad: 9, icon: 7, size: 12 };

function stepBox(step: StepNode): Box {
  const label = step.note === "" ? step.name : `${step.name} · ${step.note}`;
  const w = chip.pad + chip.icon * 2 + 6 + widthOf(label, chip.size) + chip.pad + 2;
  return {
    w,
    h: chip.h,
    draw(x, y) {
      const g = el("g", { class: `step s-${step.state}` });
      g.append(el("title", {}, `${step.name}: ${stateText[step.state]}${step.note === "" ? "" : `, ${step.note}`}`));
      g.append(el("rect", { class: "chip", x, y, width: w, height: chip.h, rx: chip.h / 2 }));
      g.append(icon(step.state, x + chip.pad + chip.icon, y + chip.h / 2, chip.icon));
      const text = el("text", { class: "chip-name", x: x + chip.pad + chip.icon * 2 + 6, y: y + chip.h / 2 + 4 }, step.name);
      if (step.note !== "") {
        text.append(el("tspan", { class: "chip-note" }, ` · ${step.note}`));
      }
      g.append(text);
      return g;
    },
  };
}

/** Lays boxes out in rows no wider than width, in order, with a line between two neighbours of a row. */
function flow(boxes: Box[], width: number): Box {
  const rows: { boxes: Box[]; w: number; h: number }[] = [];
  for (const box of boxes) {
    const row = rows.at(-1);
    if (row && row.w + chip.gap + box.w <= width) {
      row.boxes.push(box);
      row.w += chip.gap + box.w;
      row.h = Math.max(row.h, box.h);
    } else {
      rows.push({ boxes: [box], w: box.w, h: box.h });
    }
  }
  const rowGap = 10;
  return {
    w: Math.max(0, ...rows.map((row) => row.w)),
    h: rows.reduce((sum, row) => sum + row.h, 0) + rowGap * Math.max(0, rows.length - 1),
    draw(x, y) {
      const g = el("g");
      let top = y;
      for (const row of rows) {
        let left = x;
        row.boxes.forEach((box, i) => {
          if (i > 0) {
            g.append(el("path", { class: "link", d: `M${left - chip.gap + 3} ${top + row.h / 2} h${chip.gap - 6}` }));
          }
          g.append(box.draw(left, top + (row.h - box.h) / 2));
          left += box.w + chip.gap;
        });
        top += row.h + rowGap;
      }
      return g;
    },
  };
}

function loopBox(loop: LoopNode, width: number): Box {
  const pad = 10;
  const head = 20;
  const label = loop.note === "" ? loop.name : `${loop.name} · ${loop.note}`;
  const inner = flow(loop.steps.map(stepBox), width - pad * 2);
  const w = Math.min(width, Math.max(inner.w, widthOf(label, 11) + 28) + pad * 2);
  const h = pad + head + inner.h + pad;
  return {
    w,
    h,
    draw(x, y) {
      const g = el("g", { class: `loop s-${loop.state}` });
      g.append(el("title", {}, `${loop.name}: ${stateText[loop.state]}${loop.note === "" ? "" : `, ${loop.note}`}`));
      g.append(el("rect", { class: "loop-box", x, y, width: w, height: h, rx: 14 }));
      g.append(icon(loop.state, x + pad + 6, y + pad + 7, 6));
      const text = el("text", { class: "loop-name", x: x + pad + 17, y: y + pad + 11 }, loop.name);
      if (loop.note !== "") {
        text.append(el("tspan", { class: "chip-note" }, ` · ${loop.note}`));
      }
      g.append(text, inner.draw(x + pad, y + pad + head));
      return g;
    },
  };
}

function nodeBox(node: Node, width: number): Box {
  return node.kind === "step" ? stepBox(node) : loopBox(node, width);
}

function phaseBox(phase: Phase, w: number): Box {
  const h = 54;
  return {
    w,
    h,
    draw(x, y) {
      const g = el("g", { class: `phase s-${phase.state}`, "data-phase": phase.id });
      g.append(el("title", {}, `${phase.title}: ${stateText[phase.state]}${phase.note === "" ? "" : `, ${phase.note}`}`));
      g.append(el("rect", { class: "phase-box", x, y, width: w, height: h, rx: 14 }));
      g.append(icon(phase.state, x + 24, y + h / 2, 11));
      g.append(el("text", { class: "phase-title", x: x + 44, y: y + 23 }, phase.title));
      g.append(el("text", { class: "phase-state", x: x + 44, y: y + 40 }, stateText[phase.state]));
      // The address comes from another site: only an http address becomes a link.
      if (!/^https?:\/\//i.test(phase.url)) {
        return g;
      }
      const a = el("a", { href: phase.url, target: "_blank", rel: "noopener noreferrer" });
      a.append(g);
      return a;
    },
  };
}

/** The graph of a run, width units wide. Its height follows from what it shows. */
export function graph(workflow: Workflow, width: number): SVGSVGElement {
  const gap = 26;
  const count = workflow.phases.length;
  // A phase is as wide as its words need, and the phases share what is left.
  const needs = workflow.phases.map((phase) => 44 + Math.max(widthOf(phase.title, 13), widthOf(stateText[phase.state], 11)) + 10);
  const spare = Math.max(0, width - gap * (count - 1) - needs.reduce((sum, need) => sum + need, 0)) / count;
  // Too narrow for the words: every phase gives up its share, and a title may be cut.
  const fit = Math.min(1, (width - gap * (count - 1)) / needs.reduce((sum, need) => sum + need, 0));
  const widths = needs.map((need) => need * fit + spare);
  const lefts = widths.map((_, i) => widths.slice(0, i).reduce((sum, w) => sum + w + gap, 0));
  const svg = el("svg", { class: "graph", role: "img", width: "100%" });
  svg.setAttribute("aria-label", workflow.phases.map((phase) => `${phase.title} ${stateText[phase.state]}`).join(", "));

  const top = 2;
  let bottom = top;
  workflow.phases.forEach((phase, i) => {
    const box = phaseBox(phase, widths[i]);
    const x = lefts[i];
    if (i > 0) {
      // The line to this phase is solid when the phase before it passed.
      const done = workflow.phases[i - 1].state === "passed";
      svg.append(el("path", { class: done ? "link done" : "link", d: `M${x - gap + 4} ${top + box.h / 2} h${gap - 12}` }));
      svg.append(el("path", { class: done ? "arrow done" : "arrow", d: `M${x - 9} ${top + box.h / 2 - 4} l5 4 l-5 4` }));
    }
    svg.append(box.draw(x, top));
    bottom = top + box.h;
  });

  // The steps of the factory, below the phase that runs them.
  const index = workflow.phases.findIndex((phase) => phase.nodes.length > 0);
  if (index >= 0) {
    const pad = 12;
    const lane = flow(
      workflow.phases[index].nodes.map((node) => nodeBox(node, width - pad * 2)),
      width - pad * 2,
    );
    const stem = lefts[index] + 24;
    const laneTop = bottom + 14;
    svg.append(el("path", { class: "link", d: `M${stem} ${bottom + 2} v10` }));
    svg.append(el("rect", { class: "lane", x: 0.5, y: laneTop, width: width - 1, height: lane.h + pad * 2, rx: 16 }));
    svg.append(lane.draw(pad, laneTop + pad));
    bottom = laneTop + lane.h + pad * 2;
  }

  svg.setAttribute("viewBox", `0 0 ${width} ${bottom + 2}`);
  return svg;
}
