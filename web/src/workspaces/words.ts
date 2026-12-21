import type { Folder, Folders, Place } from "../api/types";
import type { Tone } from "../ui/Chip";
import { count } from "../ui/format";

// The words of the view of the workspaces. A component shows what these
// functions give and holds no sentence of its own.

/** What the chips of a workspace say: its runs at work, what waits there, and that the operator named it. */
export function marksOf(place: Place): { text: string; tone: Tone }[] {
  const marks: { text: string; tone: Tone }[] = [];
  if (place.at_work > 0) {
    marks.push({ text: `${count(place.at_work, "run")} at work`, tone: "rest" });
  }
  if (place.waiting > 0) {
    marks.push({ text: place.waiting === 1 ? "1 run waits" : `${place.waiting} runs wait`, tone: "wait" });
  }
  if (place.named) {
    marks.push({ text: "Named at the start", tone: "rest" });
  }
  return marks;
}

/** What the chips of a folder say: what it holds, and whether it is served. */
export function folderMarks(folder: Folder): { text: string; tone: Tone }[] {
  const marks: { text: string; tone: Tone }[] = [];
  if (folder.repository) {
    marks.push({ text: "Repository", tone: "rest" });
  }
  if (folder.packages) {
    marks.push({ text: "Packages", tone: "rest" });
  }
  if (folder.workspace) {
    marks.push({ text: "Served", tone: "ok" });
  }
  return marks;
}

/** The folders from the root of the file view down to the folder that it shows, each with its path. */
export function crumbsOf(at: Folders): { name: string; path: string }[] {
  const crumbs = [{ name: at.root, path: at.root }];
  if (at.path === at.root || !at.path.startsWith(at.root)) {
    return crumbs;
  }
  let path = at.root;
  for (const name of at.path.slice(at.root.length).split("/").filter(Boolean)) {
    path = path.endsWith("/") ? path + name : `${path}/${name}`;
    crumbs.push({ name, path });
  }
  return crumbs;
}

/** What opening the folder of the file view means, in one sentence. */
export function openingOf(at: Folders): string {
  if (at.workspace) {
    return "This folder is served as a workspace.";
  }
  if (at.packages) {
    return "This folder holds apm.yml: the factory of the workspace comes from its packages.";
  }
  return "This folder holds no apm.yml. It can be opened, and the web UI then asks to set its factory up.";
}
