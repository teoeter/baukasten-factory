import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleMe } from "../api/examples";
import { Header } from "./Header";

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/");
});

const ana = { state: "ready", value: exampleMe } as const;
const nothing = () => {};

test("the header has the four views, and marks the one that shows", () => {
  render(<Header view="inbox" person={ana} theme="light" onToggleTheme={nothing} />);

  const nav = screen.getByRole("navigation", { name: "Views of the factory" });
  expect(within(nav).getAllByRole("link").map((a) => a.textContent)).toEqual(["Live", "Inbox", "Design", "Costs"]);
  expect(within(nav).getByRole("link", { name: "Inbox" }).getAttribute("aria-current")).toBe("page");
  expect(within(nav).getByRole("link", { name: "Inbox" }).className).toBe("vw vo");
  expect(within(nav).getByRole("link", { name: "Live" }).getAttribute("aria-current")).toBeNull();
});

test("the header says how many runs wait for a person, and nothing when none does", () => {
  const { rerender } = render(<Header view="live" person={ana} waits={3} theme="light" onToggleTheme={nothing} />);

  const nav = screen.getByRole("navigation", { name: "Views of the factory" });
  expect(within(nav).getByRole("link", { name: "Inbox, 3 runs wait for a person" }).textContent).toBe("Inbox3");

  rerender(<Header view="live" person={ana} waits={1} theme="light" onToggleTheme={nothing} />);
  expect(within(nav).getByRole("link", { name: "Inbox, 1 run waits for a person" })).toBeDefined();

  rerender(<Header view="live" person={ana} waits={0} theme="light" onToggleTheme={nothing} />);
  expect(within(nav).getByRole("link", { name: "Inbox" }).textContent).toBe("Inbox");
});

test("a view of the header opens without loading the page", () => {
  render(<Header view="live" person={ana} theme="light" onToggleTheme={nothing} />);

  fireEvent.click(screen.getByRole("link", { name: "Costs" }));

  expect(window.location.pathname).toBe("/costs");
});

test("the header shows who the web API names", () => {
  render(<Header view="live" person={ana} theme="light" onToggleTheme={nothing} />);

  expect(screen.getByRole("img", { name: "Signed in as ana" }).textContent).toBe("A");
});

test("the header says when nobody is named", () => {
  render(<Header view="live" person={{ state: "ready", value: { name: "", source: "none" } }} theme="light" onToggleTheme={nothing} />);

  expect(screen.getByRole("img", { name: "Nobody is named for this browser" }).textContent).toBe("?");
});

test("the switch of the theme names the theme it switches to", () => {
  const onToggleTheme = vi.fn();
  const { rerender } = render(<Header view="live" person={ana} theme="light" onToggleTheme={onToggleTheme} />);

  const button = screen.getByRole("button", { name: "Switch between the light and the dark theme" });
  expect(button.textContent).toBe("Dark");
  expect(button.getAttribute("aria-pressed")).toBe("false");
  fireEvent.click(button);
  expect(onToggleTheme).toHaveBeenCalledTimes(1);

  rerender(<Header view="live" person={ana} theme="dark" onToggleTheme={onToggleTheme} />);
  expect(button.textContent).toBe("Light");
  expect(button.getAttribute("aria-pressed")).toBe("true");
});

test("the field of the header opens the search", () => {
  const onFind = vi.fn();
  render(<Header view="live" person={ana} onFind={onFind} theme="light" onToggleTheme={nothing} />);

  const field = screen.getByRole("button", { name: "Find a run, a step, a module, or do something" });
  expect(field.getAttribute("aria-keyshortcuts")).toBe("Meta+K Control+K");
  fireEvent.click(field);
  expect(onFind).toHaveBeenCalledOnce();
});

test("the bell opens the notifications and marks that some are new", () => {
  const { container, rerender } = render(<Header view="live" person={ana} news={3} theme="light" onToggleTheme={nothing} />);
  expect(screen.getByRole("link", { name: "Notifications, 3 new" }).getAttribute("href")).toBe("/notifications");
  expect(container.querySelector(".bell-new")).not.toBeNull();

  rerender(<Header view="live" person={ana} notesOpen theme="light" onToggleTheme={nothing} />);
  expect(screen.getByRole("link", { name: "Notifications" }).getAttribute("href")).toBe("/");
});

test("a new run is one click away", () => {
  render(<Header view="live" person={ana} theme="light" onToggleTheme={nothing} />);

  expect(screen.getByRole("link", { name: "New run" }).getAttribute("href")).toBe("/new");
});

test("on a narrow screen the header of the live view leads to the inbox and to the notifications, and to nothing else", () => {
  render(<Header view="live" person={ana} waits={3} news={2} short theme="light" onToggleTheme={nothing} />);

  const nav = screen.getByRole("navigation", { name: "Views of the factory" });
  expect(within(nav).getAllByRole("link").map((a) => a.getAttribute("aria-label"))).toEqual(["Notifications, 2 new", "Inbox, 3 runs wait for a person"]);
  expect(within(nav).getByRole("link", { name: "Inbox, 3 runs wait for a person" }).textContent).toBe("Inbox3");
  expect(screen.getByRole("link", { name: "Baukasten Factory" }).getAttribute("href")).toBe("/");
  expect(screen.queryByRole("link", { name: "New run" })).toBeNull();
  expect(screen.queryByRole("button")).toBeNull();
});

test("on a narrow screen the header of every other view leads back to the live view", () => {
  const { rerender } = render(<Header view="inbox" person={ana} waits={3} short theme="light" onToggleTheme={nothing} />);

  const nav = screen.getByRole("navigation", { name: "Views of the factory" });
  expect(within(nav).getAllByRole("link").map((a) => [a.textContent, a.getAttribute("href")])).toEqual([["Live", "/"]]);

  // The list of the notifications lies over the live view.
  rerender(<Header view="live" person={ana} notesOpen short theme="light" onToggleTheme={nothing} />);
  expect(within(nav).getAllByRole("link").map((a) => a.textContent)).toEqual(["Live"]);
});

test("the header names the workspace and leads to the view of the workspaces", () => {
  const { rerender } = render(<Header view="live" person={ana} workspace="orders" theme="light" onToggleTheme={nothing} />);

  const tab = screen.getByRole("link", { name: "Workspace orders. Choose another" });
  expect(tab.textContent).toBe("orders");
  expect(tab.getAttribute("href")).toBe("/workspaces");
  expect(tab.getAttribute("aria-current")).toBeNull();
  // The four views stay as they are.
  expect(within(screen.getByRole("navigation", { name: "Views of the factory" })).getAllByRole("link")).toHaveLength(4);

  fireEvent.click(tab);
  expect(window.location.pathname).toBe("/workspaces");

  // On the view of the workspaces the name is the tab that shows.
  rerender(<Header view={undefined} person={ana} workspace="orders" onWorkspaces theme="light" onToggleTheme={nothing} />);
  expect(screen.getByRole("link", { name: "Workspace orders. Choose another" }).getAttribute("aria-current")).toBe("page");

  // A web API that names no workspace of the page: the header shows none.
  rerender(<Header view="live" person={ana} theme="light" onToggleTheme={nothing} />);
  expect(screen.queryByRole("link", { name: /^Workspace / })).toBeNull();
});

test("without a workspace the header has the logo, the theme and the person only", () => {
  const onToggle = vi.fn();
  render(<Header view={undefined} person={ana} bare theme="light" onToggleTheme={onToggle} />);

  expect(screen.queryByRole("navigation", { name: "Views of the factory" })).toBeNull();
  expect(screen.queryByRole("link", { name: "New run" })).toBeNull();
  expect(screen.getAllByRole("link").map((a) => a.textContent)).toEqual(["Baukasten Factory"]);
  expect(screen.getByRole("img", { name: "Signed in as ana" })).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Switch between the light and the dark theme" }));
  expect(onToggle).toHaveBeenCalled();
});
