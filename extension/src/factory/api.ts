import { Trouble } from "../workflow/model";

// The calls of the web API of the factory: api/openapi.yaml. The extension
// reaches it as a program of the person (ADR-0058) and uses two routes that
// exist: it starts a run with the request as text, and it reads the run.

export type Fetch = typeof fetch;

/** A web API at an address, and the fetch to reach it with. */
export interface Factory {
  base: string;
  fetch: Fetch;
}

/** A step of a run, as `GET /runs/{id}` gives it. Only what the graph shows. */
export interface ApiStep {
  loop: string;
  step: string;
  state: "todo" | "works" | "loop" | "passed" | "failed" | "awaiting-approval" | "skipped";
  attempts: number;
  max_attempts: number;
  passes: number;
}

/** A run, as `GET /runs/{id}` gives it. Only what the graph shows. */
export interface ApiRun {
  id: string;
  title: string;
  status: "running" | "completed" | "stopped" | "awaiting-approval" | "failed";
  message: string;
  started_at: string;
  task: { step: string; index: number; total: number } | null;
  steps: ApiStep[];
}

async function send(factory: Factory, path: string, init: RequestInit = {}): Promise<Response> {
  let res: Response;
  try {
    res = await factory.fetch(`${factory.base}/api/v1${path}`, { credentials: "include", ...init });
  } catch {
    throw new Trouble({ message: `The factory web API at ${factory.base} cannot be reached. Is factory-api running?` });
  }
  if (!res.ok) {
    // An error of the web API is JSON with a kind and a message for the person.
    let message = `status ${res.status}`;
    try {
      message = ((await res.json()) as { message?: string }).message ?? message;
    } catch {
      // Not JSON: something else answered at this address.
    }
    throw new Trouble({ message: `The factory web API refuses: ${message}` });
  }
  return res;
}

/** Starts a run from the request as text. As `factory produce`. */
export async function startRun(factory: Factory, request: string): Promise<{ id: string }> {
  const res = await send(factory, "/runs", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ request }) });
  return (await res.json()) as { id: string };
}

export async function readRun(factory: Factory, id: string): Promise<ApiRun> {
  return (await (await send(factory, `/runs/${encodeURIComponent(id)}`)).json()) as ApiRun;
}

/** The person that the web API acts for. The name is empty when nobody is named. */
export async function me(factory: Factory): Promise<{ name: string }> {
  return (await (await send(factory, "/me")).json()) as { name: string };
}
