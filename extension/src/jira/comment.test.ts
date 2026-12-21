import { expect, test, vi } from "vitest";
import type { Workflow } from "../workflow/model";
import { commentOf, writeComment } from "./comment";

const base = "https://jira.example.com";
const working: Workflow = {
  title: "SHOP-12: Customers can cancel an order",
  runId: "20261219-101500-a1b2",
  startedAt: "2026-12-19T10:15:00Z",
  outcome: "working",
  message: "The factory works at the step implement, task 1 of 2.",
  phases: [
    {
      id: "produce",
      title: "Produce",
      state: "working",
      note: "",
      url: "https://gitlab.example.com/shop/orders/-/jobs/1",
      nodes: [
        { kind: "step", name: "specify", state: "passed", note: "attempt 2 of 3" },
        { kind: "loop", name: "build", state: "working", note: "task 1 of 2", steps: [{ kind: "step", name: "implement", state: "working", note: "" }] },
      ],
    },
    { id: "gates", title: "Gates", state: "waiting", note: "", url: "", nodes: [] },
    { id: "merge-request", title: "Merge request", state: "waiting", note: "", url: "", nodes: [] },
  ],
  links: [{ label: "Pipeline", url: "https://gitlab.example.com/shop/orders/-/pipelines/41" }],
  note: "",
};

test("the comment names each phase with its state and its link", () => {
  expect(commentOf(working)).toBe(
    [
      "h4. (on) Baukasten Factory: the implementation is at work",
      "",
      "The factory works at the step implement, task 1 of 2.",
      "",
      "||Phase||State||",
      "|[Produce|https://gitlab.example.com/shop/orders/-/jobs/1]|(on) at work|",
      "|Gates|(off) waiting|",
      "|Merge request|(off) waiting|",
      "",
      "*Steps:* (/) specify (attempt 2 of 3) → (on) build (task 1 of 2): (on) implement",
      "",
      "[Pipeline|https://gitlab.example.com/shop/orders/-/pipelines/41] · Run {{20261219-101500-a1b2}}",
      "",
      "_Written by the browser extension of Baukasten Factory. It writes this comment again when the state of the run changes._",
    ].join("\n"),
  );
});

test("the comment of a run that ended says how", () => {
  expect(commentOf({ ...working, outcome: "passed", message: "The merge request !8 is ready for review." })).toContain(
    "h4. (/) Baukasten Factory: the implementation is ready for review\n\nThe merge request \\!8 is ready for review.",
  );
  expect(commentOf({ ...working, outcome: "failed", message: "The run failed: gate inner/verify failed" })).toContain(
    "h4. (x) Baukasten Factory: the implementation failed",
  );
});

test("what the factory said is shown as text, not as markup", () => {
  const text = commentOf({ ...working, message: "The run failed: {code} in [a|b] *bold*" });

  expect(text).toContain("The run failed: \\{code\\} in \\[a\\|b\\] \\*bold\\*");
});

test("the same state gives the same comment", () => {
  expect(commentOf(working)).toBe(commentOf(structuredClone(working)));
});

test("a run gets a new comment, and then that comment again", async () => {
  const fetcher = vi.fn(async (_url: string, _init: RequestInit) => new Response(JSON.stringify({ id: "10042" }), { status: 201 }));

  const id = await writeComment(base, "SHOP-12", "", "first", fetcher as unknown as typeof fetch);
  await writeComment(base, "SHOP-12", id, "second", fetcher as unknown as typeof fetch);

  expect(id).toBe("10042");
  expect(fetcher.mock.calls.map(([url, init]) => `${init.method} ${url}`)).toEqual([
    "POST https://jira.example.com/rest/api/2/issue/SHOP-12/comment",
    "PUT https://jira.example.com/rest/api/2/issue/SHOP-12/comment/10042",
  ]);
  expect(JSON.parse(String(fetcher.mock.calls[1][1].body))).toEqual({ body: "second" });
  expect((fetcher.mock.calls[0][1].headers as Record<string, string>)["X-Atlassian-Token"]).toBe("no-check");
});

test("a comment that was removed in Jira is written anew", async () => {
  const fetcher = vi.fn(async (_url: string, init: RequestInit) =>
    init.method === "PUT" ? new Response("{}", { status: 404 }) : new Response(JSON.stringify({ id: "10043" }), { status: 201 }),
  );

  expect(await writeComment(base, "SHOP-12", "10042", "again", fetcher as unknown as typeof fetch)).toBe("10043");
});

test("a person who may not comment is told so", async () => {
  const refused = vi.fn(async () => new Response("{}", { status: 403 }));

  await expect(writeComment(base, "SHOP-12", "", "x", refused as unknown as typeof fetch)).rejects.toThrow("Jira does not let you comment on this ticket.");
});
