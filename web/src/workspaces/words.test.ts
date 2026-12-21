import { expect, test } from "vitest";
import { exampleFolders, exampleWorkspaces } from "../api/examples";
import { crumbsOf, folderMarks, marksOf, openingOf } from "./words";

const [orders, shop] = exampleWorkspaces.workspaces;

test("the chips of a workspace say what works, what waits and who named it", () => {
  expect(marksOf(orders)).toEqual([
    { text: "1 run at work", tone: "rest" },
    { text: "2 runs wait", tone: "wait" },
    { text: "Named at the start", tone: "rest" },
  ]);
  expect(marksOf(shop)).toEqual([]);
  expect(marksOf({ ...shop, at_work: 2, waiting: 1 }).map((m) => m.text)).toEqual(["2 runs at work", "1 run waits"]);
});

test("the chips of a folder say what it holds and whether it is served", () => {
  const [notes, served, , billing] = exampleFolders.folders;
  expect(folderMarks(notes)).toEqual([]);
  expect(folderMarks(served).map((m) => m.text)).toEqual(["Repository", "Packages", "Served"]);
  expect(folderMarks(billing).map((m) => m.text)).toEqual(["Repository", "Packages"]);
});

test("the path of the file view is one link for each folder from the root down", () => {
  expect(crumbsOf(exampleFolders)).toEqual([
    { name: "/home/ana", path: "/home/ana" },
    { name: "work", path: "/home/ana/work" },
  ]);
  expect(crumbsOf({ ...exampleFolders, path: "/home/ana", parent: "" })).toEqual([{ name: "/home/ana", path: "/home/ana" }]);
  expect(crumbsOf({ ...exampleFolders, root: "/", path: "/srv/work" }).map((c) => c.path)).toEqual(["/", "/srv", "/srv/work"]);
});

test("the file view says what opening a folder means", () => {
  expect(openingOf(exampleFolders)).toContain("holds no apm.yml");
  expect(openingOf({ ...exampleFolders, packages: true })).toContain("holds apm.yml");
  expect(openingOf({ ...exampleFolders, workspace: "work-00000000" })).toBe("This folder is served as a workspace.");
});
