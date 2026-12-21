// The sentences of the design. In the web UI a step is a block, a component
// is a brick and a package is a module, as the UX specification says.
import type { Factory, FactoryStep, InstalledPackage, OnePackage, PackageCheck, PackageComponent, StepRef } from "../api/types";
import { keyOf, walk } from "../api/types";
import type { Brick, Mark } from "../map/FactoryMap";
import { count, listOf, word } from "../ui/format";

/** What a block says below its name: the checks of its gate. */
export function labelOf(step: FactoryStep): string {
  if (step.checks.length === 0) {
    return "no check";
  }
  if (step.checks.every((c) => c.type === "approval")) {
    return "a person";
  }
  return count(step.checks.length, "check");
}

/** The marks of the design: a block shows the checks of its gate, and no state of a run. */
export function marksOf(steps: FactoryStep[]): Record<string, Mark> {
  const marks: Record<string, Mark> = {};
  for (const step of walk(steps)) {
    marks[keyOf(step)] = { state: "todo", label: labelOf(step), plain: true };
  }
  return marks;
}

/** What the map writes into a loop: its name, and that it runs once for each task when it does. */
export function notesOf(steps: FactoryStep[]): Record<string, { title: string; detail?: string }> {
  const notes: Record<string, { title: string; detail?: string }> = {};
  for (const step of steps) {
    if (step.runs_loop) {
      notes[keyOf(step)] = { title: `${step.runs_loop} loop`, detail: step.per_task ? "Once for each task of the plan" : undefined };
    }
  }
  return notes;
}

/** How a marketplace is named: by its address when that is short, as owner/repo is, and else by its name. */
export function marketOf(market: { name: string; source: string }): string {
  return /^[\w.-]+(\/[\w.-]+){1,2}$/.test(market.source) ? market.source : market.name;
}

/** The modules above each block. With a focus that module is marked and the others are dimmed. */
export function bricksOf(steps: FactoryStep[], focus?: string): Record<string, Brick[]> {
  const out: Record<string, Brick[]> = {};
  for (const step of walk(steps)) {
    out[keyOf(step)] = step.packages.map((p) => ({ name: p.name, tone: focus === undefined ? undefined : p.name === focus ? "on" : "dim" }));
  }
  return out;
}

/** "2 loops · 10 steps" */
export function shapeOf(factory: Factory): string {
  const steps = walk(factory.steps);
  const loops = new Set(steps.map((s) => s.loop));
  return `${count(loops.size, "loop")} · ${count(steps.length, "step")}`;
}

/** One brick on a block: its id, its type and its module. */
export interface BrickRow {
  id: string;
  type: string;
  module: string;
}

export function rowsOf(step: FactoryStep): BrickRow[] {
  return step.packages.flatMap((p) => p.components.map((c) => ({ id: c.id, type: c.type, module: p.name })));
}

// The types in the order a person reads a module: what guides the agent,
// what it runs, what checks it.
const types = ["skill", "instruction", "action", "validator", "judge", "approval"];

/** "1 skill · 2 validators · 3 judges" */
export function countsOf(components: { type: string }[]): string {
  const parts = types
    .map((type) => [type, components.filter((c) => c.type === type).length] as const)
    .filter(([, n]) => n > 0)
    .map(([type, n]) => count(n, type));
  return parts.join(" · ");
}

/** "Sits on specify, verify, review" */
export function sitsOn(steps: StepRef[]): string {
  return steps.length === 0 ? "Sits on no block of this factory" : `Sits on ${steps.map((s) => s.step).join(", ")}`;
}

/** The type of a brick, with the threshold of a judge. */
export function kindOf(component: PackageComponent): string {
  return component.threshold > 0 ? `${component.type}, needs ${component.threshold.toFixed(2)}` : component.type;
}

/** The check of a module that failed most often, by its share of failures. */
export function worstOf(checks: PackageCheck[]): PackageCheck | undefined {
  const failed = checks.filter((c) => c.failed > 0);
  return failed.sort((a, b) => b.failed / b.ran - a.failed / a.ran)[0];
}

/** What the runs say about a module, below the headline of its worst check. */
export function detailOf(module: OnePackage, check: PackageCheck): string {
  const parts: string[] = [];
  if (check.mean_score !== null) {
    parts.push(`Mean score ${check.mean_score.toFixed(2)}, needs ${check.threshold.toFixed(2)}.`);
  }
  const finding = module.findings.find((f) => f.check === check.check && f.key !== "" && f.count > 1);
  if (finding) {
    parts.push(`Its finding “${finding.key}” came back ${finding.count === 2 ? "twice" : `${word(finding.count)} times`}.`);
  }
  return parts.join(" ");
}

/** What removing a module breaks. Empty when nothing requires it. */
export function removalOf(module: InstalledPackage): string {
  const needs = [...module.required_by, ...module.required_at.map((s) => `the block ${s.step}`)];
  if (module.factory) {
    return "This module ships the factory definition. Without it the workspace has no factory.";
  }
  if (needs.length === 0) {
    return "";
  }
  const verb = needs.length === 1 ? "requires" : "require";
  const until = module.required_by.length > 0 ? ` until ${listOf(module.required_by)} ${module.required_by.length === 1 ? "goes" : "go"} too` : "";
  const first = listOf(needs);
  return `${first.charAt(0).toUpperCase()}${first.slice(1)} ${verb} this module. Removing it makes the factory not valid${until}.`;
}

/** What a change of the packages says when it is done. */
export function commitOf(change: { commit: string }): string {
  return change.commit ? `Commit ${change.commit.slice(0, 7)} holds the change alone.` : "No commit was made.";
}
