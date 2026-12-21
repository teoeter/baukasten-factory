// The workspace of an address of the web UI. One web API serves several
// workspaces, and the address names the one that the page shows: /w/<id> in
// front of every address. An address without it means the first workspace
// (ADR-0069). Only this file reads that part of an address.

const front = /^\/w\/([^/]+)(?=\/|$)/;

/** The view of the workspaces. It belongs to no workspace. */
export const workspacesAt = "/workspaces";

/** The id of the workspace that an address names. Empty when it names none. */
export function workspaceOf(path: string): string {
  const named = front.exec(path);
  if (!named) {
    return "";
  }
  try {
    return decodeURIComponent(named[1]);
  } catch {
    return named[1];
  }
}

/** An address without its workspace, as the table of routes reads it. */
export function withoutWorkspace(path: string): string {
  const rest = path.replace(front, "");
  return rest === "" ? "/" : rest;
}

/** The address to inside the workspace with an id. An empty id means the first workspace. */
export function inWorkspace(id: string, to: string): string {
  if (!id) {
    return to;
  }
  return `/w/${encodeURIComponent(id)}${to === "/" ? "" : to}`;
}

/**
 * Keeps an address inside the workspace that the address of the browser
 * names. The view of the workspaces, and an address that names a workspace
 * itself, stay as they are.
 */
export function within(to: string): string {
  if (!to.startsWith("/") || front.test(to) || withoutSearch(to) === workspacesAt) {
    return to;
  }
  return inWorkspace(workspaceOf(window.location.pathname), to);
}

function withoutSearch(to: string): string {
  return to.replace(/[?#].*$/, "");
}
