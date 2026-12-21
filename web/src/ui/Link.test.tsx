import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { Link } from "./Link";

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/");
});

test("a click moves the address without loading the page, and tells the shell", () => {
  const heard = vi.fn();
  window.addEventListener("popstate", heard);
  render(<Link to="/inbox">Inbox</Link>);

  const notPrevented = fireEvent.click(screen.getByRole("link", { name: "Inbox" }));

  expect(notPrevented).toBe(false);
  expect(window.location.pathname).toBe("/inbox");
  expect(heard).toHaveBeenCalledTimes(1);
  window.removeEventListener("popstate", heard);
});

test("a click with a key held is left to the browser", () => {
  // The page of the test must not go anywhere: this stands in for the browser.
  let left = false;
  const browser = (event: Event) => {
    left = !event.defaultPrevented;
    event.preventDefault();
  };
  document.addEventListener("click", browser);
  render(<Link to="/inbox">Inbox</Link>);

  fireEvent.click(screen.getByRole("link", { name: "Inbox" }), { metaKey: true });

  expect(left).toBe(true);
  expect(window.location.pathname).toBe("/");
  document.removeEventListener("click", browser);
});

test("the link of the current view says so", () => {
  render(
    <Link to="/" current>
      Live
    </Link>,
  );

  expect(screen.getByRole("link", { name: "Live" }).getAttribute("aria-current")).toBe("page");
});
