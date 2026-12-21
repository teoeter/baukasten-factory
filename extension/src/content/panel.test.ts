import { beforeEach, expect, test, vi } from "vitest";
import type { Workflow } from "../workflow/model";
import { Panel, since, type View } from "./panel";

const ticket = { key: "SHOP-12", summary: "Customers can cancel an order" };
const working: Workflow = {
  title: "SHOP-12: Customers can cancel an order",
  runId: "20261219-101500-a1b2",
  startedAt: "2026-12-19T10:15:00Z",
  outcome: "working",
  message: "The factory works at the step specify.",
  phases: [
    { id: "produce", title: "Produce", state: "working", note: "", url: "https://gitlab.example.com/j/1", nodes: [{ kind: "step", name: "specify", state: "working", note: "" }] },
    { id: "gates", title: "Gates", state: "waiting", note: "", url: "", nodes: [] },
    { id: "merge-request", title: "Merge request", state: "waiting", note: "", url: "", nodes: [] },
  ],
  links: [{ label: "Pipeline", url: "https://gitlab.example.com/p/41" }],
  note: "",
};
const idle: View = { kind: "idle", ticket, target: "shop/orders · main" };

let root: HTMLElement;
const handlers = { start: vi.fn(), settings: vi.fn(), fold: vi.fn() };
const panel = (folded = false) => new Panel(root, handlers, { folded, now: () => new Date("2026-12-19T10:27:30Z") });
const text = (selector: string) => root.querySelector(selector)?.textContent ?? null;
const click = (selector: string) => root.querySelector<HTMLElement>(selector)!.click();

beforeEach(() => {
  document.body.innerHTML = "";
  root = document.body.appendChild(document.createElement("div"));
  vi.clearAllMocks();
});

test("a ticket shows the button Start implementation", () => {
  panel().show(idle);

  expect(text(".key")).toBe("SHOP-12");
  expect(text(".title")).toBe("Customers can cancel an order");
  expect(text(".target")).toBe("shop/orders · main");
  expect(text(".go")).toBe("Start implementation");
  // To show a ticket starts nothing (BR-0803).
  expect(handlers.start).not.toHaveBeenCalled();
});

test("the button sends the ticket once", () => {
  panel().show(idle);

  click(".go");
  click(".go");

  expect(handlers.start).toHaveBeenCalledTimes(1);
  expect(text(".go")).toBe("Starting…");
  expect(root.querySelector<HTMLButtonElement>(".go")!.disabled).toBe(true);
});

test("a start that failed says why, and the button is there again", () => {
  const p = panel();
  p.show(idle);
  click(".go");

  p.show({ ...idle, problem: { message: "Sign in to GitLab in this browser.", link: { label: "Sign in to GitLab", url: "https://gitlab.example.com/users/sign_in" } } });

  expect(text('[role="alert"] span')).toBe("Sign in to GitLab in this browser.");
  expect(root.querySelector('[role="alert"] a')?.getAttribute("href")).toBe("https://gitlab.example.com/users/sign_in");
  expect(root.querySelector<HTMLButtonElement>(".go")!.disabled).toBe(false);
});

test("settings that lack something show a way to the settings", () => {
  panel().show({ kind: "setup", message: "The address of GitLab is missing." });

  expect(text(".note span")).toBe("The address of GitLab is missing.");
  expect(root.querySelector(".go")).toBeNull();
  click('[data-id="settings"]');
  expect(handlers.settings).toHaveBeenCalledTimes(1);
});

test("a run shows its state, the graph, the message and the links", () => {
  panel().show({ kind: "run", ticket, workflow: working });

  expect(text(".badge")).toBe("At work");
  expect(text(".since")).toBe("for 12 min");
  expect(root.querySelectorAll(".card .graph .phase")).toHaveLength(3);
  expect(text(".message")).toBe("The factory works at the step specify.");
  expect([...root.querySelectorAll(".links a")].map((a) => `${a.textContent} ${a.getAttribute("href")}`)).toEqual(["Pipeline https://gitlab.example.com/p/41"]);
  // A run at work has no button (BR-0804).
  expect(root.querySelector('[data-id="start"]')).toBeNull();
});

test("a run that ended offers to start again", () => {
  const p = panel();
  p.show({ kind: "run", ticket, workflow: { ...working, outcome: "failed", message: "The run failed: gate inner/verify failed" } });

  expect(text(".badge")).toBe("Failed");
  expect(root.querySelector(".since")).toBeNull();
  click(".again");
  expect(handlers.start).toHaveBeenCalledTimes(1);

  p.show({
    kind: "run",
    ticket,
    workflow: { ...working, outcome: "passed", links: [...working.links, { label: "Merge request", url: "https://gitlab.example.com/mr/8" }] },
  });
  expect(text(".badge")).toBe("Ready for review");
  expect(root.querySelector(".out.main")?.textContent).toBe("Merge request");
});

test("a note says what went wrong beside the run", () => {
  panel().show({
    kind: "run",
    ticket,
    workflow: { ...working, note: "The comment on the ticket was not written: Jira does not let you comment on this ticket." },
    problem: { message: "Sign in to GitLab in this browser.", link: { label: "Sign in to GitLab", url: "https://gitlab.example.com/users/sign_in" } },
  });

  expect([...root.querySelectorAll(".note span")].map((n) => n.textContent)).toEqual([
    "Sign in to GitLab in this browser.",
    "The comment on the ticket was not written: Jira does not let you comment on this ticket.",
  ]);
});

test("a folded panel keeps the state of the run", () => {
  const p = panel();
  p.show({ kind: "run", ticket, workflow: working });

  click('[data-id="fold"]');

  expect(root.querySelector(".card")).toBeNull();
  expect(text(".pill")).toBe("SHOP-12At work");
  expect(handlers.fold).toHaveBeenLastCalledWith(true);

  // The state follows while the panel is folded.
  p.show({ kind: "run", ticket, workflow: { ...working, outcome: "passed" } });
  expect(text(".pill .badge")).toBe("Ready for review");

  click(".pill");
  expect(root.querySelectorAll(".card .graph")).toHaveLength(1);
  expect(handlers.fold).toHaveBeenLastCalledWith(false);
});

test("a panel that was folded before starts folded", () => {
  panel(true).show(idle);

  expect(root.querySelector(".card")).toBeNull();
  expect(text(".pill")).toBe("SHOP-12");
});

test("the graph opens as an overlay over the ticket", () => {
  const p = panel();
  p.show({ kind: "run", ticket, workflow: working });

  click('[data-id="overlay"]');

  const dialog = root.querySelector('[role="dialog"]')!;
  expect(dialog.getAttribute("aria-modal")).toBe("true");
  expect(dialog.getAttribute("aria-label")).toBe("The run of SHOP-12");
  expect(dialog.querySelector(".graph")?.getAttribute("viewBox")).toMatch(/^0 0 820 /);
  expect(document.activeElement?.getAttribute("data-id")).toBe("close");

  // The overlay follows the run while it is open.
  p.show({ kind: "run", ticket, workflow: { ...working, message: "The gates run again on a clean machine." } });
  expect(root.querySelector('[role="dialog"] .message')?.textContent).toBe("The gates run again on a clean machine.");

  // The escape key closes it, and the focus goes back to the button that opened it.
  root.querySelector('[data-id="close"]')!.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
  expect(root.querySelector('[role="dialog"]')).toBeNull();
  expect(document.activeElement?.getAttribute("data-id")).toBe("overlay");

  // A click beside the sheet closes it too.
  click('[data-id="overlay"]');
  click(".scrim");
  expect(root.querySelector('[role="dialog"]')).toBeNull();
});

test("a page without a ticket shows nothing", () => {
  const p = panel();
  p.show(idle);

  p.show({ kind: "hidden" });

  expect(root.childElementCount).toBe(0);
});

test("the time a run has been at work is said in a few words", () => {
  const now = new Date("2026-12-19T12:20:10Z");
  expect(since("2026-12-19T12:19:50Z", now)).toBe("just started");
  expect(since("2026-12-19T12:05:00Z", now)).toBe("for 15 min");
  expect(since("2026-12-19T10:15:00Z", now)).toBe("for 2 h 5 min");
});

test("a state that is shown again is not drawn again", () => {
  const p = panel();
  p.show({ kind: "run", ticket, workflow: working });
  const card = root.querySelector(".card");
  expect(card?.classList.contains("enter")).toBe(true);

  // The same state: the page keeps its nodes, so nothing moves or flickers.
  p.show({ kind: "run", ticket, workflow: structuredClone(working) });
  expect(root.querySelector(".card")).toBe(card);

  // A new state is drawn, and the card does not move in again.
  p.show({ kind: "run", ticket, workflow: { ...working, message: "The gates run again on a clean machine." } });
  expect(root.querySelector(".card")).not.toBe(card);
  expect(root.querySelector(".card")?.classList.contains("enter")).toBe(false);
});
