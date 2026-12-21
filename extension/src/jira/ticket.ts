import { Trouble } from "../workflow/model";
import { projectOf } from "./key";

// A ticket of Jira, read through the REST API v2 that Jira Data Center has,
// and the request that the factory gets from it.

export interface Ticket {
  key: string;
  projectKey: string;
  /** The address of the ticket for a person. */
  url: string;
  summary: string;
  type: string;
  priority: string;
  labels: string[];
  /** The description as Jira keeps it: wiki markup. */
  description: string;
}

type Fetch = typeof fetch;

/** Reads the ticket key from the Jira at base, with the session of the person. */
export async function readTicket(base: string, key: string, fetcher: Fetch): Promise<Ticket> {
  const signIn = { label: "Sign in to Jira", url: `${base}/login.jsp` };
  let res: Response;
  try {
    res = await fetcher(`${base}/rest/api/2/issue/${encodeURIComponent(key)}?fields=summary,description,issuetype,priority,labels`, {
      credentials: "include",
      headers: { Accept: "application/json" },
    });
  } catch {
    throw new Trouble({ message: `Jira at ${base} cannot be reached.` });
  }
  if (res.status === 401) {
    throw new Trouble({ message: "Sign in to Jira in this browser to read the ticket.", link: signIn });
  }
  if (res.status === 403 || res.status === 404) {
    throw new Trouble({ message: `Jira does not give the ticket ${key}: it does not exist, or you may not read it.` });
  }
  if (!res.ok) {
    throw new Trouble({ message: `Jira answered ${res.status} for the ticket ${key}.` });
  }
  const fields = ((await res.json()) as { fields?: Record<string, unknown> }).fields ?? {};
  const name = (value: unknown) => (value as { name?: string } | null)?.name ?? "";
  return {
    key,
    projectKey: projectOf(key),
    url: `${base}/browse/${key}`,
    summary: typeof fields.summary === "string" ? fields.summary : "",
    type: name(fields.issuetype),
    priority: name(fields.priority),
    labels: Array.isArray(fields.labels) ? (fields.labels as string[]) : [],
    description: typeof fields.description === "string" ? fields.description : "",
  };
}

// GitLab skips the pipeline of a commit whose message holds one of these.
// The request ends up in the commit of the run, whose push must start the
// pipeline of the branch (docs/run-in-a-pipeline.md).
const skipsThePipeline = /\[(?:skip ci|ci skip)\]/gi;

/** The title of a ticket as the first line of a request: the key, then the summary. */
export function titleOf(ticket: Pick<Ticket, "key" | "summary">): string {
  return `${ticket.key}: ${ticket.summary}`.replace(skipsThePipeline, "").replace(/\s+/g, " ").trim();
}

/**
 * The request of a ticket, as text. The first line becomes the subject of
 * the commit of the run and the title of the merge request.
 */
export function requestText(ticket: Ticket): string {
  const facts = [
    ticket.type && `Type: ${ticket.type}.`,
    ticket.priority && `Priority: ${ticket.priority}.`,
    ticket.labels.length > 0 && `Labels: ${ticket.labels.join(", ")}.`,
  ].filter(Boolean);
  const parts = [`# ${titleOf(ticket)}`, [`Ticket: ${ticket.url}`, facts.join(" ")].filter(Boolean).join("\n")];
  const description = ticket.description.replace(/\r\n/g, "\n").replace(skipsThePipeline, "").trim();
  if (description !== "") {
    parts.push(description);
  }
  return parts.join("\n\n") + "\n";
}
