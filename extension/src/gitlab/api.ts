import { Trouble, type Problem } from "../workflow/model";

// The calls of GitLab. Each goes out with the session of the person in this
// browser, and the extension keeps no token (ADR-0056, BR-0802). Only the
// service worker calls these.

export type Fetch = typeof fetch;

/** A GitLab at an address, and the fetch to reach it with. */
export interface GitLab {
  base: string;
  fetch: Fetch;
}

export interface Project {
  id: number;
  path_with_namespace: string;
  default_branch: string;
  web_url: string;
}

export interface Pipeline {
  id: number;
  status: string;
  web_url: string;
}

export interface Job {
  id: number;
  name: string;
  status: string;
  web_url: string;
}

export interface MergeRequest {
  iid: number;
  title: string;
  state: string;
  web_url: string;
}

/** The problem of a person who is not signed in. */
export function signIn(base: string): Problem {
  return { message: "Sign in to GitLab in this browser.", link: { label: "Sign in to GitLab", url: `${base}/users/sign_in` } };
}

async function send(gitlab: GitLab, path: string, init: RequestInit = {}): Promise<Response> {
  let res: Response;
  try {
    res = await gitlab.fetch(gitlab.base + path, { credentials: "include", ...init, headers: { Accept: "application/json", ...init.headers } });
  } catch {
    throw new Trouble({ message: `GitLab at ${gitlab.base} cannot be reached. Check the address in the settings, and that the extension may reach it.` });
  }
  if (res.status === 401) {
    throw new Trouble(signIn(gitlab.base));
  }
  return res;
}

/** What GitLab said in an answer that is an error, as one line. */
async function said(res: Response): Promise<string> {
  const text = await res.text();
  try {
    const body = JSON.parse(text) as { message?: unknown; error?: unknown };
    const message = body.message ?? body.error;
    if (typeof message === "string") {
      return message;
    }
    if (message !== undefined) {
      return JSON.stringify(message);
    }
  } catch {
    // Not JSON: GitLab answered with a page.
  }
  return `status ${res.status}`;
}

async function get<T>(gitlab: GitLab, path: string, what: string): Promise<T> {
  const res = await send(gitlab, path);
  if (!res.ok) {
    throw new Trouble({ message: `GitLab does not give ${what}: ${await said(res)}.` });
  }
  return (await res.json()) as T;
}

const api = "/api/v4";
const id = (project: number | string) => encodeURIComponent(String(project));

/** The person who is signed in to GitLab in this browser. */
export function user(gitlab: GitLab): Promise<{ username: string; name: string }> {
  return get(gitlab, `${api}/user`, "the person who is signed in");
}

/** The project at path, such as shop/orders. */
export async function project(gitlab: GitLab, path: string): Promise<Project> {
  const res = await send(gitlab, `${api}/projects/${id(path)}`);
  if (res.status === 404) {
    throw new Trouble({ message: `GitLab has no project ${path}, or you may not see it. Check the project in the settings.`, settings: true });
  }
  if (!res.ok) {
    throw new Trouble({ message: `GitLab does not give the project ${path}: ${await said(res)}.` });
  }
  return (await res.json()) as Project;
}

/**
 * The token that GitLab puts into each of its pages against forged requests.
 * A request that changes something with the session of the browser needs it.
 * It is read from the page of a new pipeline of the project, and not kept.
 */
export async function csrfToken(gitlab: GitLab, projectPath: string): Promise<string> {
  const res = await send(gitlab, `/${projectPath}/-/pipelines/new`, { headers: { Accept: "text/html" } });
  // A person who is signed out is sent to the sign-in page, of GitLab or of the single sign-on.
  const page = res.url === "" ? gitlab.base : res.url;
  if (!res.ok || page.includes("/users/sign_in") || !page.startsWith(gitlab.base)) {
    throw new Trouble(signIn(gitlab.base));
  }
  const html = await res.text();
  const tag = /<meta\b[^>]*\bname=["']csrf-token["'][^>]*>/i.exec(html)?.[0] ?? "";
  const token = /\bcontent=["']([^"']+)["']/i.exec(tag)?.[1] ?? "";
  if (token === "") {
    throw new Trouble({
      message: "GitLab gave no token for the request. Sign in to GitLab in this browser, then try again.",
      link: signIn(gitlab.base).link,
    });
  }
  return token;
}

/** The name of the variable that the job factory-produce reads the request from. */
export const intentVariable = "FACTORY_INTENT";

/**
 * Starts a pipeline on ref of the project with the request. The request goes
 * as the variable FACTORY_INTENT, or as the input intent (GitLab 18.1 or
 * later), as the settings say: docs/run-in-a-pipeline.md.
 */
export async function startPipeline(
  gitlab: GitLab,
  target: Project,
  ref: string,
  intent: string,
  intentAs: "variable" | "input",
): Promise<Pipeline> {
  const token = await csrfToken(gitlab, target.path_with_namespace);
  const body = intentAs === "input" ? { ref, inputs: { intent } } : { ref, variables: [{ key: intentVariable, value: intent }] };
  const res = await send(gitlab, `${api}/projects/${id(target.id)}/pipeline`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-CSRF-Token": token },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Trouble({ message: `GitLab did not start the pipeline on ${ref} of ${target.path_with_namespace}: ${await said(res)}.` });
  }
  return (await res.json()) as Pipeline;
}

export function pipeline(gitlab: GitLab, projectId: number, pipelineId: number): Promise<Pipeline> {
  return get(gitlab, `${api}/projects/${id(projectId)}/pipelines/${pipelineId}`, `the pipeline ${pipelineId}`);
}

export function jobs(gitlab: GitLab, projectId: number, pipelineId: number): Promise<Job[]> {
  return get(gitlab, `${api}/projects/${id(projectId)}/pipelines/${pipelineId}/jobs?per_page=100`, `the jobs of the pipeline ${pipelineId}`);
}

/** The log of a job, as text. Empty when the job has none yet. */
export async function trace(gitlab: GitLab, projectId: number, jobId: number): Promise<string> {
  const res = await send(gitlab, `${api}/projects/${id(projectId)}/jobs/${jobId}/trace`, { headers: { Accept: "text/plain" } });
  if (res.status === 404) {
    return "";
  }
  if (!res.ok) {
    throw new Trouble({ message: `GitLab does not give the log of the job ${jobId}: ${await said(res)}.` });
  }
  return res.text();
}

/** The newest pipeline of a branch, or null when the branch has none. */
export async function branchPipeline(gitlab: GitLab, projectId: number, ref: string): Promise<Pipeline | null> {
  const found = await get<Pipeline[]>(
    gitlab,
    `${api}/projects/${id(projectId)}/pipelines?ref=${encodeURIComponent(ref)}&order_by=id&sort=desc&per_page=1`,
    `the pipeline of the branch ${ref}`,
  );
  return found[0] ?? null;
}

/** The newest merge request from a branch, or null when there is none. */
export async function mergeRequest(gitlab: GitLab, projectId: number, branch: string): Promise<MergeRequest | null> {
  const found = await get<MergeRequest[]>(
    gitlab,
    `${api}/projects/${id(projectId)}/merge_requests?source_branch=${encodeURIComponent(branch)}&order_by=created_at&sort=desc&per_page=1`,
    `the merge request of the branch ${branch}`,
  );
  return found[0] ?? null;
}
