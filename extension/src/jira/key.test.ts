import { expect, test } from "vitest";
import { keyOf, projectOf } from "./key";

test("the address of a ticket names its key", () => {
  expect(keyOf("https://jira.example.com/browse/SHOP-12")).toBe("SHOP-12");
  expect(keyOf("https://host.example/jira/browse/OPS2-7?focusedCommentId=3")).toBe("OPS2-7");
  expect(keyOf("https://jira.example.com/projects/SHOP/issues/SHOP-12?filter=all")).toBe("SHOP-12");
});

test("a board names the open ticket in its query", () => {
  expect(keyOf("https://jira.example.com/secure/RapidBoard.jspa?rapidView=4&selectedIssue=SHOP-9")).toBe("SHOP-9");
});

test("a page of a ticket names its key in a meta tag", () => {
  document.head.innerHTML = '<meta name="ajs-issue-key" content="SHOP-3">';
  expect(keyOf("https://jira.example.com/secure/Dashboard.jspa", document)).toBe("SHOP-3");
  document.head.innerHTML = "";
});

test("a page without a ticket has no key", () => {
  expect(keyOf("https://jira.example.com/secure/Dashboard.jspa", document)).toBeNull();
  expect(keyOf("https://jira.example.com/browse/SHOP")).toBeNull();
  expect(keyOf("https://jira.example.com/browse/shop-12")).toBeNull();
  expect(keyOf("not an address")).toBeNull();
});

test("the key of a ticket starts with the key of its project", () => {
  expect(projectOf("SHOP-12")).toBe("SHOP");
  expect(projectOf("MY_TEAM-7")).toBe("MY_TEAM");
});
