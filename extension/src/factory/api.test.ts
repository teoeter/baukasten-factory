import { expect, test, vi } from "vitest";
import conflict from "../../../api/testdata/error-conflict.json";
import { Trouble } from "../workflow/model";
import { readRun, startRun, type Factory } from "./api";

const base = "http://127.0.0.1:8321";

function factory(res: () => Response): Factory & { calls: [string, RequestInit][] } {
  const calls: [string, RequestInit][] = [];
  const fetcher = vi.fn(async (url: string, init: RequestInit = {}) => {
    calls.push([url, init]);
    return res();
  });
  return { base, fetch: fetcher as unknown as typeof fetch, calls };
}

test("a run starts from the request as text", async () => {
  const f = factory(() => new Response(JSON.stringify({ id: "20261219-101500-a1b2" }), { status: 201 }));

  expect(await startRun(f, "# SHOP-12: Cancel\n")).toEqual({ id: "20261219-101500-a1b2" });

  const [url, init] = f.calls[0];
  expect(url).toBe("http://127.0.0.1:8321/api/v1/runs");
  expect(init.method).toBe("POST");
  expect(JSON.parse(String(init.body))).toEqual({ request: "# SHOP-12: Cancel\n" });
});

test("what the web API answers to a refused start is shown", async () => {
  const f = factory(() => new Response(JSON.stringify(conflict), { status: 409 }));

  const problem = await startRun(f, "x").catch((e: Trouble) => e.problem);

  expect(problem).toEqual({ message: `The factory web API refuses: ${conflict.message}` });
});

test("a web API that is not there says so", async () => {
  const down: Factory = { base, fetch: vi.fn(async () => Promise.reject(new TypeError("Failed to fetch"))) as unknown as typeof fetch };

  const problem = await readRun(down, "latest").catch((e: Trouble) => e.problem);

  expect(problem).toEqual({ message: "The factory web API at http://127.0.0.1:8321 cannot be reached. Is factory-api running?" });
});
