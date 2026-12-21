import { safeLink } from "../settings/settings";
import { graph } from "../workflow/graph";
import type { Link, Problem, Workflow } from "../workflow/model";

// The panel on the page of a ticket: a card docked at the edge of the
// window, which folds to a small mark and opens the graph as an overlay
// over the ticket (UC-0801, UC-0802). It only shows what it is given, and
// tells its handlers what the person did.

export interface Shown {
  key: string;
  summary: string;
}

export type View =
  | { kind: "hidden" }
  /** The settings lack something. */
  | { kind: "setup"; message: string }
  /** A ticket with no run: the button, and what the last try said. */
  | { kind: "idle"; ticket: Shown; target: string; problem?: Problem }
  /** A ticket with a run. The problem says why the state is not newer. */
  | { kind: "run"; ticket: Shown; workflow: Workflow; problem?: Problem };

export interface Handlers {
  /** The person pressed the button: the only way a ticket is sent (BR-0803). */
  start(): void;
  settings(): void;
  fold?(folded: boolean): void;
}

type Child = Node | string | null | false | undefined;

function h<K extends keyof HTMLElementTagNameMap>(tag: K, attrs: Record<string, string> = {}, ...children: Child[]): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(attrs)) {
    node.setAttribute(key, value);
  }
  node.append(...children.filter((child): child is Node | string => child !== null && child !== false && child !== undefined));
  return node;
}

/** A small icon, drawn as lines. */
function glyph(paths: string, viewBox = "0 0 16 16"): SVGSVGElement {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", viewBox);
  svg.setAttribute("fill", "none");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "1.6");
  svg.setAttribute("stroke-linecap", "round");
  svg.setAttribute("stroke-linejoin", "round");
  svg.setAttribute("aria-hidden", "true");
  for (const d of paths.split("|")) {
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute("d", d);
    svg.append(path);
  }
  return svg;
}

const icons = {
  fold: () => glyph("M4 6.5l4 4 4-4"),
  open: () => glyph("M9.5 2.5h4v4|M13.5 2.5L9 7|M6.5 13.5h-4v-4|M2.5 13.5L7 9"),
  close: () => glyph("M4 4l8 8|M12 4l-8 8"),
  out: () => glyph("M6.5 3.5h-3v9h9v-3|M9.5 3h3.5v3.5|M13 3L7.5 8.5"),
  branch: () => glyph("M5 3.5v9|M11 3.5v2.2c0 2-6 1.6-6 4|M5 2.2a1.3 1.3 0 100 2.6 1.3 1.3 0 000-2.6|M11 2.2a1.3 1.3 0 100 2.6 1.3 1.3 0 000-2.6|M5 11.2a1.3 1.3 0 100 2.6 1.3 1.3 0 000-2.6"),
  busy: () => glyph("M8 2.5a5.5 5.5 0 105.5 5.5"),
};

/** The mark of the factory: three building blocks. */
function logo(): SVGSVGElement {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", "0 0 20 20");
  svg.setAttribute("class", "logo");
  svg.setAttribute("aria-hidden", "true");
  const block = (x: number, y: number, fill: string) => {
    const rect = document.createElementNS("http://www.w3.org/2000/svg", "rect");
    for (const [key, value] of Object.entries({ x, y, width: 8.5, height: 8.5, rx: 2.4, fill })) {
      rect.setAttribute(key, String(value));
    }
    return rect;
  };
  svg.append(block(1, 10.5, "#004b5a"), block(10.5, 10.5, "#004b5a"), block(5.75, 1, "#ffcc00"));
  return svg;
}

function play(): SVGSVGElement {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", "0 0 12 12");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
  path.setAttribute("d", "M3.2 1.6v8.8L10.4 6z");
  path.setAttribute("fill", "currentColor");
  svg.append(path);
  return svg;
}

/** How long a run has been at work, in a few words. */
export function since(startedAt: string, now: Date): string {
  const minutes = Math.floor((now.getTime() - new Date(startedAt).getTime()) / 60000);
  if (!Number.isFinite(minutes) || minutes < 1) {
    return "just started";
  }
  if (minutes < 60) {
    return `for ${minutes} min`;
  }
  return `for ${Math.floor(minutes / 60)} h ${minutes % 60} min`;
}

const headlines: Record<Workflow["outcome"], string> = {
  working: "At work",
  passed: "Ready for review",
  failed: "Failed",
};

export class Panel {
  private view: View = { kind: "hidden" };
  private folded: boolean;
  private overlay = false;
  /** Set by the click on the button, until the next view comes: one click sends one ticket. */
  private starting = false;
  private readonly onKey = (event: KeyboardEvent) => {
    if (event.key === "Escape" && this.overlay) {
      event.stopPropagation();
      this.closeOverlay();
    }
  };

  constructor(
    private readonly root: HTMLElement,
    private readonly handlers: Handlers,
    options: { folded?: boolean; now?: () => Date } = {},
  ) {
    this.folded = options.folded ?? false;
    this.now = options.now ?? (() => new Date());
    this.root.addEventListener("keydown", this.onKey);
  }

  private readonly now: () => Date;

  show(view: View): void {
    // The same state again, within the same minute, changes nothing on the page.
    const drawn = JSON.stringify([view, Math.floor(this.now().getTime() / 60000)]);
    const same = drawn === this.drawn && !this.starting;
    this.drawn = drawn;
    this.view = view;
    this.starting = false;
    if (view.kind !== "run") {
      this.overlay = false;
    }
    if (!same) {
      this.render();
    }
  }

  /** What the last show drew, and which parts were on the page: a part moves in only when it is new. */
  private drawn = "";
  private had = { dock: "", sheet: false };

  private render(): void {
    // The panel is drawn anew for each state. The focus stays where it was.
    const active = (this.root.getRootNode() as Document | ShadowRoot).activeElement;
    const focused = active instanceof HTMLElement ? active.dataset.id : undefined;
    const scrolled = [".card", ".sheet"].map((part) => this.root.querySelector(part)?.scrollTop ?? 0);
    this.root.replaceChildren();
    const view = this.view;
    const had = this.had;
    this.had = { dock: "", sheet: false };
    if (view.kind === "hidden") {
      return;
    }
    const dock = h("div", { class: "dock" });
    const docked = this.folded ? this.pill(view) : this.card(view);
    this.had.dock = this.folded ? "pill" : "card";
    docked.classList.toggle("enter", had.dock !== this.had.dock);
    dock.append(docked);
    this.root.append(dock);
    if (this.overlay && view.kind === "run") {
      const scrim = this.sheet(view);
      this.had.sheet = true;
      scrim.classList.toggle("enter", !had.sheet);
      this.root.append(scrim);
    }
    [".card", ".sheet"].forEach((part, i) => {
      const node = this.root.querySelector(part);
      if (node) {
        node.scrollTop = scrolled[i];
      }
    });
    if (focused !== undefined) {
      this.root.querySelector<HTMLElement>(`[data-id="${focused}"]`)?.focus();
    }
  }

  private button(id: string, label: string, icon: SVGSVGElement, act: () => void): HTMLButtonElement {
    const button = h("button", { type: "button", class: "ghost", "aria-label": label, title: label, "data-id": id }, icon);
    button.addEventListener("click", act);
    return button;
  }

  private head(key: string, ...buttons: Child[]): HTMLElement {
    return h(
      "header",
      { class: "head" },
      logo(),
      h("span", { class: "brand" }, "Baukasten Factory"),
      key !== "" && h("span", { class: "key" }, key),
      h("span", { class: "spacer" }),
      ...buttons,
    );
  }

  private setFolded(folded: boolean): void {
    this.folded = folded;
    this.handlers.fold?.(folded);
    this.render();
    this.root.querySelector<HTMLElement>(folded ? '[data-id="unfold"]' : '[data-id="fold"]')?.focus();
  }

  private pill(view: Exclude<View, { kind: "hidden" }>): HTMLElement {
    const label = view.kind === "setup" ? "Set up" : view.kind === "idle" ? view.ticket.key : `${view.ticket.key}`;
    const pill = h("button", { type: "button", class: "pill", "data-id": "unfold", "aria-label": "Show the panel of Baukasten Factory" }, logo(), label);
    if (view.kind === "run") {
      pill.append(h("span", { class: `badge ${view.workflow.outcome}` }, headlines[view.workflow.outcome]));
    }
    pill.addEventListener("click", () => this.setFolded(false));
    return pill;
  }

  private startButton(label: string, kind: "go" | "again"): HTMLButtonElement {
    const busy = this.starting;
    const button = h("button", { type: "button", class: kind, "data-id": "start" });
    if (kind === "go") {
      button.append(h("span", { class: "spark" }, busy ? icons.busy() : play()));
    }
    button.append(busy ? "Starting…" : label);
    if (busy) {
      button.disabled = true;
      button.setAttribute("aria-busy", "true");
    }
    button.addEventListener("click", () => {
      if (this.starting) {
        return;
      }
      this.starting = true;
      this.render();
      this.handlers.start();
    });
    return button;
  }

  private trouble(problem: Problem, kind: "alert" | "note"): HTMLElement {
    const box = h("div", { class: kind, role: kind === "alert" ? "alert" : "status" }, h("span", {}, problem.message));
    if (problem.link) {
      box.append(this.anchor(problem.link, ""));
    }
    if (problem.settings) {
      const open = h("button", { type: "button", class: "linkish", "data-id": "settings" }, "Open the settings");
      open.addEventListener("click", () => this.handlers.settings());
      box.append(open);
    }
    return box;
  }

  private anchor(link: Link, cls: string): HTMLAnchorElement {
    // The address comes from another site: only an http address becomes a link.
    const a = h("a", { href: safeLink(link.url) || "#", target: "_blank", rel: "noopener noreferrer" }, link.label);
    if (cls !== "") {
      a.className = cls;
      a.append(icons.out());
    }
    return a;
  }

  private card(view: Exclude<View, { kind: "hidden" }>): HTMLElement {
    const fold = this.button("fold", "Fold the panel", icons.fold(), () => this.setFolded(true));
    const card = h("section", { class: "card", "aria-label": "Baukasten Factory" });
    if (view.kind === "setup") {
      card.append(this.head("", fold), h("div", { class: "body" }, this.trouble({ message: view.message, settings: true }, "note")));
      return card;
    }
    if (view.kind === "idle") {
      card.append(
        this.head(view.ticket.key, fold),
        h(
          "div",
          { class: "body" },
          h("h2", { class: "title" }, view.ticket.summary),
          view.target !== "" && h("p", { class: "target" }, icons.branch(), view.target),
          view.problem && !this.starting && this.trouble(view.problem, "alert"),
          this.startButton("Start implementation", "go"),
        ),
      );
      return card;
    }
    const open = this.button("overlay", "Show the graph over the ticket", icons.open(), () => this.openOverlay());
    card.append(this.head(view.ticket.key, open, fold), h("div", { class: "body" }, ...this.run(view, 408)));
    return card;
  }

  /** What a run shows, in the card and in the overlay. */
  private run(view: Extract<View, { kind: "run" }>, width: number): Child[] {
    const { workflow } = view;
    const last = workflow.links.at(-1);
    return [
      h(
        "p",
        { class: "headline" },
        h("span", { class: `badge ${workflow.outcome}` }, headlines[workflow.outcome]),
        workflow.outcome === "working" && h("span", { class: "since" }, since(workflow.startedAt, this.now())),
      ),
      graph(workflow, width),
      workflow.message !== "" && h("p", { class: "message" }, workflow.message),
      view.problem && this.trouble(view.problem, "note"),
      workflow.note !== "" && this.trouble({ message: workflow.note }, "note"),
      h(
        "div",
        { class: "links" },
        // The merge request is where the person goes next: it stands out.
        ...workflow.links.map((link) => this.anchor(link, link === last && workflow.outcome === "passed" ? "out main" : "out")),
      ),
      workflow.outcome !== "working" && this.startButton("Start again", "again"),
    ];
  }

  private sheet(view: Extract<View, { kind: "run" }>): HTMLElement {
    const close = this.button("close", "Close", icons.close(), () => this.closeOverlay());
    const sheet = h(
      "div",
      { class: "sheet", role: "dialog", "aria-modal": "true", "aria-label": `The run of ${view.ticket.key}` },
      this.head(view.ticket.key, close),
      h("h2", { class: "title" }, view.ticket.summary),
      ...this.run(view, 820),
    );
    const scrim = h("div", { class: "scrim" }, sheet);
    scrim.addEventListener("click", (event) => {
      if (event.target === scrim) {
        this.closeOverlay();
      }
    });
    return scrim;
  }

  private openOverlay(): void {
    this.overlay = true;
    this.render();
    this.root.querySelector<HTMLElement>('[data-id="close"]')?.focus();
  }

  private closeOverlay(): void {
    this.overlay = false;
    this.render();
    this.root.querySelector<HTMLElement>('[data-id="overlay"]')?.focus();
  }
}
