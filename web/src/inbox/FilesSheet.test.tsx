import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { exampleApprovals, exampleDecide, exampleFile, exampleFileNew, exampleWaiting } from "../api/examples";
import type { FileView } from "../api/types";
import { text } from "../ui/testing";
import { FilesSheet } from "./FilesSheet";
import { useDecide } from "./useDecide";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
});

const wait = exampleWaiting.waiting[0];

interface Props {
  selected?: string;
  opened?: string[];
  file?: FileView;
  onOpen?: (path: string) => void;
  onClose?: () => void;
}

function Files({ selected = "app/orders.go", opened = ["app/orders.go"], file = exampleFile, onOpen = () => {}, onClose = () => {} }: Props) {
  const deciding = useDecide(exampleApprovals, () => {}, () => {});
  return (
    <FilesSheet
      wait={wait}
      approvals={exampleApprovals}
      deciding={deciding}
      person="ana"
      selected={selected}
      opened={opened}
      onOpen={onOpen}
      file={{ state: "ready", value: file }}
      next="/inbox/20261218-100000-bbbb"
      onClose={onClose}
    />
  );
}

test("the sheet lists the files of the approval by folder, with what changed in each", () => {
  render(<Files />);

  const dialog = screen.getByRole("dialog", { name: "The files of the approval" });
  expect(within(dialog).getByRole("heading", { level: 2, name: "Read what you approve" })).toBeDefined();
  expect(text(dialog)).toContain("review · approval of sign");
  const files = within(dialog).getAllByRole("button", { pressed: false }).filter((b) => b.className.includes("fi"));
  expect(files).toHaveLength(3);
  const shown = within(dialog).getByRole("button", { name: /orders\.go Changed/ });
  expect(shown.getAttribute("aria-pressed")).toBe("true");
  expect(text(shown)).toContain("✓ orders.go Changed · in app +14");
  expect(text(within(dialog).getByRole("button", { name: /orders_test\.go/ }))).toContain("orders_test.go New · in app +10");
  expect(text(within(dialog).getByRole("button", { name: /^b\.md/ }))).toContain("b.md New · in specs +4");
  // Two folders, in the order of the files.
  expect([...dialog.querySelectorAll(".files-group .eyebrow")].map((e) => e.textContent)).toEqual(["app", "specs"]);
});

test("the changes of a file are shown against the commit that the run started from", () => {
  render(<Files />);

  const body = screen.getByRole("region", { name: "The file" });
  const lines = [...body.querySelectorAll(".dl")];
  expect(lines).toHaveLength(exampleFile.diff.length);
  expect(text(lines[0])).toBe("1 package app");
  expect(lines[0].className).toBe("dl");
  expect(text(lines[2])).toBe('3 + import "errors"');
  expect(lines[2].className).toBe("dl add");
  expect(screen.getByText("Changed", { selector: ".c" })).toBeDefined();
  expect(text(screen.getByRole("dialog"))).toContain("No check of a gate read this file.");
});

test("the whole file is shown when the person asks for it", () => {
  render(<Files />);

  fireEvent.click(screen.getByRole("button", { name: "Whole file" }));

  const lines = [...screen.getByRole("region", { name: "The file" }).querySelectorAll(".dl")];
  expect(lines).toHaveLength(exampleFile.content.trimEnd().split("\n").length);
  expect(lines.every((l) => l.className === "dl")).toBe(true);
  expect(text(lines[lines.length - 1])).toBe(`${lines.length} }`);
  expect(screen.getByRole("button", { name: "Whole file" }).getAttribute("aria-pressed")).toBe("true");
});

test("the checks that read a file are named with their results", () => {
  render(<Files selected="specs/b.md" opened={["specs/b.md"]} file={exampleFileNew} />);

  expect(text(screen.getByRole("dialog"))).toContain("The gate already checked this file: format passed wording 0.95");
  expect(screen.getByText("New", { selector: ".c" })).toBeDefined();
});

test("a click on a file asks to open it", () => {
  const onOpen = vi.fn();
  render(<Files onOpen={onOpen} />);

  fireEvent.click(screen.getByRole("button", { name: /^a\.md/ }));

  expect(onOpen).toHaveBeenCalledWith("specs/a.md");
});

test("the sheet says how many files the person opened, and the approval covers all of them", async () => {
  const decide = vi.spyOn(client, "decide").mockResolvedValue(exampleDecide);
  render(<Files opened={["app/orders.go", "specs/a.md", "specs/b.md"]} />);

  expect(screen.getByRole("img", { name: "You opened 3 of 4 files" })).toBeDefined();
  expect(text(screen.getByRole("dialog"))).toContain("Your approval is bound to these 4 files as they are now, digest a16b…10e1. If one changes, the gate asks again.");

  fireEvent.click(screen.getByRole("button", { name: "Approve as ana" }));

  expect(text(screen.getByRole("alertdialog", { name: "Confirm the approval" }))).toBe("Approve 4 files as ana? You opened 3 of them. The approval counts for all 4.");
  expect(decide).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "Yes, approve" }));

  const status = await screen.findByRole("status");
  expect(text(status)).toContain("Approved. The gate of review opens and the run goes on.");
  expect(text(status)).toContain("Recorded for ana, digest a16b…10e1.");
  expect(decide).toHaveBeenCalledWith(wait.id, { reject: false, reason: "", digests: { "demo/sign": exampleApprovals.checks[0].digest } });
  expect(screen.getByRole("link", { name: "See the record" }).getAttribute("href")).toBe("/inbox/record");
});

test("a person who opened every file is told so", () => {
  render(<Files opened={["app/orders.go", "app/orders_test.go", "specs/a.md", "specs/b.md"]} />);

  fireEvent.click(screen.getByRole("button", { name: "Approve as ana" }));

  expect(text(screen.getByRole("alertdialog"))).toBe("Approve 4 files as ana? You opened all of them.");
});

test("a rejection is asked for in the panel, so the sheet closes", () => {
  const onClose = vi.fn();
  render(<Files onClose={onClose} />);

  fireEvent.click(screen.getByRole("button", { name: "Reject with a reason" }));

  expect(onClose).toHaveBeenCalledTimes(1);
});

test("a file that did not change in the run is shown whole, and the sheet says why", () => {
  render(<Files file={{ ...exampleFile, state: "unchanged", diff: [], added: 0 }} />);

  expect(text(screen.getByRole("region", { name: "The file" }))).toContain("This file did not change in the run. Here is the whole file.");
});
