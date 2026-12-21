import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { navigate } from "../ui/Link";
import { match, useRoute } from "./routes";

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/");
});

test("each address names its view", () => {
  expect(match("/")).toEqual({ view: "live", runId: "latest" });
  expect(match("/runs/20261219-123000-a1b2")).toEqual({ view: "live", runId: "20261219-123000-a1b2" });
  expect(match("/runs/latest/")).toEqual({ view: "live", runId: "latest" });
  expect(match("/inbox")).toEqual({ view: "inbox" });
  expect(match("/design")).toEqual({ view: "design" });
  expect(match("/notifications")).toEqual({ view: "live", runId: "latest", over: "notifications" });
  expect(match("/notifications/rules")).toEqual({ view: "live", runId: "latest", over: "rules" });
  expect(match("/notifications/other")).toEqual({ view: "unknown", path: "/notifications/other" });
  expect(match("/design/marketplace")).toEqual({ view: "design", sheet: "marketplace" });
  expect(match("/design/packages/spec-as-code")).toEqual({ view: "design", pkg: "spec-as-code" });
  expect(match("/design/packages")).toEqual({ view: "unknown", path: "/design/packages" });
  expect(match("/costs")).toEqual({ view: "costs" });
  expect(match("/costs/20261218-135000-cccc")).toEqual({ view: "costs", runId: "20261218-135000-cccc" });
  expect(match("/costs/a/b")).toEqual({ view: "unknown", path: "/costs/a/b" });
});

test("an address that names no view is unknown", () => {
  expect(match("/nothing")).toEqual({ view: "unknown", path: "/nothing" });
  expect(match("/runs")).toEqual({ view: "unknown", path: "/runs" });
  expect(match("/inbox/20261219-121100-aaaa/part")).toEqual({ view: "unknown", path: "/inbox/20261219-121100-aaaa/part" });
  expect(match("/inbox/20261219-121100-aaaa/files/more")).toEqual({ view: "unknown", path: "/inbox/20261219-121100-aaaa/files/more" });
});

test("the route follows the address of the browser", () => {
  const { result } = renderHook(() => useRoute());
  expect(result.current).toEqual({ view: "live", runId: "latest" });

  act(() => navigate("/costs"));
  expect(result.current).toEqual({ view: "costs" });

  act(() => {
    window.history.replaceState(null, "", "/inbox");
    window.dispatchEvent(new PopStateEvent("popstate"));
  });
  expect(result.current).toEqual({ view: "inbox" });
});

test("the sheets over the map have addresses of their own", () => {
  expect(match("/new")).toEqual({ view: "live", runId: "latest", sheet: { kind: "start" } });
  expect(match("/runs/20261219-123000-a1b2/sessions/6")).toEqual({
    view: "live",
    runId: "20261219-123000-a1b2",
    sheet: { kind: "session", seq: 6 },
  });
  expect(match("/runs/latest/stop")).toEqual({ view: "live", runId: "latest", sheet: { kind: "stop", now: false } });
  expect(match("/runs/latest/stop", "?now=1")).toEqual({ view: "live", runId: "latest", sheet: { kind: "stop", now: true } });
});

test("the inbox has an address for a decision and for each sheet over it", () => {
  expect(match("/inbox")).toEqual({ view: "inbox" });
  expect(match("/inbox/record")).toEqual({ view: "inbox", sheet: "record" });
  expect(match("/inbox/20261219-121100-aaaa")).toEqual({ view: "inbox", runId: "20261219-121100-aaaa" });
  expect(match("/inbox/20261219-121100-aaaa/files")).toEqual({ view: "inbox", runId: "20261219-121100-aaaa", sheet: "files", file: undefined });
  expect(match("/inbox/20261219-121100-aaaa/files", "?path=specs%2Fb.md")).toEqual({ view: "inbox", runId: "20261219-121100-aaaa", sheet: "files", file: "specs/b.md" });
  expect(match("/inbox/20261218-100000-bbbb/findings")).toEqual({ view: "inbox", runId: "20261218-100000-bbbb", sheet: "findings" });
});

test("the console in full screen names its run and may name its step", () => {
  expect(match("/runs/latest/console")).toEqual({ view: "console", runId: "latest", step: "" });
  expect(match("/runs/latest/console", "?step=inner/verify")).toEqual({ view: "console", runId: "latest", step: "inner/verify" });
});

test("an address below a run that the web UI does not know is unknown", () => {
  expect(match("/runs/latest/sessions/last").view).toBe("unknown");
  expect(match("/runs/latest/nowhere").view).toBe("unknown");
});

test("an address below /w names its workspace", () => {
  // The workspace in front names no view: the rest of the address does.
  expect(match("/w/shop-77d0e4c1")).toEqual({ view: "live", runId: "latest" });
  expect(match("/w/shop-77d0e4c1/")).toEqual({ view: "live", runId: "latest" });
  expect(match("/w/shop-77d0e4c1/new")).toEqual({ view: "live", runId: "latest", sheet: { kind: "start" } });
  expect(match("/w/shop-77d0e4c1/runs/20261219-123000-a1b2")).toEqual({ view: "live", runId: "20261219-123000-a1b2" });
  expect(match("/w/shop-77d0e4c1/inbox/record")).toEqual({ view: "inbox", sheet: "record" });
  expect(match("/w/shop-77d0e4c1/runs/latest/console", "?step=inner/verify")).toEqual({ view: "console", runId: "latest", step: "inner/verify" });
  expect(match("/w/shop-77d0e4c1/nothing").view).toBe("unknown");
  // The view of the workspaces belongs to no workspace.
  expect(match("/workspaces")).toEqual({ view: "workspaces" });
  expect(match("/workspaces/")).toEqual({ view: "workspaces" });
  expect(match("/workspaces/other").view).toBe("unknown");
});

test("a link keeps the workspace of the page in the address", () => {
  window.history.replaceState(null, "", "/w/shop-77d0e4c1/inbox");
  const { result } = renderHook(() => useRoute());
  expect(result.current).toEqual({ view: "inbox" });

  act(() => navigate("/costs"));

  expect(window.location.pathname).toBe("/w/shop-77d0e4c1/costs");
  expect(result.current).toEqual({ view: "costs" });

  act(() => navigate("/workspaces"));
  expect(window.location.pathname).toBe("/workspaces");
  expect(result.current).toEqual({ view: "workspaces" });
});
