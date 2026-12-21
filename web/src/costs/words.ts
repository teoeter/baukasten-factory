// The words that the costs put on a run, its steps and the list of all
// runs. They are the words of the artboard "Costs on the map". No rule of
// the factory is here: each word says what the web API gave.
import type { Costs, FactoryStep, Limits, Run, RunCost, RunStep } from "../api/types";
import { keyOf, walk } from "../api/types";
import { count, money, word } from "../ui/format";

/** The head of the costs of one run: $0.64 of a limit of $34.00. */
export function headOf(run: Run): string {
  return run.limit_usd > 0 ? `${money(run.cost_usd)} of a limit of ${money(run.limit_usd)}` : `${money(run.cost_usd)}, and no limit`;
}

/** How much of its limit a run spent: 2% of its limit. Empty without a limit. */
export function shareOf(run: { cost_usd: number; limit_usd: number }): string {
  return run.limit_usd > 0 ? `${Math.round((run.cost_usd / run.limit_usd) * 100)}% of its limit` : "";
}

/** The agent sessions of a run. */
export function sessionsOf(run: Run): number {
  return run.steps.reduce((n, s) => n + s.sessions, 0);
}

function stepOf(run: Run, step: FactoryStep): RunStep | undefined {
  return run.steps.find((s) => keyOf(s) === keyOf(step));
}

/**
 * The words below the name of a step on the map of the costs: what its
 * sessions cost, the passes of the loop that it runs, or why it costs
 * nothing.
 */
export function labelOf(step: FactoryStep, run: Run): string {
  const at = stepOf(run, step);
  if (at && at.sessions > 0) {
    return money(at.cost_usd);
  }
  if (step.runs_loop) {
    return at && at.passes > 0 ? count(at.passes, "pass", "passes") : "to do";
  }
  if (!step.agent) {
    return step.checks.some((c) => c.type === "approval") ? "a person" : "no agent";
  }
  return at?.state === "skipped" ? "skipped" : "to do";
}

/**
 * The share of each step that cost something, against the step that cost
 * the most. The map draws it as a bar under the step.
 */
export function barsOf(run: Run): Record<string, number> {
  const most = Math.max(0, ...run.steps.map((s) => s.cost_usd));
  const bars: Record<string, number> = {};
  for (const s of run.steps) {
    if (most > 0 && s.cost_usd > 0) {
      bars[keyOf(s)] = s.cost_usd / most;
    }
  }
  return bars;
}

/** The step that cost the most: implement, $0.27 in two passes of the loop. Empty when no step cost anything. */
export function dearestOf(steps: FactoryStep[], run: Run): string {
  let top: RunStep | undefined;
  for (const s of run.steps) {
    if (s.cost_usd > 0 && (!top || s.cost_usd > top.cost_usd)) {
      top = s;
    }
  }
  if (!top) {
    return "";
  }
  const inLoop = walk(steps).some((s) => s.steps.some((child) => keyOf(child) === keyOf(top)));
  const how = inLoop && top.passes > 1 ? `${word(top.passes)} passes of the loop` : count(top.sessions, "session");
  return `${top.step}, ${money(top.cost_usd)} in ${how}.`;
}

/** What to write into the loop of a step: the task at work, and what the steps of the loop cost. */
export function loopOf(step: FactoryStep, run: Run): string {
  const cost = walk(step.steps).reduce((sum, s) => sum + (stepOf(run, s)?.cost_usd ?? 0), 0);
  const task = run.task && run.task.step === keyOf(step) ? `Task ${run.task.index} of ${run.task.total} · ` : "";
  return `${task}${money(cost)} in the loop${run.status === "running" ? " so far" : ""}`;
}

/** The sentence under what all runs spent: 4 runs, 35 agent sessions. One run reached its limit. */
export function sumOf(costs: Costs): { text: string; waits: string } {
  const text = `${count(costs.runs.length, "run")}, ${count(costs.sessions, "agent session")}.`;
  if (costs.at_limit === 0) {
    return { text, waits: "" };
  }
  return {
    text: `${text} ${costs.at_limit === 1 ? "One run" : `${word(costs.at_limit).replace(/^./, (c) => c.toUpperCase())} runs`} reached ${costs.at_limit === 1 ? "its limit" : "their limit"} and`,
    waits: costs.at_limit === 1 ? "waits for a decision" : "wait for a decision",
  };
}

/** Where a run stands, in the list of all runs. */
export function standOf(run: RunCost): string {
  const at = run.step ? ` at ${run.step}` : "";
  switch (run.wait) {
    case "budget":
      return `Stopped at its limit${at}`;
    case "approval":
      return "Waits for approval";
    case "gate":
      return `Failed${at}`;
  }
  switch (run.status) {
    case "running":
      return "Works now";
    case "completed":
      return "Completed";
    case "stopped":
      return `Stopped${at}`;
    case "awaiting-approval":
      return "Waits for approval";
    case "failed":
      return run.reason === "budget" ? `Stopped at its limit${at}, and was left` : `Failed${at}`;
  }
}

/** The cost of a run against its limit, in the list of all runs. */
export function againstOf(run: RunCost): string {
  return run.limit_usd > 0 ? `${money(run.cost_usd)} of ${money(run.limit_usd)}` : `${money(run.cost_usd)}, no limit`;
}

/** Where the limits come from, under the form of the budget. */
export function fromOf(limits: Limits): string {
  switch (limits.from) {
    case "workspace":
      return `From ${limits.file} of the workspace.`;
    case "package":
      return `From the runner settings of the package of the factory. Saving writes ${limits.file} of the workspace and keeps every other setting.`;
    case "none":
      return `The workspace has no ${limits.file} yet. Saving writes one.`;
  }
}

/**
 * Reads what a person wrote into a field of the budget. An empty field is
 * zero: no limit. Text that is no number, or a number below zero, is not a
 * limit.
 */
export function amountOf(text: string): number | undefined {
  const trimmed = text.trim();
  if (trimmed === "") {
    return 0;
  }
  const value = Number(trimmed);
  return Number.isFinite(value) && value >= 0 ? value : undefined;
}

/** A limit as a field shows it. No limit is an empty field. */
export function fieldOf(usd: number): string {
  return usd > 0 ? String(usd) : "";
}
