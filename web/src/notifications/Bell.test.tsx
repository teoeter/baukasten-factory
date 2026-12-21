import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { Bell } from "./Bell";

afterEach(cleanup);

test("the bell opens the notifications and says how many are new", () => {
  const { container, rerender } = render(<Bell news={4} open={false} />);
  const bell = screen.getByRole("link", { name: "Notifications, 4 new" });
  expect(bell.getAttribute("href")).toBe("/notifications");
  expect(container.querySelector(".bell-new")).not.toBeNull();

  rerender(<Bell news={0} open={false} />);
  expect(screen.getByRole("link", { name: "Notifications" })).toBeDefined();
  expect(container.querySelector(".bell-new")).toBeNull();
});

test("the bell of the open list closes it", () => {
  render(<Bell news={0} open />);
  const bell = screen.getByRole("link", { name: "Notifications" });
  expect(bell.getAttribute("href")).toBe("/");
  expect(bell.getAttribute("aria-current")).toBe("page");
});
