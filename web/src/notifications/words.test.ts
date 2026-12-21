import { expect, test } from "vitest";
import { copyOf, exampleNotificationAside, exampleNotificationRules, exampleNotifications } from "../api/examples";
import { aboutOf, hasTime, headOf, isAside, kindOf, nobodyOf, ofFactory, quietOf, tellOf, toneOf, whenOf } from "./words";

const [approval, escalated, limit] = exampleNotifications.needs;
const now = new Date("2026-12-19T12:34:00Z");
const rule = (event: string) => exampleNotificationRules.rules.find((r) => r.event === event)!;

test("what needs a person is named as the inbox names it, with what it is about", () => {
  expect(kindOf(approval)).toEqual({ text: "Approval", tone: "wait" });
  expect(kindOf(escalated)).toEqual({ text: "Escalation", tone: "bad" });
  expect(kindOf(limit)).toEqual({ text: "Cost limit", tone: "bad" });
  expect(aboutOf(approval)).toBe("Cancel an order · review · 4 files");
  expect(aboutOf(escalated)).toBe("Refund a cancelled order · review · 8 findings");
  expect(aboutOf(limit)).toBe("List all orders of a customer · verify");
});

test("what happened says its run and its detail, and is marked by how it went", () => {
  const refused = exampleNotifications.happened[0];
  expect(refused.event).toBe("tool-refused");
  expect(aboutOf(refused)).toBe("List all orders of a customer · at implement");
  expect(toneOf(refused)).toBe("warn");
  expect(toneOf({ ...refused, event: "run-completed" })).toBe("ok");
  expect(toneOf({ ...refused, event: "factory-not-valid" })).toBe("bad");
  expect(ofFactory(refused)).toBe(false);
  expect(ofFactory({ ...refused, run: "" })).toBe(true);
});

test("a notification is aside until its time, and the year 1 is no time", () => {
  expect(hasTime(approval.at)).toBe(true);
  expect(hasTime(approval.aside_until)).toBe(false);
  expect(isAside(approval, now)).toBe(false);
  const aside = exampleNotificationAside.needs[0];
  expect(isAside(aside, now)).toBe(true);
  expect(isAside(aside, new Date("2026-12-19T13:35:00Z"))).toBe(false);
});

test("the foot names the quiet hours, and the reminder how many runs wait", () => {
  expect(quietOf({ from: "19:00", to: "07:00" }, true)).toBe("No push and no chat from 19:00 to 07:00");
  expect(quietOf(null, true)).toBe("No quiet hours");
  expect(quietOf(null, false)).toBe("No chat channel is set");
  expect(headOf(3, "17 min")).toBe("Another run waits for you · 17 min");
  expect(headOf(1, "2 h")).toBe("A run waits for you · 2 h");
});

test("a rule says who it tells and what happens when nobody answers", () => {
  expect(tellOf(rule("gate-waits"), exampleNotificationRules)).toEqual({ who: "The approvers of the gate", names: "everyone" });
  const named = copyOf(exampleNotificationRules);
  named.groups = { approvers: ["ana", "ben"], operators: ["teo"] };
  expect(tellOf(rule("gate-waits"), named).names).toBe("ana, ben");
  expect(tellOf(rule("run-at-limit"), named)).toEqual({ who: "The factory operators", names: "teo" });
  expect(tellOf(rule("run-escalated"), named)).toEqual({ who: "The requester of the run", names: "who started it" });

  expect(nobodyOf(rule("gate-waits"))).toBe("Again after 30 min, then the factory operators after 2 h");
  expect(nobodyOf({ ...rule("gate-waits"), operators_after_min: 0 })).toBe("Again after 30 min");
  expect(nobodyOf({ ...rule("gate-waits"), again_after_min: 0, operators_after_min: 90 })).toBe("The factory operators after 90 min");
  expect(nobodyOf(rule("run-at-limit"))).toBe("Nothing more: the run stays stopped");
  expect(nobodyOf(rule("factory-not-valid"))).toBe("No run starts until it is valid");
  expect(nobodyOf(rule("run-completed"))).toBe("Nothing more");
  expect(whenOf(rule("cost-warning"), 80)).toBe("A run reaches 80% of its cost limit");
  expect(whenOf(rule("gate-waits"), 80)).toBe("A gate waits for a person");
});
