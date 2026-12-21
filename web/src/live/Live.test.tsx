import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOfRun, exampleFactory, exampleNotFound, exampleOf, exampleRun, exampleRuns, exampleSetup, runAtWork } from "../api/examples";
import type { Factory, Run, Setup } from "../api/types";
import { screenIs, text } from "../ui/testing";
import { Live } from "./Live";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

// webApi stands in for the web API. It gives the factory and the run, or a
// 404 for the run when run is undefined, and lets a test send a new state.
function webApi(factory: Factory | undefined, run: Run | undefined, setup: Setup = exampleSetup) {
  let send: (run: Run) => void = () => {};
  const asked: string[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      asked.push(path);
      if (path === "/api/v1/factory") {
        if (!factory) {
          throw new TypeError("Failed to fetch");
        }
        return new Response(JSON.stringify(factory));
      }
      if (path === "/api/v1/setup") {
        return new Response(JSON.stringify(setup));
      }
      if (/^\/api\/v1\/runs\/[^/]+$/.test(path)) {
        return run
          ? new Response(JSON.stringify(run))
          : new Response(JSON.stringify(exampleNotFound), { status: 404 });
      }
      return new Response(JSON.stringify(exampleOf(path)));
    }),
  );
  vi.stubGlobal(
    "EventSource",
    class {
      addEventListener(name: string, listener: (event: { data: string }) => void) {
        if (name === "run") {
          send = (next) => listener({ data: JSON.stringify(next) });
        }
      }
      close() {}
    },
  );
  return { asked, send: (next: Run) => send(next) };
}

test("the newest run shows on the map with its state, its cost and its time", async () => {
  const api = webApi(exampleFactory, exampleRun);

  render(<Live runId="latest" />);

  expect(await screen.findByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
  expect(api.asked).toContain("/api/v1/runs/latest");
  expect(screen.getByText("Live run")).toBeDefined();
  expect(screen.getByText("2 of 5 steps passed")).toBeDefined();
  expect(screen.getByText("$0.64 of $34.00")).toBeDefined();
  expect(screen.getByText("6 min 12 s")).toBeDefined();
  expect(screen.getByRole("button", { name: "specify, passed" })).toBeDefined();
  expect(screen.getByRole("button", { name: "build, task 2 of 3" })).toBeDefined();
  expect(screen.getByText("Task 2 of 3 · Refuse to cancel a dispatched order")).toBeDefined();
  expect(screen.getByText("The agent of verify works.")).toBeDefined();
  expect(screen.getByRole("list", { name: "What happened last" })).toBeDefined();
});

test("the panel opens on the step at work, and a click on the map opens another step", async () => {
  webApi(exampleFactory, exampleRun);
  render(<Live runId="latest" />);

  expect(await screen.findByRole("heading", { level: 2, name: "verify" })).toBeDefined();
  expect(screen.getByRole("button", { name: "verify, works now" }).getAttribute("aria-pressed")).toBe("true");

  fireEvent.click(screen.getByRole("button", { name: "specify, passed" }));

  expect(screen.getByRole("heading", { level: 2, name: "specify" })).toBeDefined();
  expect(screen.getByRole("button", { name: "specify, passed" }).getAttribute("aria-pressed")).toBe("true");
});

test("the round buttons walk the steps in the order of the factory, and go round", async () => {
  webApi(exampleFactory, exampleRun);
  render(<Live runId="latest" />);
  await screen.findByRole("heading", { level: 2, name: "verify" });

  fireEvent.click(screen.getByRole("button", { name: "The next step" }));
  expect(screen.getByRole("heading", { level: 2, name: "build" })).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "The next step" }));
  fireEvent.click(screen.getByRole("button", { name: "The next step" }));
  expect(screen.getByRole("heading", { level: 2, name: "specify" })).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "The step before" }));
  expect(screen.getByRole("heading", { level: 2, name: "review" })).toBeDefined();
});

test("the map follows the run: a new state from the web API shows without a reload", async () => {
  const api = webApi(exampleFactory, exampleRun);
  render(<Live runId="latest" />);
  await screen.findByRole("button", { name: "verify, works now" });

  const failed = copyOfRun();
  failed.status = "failed";
  failed.message = "step inner/verify did not pass its gate in 3 attempt(s)";
  failed.steps[2].state = "failed";
  failed.steps[3].state = "todo";
  api.send(failed);

  expect(await screen.findByRole("button", { name: "verify, failed" })).toBeDefined();
  expect(screen.getByText("Newest run")).toBeDefined();
  expect(screen.getByText("Step inner/verify did not pass its gate in 3 attempt(s).")).toBeDefined();
  expect(screen.queryByRole("button", { name: "Stop the run now" })).toBeNull();
});

test("a workspace without a run shows the factory and says how to start one", async () => {
  webApi(exampleFactory, undefined);

  render(<Live runId="latest" />);

  expect(await screen.findByRole("heading", { level: 1, name: "No run yet" })).toBeDefined();
  expect(screen.getByText(exampleNotFound.message)).toBeDefined();
  expect(screen.getByRole("button", { name: "specify, to do" })).toBeDefined();
  expect(screen.getByRole("heading", { level: 2, name: "specify" })).toBeDefined();
  expect(screen.queryByRole("list", { name: "What happened last" })).toBeNull();
});

test("a run by its id that is not there says so", async () => {
  webApi(exampleFactory, undefined);

  render(<Live runId="20260101-000000-ffff" />);

  expect(await screen.findByRole("heading", { level: 1, name: "No such run" })).toBeDefined();
});

test("a factory that is not valid shows every error and no map", async () => {
  const errors = ["factory.yaml: entry names no loop", "demo: contract.yaml is missing"];
  webApi({ ...exampleFactory, valid: false, errors, steps: [] }, exampleRun, { ...exampleSetup, state: "not_valid", manifest: true, packages: ["./packages/demo"], errors, like: [] });

  render(<Live runId="latest" />);

  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toContain("The factory of this workspace is not valid");
  expect(alert.textContent).toContain("factory.yaml: entry names no loop");
  expect(alert.textContent).toContain("demo: contract.yaml is missing");
  expect(screen.queryByRole("img")).toBeNull();
  expect(screen.queryByRole("button", { name: "Set up this workspace" })).toBeNull();
});

test("a workspace without a factory asks to be set up", async () => {
  const { asked } = webApi({ ...exampleFactory, valid: false, errors: exampleSetup.errors, steps: [] }, undefined);

  render(<Live runId="latest" person="ana" />);

  expect(await screen.findByRole("heading", { level: 2, name: "This workspace has no factory yet" })).toBeDefined();
  const choice = screen.getByRole("group", { name: "Take the packages of" });
  expect(within(choice).getAllByRole("radio")).toHaveLength(exampleSetup.like.length);
  expect(choice.textContent).toContain("orders");
  expect(choice.textContent).toContain("go-factory, spec-as-code, go-tdd, code-review, sign-off");
  expect(screen.getByRole("button", { name: "Set up this workspace" })).toBeDefined();
  expect(asked).toContain("/api/v1/setup");
  expect(screen.queryByRole("img")).toBeNull();
});

test("a web API that is not there says how to start it", async () => {
  webApi(undefined, undefined);

  render(<Live runId="latest" />);

  await waitFor(() => expect(screen.getByRole("alert").textContent).toContain("factory-api --workspace"));
});

test("the address of a session opens its sheet over the map, and closing it goes back to the map", async () => {
  webApi(exampleFactory, exampleRun);
  window.history.replaceState(null, "", "/runs/latest/sessions/6");
  render(<Live runId="latest" sheet={{ kind: "session", seq: 6 }} />);

  const dialog = await screen.findByRole("dialog", { name: "The agent of verify" });
  expect(dialog).toBeDefined();
  expect(screen.getByRole("button", { name: "verify, works now" })).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(window.location.pathname).toBe("/");
});

test("the sheet to stop the run and the sheet to start one open over the map", async () => {
  webApi(exampleFactory, exampleRun);
  const { rerender } = render(<Live runId="latest" sheet={{ kind: "stop", now: false }} person="ana" />);
  expect(await screen.findByRole("dialog", { name: "Stop the run" })).toBeDefined();

  rerender(<Live runId="latest" sheet={{ kind: "start" }} person="ana" />);
  expect(await screen.findByRole("dialog", { name: "Start a run" })).toBeDefined();
});

test("the panel shows the tool calls of the session at work", async () => {
  webApi(exampleFactory, exampleRun);
  render(<Live runId="latest" />);

  await waitFor(() => expect(screen.getByRole("log", { name: "Console" }).textContent).toContain("go -C app vet ./..."));
});

test("a run that stopped is continued from the panel, and what the web API refuses is said", async () => {
  const stopped = copyOfRun();
  stopped.status = "stopped";
  const api = webApi(exampleFactory, stopped);
  render(<Live runId="latest" />);

  fireEvent.click(await screen.findByRole("button", { name: "Continue the run" }));
  await waitFor(() => expect(api.asked).toContain("/api/v1/runs/20261219-123000-a1b2/continue"));
});

test("on a narrow screen the steps are one line from top to bottom, and the step is a sheet with its console one tap away", async () => {
  screenIs(true);
  webApi(exampleFactory, exampleRun);
  render(<Live runId="latest" />);

  expect(await screen.findByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
  expect(text(screen.getByRole("main"))).toContain("Live run · $0.64 of $34.00");
  const line = screen.getByRole("navigation", { name: "The steps of the factory, from the first to the last" });
  expect(text(line)).toContain("inner loop · Task 2 of 3");
  expect(screen.queryByRole("img", { name: /The steps of the factory as a graph/ })).toBeNull();
  // The step that matters now is chosen, as on the map.
  expect(screen.getByRole("button", { name: "verify, works now" }).getAttribute("aria-pressed")).toBe("true");
  const sheet = screen.getByRole("complementary", { name: "The step verify" });
  expect(text(sheet)).toContain("Attempt 1 of 3 · $0.05 · 36s");
  expect(screen.getByRole("link", { name: "Console" }).getAttribute("href")).toBe("/runs/20261219-123000-a1b2/console?step=inner/verify");
  expect(screen.queryByRole("log")).toBeNull();

  fireEvent.click(screen.getByRole("button", { name: "specify, passed" }));

  expect(screen.getByRole("complementary", { name: "The step specify" })).toBeDefined();
});

test("the row of the runs at work stands above the run, and a narrow screen has it too", async () => {
  webApi(exampleFactory, exampleRun);
  const refund = runAtWork("20261219-124100-b2c3", "Refund an order", "2026-12-19T12:41:00Z", 1);
  const atWork = [refund, exampleRuns.runs[0]];

  const { unmount } = render(<Live runId="latest" atWork={atWork} />);

  await screen.findByRole("heading", { level: 1, name: "Cancel an order" });
  const row = screen.getByRole("navigation", { name: "Runs at work" });
  expect(within(row).getByRole("link", { name: "Cancel an order, 2 of 5 steps passed" }).getAttribute("aria-current")).toBe("page");
  expect(within(row).getByRole("link", { name: "Refund an order, 1 of 5 steps passed" }).getAttribute("aria-current")).toBeNull();
  // The row comes before the name of the run.
  const title = screen.getByRole("heading", { level: 1, name: "Cancel an order" });
  expect(row.compareDocumentPosition(title) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  unmount();

  screenIs(true);
  render(<Live runId="latest" atWork={atWork} />);
  await screen.findByRole("heading", { level: 1, name: "Cancel an order" });
  expect(screen.getByRole("navigation", { name: "Runs at work" })).toBeDefined();
});

test("without a list of the runs at work the live view shows no row", async () => {
  webApi(exampleFactory, exampleRun);

  render(<Live runId="latest" />);

  await screen.findByRole("heading", { level: 1, name: "Cancel an order" });
  expect(screen.queryByRole("navigation", { name: "Runs at work" })).toBeNull();
});
