import { expect, test, vi } from "vitest";
import apiRun from "../../../api/testdata/run.json";
import passedRun from "../../../core/runner/testdata/lines.log?raw";
import type { Ticket } from "../jira/ticket";
import { defaults, type Settings } from "../settings/settings";
import { start, status, test as testAddress, watch, type Deps, type Kept } from "./runs";

const jira = "https://jira.example.com";
const gitlab = "https://gitlab.example.com";
const factory = "http://127.0.0.1:8321";

const ticket = (key = "SHOP-12"): Ticket => ({
  key,
  projectKey: key.split("-")[0],
  url: `${jira}/browse/${key}`,
  summary: "Customers can cancel an order",
  type: "Story",
  priority: "High",
  labels: [],
  description: "As a customer I want to cancel an order.",
});

/** A Jira, a GitLab and a web API that answer from what the test sets. */
function world(over: Partial<Settings> = {}) {
  const w = {
    settings: { ...defaults, jiraUrl: jira, gitlabUrl: gitlab, project: "shop/orders", ...over } as Settings,
    signedIn: true,
    mayComment: true,
    /** The state of the job factory-produce of each pipeline, and its log. */
    produce: "running",
    log: "run 20261219-101500-a1b2\nstep outer/specify: agent started, attempt 1 of 3\n",
    pipelines: 0,
    comments: [] as { id: string; body: string }[],
    writes: [] as string[],
    calls: [] as string[],
    kept: {} as Record<string, Kept>,
    time: new Date("2026-12-19T10:15:00Z"),
  };
  const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status });
  const fetcher = vi.fn(async (input: string, init: RequestInit = {}) => {
    const method = init.method ?? "GET";
    w.calls.push(`${method} ${input}`);
    const url = new URL(input);
    const path = url.pathname;
    if (input.startsWith(jira)) {
      if (method === "GET") {
        return json({ name: "ana", displayName: "Ana Kovac" });
      }
      w.writes.push(`${method} ${path}`);
      if (!w.mayComment) {
        return json({}, 403);
      }
      const body = (JSON.parse(String(init.body)) as { body: string }).body;
      if (method === "POST") {
        w.comments.push({ id: String(10041 + w.comments.length), body });
        return json({ id: w.comments.at(-1)!.id }, 201);
      }
      const comment = w.comments.find((c) => path.endsWith(`/${c.id}`))!;
      comment.body = body;
      return json({ id: comment.id });
    }
    if (input.startsWith(factory)) {
      if (method === "POST") {
        return json({ id: "20261219-123000-a1b2" }, 201);
      }
      return path.endsWith("/me") ? json({ name: "ana" }) : json(apiRun);
    }
    // GitLab.
    if (!w.signedIn) {
      return json({ message: "401 Unauthorized" }, 401);
    }
    if (path.endsWith("/-/pipelines/new")) {
      const page = new Response('<meta name="csrf-token" content="tok">');
      Object.defineProperty(page, "url", { value: input });
      return page;
    }
    if (path === "/api/v4/user") {
      return json({ username: "ana", name: "Ana Kovac" });
    }
    if (path === "/api/v4/projects/shop%2Forders" || path === "/api/v4/projects/ops%2Finfra") {
      return json({ id: 7, path_with_namespace: decodeURIComponent(path.split("/").pop()!), default_branch: "main", web_url: "" });
    }
    if (method === "POST" && path === "/api/v4/projects/7/pipeline") {
      w.pipelines++;
      return json({ id: 40 + w.pipelines, status: "created", web_url: `${gitlab}/shop/orders/-/pipelines/${40 + w.pipelines}` }, 201);
    }
    if (/\/pipelines\/\d+\/jobs$/.test(path)) {
      return json([{ id: 1, name: "factory-produce", status: w.produce, web_url: `${gitlab}/shop/orders/-/jobs/1` }]);
    }
    if (/\/pipelines\/\d+$/.test(path)) {
      return json({ id: Number(path.split("/").pop()), status: "running", web_url: `${gitlab}/shop/orders/-/pipelines/41` });
    }
    if (path.endsWith("/jobs/1/trace")) {
      return new Response(w.log);
    }
    if (path.endsWith("/pipelines") || path.endsWith("/merge_requests")) {
      return json([]);
    }
    return json({ message: "404 Not found" }, 404);
  });
  const deps: Deps = {
    fetch: fetcher as unknown as typeof fetch,
    settings: async () => w.settings,
    now: () => w.time,
    runs: {
      get: async (key) => w.kept[key] && structuredClone(w.kept[key]),
      set: async (key, kept) => {
        w.kept[key] = structuredClone(kept);
      },
      remove: async (key) => {
        delete w.kept[key];
      },
      all: async () => structuredClone(w.kept),
    },
  };
  return { ...w, w, deps };
}

test("a ticket starts a pipeline, and the run is kept with its ticket", async () => {
  const { w, deps } = world();

  const answer = await start(deps, ticket());

  const post = (deps.fetch as unknown as ReturnType<typeof vi.fn>).mock.calls.find(([url, init]) => String(url).endsWith("/pipeline") && init?.method === "POST")!;
  const body = JSON.parse(String(post[1].body)) as { ref: string; variables: { key: string; value: string }[] };
  expect(w.pipelines).toBe(1);
  expect(body.ref).toBe("main");
  expect(body.variables[0].key).toBe("FACTORY_INTENT");
  expect(body.variables[0].value.split("\n")[0]).toBe("# SHOP-12: Customers can cancel an order");
  expect(w.kept["SHOP-12"]).toMatchObject({
    ticket: { key: "SHOP-12", title: "SHOP-12: Customers can cancel an order" },
    target: "gitlab",
    base: gitlab,
    project: { id: 7, path: "shop/orders" },
    pipeline: { id: 41 },
    startedAt: "2026-12-19T10:15:00.000Z",
  });
  expect(answer).toMatchObject({ ok: true, workflow: { outcome: "working", title: "SHOP-12: Customers can cancel an order" } });
});

test("a rule of the settings sends the tickets of a Jira project to its GitLab project and branch", async () => {
  const { w, deps } = world({ projects: [{ key: "OPS", project: "ops/infra", ref: "develop" }] });

  await start(deps, ticket("OPS-3"));

  const post = (deps.fetch as unknown as ReturnType<typeof vi.fn>).mock.calls.find(([, init]) => init?.method === "POST" && String(init.body).includes("FACTORY_INTENT"))!;
  expect(JSON.parse(String(post[1].body)).ref).toBe("develop");
  expect(w.kept["OPS-3"].project).toEqual({ id: 7, path: "ops/infra" });
});

test("a ticket with no project in the settings starts nothing", async () => {
  const { w, deps } = world({ project: "", projects: [{ key: "SHOP", project: "shop/orders", ref: "" }] });

  const answer = await start(deps, ticket("OPS-3"));

  expect(answer).toEqual({ ok: false, problem: { message: "The settings name no GitLab project for the Jira project OPS.", settings: true } });
  expect(w.calls).toEqual([]);
  expect(w.kept).toEqual({});
});

test("settings that lack an address start nothing and point at the settings", async () => {
  const { w, deps } = world({ gitlabUrl: "" });

  expect(await start(deps, ticket())).toEqual({ ok: false, problem: { message: "The address of GitLab is missing.", settings: true } });
  expect(w.calls).toEqual([]);
});

test("a ticket with a run at work starts no second run", async () => {
  const { w, deps } = world();
  await start(deps, ticket());

  const again = await start(deps, ticket());

  expect(again).toEqual({ ok: false, problem: { message: "A run of the ticket SHOP-12 is at work. A second run starts when it has ended." } });
  expect(w.pipelines).toBe(1);
});

test("a ticket whose run ended starts a new run", async () => {
  const { w, deps } = world();
  await start(deps, ticket());
  w.produce = "failed";
  await status(deps, "SHOP-12");

  const again = await start(deps, ticket());

  expect(again.ok).toBe(true);
  expect(w.pipelines).toBe(2);
  expect(w.kept["SHOP-12"].pipeline).toMatchObject({ id: 42 });
  // The new run gets a comment of its own (BR-0805).
  expect(w.comments).toHaveLength(2);
});

test("a ticket goes to the web API when the settings name it", async () => {
  const { w, deps } = world({ target: "factory", factoryUrl: factory });

  const answer = await start(deps, ticket());

  const posts = w.calls.filter((call) => call.startsWith("POST") && !call.includes(jira));
  expect(posts).toEqual([`POST ${factory}/api/v1/runs`]);
  expect(w.calls.some((call) => call.includes(gitlab))).toBe(false);
  expect(w.kept["SHOP-12"]).toMatchObject({ target: "factory", base: factory, runId: "20261219-123000-a1b2" });
  expect(answer).toMatchObject({ ok: true, workflow: { title: "SHOP-12: Customers can cancel an order", phases: [{ id: "run" }] } });
});

test("a person who is signed out sees the last state and is told to sign in", async () => {
  const { w, deps } = world();
  await start(deps, ticket());
  w.signedIn = false;

  const answer = await status(deps, "SHOP-12");

  expect(answer).toMatchObject({
    ok: true,
    workflow: { outcome: "working", runId: "20261219-101500-a1b2" },
    problem: { message: "Sign in to GitLab in this browser.", link: { url: `${gitlab}/users/sign_in` } },
  });
});

test("a person who is signed out of GitLab starts nothing", async () => {
  const { w, deps } = world();
  w.signedIn = false;

  const answer = await start(deps, ticket());

  expect(answer).toMatchObject({ ok: false, problem: { message: "Sign in to GitLab in this browser." } });
  expect(w.kept).toEqual({});
  expect(w.writes).toEqual([]);
});

test("a ticket without a run has no state, and nothing is asked", async () => {
  const { w, deps } = world();

  expect(await status(deps, "SHOP-99")).toEqual({ ok: true, workflow: null });
  expect(w.calls).toEqual([]);
});

test("the comment is written at the start and again only when the state changed", async () => {
  const { w, deps } = world();

  await start(deps, ticket());
  expect(w.writes).toEqual(["POST /rest/api/2/issue/SHOP-12/comment"]);
  expect(w.comments[0].body).toContain("the implementation is at work");
  expect(w.comments[0].body).toContain("(on) specify");

  // The same state: nothing is written.
  await status(deps, "SHOP-12");
  expect(w.writes).toHaveLength(1);

  // A step passed its gate: the same comment is written again.
  w.log += "gate outer/specify: PASS\n  pass    demo/format (validator, block)\n";
  await status(deps, "SHOP-12");
  expect(w.writes).toEqual(["POST /rest/api/2/issue/SHOP-12/comment", "PUT /rest/api/2/issue/SHOP-12/comment/10041"]);
  expect(w.comments).toHaveLength(1);
  expect(w.comments[0].body).toContain("(/) specify");
});

test("no comment is written when the settings turn it off", async () => {
  const { w, deps } = world({ comment: false });

  await start(deps, ticket());
  w.log = passedRun;
  await status(deps, "SHOP-12");

  expect(w.writes).toEqual([]);
  expect(w.calls.some((call) => call.includes(jira))).toBe(false);
});

test("a comment that Jira refuses leaves a note, and the run goes on", async () => {
  const { w, deps } = world();
  w.mayComment = false;

  const answer = await start(deps, ticket());

  expect(w.kept["SHOP-12"].pipeline).toMatchObject({ id: 41 });
  expect(answer).toMatchObject({
    ok: true,
    workflow: { outcome: "working", note: "The comment on the ticket was not written: Jira does not let you comment on this ticket." },
  });
  // The same text is not sent again. A new state is tried again.
  await status(deps, "SHOP-12");
  expect(w.writes).toHaveLength(1);
  w.mayComment = true;
  w.log += "gate outer/specify: PASS\n  pass    demo/format (validator, block)\n";
  const later = await status(deps, "SHOP-12");
  expect(w.comments).toHaveLength(1);
  expect(later).toMatchObject({ ok: true, workflow: { note: "" } });
});

test("every run at work is read when the alarm fires", async () => {
  const { w, deps } = world();
  await start(deps, ticket("SHOP-12"));
  await start(deps, ticket("SHOP-13"));
  w.calls.length = 0;
  w.log += "gate outer/specify: PASS\n  pass    demo/format (validator, block)\n";

  const working = await watch(deps);

  expect(working).toBe(2);
  expect(w.calls.filter((call) => call.endsWith("/jobs/1/trace"))).toHaveLength(2);
  expect(w.comments.map((c) => c.body.includes("(/) specify"))).toEqual([true, true]);

  // A run that ended is not read again, and the alarm can stop.
  w.produce = "failed";
  expect(await watch(deps)).toBe(0);
  w.calls.length = 0;
  expect(await watch(deps)).toBe(0);
  expect(w.calls).toEqual([]);
});

test("a run that never ended is left alone after a day, and an old run is forgotten after a month", async () => {
  const { w, deps } = world();
  await start(deps, ticket("SHOP-12"));
  w.calls.length = 0;

  w.time = new Date("2026-12-20T10:16:00Z");
  expect(await watch(deps)).toBe(0);
  expect(w.calls).toEqual([]);

  w.kept["SHOP-12"].workflow!.outcome = "failed";
  w.time = new Date("2027-01-19T10:16:00Z");
  await watch(deps);
  expect(w.kept).toEqual({});
});

test("a test of an address says whether the person is signed in", async () => {
  const { w, deps } = world({ factoryUrl: factory });

  expect(await testAddress(deps, "gitlab", w.settings)).toEqual({ ok: true, text: "Signed in to GitLab as ana." });
  expect(await testAddress(deps, "jira", w.settings)).toEqual({ ok: true, text: "Signed in to Jira as Ana Kovac." });
  expect(await testAddress(deps, "factory", w.settings)).toEqual({ ok: true, text: "The factory web API answers, and acts for ana." });

  w.signedIn = false;
  expect(await testAddress(deps, "gitlab", w.settings)).toMatchObject({ ok: false, problem: { message: "Sign in to GitLab in this browser." } });
});
