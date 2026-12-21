import type { Decision, Tally, Wait } from "../api/types";
import type { Tone } from "../ui/Chip";
import { clock, count, money, waited, word } from "../ui/format";

// The numbers in words are those of every view.
export { count, waited, word };

// The words of the inbox, as the UX specification writes them. A component
// shows what these functions give and holds no sentence of its own.

/** The loop and the step of a wait as one key. */
export function stepKey(wait: { loop: string; step: string }): string {
  return `${wait.loop}/${wait.step}`;
}

/** The name of a kind of wait, and how a chip shows it. */
export function kindOf(wait: Wait): { text: string; tone: Tone } {
  switch (wait.kind) {
    case "approval":
      return { text: "Approval", tone: "wait" };
    case "gate":
      return { text: "Escalation", tone: "bad" };
    case "budget":
      return { text: "Cost limit", tone: "bad" };
  }
}

function sameDay(a: Date, b: Date, timeZone?: string): boolean {
  const day = new Intl.DateTimeFormat("en-GB", { year: "numeric", month: "2-digit", day: "2-digit", timeZone });
  return day.format(a) === day.format(b);
}

/** Whether a moment is on the day of now. timeZone is for the tests. */
export function isToday(iso: string, now: Date, timeZone?: string): boolean {
  return sameDay(new Date(iso), now, timeZone);
}

/** A moment as a person says it: Today 12:17, Yesterday 10:31, 17 Dec 11:05. timeZone is for the tests. */
export function when(iso: string, now: Date, timeZone?: string): string {
  const at = new Date(iso);
  if (sameDay(at, now, timeZone)) {
    return `Today ${clock(iso, timeZone)}`;
  }
  if (sameDay(at, new Date(now.getTime() - 24 * 3600 * 1000), timeZone)) {
    return `Yesterday ${clock(iso, timeZone)}`;
  }
  const day = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", timeZone }).format(at);
  return `${day} ${clock(iso, timeZone)}`;
}

/** How often, in words: once, twice, three times. */
export function times(n: number): string {
  if (n === 1) {
    return "once";
  }
  return n === 2 ? "twice" : `${word(n)} times`;
}

/** A count that begins a sentence: Two files. */
export function countWord(n: number, one: string, many = `${one}s`): string {
  return `${capital(word(n))} ${n === 1 ? one : many}`;
}

function capital(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** A digest in its short form: 9f2c…e1a7. */
export function shortDigest(digest: string): string {
  const hex = digest.replace(/^sha256:/, "");
  return hex.length > 10 ? `${hex.slice(0, 4)}…${hex.slice(-4)}` : hex;
}

/** A score with two places: 0.52. */
export function score(value: number): string {
  return value.toFixed(2);
}

/** The name of a check without its package: wording. */
export function checkName(check: string): string {
  return check.includes("/") ? check.slice(check.indexOf("/") + 1) : check;
}

/** The question that a wait asks a person. */
export function questionOf(wait: Wait): string {
  switch (wait.kind) {
    case "approval":
      return wait.asks_again ? "Files changed after an approval. Approve again?" : `May this change pass ${wait.step}?`;
    case "gate":
      return `${capital(wait.step)} failed ${times(Math.max(wait.attempts, 1))}. What now?`;
    case "budget":
      return wait.limit_usd > 0 ? `This run spent its ${money(wait.limit_usd)}. Raise the limit?` : "This run stopped at its cost limit. Raise the limit?";
  }
}

/** Why a run waits, in the sentences of the list. */
export function whyOf(wait: Wait): string {
  switch (wait.kind) {
    case "approval":
      return wait.asks_again
        ? `An approval counts for the content it was given for. Files have other content now, so the gate of ${wait.step} asks again.`
        : `Every blocking check of the gate passed, so the gate of ${wait.step} asks a person.`;
    case "gate":
      return wait.agent
        ? `The gate of ${wait.step} still failed after the last attempt. No agent has an attempt left, so a person takes the run over.`
        : `The gate of ${wait.step} failed, and no agent works at ${wait.step}, so a person takes the run over.`;
    case "budget":
      return `The run reached the cost limit of a run and stopped before a session of ${wait.step}.`;
  }
}

/**
 * The short line under the map: why the run stopped. changed is how many
 * files have other content than a person approved, when the view knows it.
 */
export function stoppedOf(wait: Wait, changed = 0): { label: string; text: string } {
  switch (wait.kind) {
    case "approval":
      return wait.asks_again
        ? { label: "Why it asks again", text: `An approval counts for the content it was given for. ${changed > 0 ? countWord(changed, "file has", "files have") : "Files have"} other content now.` }
        : { label: "Why it stopped", text: `Every blocking check passed, so the gate of ${wait.step} asks a person.` };
    case "gate":
      return {
        label: "Why it stopped",
        text: wait.agent
          ? `The gate of ${wait.step} failed ${times(Math.max(wait.attempts, 1))}. No agent has an attempt left.`
          : `The gate of ${wait.step} failed. No agent works at ${wait.step}.`,
      };
    case "budget":
      return { label: "Why it stopped", text: `The run reached its cost limit before a session of ${wait.step}.` };
  }
}

/** The check that fails, as a row says it: wording, 0.52 of 0.80. */
export function failingOf(wait: Wait): string {
  const name = checkName(wait.check);
  return wait.score !== null && wait.threshold !== null ? `${name}, ${score(wait.score)} of ${score(wait.threshold)}` : name;
}

/** The rows beside a wait in the list. timeZone is for the tests. */
export function rowsOf(wait: Wait, now: Date, timeZone?: string): [string, string][] {
  const since: [string, string] = ["Since", when(wait.since, now, timeZone).replace(/^[TY]/, (c) => c.toLowerCase())];
  switch (wait.kind) {
    case "approval":
      return [["Waits at", `the gate of ${wait.step}`], since, ["It covers", `${count(wait.files, "file")}, as they are now`]];
    case "gate":
      return [["Failed at", `the gate of ${wait.step}`], since, ...(wait.check ? ([[wait.score !== null ? "The judge that fails" : "The check that fails", failingOf(wait)]] as [string, string][]) : [])];
    case "budget":
      return [["Stopped at", `${wait.step}, in the ${wait.loop} loop`], since, ["Spent", `${money(wait.cost_usd)} in ${count(wait.sessions, "session")}`]];
  }
}

/** What a person can do about a wait. */
export function canOf(wait: Wait): string[] {
  switch (wait.kind) {
    case "approval":
      return [
        "Approve. The run goes on.",
        wait.agent
          ? `Reject with a reason. The agent of ${wait.step} works again with it.`
          : `Reject with a reason. No agent works at ${wait.step}, so the run fails.`,
      ];
    case "gate":
      return [
        "Repair the files yourself. The run continues at the gate.",
        ...(wait.agent ? [`Give the agent ${count(wait.max_attempts, "new attempt")}.`] : []),
        "Leave the run failed.",
      ];
    case "budget":
      return [`Raise the limit. The run continues at ${wait.step}.`, "Leave the run stopped. Nothing more is spent."];
  }
}

/** Where a run stands, for a screen reader: Four of five steps passed. The run waits at review. */
export function whereOf(wait: Wait): string {
  const stands = wait.kind === "approval" ? "waits at" : wait.kind === "gate" ? "failed at" : "stopped at";
  return `${capital(word(wait.steps_passed))} of ${word(wait.steps_total)} steps passed. The run ${stands} ${wait.step}.`;
}

/** The cost of a run against its limit: $0.58 of $10.00. */
export function costOf(wait: { cost_usd: number; limit_usd: number }): string {
  return wait.limit_usd > 0 ? `${money(wait.cost_usd)} of ${money(wait.limit_usd)}` : money(wait.cost_usd);
}

/** The head of the inbox: Three runs wait for you. */
export function headOf(n: number): string {
  if (n === 0) {
    return "No run waits for you";
  }
  return n === 1 ? "One run waits for you" : `${capital(word(n))} runs wait for you`;
}

/** How many of each kind wait: 1 approval, 1 escalation, 1 cost limit. */
export function kindsOf(waits: Wait[]): { text: string; tone: Tone }[] {
  const of = (kind: Wait["kind"]) => waits.filter((w) => w.kind === kind).length;
  const out: { text: string; tone: Tone }[] = [];
  if (of("approval") > 0) {
    out.push({ text: count(of("approval"), "approval"), tone: "wait" });
  }
  if (of("gate") > 0) {
    out.push({ text: count(of("gate"), "escalation"), tone: "bad" });
  }
  if (of("budget") > 0) {
    out.push({ text: count(of("budget"), "cost limit"), tone: "bad" });
  }
  return out;
}

/** The longest wait of a list. Empty when nothing waits. */
export function longestOf(waits: Wait[], now: Date): string {
  if (waits.length === 0) {
    return "";
  }
  const oldest = waits.reduce((a, b) => (new Date(a.since) < new Date(b.since) ? a : b));
  return waited(oldest.since, now);
}

/** A tally in words: 6 of 6 passed. */
export function tallyOf(tally: Tally): string {
  return `${tally.passed} of ${tally.total} passed`;
}

/** The name of a decision in the record, and how a chip shows it. */
export function decisionOf(d: Decision): { text: string; tone: Tone } {
  if (d.decision === "rejected") {
    return { text: "Rejected", tone: "bad" };
  }
  if (d.lapsed) {
    return { text: "Approved, then asked again", tone: "wait" };
  }
  return { text: d.again ? "Approved again" : "Approved", tone: "ok" };
}

/** What followed a decision, as the record says it. */
export function followedOf(d: Decision): string {
  const reason = d.reason ? `“${d.reason}” ` : "";
  if (d.lapsed) {
    return "A file changed after it. The approval no longer counted.";
  }
  switch (d.run_status) {
    case "completed":
      return `${reason}The run went on and completed.`;
    case "failed":
      return `${reason}The run failed.`;
    case "running":
      return `${reason}The run is at work.`;
    case "awaiting-approval":
      return `${reason}The run waits for an approval.`;
    case "stopped":
      return `${reason}The run was stopped.`;
    default:
      return `${reason}${d.run ? "The run is no longer in the workspace." : "No run waited at this gate."}`;
  }
}

/** The sum under the record: 5 decisions in 3 days: 3 approvals, 2 rejections. */
export function sumOf(log: { decisions: Decision[]; approved: number; rejected: number; lapsed: number }): string {
  // The days from the first decision to the last, as the calendar of the person counts them.
  const days = log.decisions.map((d) => {
    const at = new Date(d.at);
    return Math.round(new Date(at.getFullYear(), at.getMonth(), at.getDate()).getTime() / 86400000);
  });
  const span = days.length === 0 ? 0 : Math.max(...days) - Math.min(...days) + 1;
  const again = log.lapsed === 0 ? "" : ` ${log.lapsed === 1 ? "One approval was" : `${capital(word(log.lapsed))} approvals were`} asked again after the files changed.`;
  return `${count(log.decisions.length, "decision")}${span > 1 ? ` in ${span} days` : ""}: ${count(log.approved, "approval")}, ${count(log.rejected, "rejection")}.${again}`;
}

/** The folder of a file, as the name of its group: SPECS. A file at the root is in the group of the workspace. */
export function groupOf(path: string): string {
  return path.includes("/") ? path.slice(0, path.indexOf("/")) : "workspace";
}

/** The name of a file without its folder. */
export function baseOf(path: string): string {
  return path.slice(path.lastIndexOf("/") + 1);
}

/** The folder of a file. Empty for a file at the root. */
export function dirOf(path: string): string {
  return path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "";
}

/** What happened to a file since the commit of the run: New, Changed, Unchanged. */
export function stateOf(state: string): string {
  switch (state) {
    case "new":
      return "New";
    case "changed":
      return "Changed";
    case "unchanged":
      return "Unchanged";
    default:
      return "File";
  }
}

/** A check that read a file, as a chip says it: format passed, wording 0.95. */
export function readOf(check: { check: string; status: string; score: number | null }): { text: string; tone: Tone } {
  const tone: Tone = check.status === "pass" ? "ok" : check.status === "fail" || check.status === "error" ? "bad" : "rest";
  if (check.score !== null) {
    return { text: `${check.check} ${score(check.score)}`, tone };
  }
  const said = check.status === "pass" ? "passed" : check.status === "fail" ? "failed" : check.status;
  return { text: `${check.check} ${said}`, tone };
}
