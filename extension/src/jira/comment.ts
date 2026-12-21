import { stateText, Trouble, type Node, type Phase, type State, type Workflow } from "../workflow/model";

// The comment of a run on its ticket: one comment for each run, written
// again in place when the state changed (ADR-0060, BR-0805). The text is
// wiki markup of Jira Data Center.

type Fetch = typeof fetch;

/** The icons of Jira for a state. Each stands beside the word of the state. */
const icon: Record<State, string> = {
  waiting: "(off)",
  working: "(on)",
  passed: "(/)",
  failed: "(x)",
  skipped: "(-)",
};

/** Text that Jira shows as it is, with no markup of its own. */
function plain(text: string): string {
  return text.replace(/([\\{}[\]|*_!~^+?-])/g, "\\$1");
}

function link(label: string, url: string): string {
  return url === "" ? plain(label) : `[${plain(label)}|${url}]`;
}

function steps(nodes: Node[]): string {
  return nodes
    .map((node) => {
      const note = node.note === "" ? "" : ` (${plain(node.note)})`;
      if (node.kind === "step") {
        return `${icon[node.state]} ${plain(node.name)}${note}`;
      }
      const inner = node.steps.map((step) => `${icon[step.state]} ${plain(step.name)}`).join(", ");
      return `${icon[node.state]} ${plain(node.name)}${note}: ${inner}`;
    })
    .join(" → ");
}

function row(phase: Phase): string {
  const note = phase.note === "" ? "" : `, ${plain(phase.note)}`;
  return `|${link(phase.title, phase.url)}|${icon[phase.state]} ${stateText[phase.state]}${note}|`;
}

const headings: Record<Workflow["outcome"], string> = {
  working: "(on) Baukasten Factory: the implementation is at work",
  passed: "(/) Baukasten Factory: the implementation is ready for review",
  failed: "(x) Baukasten Factory: the implementation failed",
};

/**
 * The comment for the state of a run. The same state gives the same text,
 * so that a comment is written again only when something changed: the text
 * holds no time.
 */
export function commentOf(workflow: Workflow): string {
  const lines = [`h4. ${headings[workflow.outcome]}`, "", plain(workflow.message), "", "||Phase||State||", ...workflow.phases.map(row)];
  const withSteps = workflow.phases.find((phase) => phase.nodes.length > 0);
  if (withSteps) {
    lines.push("", `*Steps:* ${steps(withSteps.nodes)}`);
  }
  const facts = [...workflow.links.map((l) => link(l.label, l.url)), workflow.runId === "" ? "" : `Run {{${workflow.runId}}}`].filter(Boolean);
  lines.push("", facts.join(" · "), "", "_Written by the browser extension of Baukasten Factory. It writes this comment again when the state of the run changes._");
  return lines.join("\n");
}

/**
 * Writes the comment of a run to the ticket key of the Jira at base: a new
 * comment when id is empty, else the comment id again. Returns the id.
 */
export async function writeComment(base: string, key: string, id: string, body: string, fetcher: Fetch): Promise<string> {
  const comments = `${base}/rest/api/2/issue/${encodeURIComponent(key)}/comment`;
  let res: Response;
  try {
    res = await fetcher(id === "" ? comments : `${comments}/${encodeURIComponent(id)}`, {
      method: id === "" ? "POST" : "PUT",
      credentials: "include",
      // Jira asks for this header on a request that a script sends.
      headers: { "Content-Type": "application/json", Accept: "application/json", "X-Atlassian-Token": "no-check" },
      body: JSON.stringify({ body }),
    });
  } catch {
    throw new Trouble({ message: `Jira at ${base} cannot be reached.` });
  }
  if (res.status === 401) {
    throw new Trouble({ message: "you are not signed in to Jira in this browser.", link: { label: "Sign in to Jira", url: `${base}/login.jsp` } });
  }
  if (res.status === 404 && id !== "") {
    // The comment was removed in Jira. A new one takes its place.
    return writeComment(base, key, "", body, fetcher);
  }
  if (!res.ok) {
    throw new Trouble({ message: res.status === 403 ? "Jira does not let you comment on this ticket." : `Jira answered ${res.status}.` });
  }
  return String(((await res.json()) as { id?: string | number }).id ?? id);
}

/** The person who is signed in to Jira in this browser. */
export async function myself(base: string, fetcher: Fetch): Promise<{ name: string; displayName: string }> {
  let res: Response;
  try {
    res = await fetcher(`${base}/rest/api/2/myself`, { credentials: "include", headers: { Accept: "application/json" } });
  } catch {
    throw new Trouble({ message: `Jira at ${base} cannot be reached. Check the address, and that the extension may reach it.` });
  }
  if (!res.ok) {
    throw new Trouble({ message: "Sign in to Jira in this browser.", link: { label: "Sign in to Jira", url: `${base}/login.jsp` } });
  }
  return (await res.json()) as { name: string; displayName: string };
}
