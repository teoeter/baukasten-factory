import type {
  ApiErrorBody,
  Approvals,
  Attempt,
  Console,
  Costs,
  DecideReply,
  DecisionLog,
  Factory,
  FactoryCommand,
  FileView,
  Findings,
  Found,
  Intent,
  IntentCheck,
  IntentDraft,
  IntentReview,
  InterviewReply,
  InterviewTurn,
  Limits,
  Market,
  Marketplace,
  NotificationRules,
  Notifications,
  Offers,
  OnePackage,
  Packages,
  PackagesChanged,
  Packed,
  Person,
  RulesChange,
  Run,
  RunSummary,
  SavedLimits,
  SavedNotificationRules,
  Skills,
  StartRequest,
  Tested,
  Wait,
  Working,
  Folder,
  Folders,
  Place,
  Setup,
  Workspace,
  Prompted,
} from "./types";
import { workspaceOf } from "../ui/place";

// Only this folder calls the web API. Every path is one that
// api/openapi.yaml names.
const root = "/api/v1";

/**
 * Where the routes of the workspace of the page start. The address of the
 * browser names the workspace, and without one the web API means the first.
 */
function prefix(): string {
  const id = workspaceOf(window.location.pathname);
  return id ? `${root}/workspaces/${encodeURIComponent(id)}` : root;
}

/** An answer of the web API that is not a success. */
export class ApiError extends Error {
  readonly kind: string;
  readonly status: number;
  /** Every error, when there is more than one to repair. */
  readonly errors: string[];

  constructor(status: number, body: ApiErrorBody) {
    super(body.message);
    this.name = "ApiError";
    this.kind = body.kind;
    this.status = status;
    this.errors = body.errors ?? [];
  }
}

function get<T>(path: string): Promise<T> {
  return ask<T>(path, { headers: { Accept: "application/json" } });
}

/** Sends a request that changes something, or that costs a call of a model. */
function post<T>(path: string, body: unknown, method = "POST"): Promise<T> {
  return ask<T>(path, {
    method,
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

async function ask<T>(path: string, init: RequestInit): Promise<T> {
  const res = await fetch(prefix() + path, init);
  if (!res.ok) {
    let body: ApiErrorBody = { kind: "failed", message: `The web API answered ${res.status}.` };
    try {
      body = (await res.json()) as ApiErrorBody;
    } catch {
      // The answer is not JSON: a proxy answered, or the web API is not there.
    }
    throw new ApiError(res.status, body);
  }
  return (await res.json()) as T;
}

export function getMe(): Promise<Person> {
  return get<Person>("/me");
}

export function getFactory(): Promise<Factory> {
  return get<Factory>("/factory");
}

export async function listRuns(): Promise<RunSummary[]> {
  return (await get<{ runs: RunSummary[] }>("/runs")).runs;
}

/** One run. The id "latest" names the newest run. */
export function getRun(id: string): Promise<Run> {
  return get<Run>(`/runs/${encodeURIComponent(id)}`);
}

/**
 * Follows a run: calls onRun with its state now and again each time it
 * changed, and onWorking each time the console of the session at work grew.
 * The browser connects again by itself when the connection drops. The
 * function that comes back ends the following.
 */
export function followRun(id: string, onRun: (run: Run) => void, onWorking?: (working: Working) => void): () => void {
  const source = new EventSource(`${prefix()}/runs/${encodeURIComponent(id)}/events`);
  source.addEventListener("run", (event) => {
    onRun(JSON.parse((event as MessageEvent<string>).data) as Run);
  });
  source.addEventListener("console", (event) => {
    onWorking?.(JSON.parse((event as MessageEvent<string>).data) as Working);
  });
  return () => source.close();
}

/** One attempt of a run, with its agent session. */
export function getAttempt(run: string, seq: number): Promise<Attempt> {
  return get<Attempt>(`/runs/${encodeURIComponent(run)}/attempts/${seq}`);
}

/** The console of an attempt: every line, or the lines after the line with the number after. */
export function getConsole(run: string, seq: number, after = 0): Promise<Console> {
  return get<Console>(`/runs/${encodeURIComponent(run)}/attempts/${seq}/console${after > 0 ? `?after=${after}` : ""}`);
}

export function getWorkspace(): Promise<Workspace> {
  return get<Workspace>("/workspace");
}

/** Starts a run and gives its id. */
export async function startRun(request: StartRequest): Promise<string> {
  return (await post<{ id: string }>("/runs", request)).id;
}

/** Asks a run at work to stop: after its current step, or now. */
export async function stopRun(run: string, now: boolean): Promise<string> {
  return (await post<{ id: string }>(`/runs/${encodeURIComponent(run)}/stop`, { now })).id;
}

/**
 * Continues a run that is not completed. With work, a run that failed at a
 * gate starts with the agent of that step and the findings of the last gate.
 */
export async function continueRun(run: string, work = false): Promise<string> {
  return (await post<{ id: string }>(`/runs/${encodeURIComponent(run)}/continue`, work ? { work } : {})).id;
}

/** The runs that wait for a person. */
export async function listWaiting(): Promise<Wait[]> {
  return (await get<{ waiting: Wait[] }>("/waiting")).waiting;
}

/** What a person decides at the gate that a run waits at. */
export function getApprovals(run: string): Promise<Approvals> {
  return get<Approvals>(`/runs/${encodeURIComponent(run)}/approvals`);
}

/** One file of an approval, with its changes. */
export function getFile(run: string, path: string): Promise<FileView> {
  return get<FileView>(`/runs/${encodeURIComponent(run)}/files?path=${encodeURIComponent(path)}`);
}

/**
 * Records an approval, or a rejection with its reason, and continues the
 * run. digests is the digest that the person saw, by check: the web API
 * records nothing for files that changed since.
 */
export function decide(run: string, decision: { reject: boolean; reason?: string; digests: Record<string, string> }): Promise<DecideReply> {
  return post<DecideReply>(`/runs/${encodeURIComponent(run)}/approvals`, { reject: decision.reject, reason: decision.reason ?? "", digests: decision.digests });
}

/** Why a step still failed its gate after the last attempt. */
export function getFindings(run: string): Promise<Findings> {
  return get<Findings>(`/runs/${encodeURIComponent(run)}/findings`);
}

/** Leaves a run that failed its gate or stopped at its cost limit as it is. */
export async function leaveRun(run: string): Promise<string> {
  return (await post<{ id: string }>(`/runs/${encodeURIComponent(run)}/leave`, {})).id;
}

/** The record of decisions, the newest first. */
export function listDecisions(): Promise<DecisionLog> {
  return get<DecisionLog>("/decisions");
}

/** What the runs of the workspace spent, each against its limit. */
export function listCosts(): Promise<Costs> {
  return get<Costs>("/costs");
}

/** The three cost limits of the runner settings in force. */
export function getLimits(): Promise<Limits> {
  return get<Limits>("/limits");
}

/**
 * Saves the three cost limits. The engine writes the runner settings of the
 * workspace and commits that file alone. Zero means no limit.
 */
export function setLimits(limits: { run_usd: number; task_usd: number; session_usd: number }): Promise<SavedLimits> {
  return post<SavedLimits>("/limits", limits, "PUT");
}

/** Gives a prompt of the person to the agent session of an attempt that runs. */
export function promptSession(run: string, seq: number, text: string): Promise<Prompted> {
  return post<Prompted>(`/runs/${encodeURIComponent(run)}/attempts/${seq}/prompts`, { text });
}

/** Runs a factory command on a run and gives what it prints at a terminal. */
export async function runCommand(run: string, command: FactoryCommand, step?: string): Promise<string> {
  const body = step ? { command, step } : { command };
  return (await post<{ output: string }>(`/runs/${encodeURIComponent(run)}/commands`, body)).output;
}

export function checkIntent(intent: Intent): Promise<IntentCheck> {
  return post<IntentCheck>("/intents/check", intent);
}

export function reviewIntent(intent: Intent): Promise<IntentReview> {
  return post<IntentReview>("/intents/review", intent);
}

export function draftIntent(source: string): Promise<IntentDraft> {
  return post<IntentDraft>("/intents/draft", { source });
}

export function interviewIntent(turns: InterviewTurn[], finish: boolean): Promise<InterviewReply> {
  return post<InterviewReply>("/intents/interview", { turns, finish });
}

/** Saves an intent and gives its file, relative to the workspace. */
export async function saveIntent(intent: Intent): Promise<string> {
  return (await post<{ file: string }>("/intents", intent)).file;
}

/** The installed packages, with what each adds to which step. */
export function listPackages(): Promise<Packages> {
  return get<Packages>("/packages");
}

/** One installed package and the numbers of its checks in the runs. */
export function getPackage(name: string): Promise<OnePackage> {
  return get<OnePackage>(`/packages/${encodeURIComponent(name)}`);
}

/** Has the package manager install packages of marketplaces. The factory is validated and the change committed. */
export function addPackages(packages: { name: string; marketplace: string }[]): Promise<PackagesChanged> {
  return post<PackagesChanged>("/packages", { packages });
}

/** Has the package manager remove an installed package. */
export function removePackage(name: string): Promise<PackagesChanged> {
  return post<PackagesChanged>(`/packages/${encodeURIComponent(name)}`, undefined, "DELETE");
}

export async function listMarketplaces(): Promise<Marketplace[]> {
  return (await get<{ marketplaces: Marketplace[] }>("/marketplaces")).marketplaces;
}

/** Has the package manager register a marketplace by its address. Gives every marketplace. */
export async function connectMarketplace(address: string): Promise<Marketplace[]> {
  return (await post<{ marketplaces: Marketplace[] }>("/marketplaces", { address })).marketplaces;
}

/** The packages that one marketplace offers. */
export function listOffers(marketplace: string): Promise<Offers> {
  return get<Offers>(`/marketplaces/${encodeURIComponent(marketplace)}/packages`);
}

/**
 * Every marketplace with what it offers. A marketplace whose packages the
 * package manager cannot list is given with the reason, and the others are
 * not lost.
 */
export async function listMarkets(): Promise<Market[]> {
  const marketplaces = await listMarketplaces();
  return Promise.all(
    marketplaces.map(async (m) => {
      try {
        return { ...m, packages: (await listOffers(m.name)).packages, problem: "" };
      } catch (error) {
        return { ...m, packages: [], problem: error instanceof Error ? error.message : String(error) };
      }
    }),
  );
}

/** The skills of the workspace that no installed package ships. */
export function listSkills(): Promise<Skills> {
  return get<Skills>("/skills");
}

/** Packs a skill onto a step. With preview nothing is written: the answer holds the entry of the contract. */
export function packSkill(step: { loop: string; step: string }, skill: string, preview: boolean): Promise<Packed> {
  return post<Packed>("/components", { loop: step.loop, step: step.step, skill, preview });
}

/** The notifications of the person of this browser: what needs them, then what happened. */
export function listNotifications(): Promise<Notifications> {
  return get<Notifications>("/notifications");
}

/** Marks one notification as read, or all without an id. Gives the notifications as they are then. */
export function readNotifications(id?: string): Promise<Notifications> {
  return post<Notifications>("/notifications/read", id ? { id } : {});
}

/** Puts a notification aside for one hour, or takes that back. The run keeps waiting. */
export function putAside(id: string, aside: boolean): Promise<Notifications> {
  return post<Notifications>(`/notifications/${encodeURIComponent(id)}/aside`, undefined, aside ? "POST" : "DELETE");
}

/** Who is told about which event, and how. */
export function getNotificationRules(): Promise<NotificationRules> {
  return get<NotificationRules>("/notification-rules");
}

/** Saves the rules. The engine writes the rules file and commits it alone. */
export function setNotificationRules(change: RulesChange): Promise<SavedNotificationRules> {
  return post<SavedNotificationRules>("/notification-rules", change, "PUT");
}

/** Posts a test message to the chat channel and says whether the channel took it. */
export function testChat(): Promise<Tested> {
  return post<Tested>("/notification-rules/test", undefined);
}

/** What a person can do now, and the runs, steps and packages that match a text. */
export function search(q: string): Promise<Found> {
  return get<Found>(`/search?q=${encodeURIComponent(q)}`);
}

/** The workspaces that the web API serves, the one of this page marked. */
export async function listWorkspaces(): Promise<Place[]> {
  return (await get<{ workspaces: Place[] }>("/workspaces")).workspaces;
}

/** The file view: the folders of one folder. Without a path it starts where the web API started. */
export function listFolders(path = ""): Promise<Folders> {
  return get<Folders>(`/folders${path ? `?path=${encodeURIComponent(path)}` : ""}`);
}

/** Makes one folder in a folder of the file view, and gives it. */
export function makeFolder(path: string, name: string): Promise<Folder> {
  return post<Folder>("/folders", { path, name });
}

/** What the workspace has of what a factory needs. */
export function getSetup(): Promise<Setup> {
  return get<Setup>("/setup");
}

/** Sets the workspace up. like is the id of the served workspace whose packages it takes. Without it the packages that its apm.yml names are installed. */
export function setUpWorkspace(like = ""): Promise<PackagesChanged> {
  return post<PackagesChanged>("/setup", like ? { like } : {});
}

/** Opens a folder as a workspace. A folder that is served already gives its workspace. */
export function openWorkspace(path: string): Promise<Place> {
  return post<Place>("/workspaces", { path });
}

/** Closes a workspace that a person opened. The web API stops serving it and removes no file. */
export async function closeWorkspace(id: string): Promise<string> {
  return (await post<{ id: string }>(`/workspaces/${encodeURIComponent(id)}`, undefined, "DELETE")).id;
}
