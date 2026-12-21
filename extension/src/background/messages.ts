import type { Ticket } from "../jira/ticket";
import type { Settings } from "../settings/settings";
import type { Problem, Workflow } from "../workflow/model";

// What the panel and the settings page ask of the service worker.

export type Request =
  /** Start a run from the ticket. Sent only by the click on the button (BR-0803). */
  | { type: "start"; ticket: Ticket }
  /** The state of the run of a ticket. The workflow is null when the ticket has no run. */
  | { type: "status"; key: string }
  /** Whether the person is signed in at an address of settings that are not saved yet. */
  | { type: "test"; what: "jira" | "gitlab" | "factory"; settings: Settings }
  /** Open the settings page. */
  | { type: "options" };

/**
 * The answer to start and status. With a workflow and a problem, the
 * workflow is the last state that was read, and the problem says why there
 * is no newer one.
 */
export type Answer = { ok: true; workflow: Workflow | null; problem?: Problem } | { ok: false; problem: Problem };

export type TestAnswer = { ok: true; text: string } | { ok: false; problem: Problem };
