import { useEffect, useState } from "react";
import { withoutWorkspace, workspacesAt } from "../ui/place";

// The addresses of the web UI, as the UX specification lists them
// (docs/architecture/ux/README.md). The table is small, so it is code of the
// web UI and no library (ADR-0046).

export type View = "live" | "inbox" | "design" | "costs";

/** A sheet that lies over the live view. */
export type Sheet = { kind: "start" } | { kind: "session"; seq: number } | { kind: "stop"; now: boolean };

/** A sheet that lies over the inbox: the record of decisions, the files of an approval, the findings of a failed gate. */
export type InboxSheet = "record" | "files" | "findings";

/** What lies over the live view, from any view: the list of the notifications, or the sheet of their rules. */
export type Over = "notifications" | "rules";

export type Route =
  | { view: "live"; runId: string; sheet?: Sheet; over?: Over }
  | { view: "console"; runId: string; step: string }
  | { view: "inbox"; runId?: string; sheet?: InboxSheet; file?: string }
  | { view: "design"; pkg?: string; sheet?: "marketplace" }
  | { view: "costs"; runId?: string }
  | { view: "workspaces" }
  | { view: "unknown"; path: string };

/**
 * The view that an address names. search is what follows the question mark.
 * The workspace in front of an address names no view: ui/place.ts reads it.
 */
export function match(path: string, search = ""): Route {
  if (path.replace(/\/+$/, "") === workspacesAt) {
    return { view: "workspaces" };
  }
  const parts = withoutWorkspace(path).split("/").filter(Boolean);
  const query = new URLSearchParams(search);
  if (parts.length === 0) {
    return { view: "live", runId: "latest" };
  }
  if (parts.length === 1 && parts[0] === "new") {
    return { view: "live", runId: "latest", sheet: { kind: "start" } };
  }
  if (parts[0] === "notifications" && parts.length <= 2) {
    if (parts.length === 1) {
      return { view: "live", runId: "latest", over: "notifications" };
    }
    if (parts[1] === "rules") {
      return { view: "live", runId: "latest", over: "rules" };
    }
    return { view: "unknown", path };
  }
  if (parts[0] === "runs" && parts.length >= 2) {
    const runId = decodeURIComponent(parts[1]);
    if (parts.length === 2) {
      return { view: "live", runId };
    }
    if (parts.length === 3 && parts[2] === "stop") {
      return { view: "live", runId, sheet: { kind: "stop", now: query.get("now") === "1" } };
    }
    if (parts.length === 3 && parts[2] === "console") {
      return { view: "console", runId, step: query.get("step") ?? "" };
    }
    if (parts.length === 4 && parts[2] === "sessions" && /^[1-9][0-9]*$/.test(parts[3])) {
      return { view: "live", runId, sheet: { kind: "session", seq: Number(parts[3]) } };
    }
    return { view: "unknown", path };
  }
  if (parts[0] === "inbox") {
    if (parts.length === 1) {
      return { view: "inbox" };
    }
    if (parts.length === 2 && parts[1] === "record") {
      return { view: "inbox", sheet: "record" };
    }
    const runId = decodeURIComponent(parts[1]);
    if (parts.length === 2) {
      return { view: "inbox", runId };
    }
    if (parts.length === 3 && parts[2] === "files") {
      return { view: "inbox", runId, sheet: "files", file: query.get("path") ?? undefined };
    }
    if (parts.length === 3 && parts[2] === "findings") {
      return { view: "inbox", runId, sheet: "findings" };
    }
    return { view: "unknown", path };
  }
  if (parts[0] === "design") {
    if (parts.length === 1) {
      return { view: "design" };
    }
    if (parts.length === 2 && parts[1] === "marketplace") {
      return { view: "design", sheet: "marketplace" };
    }
    if (parts.length === 3 && parts[1] === "packages") {
      return { view: "design", pkg: decodeURIComponent(parts[2]) };
    }
    return { view: "unknown", path };
  }
  if (parts[0] === "costs" && parts.length <= 2) {
    // Without a run the costs show the newest one.
    return parts.length === 1 ? { view: "costs" } : { view: "costs", runId: decodeURIComponent(parts[1]) };
  }
  return { view: "unknown", path };
}

/** The route of the address of the browser. It follows the buttons back and forward, and a Link. */
export function useRoute(): Route {
  const [at, setAt] = useState(() => ({ path: window.location.pathname, search: window.location.search }));
  useEffect(() => {
    const moved = () => setAt({ path: window.location.pathname, search: window.location.search });
    window.addEventListener("popstate", moved);
    return () => window.removeEventListener("popstate", moved);
  }, []);
  return match(at.path, at.search);
}
