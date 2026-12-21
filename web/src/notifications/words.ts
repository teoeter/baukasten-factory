// The sentences of the notifications, as the UX specification writes them.
import type { Notification, NotificationRule, NotificationRules, QuietHours } from "../api/types";
import type { Tone } from "../ui/Chip";
import { count } from "../ui/format";

/** The name of what needs a person, and how a chip shows it. */
export function kindOf(n: Notification): { text: string; tone: Tone } {
  switch (n.event) {
    case "gate-waits":
      return { text: "Approval", tone: "wait" };
    case "run-escalated":
      return { text: "Escalation", tone: "bad" };
    default:
      return { text: "Cost limit", tone: "bad" };
  }
}

/** What a notification is about: the run, the step, and the files or the findings of a wait. */
export function aboutOf(n: Notification): string {
  const parts = [n.title, n.step];
  if (n.wait && n.wait.files > 0) {
    parts.push(count(n.wait.files, "file"));
  } else if (n.wait && n.wait.findings > 0) {
    parts.push(count(n.wait.findings, "finding"));
  } else if (!n.wait && n.detail) {
    // What only happened says where in its detail: the step is in it.
    return [n.title, n.detail].filter(Boolean).join(" · ");
  }
  return parts.filter(Boolean).join(" · ");
}

/** Whether the records say when a notification began. The web API gives the year 1 when they do not. */
export function hasTime(iso: string): boolean {
  return !iso.startsWith("0001-");
}

/** Whether a person put a notification aside, and it is still aside. */
export function isAside(n: Notification, now: Date): boolean {
  return hasTime(n.aside_until) && new Date(n.aside_until).getTime() > now.getTime();
}

/** How the mark of something that happened looks: it went well, it asks for a look, or it went wrong. */
export function toneOf(n: Notification): "ok" | "warn" | "bad" {
  switch (n.event) {
    case "run-completed":
      return "ok";
    case "protected-file":
    case "factory-not-valid":
    case "channel-failed":
      return "bad";
    default:
      return "warn";
  }
}

/** Whether a notification is about the factory, and not about a run. */
export function ofFactory(n: Notification): boolean {
  return n.run === "";
}

/** The line at the foot of the list: the quiet hours. */
export function quietOf(quiet: QuietHours | null, chat: boolean): string {
  if (!chat) {
    return "No chat channel is set";
  }
  return quiet ? `No push and no chat from ${quiet.from} to ${quiet.to}` : "No quiet hours";
}

/** The head of the reminder: one run waits, or one of several. */
export function headOf(waiting: number, waits: string): string {
  return `${waiting > 1 ? "Another run waits for you" : "A run waits for you"} · ${waits}`;
}

/** Who a rule tells, with the names of the group when the rules file gives some. */
export function tellOf(rule: NotificationRule, rules: Pick<NotificationRules, "groups">): { who: string; names: string } {
  switch (rule.tell) {
    case "approvers":
      return { who: "The approvers of the gate", names: namesOf(rules.groups.approvers) };
    case "operators":
      return { who: "The factory operators", names: namesOf(rules.groups.operators) };
    default:
      return { who: "The requester of the run", names: "who started it" };
  }
}

function namesOf(group: string[]): string {
  return group.length === 0 ? "everyone" : group.join(", ");
}

function minutes(n: number): string {
  if (n % 60 === 0) {
    return `${n / 60} h`;
  }
  return `${n} min`;
}

/** What a rule does when nobody answers. */
export function nobodyOf(rule: NotificationRule): string {
  const again = rule.again_after_min > 0 ? `Again after ${minutes(rule.again_after_min)}` : "";
  const operators = rule.operators_after_min > 0 ? `the factory operators after ${minutes(rule.operators_after_min)}` : "";
  if (again && operators) {
    return `${again}, then ${operators}`;
  }
  if (again) {
    return again;
  }
  if (operators) {
    return `${operators.charAt(0).toUpperCase()}${operators.slice(1)}`;
  }
  if (rule.event === "run-at-limit") {
    return "Nothing more: the run stays stopped";
  }
  return rule.event === "factory-not-valid" ? "No run starts until it is valid" : "Nothing more";
}

/** The name of an event in the list of the rules. The share of the cost limit is part of its name. */
export function whenOf(rule: NotificationRule, warnAt: number): string {
  return rule.event === "cost-warning" ? `A run reaches ${warnAt}% of its cost limit` : rule.when;
}
