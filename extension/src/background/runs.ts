import { me, readRun, startRun, type Factory } from "../factory/api";
import { branchPipeline, jobs, mergeRequest, pipeline, project, startPipeline, trace, user, type Fetch, type GitLab } from "../gitlab/api";
import { parseLog } from "../gitlab/log";
import { commentOf, myself, writeComment } from "../jira/comment";
import { requestText, titleOf, type Ticket } from "../jira/ticket";
import { check, targetOf, used, type Settings } from "../settings/settings";
import { fromRun } from "../workflow/factory";
import { branchOf, fromGitLab, jobNames } from "../workflow/gitlab";
import { ended, problemOf, Trouble, type Workflow } from "../workflow/model";
import type { Answer, TestAnswer } from "./messages";

// The one place that joins the parts: it starts a run from a ticket, reads
// the state of a run, writes the comment of the run, and keeps the run with
// its ticket. It holds no rule of the factory (ADR-0055).

/** What is kept for the run of a ticket. No secret is among it (BR-0802). */
export interface Kept {
  ticket: { key: string; url: string; title: string };
  target: "gitlab" | "factory";
  /** The address of GitLab or of the web API when the run started. */
  base: string;
  /** The address of Jira when the run started. */
  jira: string;
  project?: { id: number; path: string };
  pipeline?: { id: number; url: string };
  /** The id of the run of the web API. */
  runId?: string;
  startedAt: string;
  /** The comment of the run on the ticket: its id, its text, and why it is missing. */
  commentId: string;
  commentBody: string;
  /** The text that Jira refused, so that it is not sent again until the state changes. */
  commentTried: string;
  commentNote: string;
  /** The last state that was read. */
  workflow: Workflow | null;
}

export interface Store {
  get(key: string): Promise<Kept | undefined>;
  set(key: string, kept: Kept): Promise<void>;
  remove(key: string): Promise<void>;
  all(): Promise<Record<string, Kept>>;
}

export interface Deps {
  fetch: Fetch;
  settings(): Promise<Settings>;
  runs: Store;
  now(): Date;
}

/** A job in one of these states has no log yet. */
const notStarted = ["created", "pending", "waiting_for_resource", "preparing", "scheduled", "manual"];

async function seeGitLab(deps: Deps, kept: Kept): Promise<Workflow> {
  const gitlab: GitLab = { base: kept.base, fetch: deps.fetch };
  const projectId = kept.project!.id;
  const [first, firstJobs] = await Promise.all([pipeline(gitlab, projectId, kept.pipeline!.id), jobs(gitlab, projectId, kept.pipeline!.id)]);
  const produce = firstJobs.find((job) => job.name === jobNames.produce);
  const log = produce && !notStarted.includes(produce.status) ? await trace(gitlab, projectId, produce.id) : "";
  let branch = null;
  let request = null;
  const runId = parseLog(log).runId;
  if (produce?.status === "success" && runId !== "") {
    // The job pushed the branch of the run, which has a pipeline of its own.
    const second = await branchPipeline(gitlab, projectId, branchOf(runId));
    if (second !== null) {
      branch = { pipeline: second, jobs: await jobs(gitlab, projectId, second.id) };
    }
    request = await mergeRequest(gitlab, projectId, branchOf(runId));
  }
  return fromGitLab({ title: kept.ticket.title, startedAt: kept.startedAt, pipeline: first, jobs: firstJobs, log, branch, mergeRequest: request });
}

async function seeFactory(deps: Deps, kept: Kept): Promise<Workflow> {
  const workflow = fromRun(await readRun({ base: kept.base, fetch: deps.fetch }, kept.runId!), kept.base);
  // The title of the ticket, not the first line that the web API cut from the request.
  return { ...workflow, title: kept.ticket.title, startedAt: kept.startedAt };
}

/** Writes the comment of the run when its text changed (BR-0805). A refused comment leaves a note. */
async function report(deps: Deps, settings: Settings, kept: Kept, workflow: Workflow): Promise<void> {
  if (!settings.comment || kept.jira === "") {
    return;
  }
  const body = commentOf(workflow);
  if (body === kept.commentBody || body === kept.commentTried) {
    return;
  }
  try {
    kept.commentId = await writeComment(kept.jira, kept.ticket.key, kept.commentId, body, deps.fetch);
    kept.commentBody = body;
    kept.commentTried = "";
    kept.commentNote = "";
  } catch (thrown) {
    kept.commentTried = body;
    kept.commentNote = `The comment on the ticket was not written: ${problemOf(thrown).message}`;
  }
}

/** One read at a time for each ticket: the panel and the alarm may ask at once. */
const reading = new Map<string, Promise<Answer>>();

/** Reads the state of the run of a ticket, writes its comment and keeps both. */
export function refresh(deps: Deps, kept: Kept): Promise<Answer> {
  const key = kept.ticket.key;
  const running = reading.get(key);
  if (running) {
    return running;
  }
  const read = (async (): Promise<Answer> => {
    let workflow: Workflow;
    try {
      workflow = kept.target === "gitlab" ? await seeGitLab(deps, kept) : await seeFactory(deps, kept);
    } catch (thrown) {
      const problem = problemOf(thrown);
      return kept.workflow === null ? { ok: false, problem } : { ok: true, workflow: kept.workflow, problem };
    }
    await report(deps, await deps.settings(), kept, workflow);
    workflow.note = kept.commentNote;
    kept.workflow = workflow;
    await deps.runs.set(key, kept);
    return { ok: true, workflow };
  })().finally(() => reading.delete(key));
  reading.set(key, read);
  return read;
}

/** The state of the run of the ticket key. A run that ended is not read again. */
export async function status(deps: Deps, key: string): Promise<Answer> {
  const kept = await deps.runs.get(key);
  if (!kept) {
    return { ok: true, workflow: null };
  }
  if (ended(kept.workflow)) {
    return { ok: true, workflow: kept.workflow };
  }
  return refresh(deps, kept);
}

/** Starts a run from a ticket, at the target that the settings name. */
export async function start(deps: Deps, ticket: Ticket): Promise<Answer> {
  const settings = await deps.settings();
  const missing = check(settings);
  if (missing.length > 0) {
    return { ok: false, problem: { message: missing[0], settings: true } };
  }
  const before = await deps.runs.get(ticket.key);
  if (before && !ended(before.workflow)) {
    // BR-0804. The state is read first: the run may have ended since.
    const now = await refresh(deps, before);
    if (!now.ok || !ended(now.workflow) || now.problem) {
      return { ok: false, problem: { message: `A run of the ticket ${ticket.key} is at work. A second run starts when it has ended.` } };
    }
  }

  const addresses = used(settings);
  const kept: Kept = {
    ticket: { key: ticket.key, url: ticket.url, title: titleOf(ticket) },
    target: settings.target,
    base: settings.target === "gitlab" ? addresses.gitlab : addresses.factory,
    jira: addresses.jira,
    startedAt: deps.now().toISOString(),
    commentId: "",
    commentBody: "",
    commentTried: "",
    commentNote: "",
    workflow: null,
  };
  try {
    if (settings.target === "gitlab") {
      const target = targetOf(settings, ticket.projectKey);
      if (target === null) {
        throw new Trouble({ message: `The settings name no GitLab project for the Jira project ${ticket.projectKey}.`, settings: true });
      }
      const gitlab: GitLab = { base: kept.base, fetch: deps.fetch };
      const found = await project(gitlab, target.project);
      const started = await startPipeline(gitlab, found, target.ref === "" ? found.default_branch : target.ref, requestText(ticket), settings.intentAs);
      kept.project = { id: found.id, path: found.path_with_namespace };
      kept.pipeline = { id: started.id, url: started.web_url };
    } else {
      const factory: Factory = { base: kept.base, fetch: deps.fetch };
      kept.runId = (await startRun(factory, requestText(ticket))).id;
    }
  } catch (thrown) {
    return { ok: false, problem: problemOf(thrown) };
  }
  // The run is kept before it is read: a read that fails must not lose it.
  await deps.runs.set(ticket.key, kept);
  const first = await refresh(deps, kept);
  if (!first.ok) {
    // The run started. Only its state could not be read yet.
    return { ok: true, workflow: null, problem: first.problem };
  }
  return first;
}

/** A run that the extension still reads is at most this old. An older one that never ended is left alone. */
const watchedFor = 24 * 60 * 60 * 1000;
/** A run that ended is kept this long, so that its ticket still shows it. */
const keptFor = 30 * 24 * 60 * 60 * 1000;

/**
 * Reads every run at work, also when no ticket is open, so that its comment
 * follows (ADR-0060). Returns how many runs are still at work.
 */
export async function watch(deps: Deps): Promise<number> {
  let working = 0;
  const now = deps.now().getTime();
  for (const [key, run] of Object.entries(await deps.runs.all())) {
    const age = now - new Date(run.startedAt).getTime();
    if (ended(run.workflow)) {
      if (age > keptFor) {
        await deps.runs.remove(key);
      }
      continue;
    }
    if (age > watchedFor) {
      continue;
    }
    const answer = await refresh(deps, run);
    if (!answer.ok || !ended(answer.workflow)) {
      working++;
    }
  }
  return working;
}

/** Says whether the person is signed in at an address of the settings. */
export async function test(deps: Deps, what: "jira" | "gitlab" | "factory", settings: Settings): Promise<TestAnswer> {
  try {
    if (what === "jira") {
      const who = await myself(settings.jiraUrl, deps.fetch);
      return { ok: true, text: `Signed in to Jira as ${who.displayName || who.name}.` };
    }
    if (what === "gitlab") {
      const who = await user({ base: settings.gitlabUrl, fetch: deps.fetch });
      return { ok: true, text: `Signed in to GitLab as ${who.username}.` };
    }
    const who = await me({ base: settings.factoryUrl, fetch: deps.fetch });
    if (who.name === "") {
      return { ok: false, problem: { message: "The factory web API answers, and names nobody. It starts a run only for a named person: set user.name in git for its workspace." } };
    }
    return { ok: true, text: `The factory web API answers, and acts for ${who.name}.` };
  } catch (thrown) {
    return { ok: false, problem: problemOf(thrown) };
  }
}
