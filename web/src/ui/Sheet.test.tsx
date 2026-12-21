import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { Sheet } from "./Sheet";

afterEach(cleanup);

function show(onClose = vi.fn()) {
  render(
    <Sheet label="Stop the run" eyebrow="Live run" title="Stop this run?" onClose={onClose}>
      <p>What is inside</p>
    </Sheet>,
  );
  return onClose;
}

test("a sheet is a dialog with its name, its title and what is inside", () => {
  show();

  const dialog = screen.getByRole("dialog", { name: "Stop the run" });
  expect(dialog.getAttribute("aria-modal")).toBe("true");
  expect(screen.getByRole("heading", { name: "Stop this run?" })).toBeDefined();
  expect(screen.getByText("What is inside")).toBeDefined();
  expect(document.activeElement).toBe(dialog);
});

test("the close button, the Escape key and a click beside the sheet close it", () => {
  const onClose = show();

  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  fireEvent.keyDown(window, { key: "Escape" });
  fireEvent.mouseDown(screen.getByRole("dialog").parentElement as HTMLElement);

  expect(onClose).toHaveBeenCalledTimes(3);
});

test("a click inside the sheet does not close it", () => {
  const onClose = show();

  fireEvent.mouseDown(screen.getByText("What is inside"));

  expect(onClose).not.toHaveBeenCalled();
});

test("a sheet can be wider and as high as the view", () => {
  render(
    <Sheet label="The findings" eyebrow="review" title="Why review failed" size="mid" fill onClose={vi.fn()}>
      <p>Inside</p>
    </Sheet>,
  );

  expect(screen.getByRole("dialog", { name: "The findings" }).className).toBe("pn sheet sheet-mid sheet-fill");
});
