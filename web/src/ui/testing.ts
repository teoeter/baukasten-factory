// What the tests of the web UI share.
import { vi } from "vitest";

/** The text of an element as a person reads it: every run of white space is one space. */
export function text(node: Node | null): string {
  return (node?.textContent ?? "").replace(/\s+/g, " ").trim();
}

/**
 * Makes the browser of a test say that every media query matches, or that
 * none does. The function it gives changes the answer and tells who listens.
 * Take it back with vi.unstubAllGlobals().
 */
export function screenIs(narrow: boolean): (narrow: boolean) => void {
  let now = narrow;
  const listeners = new Set<() => void>();
  vi.stubGlobal("matchMedia", (query: string) => ({
    media: query,
    get matches() {
      return now;
    },
    addEventListener: (_: string, listener: () => void) => listeners.add(listener),
    removeEventListener: (_: string, listener: () => void) => listeners.delete(listener),
  }));
  return (next: boolean) => {
    now = next;
    listeners.forEach((listener) => listener());
  };
}
