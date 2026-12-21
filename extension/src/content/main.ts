import type { Answer, Request } from "../background/messages";
import { keyOf, projectOf } from "../jira/key";
import { readTicket, type Ticket } from "../jira/ticket";
import { address, below, check, targetLabel, type Settings } from "../settings/settings";
import { load } from "../settings/store";
import { ended, problemOf, type Problem } from "../workflow/model";
import { Panel } from "./panel";
import css from "./panel.css?inline";

// The content script: it runs on the pages of the Jira of the settings,
// finds the ticket of the page and keeps the panel up to date. It reads the
// ticket from inside the page. Everything else it asks of the service
// worker. To open a ticket starts nothing (BR-0803).

const hostId = "baukasten-factory-panel";
/** How often the state of a run at work is asked for, and how often the address is looked at. */
const pollMs = 5000;
const lookMs = 700;

async function ask(request: Request): Promise<Answer> {
  try {
    return (await chrome.runtime.sendMessage(request)) as Answer;
  } catch {
    // The extension was loaded again while this page was open.
    return { ok: false, problem: { message: "The extension was updated. Load this page again." } };
  }
}

async function main(): Promise<void> {
  if (document.getElementById(hostId) !== null) {
    return;
  }
  let settings: Settings = await load();
  const jira = address(settings.jiraUrl);
  if (jira === null || !below(jira, location.href)) {
    return;
  }

  const host = document.createElement("div");
  host.id = hostId;
  const shadow = host.attachShadow({ mode: "open" });
  const style = document.createElement("style");
  style.textContent = css;
  const root = document.createElement("div");
  shadow.append(style, root);
  document.documentElement.append(host);

  /** The ticket of the page, and what the panel shows of it. */
  let key: string | null = null;
  let ticket: Ticket | null = null;
  let working = false;

  const folded = ((await chrome.storage.local.get("folded")) as { folded?: boolean }).folded === true;
  const panel = new Panel(
    root,
    {
      start: () => void start(),
      settings: () => void ask({ type: "options" }),
      fold: (now) => void chrome.storage.local.set({ folded: now }),
    },
    { folded },
  );

  /** Shows the answer of the service worker for the ticket of the page. */
  function paint(answer: Answer, trouble?: Problem): void {
    if (key === null) {
      return;
    }
    const shown = { key, summary: ticket?.summary ?? "" };
    if (answer.ok && answer.workflow !== null) {
      working = !ended(answer.workflow);
      // Without the ticket, the title of the run names it.
      const summary = shown.summary !== "" ? shown.summary : answer.workflow.title.replace(`${key}: `, "");
      panel.show({ kind: "run", ticket: { key, summary }, workflow: answer.workflow, problem: answer.problem });
      return;
    }
    working = false;
    const missing = check(settings);
    const target = targetLabel(settings, projectOf(key));
    if (missing.length > 0 || target === "") {
      panel.show({ kind: "setup", message: missing[0] ?? `The settings name no GitLab project for the Jira project ${projectOf(key)}.` });
      return;
    }
    panel.show({ kind: "idle", ticket: shown, target, problem: answer.ok ? (answer.problem ?? trouble) : answer.problem });
  }

  /** The page shows another ticket, or none. */
  async function open(next: string | null): Promise<void> {
    key = next;
    ticket = null;
    working = false;
    if (next === null) {
      panel.show({ kind: "hidden" });
      return;
    }
    settings = await load();
    const [answer, read] = await Promise.all([
      ask({ type: "status", key: next }),
      readTicket(jira!, next, (input, init) => fetch(input, init)).then(
        (found) => ({ found, problem: undefined }),
        (thrown: unknown) => ({ found: null, problem: problemOf(thrown) }),
      ),
    ]);
    if (key !== next) {
      return;
    }
    ticket = read.found;
    paint(answer, read.problem);
  }

  /** The person pressed the button. The ticket is read again, so that the request is what the ticket says now. */
  async function start(): Promise<void> {
    const mine = key;
    if (mine === null) {
      return;
    }
    let fresh: Ticket;
    try {
      fresh = await readTicket(jira!, mine, (input, init) => fetch(input, init));
    } catch (thrown) {
      if (key === mine) {
        paint({ ok: false, problem: problemOf(thrown) });
      }
      return;
    }
    const answer = await ask({ type: "start", ticket: fresh });
    if (key === mine) {
      ticket = fresh;
      paint(answer);
    }
  }

  setInterval(() => {
    const next = keyOf(location.href, document);
    if (next !== key) {
      void open(next);
    }
  }, lookMs);
  setInterval(() => {
    const mine = key;
    if (mine !== null && working && document.visibilityState === "visible") {
      void ask({ type: "status", key: mine }).then((answer) => {
        if (key === mine && answer.ok && answer.workflow !== null) {
          paint(answer);
        }
      });
    }
  }, pollMs);
  await open(keyOf(location.href, document));
}

void main();
