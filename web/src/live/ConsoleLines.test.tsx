import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { text } from "../ui/testing";
import { afterEach, expect, test, vi } from "vitest";
import { exampleConsole } from "../api/examples";
import { ConsoleLines } from "./ConsoleLines";
import { lineOf } from "./words";

afterEach(cleanup);

const lines = exampleConsole.lines.map(lineOf);

test("each tool call is a line with its time, its tool and what the agent asked for", () => {
  const { container } = render(<ConsoleLines lines={lines} timeZone="UTC" />);

  const rows = container.querySelectorAll(".ln-plain");
  expect(rows).toHaveLength(4);
  expect(text(rows[0])).toContain("12:33:30 Read plans/PLAN-001-cancel-an-order.tasks.yaml");
  expect(text(rows[3])).toContain("12:33:39 Bash go -C app build ./...");
});

test("a refused call says so", () => {
  render(<ConsoleLines lines={lines} timeZone="UTC" />);

  expect(text(screen.getByText(/denied by the runner settings/))).toContain(
    "Refused Bash(go install golang.org/x/tools/cmd/goimports@latest) denied by the runner settings",
  );
});

test("a line that can open shows the output of its tool call", () => {
  const onToggle = vi.fn();
  const { rerender } = render(<ConsoleLines lines={lines} onToggle={onToggle} timeZone="UTC" />);
  const first = screen.getByRole("button", { name: /plans\/PLAN-001/ });
  expect(first.getAttribute("aria-expanded")).toBe("false");

  fireEvent.click(first);
  expect(onToggle).toHaveBeenCalledWith("call-1");
  rerender(<ConsoleLines lines={lines} onToggle={onToggle} open="call-1" timeZone="UTC" />);

  expect(screen.getByRole("button", { name: /plans\/PLAN-001/ }).getAttribute("aria-expanded")).toBe("true");
  expect(text(document.querySelector("pre.out"))).toContain("T2 Refuse to cancel a dispatched order this task");
});

test("an open line without output says that it has none", () => {
  render(<ConsoleLines lines={lines} onToggle={() => {}} open="call-3" timeZone="UTC" />);

  expect(screen.getByText("No output for this line.")).toBeDefined();
});

test("a console without a line says why", () => {
  render(<ConsoleLines lines={[]} empty="No agent at this step" />);

  expect(screen.getByText(/No agent at this step/)).toBeDefined();
});
