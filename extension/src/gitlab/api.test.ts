import { expect, test, vi } from "vitest";
import { Trouble } from "../workflow/model";
import { branchPipeline, csrfToken, project, startPipeline, trace, user, type GitLab, type Project } from "./api";

const base = "https://gitlab.example.com";
const orders: Project = { id: 7, path_with_namespace: "shop/orders", default_branch: "main", web_url: `${base}/shop/orders` };
const page = '<html><head><meta name="csrf-token" content="tok-123" /></head><body>New pipeline</body></html>';

type Route = (url: string, init: RequestInit) => Response | undefined;

/** A GitLab whose answers the routes give. A page answers with the address it was asked at. */
function gitlab(...routes: Route[]): GitLab & { calls: { url: string; init: RequestInit }[] } {
  const calls: { url: string; init: RequestInit }[] = [];
  const fetcher = vi.fn(async (input: RequestInfo | URL, init: RequestInit = {}) => {
    const url = String(input);
    calls.push({ url, init });
    for (const route of routes) {
      const res = route(url, init);
      if (res) {
        if (res.url === "") {
          Object.defineProperty(res, "url", { value: url });
        }
        return res;
      }
    }
    return new Response("{}", { status: 404 });
  });
  return { base, fetch: fetcher as unknown as typeof fetch, calls };
}

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
const newPipelinePage: Route = (url) => (url.endsWith("/shop/orders/-/pipelines/new") ? new Response(page) : undefined);
const problem = (run: Promise<unknown>) => run.then(() => null, (e: Trouble) => e.problem);

test("a person who is not signed in to GitLab is told to sign in", async () => {
  const signIn = { message: "Sign in to GitLab in this browser.", link: { label: "Sign in to GitLab", url: `${base}/users/sign_in` } };

  // The API answers 401.
  expect(await problem(user(gitlab(() => json({ message: "401 Unauthorized" }, 401))))).toEqual(signIn);

  // A page sends the person to the sign-in page, so no pipeline is asked for.
  const signedOut = gitlab((url) => {
    if (url.endsWith("/-/pipelines/new")) {
      const res = new Response("<html>Sign in</html>");
      Object.defineProperty(res, "url", { value: `${base}/users/sign_in` });
      return res;
    }
    return undefined;
  });
  expect(await problem(startPipeline(signedOut, orders, "main", "# SHOP-12: Cancel", "variable"))).toEqual(signIn);
  expect(signedOut.calls.some((call) => call.init.method === "POST")).toBe(false);

  // A single sign-on sends the person to another site.
  const elsewhere = gitlab(() => {
    const res = new Response("<html>Company login</html>");
    Object.defineProperty(res, "url", { value: "https://sso.example.com/login" });
    return res;
  });
  expect(await problem(csrfToken(elsewhere, "shop/orders"))).toEqual(signIn);
});

test("the start sends the CSRF token of a GitLab page", async () => {
  const g = gitlab(newPipelinePage, (url, init) =>
    init.method === "POST" && url === `${base}/api/v4/projects/7/pipeline` ? json({ id: 41, status: "created", web_url: `${base}/shop/orders/-/pipelines/41` }, 201) : undefined,
  );

  const started = await startPipeline(g, orders, "main", "# SHOP-12: Cancel", "variable");

  expect(started.id).toBe(41);
  const post = g.calls.find((call) => call.init.method === "POST")!;
  expect((post.init.headers as Record<string, string>)["X-CSRF-Token"]).toBe("tok-123");
  expect(post.init.credentials).toBe("include");
});

test("the intent goes as the variable FACTORY_INTENT, or as the input intent", async () => {
  const body = async (intentAs: "variable" | "input") => {
    const g = gitlab(newPipelinePage, (_, init) => (init.method === "POST" ? json({ id: 41, status: "created", web_url: "" }, 201) : undefined));
    await startPipeline(g, orders, "main", "# SHOP-12: Cancel\n\nCosts $5.", intentAs);
    return JSON.parse(String(g.calls.find((call) => call.init.method === "POST")!.init.body));
  };

  expect(await body("variable")).toEqual({ ref: "main", variables: [{ key: "FACTORY_INTENT", value: "# SHOP-12: Cancel\n\nCosts $5." }] });
  expect(await body("input")).toEqual({ ref: "main", inputs: { intent: "# SHOP-12: Cancel\n\nCosts $5." } });
});

test("what GitLab answers to a refused start is shown", async () => {
  const refused = gitlab(newPipelinePage, (_, init) => (init.method === "POST" ? json({ message: { base: ["Insufficient permissions to set pipeline variables"] } }, 400) : undefined));

  expect(await problem(startPipeline(refused, orders, "main", "x", "variable"))).toEqual({
    message: 'GitLab did not start the pipeline on main of shop/orders: {"base":["Insufficient permissions to set pipeline variables"]}.',
  });

  const forbidden = gitlab(newPipelinePage, (_, init) => (init.method === "POST" ? json({ message: "403 Forbidden" }, 403) : undefined));
  expect(await problem(startPipeline(forbidden, orders, "main", "x", "variable"))).toEqual({
    message: "GitLab did not start the pipeline on main of shop/orders: 403 Forbidden.",
  });
});

test("a page without a token says to sign in again", async () => {
  const g = gitlab((url) => (url.endsWith("/-/pipelines/new") ? new Response("<html><head></head></html>") : undefined));

  expect((await problem(csrfToken(g, "shop/orders")))?.message).toBe("GitLab gave no token for the request. Sign in to GitLab in this browser, then try again.");
});

test("a project that GitLab does not have points at the settings", async () => {
  expect(await problem(project(gitlab(), "shop/nothing"))).toEqual({
    message: "GitLab has no project shop/nothing, or you may not see it. Check the project in the settings.",
    settings: true,
  });

  const g = gitlab((url) => (url === `${base}/api/v4/projects/shop%2Forders` ? json(orders) : undefined));
  expect(await project(g, "shop/orders")).toEqual(orders);
});

test("a GitLab that cannot be reached says so", async () => {
  const down: GitLab = { base, fetch: vi.fn(async () => Promise.reject(new TypeError("Failed to fetch"))) as unknown as typeof fetch };

  expect((await problem(user(down)))?.message).toBe(
    "GitLab at https://gitlab.example.com cannot be reached. Check the address in the settings, and that the extension may reach it.",
  );
});

test("a job without a log and a branch without a pipeline give nothing", async () => {
  expect(await trace(gitlab(), 7, 99)).toBe("");
  expect(await branchPipeline(gitlab((url) => (url.includes("/pipelines?ref=factory%2F2026") ? json([]) : undefined)), 7, "factory/2026")).toBeNull();
});
