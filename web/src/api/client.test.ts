import { afterEach, expect, test, vi } from "vitest";
import {
  ApiError,
  addPackages,
  checkIntent,
  connectMarketplace,
  continueRun,
  decide,
  draftIntent,
  followRun,
  getApprovals,
  getAttempt,
  getConsole,
  getFactory,
  getFile,
  getFindings,
  getLimits,
  getMe,
  getNotificationRules,
  getPackage,
  getRun,
  getWorkspace,
  interviewIntent,
  leaveRun,
  listCosts,
  listDecisions,
  listMarkets,
  listNotifications,
  listPackages,
  listRuns,
  listSkills,
  listWaiting,
  packSkill,
  putAside,
  readNotifications,
  removePackage,
  reviewIntent,
  runCommand,
  saveIntent,
  search,
  setLimits,
  promptSession,
  setNotificationRules,
  startRun,
  stopRun,
  testChat,
  closeWorkspace,
  listFolders,
  listWorkspaces,
  openWorkspace,
} from "./client";
import {
  exampleApprovals,
  exampleApprovalsAgain,
  exampleCommand,
  exampleConflict,
  exampleConsoleLive,
  exampleConsolePrompted,
  exampleCosts,
  exampleDecide,
  exampleDecisions,
  exampleFactory,
  exampleFile,
  exampleFindings,
  exampleIntentCheck,
  exampleIntentDraft,
  exampleIntentInterview,
  exampleIntentReview,
  exampleLeave,
  exampleLimits,
  exampleLimitsSaved,
  exampleMarketplaceAdded,
  exampleNotificationAside,
  exampleNotificationRules,
  exampleNotificationRulesSaved,
  exampleNotificationTest,
  exampleNotifications,
  exampleNotificationsRead,
  exampleSearch,
  exampleMarketplaces,
  exampleOffers,
  examplePackage,
  examplePackageRemoved,
  examplePackages,
  examplePackagesAdded,
  examplePrompt,
  examplePacked,
  examplePreview,
  exampleSkills,
  exampleToolFailed,
  exampleMe,
  exampleNoPerson,
  exampleNotFound,
  exampleNotValid,
  exampleRun,
  exampleRuns,
  exampleStop,
  exampleWaiting,
  exampleFolders,
  exampleWorkspaces,
} from "./examples";
import { keyOf, walk } from "./types";

afterEach(() => {
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

// answer stands in for the web API: it gives each path the example of its
// answer, as api/testdata/ keeps it.
function answer(byPath: Record<string, { status: number; body: unknown }>) {
  const asked: string[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      asked.push(path);
      const found = byPath[path];
      if (!found) {
        return new Response("no such route", { status: 404 });
      }
      return new Response(JSON.stringify(found.body), { status: found.status });
    }),
  );
  return asked;
}

test("each function asks the path that the interface names and gives the answer", async () => {
  const asked = answer({
    "/api/v1/me": { status: 200, body: exampleMe },
    "/api/v1/factory": { status: 200, body: exampleFactory },
    "/api/v1/runs": { status: 200, body: exampleRuns },
    "/api/v1/runs/latest": { status: 200, body: exampleRun },
  });

  expect(await getMe()).toEqual({ name: "ana", source: "header" });
  expect((await getFactory()).steps.map((s) => s.step)).toEqual(["specify", "build", "review"]);
  expect((await listRuns()).map((r) => r.id)).toEqual(["20261219-123000-a1b2", "20261218-090000-c3d4"]);
  expect((await getRun("latest")).title).toBe("Cancel an order");
  expect(asked).toEqual(["/api/v1/me", "/api/v1/factory", "/api/v1/runs", "/api/v1/runs/latest"]);
});

test("an answer that is not a success throws with the kind and the message of the web API", async () => {
  answer({ "/api/v1/runs/20260101-000000-ffff": { status: 404, body: exampleNotFound } });

  const error = await getRun("20260101-000000-ffff").catch((e: unknown) => e);

  expect(error).toBeInstanceOf(ApiError);
  expect((error as ApiError).kind).toBe("not-found");
  expect((error as ApiError).status).toBe(404);
  expect((error as ApiError).message).toContain("20260101-000000-ffff");
});

test("an answer that is not JSON still throws an error that says the status", async () => {
  answer({});

  const error = await getMe().catch((e: unknown) => e);

  expect(error).toBeInstanceOf(ApiError);
  expect((error as ApiError).kind).toBe("failed");
  expect((error as ApiError).message).toContain("404");
});

test("following a run gives each state that the web API sends, until it is ended", () => {
  const sources: FakeSource[] = [];
  class FakeSource {
    listeners: Record<string, (event: { data: string }) => void> = {};
    closed = false;
    constructor(readonly url: string) {
      sources.push(this);
    }
    addEventListener(name: string, listener: (event: { data: string }) => void) {
      this.listeners[name] = listener;
    }
    close() {
      this.closed = true;
    }
  }
  vi.stubGlobal("EventSource", FakeSource);
  const seen: string[] = [];

  const end = followRun("latest", (run) => seen.push(run.status));
  sources[0].listeners.run({ data: JSON.stringify(exampleRun) });
  sources[0].listeners.run({ data: JSON.stringify({ ...exampleRun, status: "failed" }) });
  end();

  expect(sources[0].url).toBe("/api/v1/runs/latest/events");
  expect(seen).toEqual(["running", "failed"]);
  expect(sources[0].closed).toBe(true);
});

// The types of types.ts are kept by hand. These lists fail when an example
// gets a field that the types do not know, or loses one.
test("the examples have the fields that the types name", () => {
  const keys = (value: object) => Object.keys(value).sort();

  expect(keys(exampleMe)).toEqual(["name", "source"]);
  expect(keys(exampleFactory)).toEqual(["entry", "errors", "name", "steps", "valid", "warnings"]);
  expect(keys(exampleFactory.steps[0])).toEqual([
    "agent", "checks", "description", "loop", "max_attempts", "packages", "per_task", "runs_loop", "session", "step",
    "steps",
  ]);
  expect(keys(exampleFactory.steps[0].session)).toEqual(["budget_usd", "model", "protect", "timeout_ms", "tools"]);
  expect(keys(exampleFactory.steps[0].packages[0])).toEqual(["components", "name"]);
  expect(keys(exampleFactory.steps[1].steps[1].checks[0])).toEqual(["check", "on_fail", "package", "type"]);
  const summary = [
    "at_work", "cost_usd", "id", "interrupted", "limit_usd", "reason", "run_workspace", "started_at", "status", "steps_passed", "steps_total", "title", "updated_at",
  ];
  expect(keys(exampleRuns.runs[0])).toEqual(summary);
  expect(keys(exampleRun)).toEqual(
    [...summary, "duration_ms", "events", "message", "request", "request_file", "steps", "stop", "task"].sort(),
  );
  expect(keys(exampleRun.steps[0])).toEqual([
    "attempts", "checks", "cost_usd", "duration_ms", "last_attempt", "loop", "max_attempts", "passes", "refused",
    "report", "sessions", "state", "step", "turns",
  ]);
  expect(keys(exampleRun.steps[2].checks[0])).toEqual(["check", "package", "status", "type"]);
  expect(keys(exampleRun.events[0])).toEqual([
    "at", "attempt", "detail", "kind", "loop", "max_attempts", "status", "step",
  ]);
  expect(keys(exampleRun.task ?? {})).toEqual(["id", "index", "step", "title", "total"]);
  expect(keys(exampleNotFound)).toEqual(["kind", "message"]);
});

test("the examples of the inbox have the fields that the types name", () => {
  const keys = (value: object) => Object.keys(value).sort();

  expect(keys(exampleWaiting.waiting[0])).toEqual([
    "agent", "asks_again", "attempts", "check", "cost_usd", "files", "findings", "id", "kind", "limit_usd", "loop",
    "max_attempts", "score", "sessions", "since", "states", "step", "steps_passed", "steps_total", "threshold", "title",
  ]);
  expect(keys(exampleApprovals)).toEqual([
    "agent", "before", "checks", "cost_usd", "loop", "run", "scores", "sessions", "since", "step",
  ]);
  expect(keys(exampleApprovals.checks[0])).toEqual(["check", "decided", "description", "digest", "files"]);
  expect(keys(exampleApprovals.checks[0].files[0])).toEqual([
    "added", "changed_at", "changed_since", "checks", "path", "removed", "state",
  ]);
  expect(keys(exampleApprovalsAgain.checks[0].decided ?? {})).toEqual(["at", "by", "decision", "digest", "holds", "reason"]);
  expect(keys(exampleFile)).toEqual(["added", "binary", "checks", "content", "cut", "diff", "path", "removed", "state"]);
  expect(keys(exampleFile.diff[0])).toEqual(["n", "sign", "text"]);
  expect(keys(exampleFindings)).toEqual([
    "agent", "attempts", "cost_usd", "findings", "judge", "loop", "max_attempts", "others", "run", "sessions", "step",
  ]);
  expect(keys(exampleFindings.attempts[0])).toEqual(["attempt", "checks", "cost_usd", "findings", "seq"]);
  expect(keys(exampleFindings.attempts[0].checks[0])).toEqual([
    "check", "findings", "on_fail", "package", "score", "status", "threshold", "type",
  ]);
  expect(keys(exampleFindings.findings[0])).toEqual([
    "artifact", "attempts", "check", "criterion", "line", "message", "package", "rule",
  ]);
  expect(keys(exampleDecisions)).toEqual(["approved", "decisions", "lapsed", "rejected"]);
  expect(keys(exampleDecisions.decisions[0])).toEqual([
    "again", "at", "by", "check", "decision", "digest", "files", "lapsed", "loop", "reason", "run", "run_status", "step",
    "title",
  ]);
  expect(keys(exampleDecide)).toEqual(["continued", "id", "message", "recorded"]);
  expect(keys(exampleDecide.recorded[0])).toEqual(["check", "digest", "files"]);
});

test("walk gives the steps in the order the factory reaches their gates", () => {
  expect(walk(exampleFactory.steps).map(keyOf)).toEqual([
    "outer/specify", "inner/implement", "inner/verify", "outer/build", "outer/review",
  ]);
  // The run lists its steps in the same order.
  expect(exampleRun.steps.map(keyOf)).toEqual(walk(exampleFactory.steps).map(keyOf));
});

// sent stands in for the web API and keeps what each request sent.
function sent(status: number, body: unknown) {
  const requests: { path: string; method: string; body: unknown; type: string | null }[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init?: RequestInit) => {
      requests.push({
        path,
        method: init?.method ?? "GET",
        body: typeof init?.body === "string" ? JSON.parse(init.body) : undefined,
        type: new Headers(init?.headers).get("Content-Type"),
      });
      return new Response(JSON.stringify(body), { status });
    }),
  );
  return requests;
}

test("a session and its console are asked by the number of the attempt", async () => {
  const requests = sent(200, exampleConsoleLive);

  const console = await getConsole("20261219-123000-a1b2", 6);
  await getConsole("20261219-123000-a1b2", 6, 3);
  await getAttempt("latest", 5);
  await getWorkspace();

  expect(console.lines.map((l) => l.tool)).toEqual(["Read", "Grep", "Bash"]);
  expect(requests.map((r) => r.path)).toEqual([
    "/api/v1/runs/20261219-123000-a1b2/attempts/6/console",
    "/api/v1/runs/20261219-123000-a1b2/attempts/6/console?after=3",
    "/api/v1/runs/latest/attempts/5",
    "/api/v1/workspace",
  ]);
});

test("a run is started, stopped and continued with a request that sends JSON", async () => {
  const requests = sent(202, exampleStop);

  expect(await startRun({ request: "Customers can cancel an order.", until: "outer/specify" })).toBe("20261219-123000-a1b2");
  expect(await stopRun("20261219-123000-a1b2", true)).toBe("20261219-123000-a1b2");
  expect(await continueRun("20261219-123000-a1b2")).toBe("20261219-123000-a1b2");

  expect(requests).toEqual([
    { path: "/api/v1/runs", method: "POST", body: { request: "Customers can cancel an order.", until: "outer/specify" }, type: "application/json" },
    { path: "/api/v1/runs/20261219-123000-a1b2/stop", method: "POST", body: { now: true }, type: "application/json" },
    { path: "/api/v1/runs/20261219-123000-a1b2/continue", method: "POST", body: {}, type: "application/json" },
  ]);
});

test("a prompt is sent to the session of its attempt", async () => {
  const requests = sent(202, examplePrompt);

  expect(await promptSession("20261219-123000-a1b2", 6, "Explain what you did so far")).toEqual(examplePrompt);

  expect(requests).toEqual([{ path: "/api/v1/runs/20261219-123000-a1b2/attempts/6/prompts", method: "POST", body: { text: "Explain what you did so far" }, type: "application/json" }]);
  expect(exampleConsolePrompted.prompts).toBe(true);
  expect(exampleConsolePrompted.lines.map((l) => l.kind)).toEqual(["call", "call", "call", "prompt", "answer"]);
});

test("the inbox asks for what waits, the approvals, a file, the findings and the record", async () => {
  const run = "20261219-121100-aaaa";
  const asked = answer({
    "/api/v1/waiting": { status: 200, body: exampleWaiting },
    [`/api/v1/runs/${run}/approvals`]: { status: 200, body: exampleApprovals },
    [`/api/v1/runs/${run}/files?path=app%2Forders.go`]: { status: 200, body: exampleFile },
    "/api/v1/runs/20261218-100000-bbbb/findings": { status: 200, body: exampleFindings },
    "/api/v1/decisions": { status: 200, body: exampleDecisions },
  });

  expect((await listWaiting()).map((w) => w.kind)).toEqual(["approval", "gate", "budget"]);
  expect((await getApprovals(run)).checks.map((c) => c.check)).toEqual(["demo/sign"]);
  expect((await getFile(run, "app/orders.go")).state).toBe("changed");
  expect((await getFindings("20261218-100000-bbbb")).judge).toEqual({ package: "demo", check: "wording", threshold: 0.8 });
  expect((await listDecisions()).decisions).toHaveLength(4);
  expect(asked).toHaveLength(5);
});

test("the costs and the limits are asked, and the limits are saved with a request that puts JSON", async () => {
  let requests = sent(200, exampleCosts);
  const costs = await listCosts();
  expect(costs.runs.map((r) => r.wait)).toEqual(["approval", "", "", "budget", "gate"]);
  expect(Object.keys(costs).sort()).toEqual(["at_limit", "cost_usd", "runs", "sessions"]);
  expect(Object.keys(costs.runs[0]).sort()).toEqual(["cost_usd", "id", "limit_usd", "loop", "reason", "sessions", "status", "step", "title", "wait"]);

  requests = sent(200, exampleLimits);
  expect(await getLimits()).toEqual({ run_usd: 10, task_usd: 8, session_usd: 0, from: "workspace", file: "runner.yaml" });
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/limits"]);

  requests = sent(200, exampleLimitsSaved);
  const saved = await setLimits({ run_usd: 15, task_usd: 8, session_usd: 2 });
  expect(Object.keys(saved).sort()).toEqual(["commit", "file", "from", "run_usd", "session_usd", "task_usd"]);
  expect(requests).toEqual([{ path: "/api/v1/limits", method: "PUT", body: { run_usd: 15, task_usd: 8, session_usd: 2 }, type: "application/json" }]);
});

test("a decision sends the digest that the person saw, and a run is left or continued with its work", async () => {
  const run = "20261219-121100-aaaa";
  const digests = { "demo/sign": exampleApprovals.checks[0].digest };

  let requests = sent(201, exampleDecide);
  expect((await decide(run, { reject: false, digests })).continued).toBe(true);
  await decide(run, { reject: true, reason: "The limit of 30 days is missing.", digests });
  expect(requests).toEqual([
    { path: `/api/v1/runs/${run}/approvals`, method: "POST", body: { reject: false, reason: "", digests }, type: "application/json" },
    {
      path: `/api/v1/runs/${run}/approvals`, method: "POST",
      body: { reject: true, reason: "The limit of 30 days is missing.", digests }, type: "application/json",
    },
  ]);

  requests = sent(200, exampleLeave);
  expect(await leaveRun("20261218-100000-bbbb")).toBe(exampleLeave.id);
  await continueRun("20261218-100000-bbbb", true);
  expect(requests.map((r) => [r.path, r.body])).toEqual([
    ["/api/v1/runs/20261218-100000-bbbb/leave", {}],
    ["/api/v1/runs/20261218-100000-bbbb/continue", { work: true }],
  ]);
});

test("a factory command gives what the command prints", async () => {
  const requests = sent(200, exampleCommand);

  expect(await runCommand("latest", "gate", "inner/verify")).toContain("gate inner/verify: PASS");
  await runCommand("latest", "status");

  expect(requests[0].body).toEqual({ command: "gate", step: "inner/verify" });
  expect(requests[1].body).toEqual({ command: "status" });
});

test("the routes of an intent take the intent and give their answer", async () => {
  const intent = exampleIntentDraft.intent;
  let requests = sent(200, exampleIntentCheck);
  expect((await checkIntent(intent)).findings.map((f) => f.rule)).toEqual(["title", "placeholder", "section-empty"]);
  expect(requests[0]).toMatchObject({ path: "/api/v1/intents/check", method: "POST", body: intent });

  requests = sent(200, exampleIntentReview);
  expect((await reviewIntent(intent)).score).toBe(0.9);
  expect(requests[0].path).toBe("/api/v1/intents/review");

  requests = sent(200, exampleIntentDraft);
  expect((await draftIntent("SHOP-42")).intent.title).toBe("Cancel an order");
  expect(requests[0]).toMatchObject({ path: "/api/v1/intents/draft", body: { source: "SHOP-42" } });

  requests = sent(200, exampleIntentInterview);
  expect((await interviewIntent([{ question: "What?", answer: "This." }], false)).question).toBe("Who cancels an order?");
  expect(requests[0]).toMatchObject({ path: "/api/v1/intents/interview", body: { turns: [{ question: "What?", answer: "This." }], finish: false } });

  requests = sent(201, { file: "intents/2026-12-20-cancel-an-order/intent.md" });
  expect(await saveIntent(intent)).toBe("intents/2026-12-20-cancel-an-order/intent.md");
  expect(requests[0].path).toBe("/api/v1/intents");
});

test("a request without a person, a conflict and an intent that is not valid each throw with their kind", async () => {
  sent(401, exampleNoPerson);
  expect(((await stopRun("latest", false).catch((e: unknown) => e)) as ApiError).kind).toBe("no-person");

  sent(409, exampleConflict);
  expect(((await stopRun("latest", false).catch((e: unknown) => e)) as ApiError).kind).toBe("conflict");

  sent(422, exampleNotValid);
  const error = (await saveIntent(exampleIntentDraft.intent).catch((e: unknown) => e)) as ApiError;
  expect(error.kind).toBe("not-valid");
  expect(error.errors).toHaveLength(3);
});

test("following a run also says when the console of the session at work grew", () => {
  const listeners: Record<string, (event: { data: string }) => void> = {};
  vi.stubGlobal(
    "EventSource",
    class {
      addEventListener(name: string, listener: (event: { data: string }) => void) {
        listeners[name] = listener;
      }
      close() {}
    },
  );
  const seen: number[] = [];

  followRun("latest", () => {}, (working) => seen.push(working.lines));
  listeners.console({ data: JSON.stringify({ seq: 6, lines: 3 }) });
  listeners.console({ data: JSON.stringify({ seq: 6, lines: 4 }) });

  expect(seen).toEqual([3, 4]);
});

test("the packages, one package and the skills are asked, with the keys that the interface names", async () => {
  let requests = sent(200, examplePackages);
  const packages = await listPackages();
  expect(packages.valid).toBe(true);
  expect(packages.packages.map((p) => p.name)).toEqual(["demo", "strict"]);
  expect(Object.keys(packages.packages[0]).sort()).toEqual(["components", "contract", "description", "dir", "factory", "name", "required_at", "required_by", "requires", "steps", "version"]);
  expect(Object.keys(packages.packages[0].components[0]).sort()).toEqual(["description", "id", "steps", "threshold", "type"]);
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/packages"]);

  requests = sent(200, examplePackage);
  const one = await getPackage("demo");
  expect(one.runs).toBe(5);
  expect(Object.keys(one.checks[0]).sort()).toEqual(["check", "failed", "mean_score", "ran", "threshold", "type"]);
  expect(Object.keys(one.findings[0]).sort()).toEqual(["check", "count", "key"]);
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/packages/demo"]);

  requests = sent(200, exampleSkills);
  expect(await listSkills()).toEqual({ folder: ".claude/skills", skills: [{ name: "house-rules", description: "The rules of the house for a review.", dir: ".claude/skills/house-rules" }] });
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/skills"]);
});

test("a package is added and removed, and a skill is packed, each with its request", async () => {
  let requests = sent(200, examplePackagesAdded);
  const added = await addPackages([{ name: "go-security", marketplace: "baukasten" }]);
  expect(Object.keys(added).sort()).toEqual(["commit", "errors", "files", "valid", "warnings"]);
  expect(requests).toEqual([{ path: "/api/v1/packages", method: "POST", body: { packages: [{ name: "go-security", marketplace: "baukasten" }] }, type: "application/json" }]);

  requests = sent(200, examplePackageRemoved);
  const removed = await removePackage("demo");
  expect(removed.valid).toBe(false);
  expect(removed.errors[0]).toContain("package strict requires package demo");
  expect(requests.map((r) => `${r.method} ${r.path}`)).toEqual(["DELETE /api/v1/packages/demo"]);

  requests = sent(200, examplePreview);
  const seen = await packSkill({ loop: "outer", step: "review" }, "house-rules", true);
  expect(seen.written).toBe(false);
  expect(seen.entry).toContain("with: [house-rules]");
  expect(Object.keys(seen).sort()).toEqual(["commit", "entry", "errors", "files", "folder", "loop", "package", "skill", "step", "valid", "warnings", "writes", "written"]);
  expect(requests).toEqual([{ path: "/api/v1/components", method: "POST", body: { loop: "outer", step: "review", skill: "house-rules", preview: true }, type: "application/json" }]);

  sent(200, examplePacked);
  expect((await packSkill({ loop: "outer", step: "review" }, "house-rules", false)).written).toBe(true);

  sent(502, exampleToolFailed);
  await expect(addPackages([{ name: "license-check", marketplace: "baukasten" }])).rejects.toMatchObject({ kind: "tool-failed", status: 502 });
});

test("the marketplaces are listed with what each offers, and one is connected by its address", async () => {
  const asked = answer({
    "/api/v1/marketplaces": { status: 200, body: exampleMarketplaceAdded },
    "/api/v1/marketplaces/baukasten/packages": { status: 200, body: exampleOffers },
    "/api/v1/marketplaces/factory-packages/packages": { status: 502, body: exampleToolFailed },
  });
  const markets = await listMarkets();
  expect(markets.map((m) => m.name)).toEqual(["baukasten", "factory-packages"]);
  expect(markets[0].packages.map((p) => `${p.name} ${p.installed}`)).toEqual(["demo true", "go-security false", "docs-review false", "license-check false"]);
  expect(Object.keys(markets[0].packages[0]).sort()).toEqual(["description", "installed", "name", "version"]);
  // A marketplace that cannot be listed says why, and the other one is not lost.
  expect(markets[1].packages).toEqual([]);
  expect(markets[1].problem).toContain("The package manager failed");
  expect(asked).toHaveLength(3);

  const requests = sent(201, exampleMarketplaceAdded);
  expect((await connectMarketplace("acme/factory-packages")).map((m) => m.source)).toEqual(["teoeter/baukasten", "acme/factory-packages"]);
  expect(requests).toEqual([{ path: "/api/v1/marketplaces", method: "POST", body: { address: "acme/factory-packages" }, type: "application/json" }]);
  expect(exampleMarketplaces.marketplaces).toHaveLength(1);
});

test("the notifications are asked, read and put aside, with the keys that the interface names", async () => {
  let requests = sent(200, exampleNotifications);
  const notes = await listNotifications();
  expect(Object.keys(notes).sort()).toEqual(["chat", "happened", "needs", "new", "quiet"]);
  expect(notes.needs.map((n) => n.event)).toEqual(["gate-waits", "run-escalated", "run-at-limit"]);
  expect(Object.keys(notes.needs[0]).sort()).toEqual(["aside_until", "at", "detail", "event", "id", "loop", "needs", "new", "run", "step", "text", "title", "told", "wait"]);
  // What needs a person carries the run that waits, as the inbox gives it.
  expect(notes.needs[0].wait?.kind).toBe("approval");
  expect(notes.happened[0].wait).toBeNull();
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/notifications"]);

  requests = sent(200, exampleNotificationsRead);
  expect((await readNotifications()).new).toBe(0);
  expect((await readNotifications("8bff295ea47293f5")).new).toBe(0);
  expect(requests.map((r) => r.body)).toEqual([{}, { id: "8bff295ea47293f5" }]);

  requests = sent(200, exampleNotificationAside);
  const aside = await putAside("8bff295ea47293f5", true);
  expect(aside.needs[0].aside_until).toBe("2026-12-19T13:34:00Z");
  await putAside("8bff295ea47293f5", false);
  expect(requests.map((r) => `${r.method} ${r.path}`)).toEqual(["POST /api/v1/notifications/8bff295ea47293f5/aside", "DELETE /api/v1/notifications/8bff295ea47293f5/aside"]);
});

test("the rules of the notifications are asked and saved, and a test message is asked for", async () => {
  let requests = sent(200, exampleNotificationRules);
  const rules = await getNotificationRules();
  expect(Object.keys(rules).sort()).toEqual(["chat", "exists", "file", "groups", "problems", "quiet", "rules", "warn_at_percent"]);
  expect(rules.rules).toHaveLength(9);
  expect(Object.keys(rules.rules[0]).sort()).toEqual(["again_after_min", "chat", "detail", "event", "needs", "operators_after_min", "tell", "when"]);
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/notification-rules"]);

  requests = sent(200, exampleNotificationRulesSaved);
  const saved = await setNotificationRules({ quiet: { from: "19:00", to: "07:00" }, chat: { "run-escalated": true } });
  expect(saved.quiet).toEqual({ from: "19:00", to: "07:00" });
  expect(saved.commit).toBe("");
  expect(requests).toEqual([{ path: "/api/v1/notification-rules", method: "PUT", body: { quiet: { from: "19:00", to: "07:00" }, chat: { "run-escalated": true } }, type: "application/json" }]);

  requests = sent(200, exampleNotificationTest);
  expect(await testChat()).toEqual({ ok: true, message: "The chat channel took the test message." });
  expect(requests.map((r) => `${r.method} ${r.path}`)).toEqual(["POST /api/v1/notification-rules/test"]);
});

test("the search asks with the text, and gives what can be done and what matches", async () => {
  const requests = sent(200, exampleSearch);
  const found = await search("refund order");
  expect(Object.keys(found).sort()).toEqual(["actions", "packages", "q", "runs", "steps"]);
  expect(found.actions.map((a) => a.kind)).toEqual(["decide", "decide", "decide", "start", "pack"]);
  expect(Object.keys(found.actions[0]).sort()).toEqual(["kind", "loop", "run", "step", "title", "wait"]);
  expect(Object.keys(found.steps[0]).sort()).toEqual(["checks", "loop", "run", "state", "step"]);
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/search?q=refund%20order"]);
});

test("an address without a workspace asks the web API without one", async () => {
  const requests = sent(200, exampleRuns);

  await listRuns();

  // The web API means the first workspace then, as it did before it served several.
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/runs"]);
});

test("an address below /w asks the web API below that workspace", async () => {
  window.history.replaceState(null, "", "/w/my%20shop-77d0e4c1/inbox");
  const requests = sent(200, exampleRuns);
  const sources: string[] = [];
  vi.stubGlobal(
    "EventSource",
    class {
      constructor(url: string) {
        sources.push(url);
      }
      addEventListener() {}
      close() {}
    },
  );

  await listRuns();
  await stopRun("20261219-123000-a1b2", false);
  followRun("latest", () => {})();

  expect(requests.map((r) => `${r.method} ${r.path}`)).toEqual(["GET /api/v1/workspaces/my%20shop-77d0e4c1/runs", "POST /api/v1/workspaces/my%20shop-77d0e4c1/runs/20261219-123000-a1b2/stop"]);
  expect(sources).toEqual(["/api/v1/workspaces/my%20shop-77d0e4c1/runs/latest/events"]);
});

test("the workspaces are listed, opened by the path of a folder and closed by their id", async () => {
  let requests = sent(200, exampleWorkspaces);
  const places = await listWorkspaces();
  expect(places.map((p) => p.id)).toEqual(["orders-1f0c9a2b", "shop-77d0e4c1"]);
  expect(Object.keys(places[0]).sort()).toEqual(["at_work", "current", "id", "max_runs", "name", "named", "path", "waiting"]);
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/workspaces"]);

  requests = sent(201, places[1]);
  expect((await openWorkspace("/home/ana/work/shop")).id).toBe("shop-77d0e4c1");
  expect(requests).toEqual([{ path: "/api/v1/workspaces", method: "POST", body: { path: "/home/ana/work/shop" }, type: "application/json" }]);

  requests = sent(200, { id: "shop-77d0e4c1" });
  expect(await closeWorkspace("shop-77d0e4c1")).toBe("shop-77d0e4c1");
  expect(requests.map((r) => `${r.method} ${r.path}`)).toEqual(["DELETE /api/v1/workspaces/shop-77d0e4c1"]);
});

test("the file view asks for the folders of a folder, or of the first folder without a path", async () => {
  const requests = sent(200, exampleFolders);

  const folders = await listFolders();
  await listFolders("/home/ana/my work");

  expect(Object.keys(folders).sort()).toEqual(["folders", "name", "packages", "parent", "path", "repository", "root", "workspace"]);
  expect(Object.keys(folders.folders[0]).sort()).toEqual(["name", "packages", "path", "repository", "workspace"]);
  expect(requests.map((r) => r.path)).toEqual(["/api/v1/folders", "/api/v1/folders?path=%2Fhome%2Fana%2Fmy%20work"]);
});
