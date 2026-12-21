// The stand-in of the web API for the tests of the design.
import { vi } from "vitest";
import { exampleOf } from "../api/examples";

export interface Sent {
  method: string;
  path: string;
  body: unknown;
}

/**
 * Stands in for the web API. given names what it answers for "METHOD /path"
 * in place of the example of that path. It gives every request it got.
 */
export function standIn(given: Record<string, { status: number; body: unknown }> = {}): Sent[] {
  const sent: Sent[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init?: RequestInit) => {
      const method = init?.method ?? "GET";
      sent.push({ method, path, body: typeof init?.body === "string" ? JSON.parse(init.body) : undefined });
      const own = given[`${method} ${path}`];
      return new Response(JSON.stringify(own ? own.body : exampleOf(path)), { status: own?.status ?? 200 });
    }),
  );
  return sent;
}
