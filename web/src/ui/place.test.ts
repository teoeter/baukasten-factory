import { afterEach, expect, test } from "vitest";
import { inWorkspace, within, withoutWorkspace, workspaceOf } from "./place";

afterEach(() => {
  window.history.replaceState(null, "", "/");
});

test("an address names its workspace, or none", () => {
  expect(workspaceOf("/w/orders-1f0c9a2b/inbox")).toBe("orders-1f0c9a2b");
  expect(workspaceOf("/w/orders-1f0c9a2b")).toBe("orders-1f0c9a2b");
  expect(workspaceOf("/w/my%20shop-77d0e4c1/runs/latest")).toBe("my shop-77d0e4c1");
  expect(workspaceOf("/inbox")).toBe("");
  expect(workspaceOf("/")).toBe("");
  // A view whose name starts with w is no workspace.
  expect(workspaceOf("/workspaces")).toBe("");
  expect(workspaceOf("/w")).toBe("");
});

test("the rest of an address is the address of a view", () => {
  expect(withoutWorkspace("/w/orders-1f0c9a2b/inbox/record")).toBe("/inbox/record");
  expect(withoutWorkspace("/w/orders-1f0c9a2b")).toBe("/");
  expect(withoutWorkspace("/w/orders-1f0c9a2b/")).toBe("/");
  expect(withoutWorkspace("/costs")).toBe("/costs");
});

test("an address is put inside a workspace by its id", () => {
  expect(inWorkspace("orders-1f0c9a2b", "/new")).toBe("/w/orders-1f0c9a2b/new");
  expect(inWorkspace("orders-1f0c9a2b", "/")).toBe("/w/orders-1f0c9a2b");
  expect(inWorkspace("my shop-77d0e4c1", "/inbox")).toBe("/w/my%20shop-77d0e4c1/inbox");
  expect(inWorkspace("", "/inbox")).toBe("/inbox");
});

test("an address stays inside the workspace of the page", () => {
  expect(within("/inbox")).toBe("/inbox");

  window.history.replaceState(null, "", "/w/shop-77d0e4c1/costs");

  expect(within("/inbox")).toBe("/w/shop-77d0e4c1/inbox");
  expect(within("/")).toBe("/w/shop-77d0e4c1");
  expect(within("/runs/20261219-123000-a1b2/stop?now=1")).toBe("/w/shop-77d0e4c1/runs/20261219-123000-a1b2/stop?now=1");
  // The view of the workspaces belongs to no workspace, and an address that names a workspace keeps it.
  expect(within("/workspaces")).toBe("/workspaces");
  expect(within("/w/orders-1f0c9a2b/new")).toBe("/w/orders-1f0c9a2b/new");
});
