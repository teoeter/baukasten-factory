import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { exampleOf } from "../api/examples";
import { screenIs } from "../ui/testing";
import { App } from "./App";

const asked: string[] = [];

beforeEach(() => {
  asked.length = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      asked.push(path);
      return new Response(JSON.stringify(exampleOf(path)));
    }),
  );
  vi.stubGlobal(
    "EventSource",
    class {
      addEventListener() {}
      close() {}
    },
  );
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
  window.localStorage.clear();
  document.documentElement.className = "";
});

test("the start address shows the newest run on the map, for the person the web API names", async () => {
  render(<App />);

  expect(await screen.findByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
  expect(await screen.findByRole("img", { name: "Signed in as ana" })).toBeDefined();
  expect(screen.getByRole("link", { name: "Live" }).getAttribute("aria-current")).toBe("page");
  expect(asked).toContain("/api/v1/runs/latest");
});

test("the address of a run shows that run", async () => {
  window.history.replaceState(null, "", "/runs/20261219-123000-a1b2");

  render(<App />);

  await screen.findByRole("heading", { level: 1, name: "Cancel an order" });
  expect(asked).toContain("/api/v1/runs/20261219-123000-a1b2");
});

test("a view of the header opens without loading the page", async () => {
  render(<App />);
  await screen.findByRole("heading", { level: 1, name: "Cancel an order" });

  fireEvent.click(screen.getByRole("link", { name: /^Inbox/ }));

  expect(await screen.findByRole("heading", { level: 1, name: "Three runs wait for you" })).toBeDefined();
  expect(screen.getByRole("link", { name: /^Inbox/ }).getAttribute("aria-current")).toBe("page");

  fireEvent.click(screen.getByRole("link", { name: "Design" }));
  expect(await screen.findByRole("heading", { level: 1, name: "Steps are blocks. Modules are bricks." })).toBeDefined();
  expect(screen.getByRole("link", { name: "Design" }).getAttribute("aria-current")).toBe("page");
  fireEvent.click(screen.getByRole("link", { name: "Costs" }));
  expect(await screen.findByRole("heading", { level: 1, name: "$0.64 of a limit of $34.00" })).toBeDefined();
  expect(await screen.findByRole("heading", { level: 2, name: "$12.79 spent" })).toBeDefined();
  expect(screen.getByRole("link", { name: "Costs" }).getAttribute("aria-current")).toBe("page");
});

test("the address of the costs can name a run", async () => {
  window.history.replaceState(null, "", "/costs/20261218-135000-cccc");
  render(<App />);

  expect(await screen.findByRole("heading", { level: 1, name: "$10.00 of a limit of $10.00" })).toBeDefined();
  expect(asked).toContain("/api/v1/runs/20261218-135000-cccc");
});

test("the header counts the runs that wait for a person", async () => {
  render(<App />);

  const inbox = await screen.findByRole("link", { name: "Inbox, 3 runs wait for a person" });
  expect(inbox.textContent).toBe("Inbox3");
  expect(asked).toContain("/api/v1/waiting");
});

test("the addresses of the inbox show a decision and the sheets over it", async () => {
  window.history.replaceState(null, "", "/inbox/20261219-121100-aaaa/files?path=specs/b.md");
  render(<App />);

  expect(await screen.findByRole("dialog", { name: "The files of the approval" })).toBeDefined();
  expect(screen.getByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(window.location.pathname).toBe("/inbox/20261219-121100-aaaa");
  expect(screen.queryByRole("dialog")).toBeNull();
});

test("an address without a view says so and leads back", async () => {
  window.history.replaceState(null, "", "/nothing/here");

  render(<App />);

  expect(screen.getByRole("alert").textContent).toContain("no view at /nothing/here");
  fireEvent.click(screen.getByRole("link", { name: "Go to the live view." }));
  expect(await screen.findByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
});

test("the switch of the theme turns the page dark and back", async () => {
  render(<App />);

  const button = screen.getByRole("button", { name: "Switch between the light and the dark theme" });
  expect(document.documentElement.classList.contains("dk")).toBe(false);
  fireEvent.click(button);
  expect(document.documentElement.classList.contains("dk")).toBe(true);
  fireEvent.click(button);
  expect(document.documentElement.classList.contains("dk")).toBe(false);
  await screen.findByRole("heading", { level: 1, name: "Cancel an order" });
});

test("the address of the console shows it in full screen, without the views of the header", async () => {
  window.history.replaceState(null, "", "/runs/latest/console?step=inner/verify");
  render(<App />);

  expect(await screen.findByRole("heading", { level: 1, name: "Console of verify" })).toBeDefined();
  expect(screen.queryByRole("navigation", { name: "Views of the factory" })).toBeNull();
});

test("the button for a new run opens the sheet to start one", async () => {
  render(<App />);
  await screen.findByRole("heading", { level: 1, name: "Cancel an order" });

  fireEvent.click(screen.getByRole("link", { name: "New run" }));

  expect(await screen.findByRole("dialog", { name: "Start a run" })).toBeDefined();
  expect(window.location.pathname).toBe("/new");
});

test("the addresses of the design name one module and the marketplace", async () => {
  window.history.replaceState(null, "", "/design/packages/demo");
  render(<App />);
  expect(await screen.findByRole("heading", { level: 1, name: "Where demo sits" })).toBeDefined();
  expect(asked).toContain("/api/v1/packages/demo");
  cleanup();

  window.history.replaceState(null, "", "/design/marketplace");
  render(<App />);
  expect(await screen.findByRole("dialog", { name: "Add packages to the factory" })).toBeDefined();
  expect(asked).toContain("/api/v1/marketplaces");
});

test("the bell counts what is new, and a bar under the header asks the question of a run that waits", async () => {
  render(<App />);

  expect(await screen.findByRole("link", { name: "Notifications, 4 new" })).toBeDefined();
  const bar = await screen.findByRole("status", { name: "A run waits for you" });
  expect(bar.textContent).toContain("Review failed three times. What now?");
  expect(asked).toContain("/api/v1/notifications");

  // Decide opens the decision of that run. There its own bar is not shown.
  fireEvent.click(screen.getByRole("link", { name: "Decide" }));
  expect(window.location.pathname).toBe("/inbox/20261218-100000-bbbb");
  expect((await screen.findByRole("status", { name: "A run waits for you" })).textContent).not.toContain("Review failed three times.");
});

test("the address of the notifications shows their list over the live view, and the address of the rules their sheet", async () => {
  window.history.replaceState(null, "", "/notifications");
  render(<App />);

  const list = await screen.findByRole("dialog", { name: "Notifications" });
  expect(list.textContent).toContain("May this change pass review?");
  // The list says what waits: the bar is not shown beside it.
  expect(screen.queryByRole("status", { name: "A run waits for you" })).toBeNull();
  expect(await screen.findByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
  expect(screen.getByRole("link", { name: /^Notifications/ }).getAttribute("aria-current")).toBe("page");

  fireEvent.click(screen.getByRole("link", { name: "Who is told, and how" }));
  expect(window.location.pathname).toBe("/notifications/rules");
  expect(await screen.findByRole("dialog", { name: "Who is told, and how" })).toBeDefined();
  expect(asked).toContain("/api/v1/notification-rules");
});

test("the key opens the search over the view, and closing it shows the view as it was", async () => {
  window.history.replaceState(null, "", "/costs");
  render(<App />);
  expect(await screen.findByRole("heading", { level: 2, name: "$12.79 spent" })).toBeDefined();

  fireEvent.keyDown(window, { key: "k", metaKey: true });
  const box = await screen.findByRole("dialog", { name: "Find or do anything" });
  expect(asked).toContain("/api/v1/search?q=");
  expect(box.textContent).toContain("Start a new run");

  fireEvent.keyDown(window, { key: "K", ctrlKey: true });
  expect(screen.queryByRole("dialog", { name: "Find or do anything" })).toBeNull();
  expect(window.location.pathname).toBe("/costs");
  expect(screen.getByRole("heading", { level: 2, name: "$12.79 spent" })).toBeDefined();

  // The field of the header opens it too.
  fireEvent.click(screen.getByRole("button", { name: "Find a run, a step, a module, or do something" }));
  expect(await screen.findByRole("dialog", { name: "Find or do anything" })).toBeDefined();
});

test("on a narrow screen the header is short, and the notifications fill the page without the live view below", async () => {
  screenIs(true);
  render(<App />);

  // The live view: the steps as a line, and a header that leads to the inbox.
  expect(await screen.findByRole("navigation", { name: "The steps of the factory, from the first to the last" })).toBeDefined();
  expect(await screen.findByRole("link", { name: "Inbox, 3 runs wait for a person" })).toBeDefined();
  expect(screen.queryByRole("link", { name: "Costs" })).toBeNull();

  fireEvent.click(await screen.findByRole("link", { name: "Notifications, 4 new" }));

  expect(window.location.pathname).toBe("/notifications");
  expect(await screen.findByRole("dialog", { name: "Notifications" })).toBeDefined();
  expect(screen.queryByRole("navigation", { name: "The steps of the factory, from the first to the last" })).toBeNull();
  expect(screen.getByRole("link", { name: "Live" }).getAttribute("href")).toBe("/");
});

test("on a narrow screen no bar lies over a decision", async () => {
  screenIs(true);
  window.history.replaceState(null, "", "/inbox/20261219-121100-aaaa");
  render(<App />);

  expect(await screen.findByRole("heading", { level: 2, name: "May this change pass review?" })).toBeDefined();
  expect(screen.queryByRole("status", { name: "A run waits for you" })).toBeNull();
});
