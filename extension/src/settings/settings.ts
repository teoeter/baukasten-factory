// The settings of the extension: addresses, projects and choices. They hold
// no secret (BR-0802). The extension reaches only the addresses that they
// name (BR-0801).

/** A project of GitLab for the tickets of one project of Jira. */
export interface ProjectRule {
  /** The key of the Jira project, such as SHOP. */
  key: string;
  /** The path of the GitLab project, such as shop/orders. */
  project: string;
  /** The branch. Empty means the default branch of the project. */
  ref: string;
}

export interface Settings {
  jiraUrl: string;
  target: "gitlab" | "factory";
  gitlabUrl: string;
  /** The GitLab project of a ticket that no rule names. */
  project: string;
  ref: string;
  projects: ProjectRule[];
  /** How the pipeline gets the request: the variable FACTORY_INTENT, or the input intent (GitLab 18.1 or later). */
  intentAs: "variable" | "input";
  factoryUrl: string;
  /** Write the state of a run to a comment of the ticket (ADR-0060). */
  comment: boolean;
}

export const defaults: Settings = {
  jiraUrl: "",
  target: "gitlab",
  gitlabUrl: "",
  project: "",
  ref: "",
  projects: [],
  intentAs: "variable",
  factoryUrl: "",
  comment: true,
};

/** The address without what follows its path, or null when text is no http address. */
export function address(text: string): string | null {
  let url: URL;
  try {
    url = new URL(text.trim());
  } catch {
    return null;
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") {
    return null;
  }
  return (url.origin + url.pathname).replace(/\/+$/, "");
}

/** Whether href is a page below the address base: the same site, and the same path or one below it. */
export function below(base: string, href: string): boolean {
  try {
    const site = new URL(base);
    const page = new URL(href);
    const path = site.pathname.replace(/\/+$/, "");
    return page.origin === site.origin && (page.pathname === path || page.pathname.startsWith(`${path}/`));
  } catch {
    return false;
  }
}

/** A link that a page may show: an http address, and nothing that runs. */
export function safeLink(url: string): string {
  try {
    const parsed = new URL(url);
    return parsed.protocol === "http:" || parsed.protocol === "https:" ? parsed.href : "";
  } catch {
    return "";
  }
}

/** The settings as they are kept: addresses without a slash at the end, keys in capitals, no empty rule. */
export function tidy(settings: Settings): Settings {
  const clean = (text: string) => address(text) ?? text.trim();
  const path = (text: string) => text.trim().replace(/^\/+|\/+$/g, "");
  return {
    ...settings,
    jiraUrl: clean(settings.jiraUrl),
    gitlabUrl: clean(settings.gitlabUrl),
    factoryUrl: clean(settings.factoryUrl),
    project: path(settings.project),
    ref: settings.ref.trim(),
    projects: settings.projects
      .map((rule) => ({ key: rule.key.trim().toUpperCase(), project: path(rule.project), ref: rule.ref.trim() }))
      .filter((rule) => rule.key !== "" || rule.project !== ""),
  };
}

/** What the settings lack, one sentence each. None when a ticket can be sent. */
export function check(settings: Settings): string[] {
  const missing: string[] = [];
  const need = (value: string, name: string) => {
    if (value.trim() === "") {
      missing.push(`The address of ${name} is missing.`);
    } else if (address(value) === null) {
      missing.push(`The address of ${name} must start with http:// or https://.`);
    }
  };
  need(settings.jiraUrl, "Jira");
  if (settings.target === "gitlab") {
    need(settings.gitlabUrl, "GitLab");
    if (settings.project.trim() === "" && settings.projects.length === 0) {
      missing.push("Name a GitLab project: the default project, or a project for a Jira project.");
    }
    for (const rule of settings.projects) {
      if (rule.key.trim() === "" || rule.project.trim() === "") {
        missing.push("A rule needs the key of a Jira project and the path of a GitLab project.");
        break;
      }
    }
  } else {
    need(settings.factoryUrl, "the factory web API");
  }
  return missing;
}

/** The addresses that the settings use, by what they are for. */
export function used(settings: Settings): { jira: string; gitlab: string; factory: string } {
  return {
    jira: address(settings.jiraUrl) ?? "",
    gitlab: settings.target === "gitlab" ? (address(settings.gitlabUrl) ?? "") : "",
    factory: settings.target === "factory" ? (address(settings.factoryUrl) ?? "") : "",
  };
}

/** The sites to ask the browser for: those of the addresses in use, and no others (BR-0801). */
export function origins(settings: Settings): string[] {
  const out: string[] = [];
  for (const base of Object.values(used(settings))) {
    if (base !== "") {
      // A pattern of the browser names a site without its port.
      const site = new URL(base);
      const pattern = `${site.protocol}//${site.hostname}/*`;
      if (!out.includes(pattern)) {
        out.push(pattern);
      }
    }
  }
  return out;
}

/** The GitLab project and branch for a ticket of the Jira project projectKey. A rule wins over the default. */
export function targetOf(settings: Settings, projectKey: string): { project: string; ref: string } | null {
  const rule = settings.projects.find((r) => r.key.toUpperCase() === projectKey.toUpperCase());
  if (rule) {
    return { project: rule.project, ref: rule.ref };
  }
  if (settings.project !== "") {
    return { project: settings.project, ref: settings.ref };
  }
  return null;
}

/** Where a ticket of projectKey goes, in a few words for the panel. Empty when nowhere. */
export function targetLabel(settings: Settings, projectKey: string): string {
  if (settings.target === "factory") {
    const base = address(settings.factoryUrl);
    return base === null ? "" : `Factory web API · ${new URL(base).host}`;
  }
  const target = targetOf(settings, projectKey);
  return target === null ? "" : `${target.project} · ${target.ref === "" ? "default branch" : target.ref}`;
}
