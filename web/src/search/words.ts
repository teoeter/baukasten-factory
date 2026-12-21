// The sentences and the addresses of what the search finds. The web API
// says what can be done and what matches: the web UI knows where it leads.
import type { Found, FoundAction, FoundStep, RunCost } from "../api/types";
import type { Tone } from "../ui/Chip";
import { count, money } from "../ui/format";

/** One line of the search: what it says, what stands beside it, and where it leads. */
export interface Result {
  key: string;
  text: string;
  /** The state of a run or of a step, as a chip. */
  chip?: { text: string; tone: Tone };
  /** The words at the end of the line: a cost, a loop, what opening it does. */
  hint: string;
  to: string;
}

/** A group of results under one title. */
export interface Group {
  title: string;
  results: Result[];
}

const run = (id: string) => `/runs/${encodeURIComponent(id)}`;

/** What a person can do, as a sentence that starts with what is done. */
export function actionOf(action: FoundAction): Result {
  switch (action.kind) {
    case "decide": {
      const text =
        action.wait === "approval" ? `Approve the gate of ${action.step}` : action.wait === "gate" ? `Decide what happens after ${action.step} failed` : "Raise the cost limit of a run that stopped";
      return { key: `decide ${action.run}`, text: `${text}: ${action.title}`, chip: { text: "Waits for you", tone: "wait" }, hint: "Opens the decision", to: `/inbox/${encodeURIComponent(action.run)}` };
    }
    case "start":
      return { key: "start", text: "Start a new run", hint: "Opens the sheet", to: "/new" };
    case "stop":
      return { key: `stop ${action.run}`, text: "Stop this run after the current step", hint: action.title, to: `${run(action.run)}/stop` };
    case "pack":
      return { key: "pack", text: "Pack a skill onto a block", hint: "Opens the design", to: "/design" };
  }
}

/** How a run stands, in the words of a chip. */
export function standsOf(r: RunCost): { text: string; tone: Tone } {
  if (r.wait === "approval") {
    return { text: "Awaiting approval", tone: "wait" };
  }
  if (r.wait === "budget") {
    return { text: "Cost limit", tone: "bad" };
  }
  switch (r.status) {
    case "running":
      return { text: "Works now", tone: "rest" };
    case "completed":
      return { text: "Completed", tone: "ok" };
    case "stopped":
      return { text: "Stopped", tone: "rest" };
    case "awaiting-approval":
      return { text: "Awaiting approval", tone: "wait" };
    default:
      return { text: r.step ? `Failed at ${r.step}` : "Failed", tone: "bad" };
  }
}

function stepOf(s: FoundStep): Result {
  const chip: Result["chip"] =
    s.state === "works" || s.state === "loop"
      ? { text: "Works now", tone: "rest" }
      : s.state === "awaiting-approval"
        ? { text: "Waits for a person", tone: "wait" }
        : s.state === "failed"
          ? { text: "Failed", tone: "bad" }
          : s.state === "passed"
            ? { text: "Passed", tone: "ok" }
            : undefined;
  const checks = s.checks > 0 ? ` · ${count(s.checks, "check")}` : "";
  return { key: `step ${s.loop}/${s.step}`, text: s.step, chip, hint: `${s.loop} loop${checks}`, to: s.run ? run(s.run) : "/design" };
}

/** What the search found, in the groups and the order of the list. A group without a result is left out. */
export function groupsOf(found: Found): Group[] {
  const groups: Group[] = [
    { title: "Do", results: found.actions.map(actionOf) },
    { title: "Runs", results: found.runs.map((r) => ({ key: `run ${r.id}`, text: r.title || r.id, chip: standsOf(r), hint: money(r.cost_usd), to: run(r.id) })) },
    { title: found.steps.some((s) => s.run) ? "Steps of the newest run" : "Steps of the factory", results: found.steps.map(stepOf) },
    { title: "Modules", results: found.packages.map((p) => ({ key: `module ${p.name}`, text: p.name, hint: p.description, to: `/design/packages/${encodeURIComponent(p.name)}` })) },
  ];
  return groups.filter((g) => g.results.length > 0);
}
