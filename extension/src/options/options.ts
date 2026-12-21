import type { TestAnswer } from "../background/messages";
import { address, check, defaults, origins, tidy, type ProjectRule, type Settings } from "../settings/settings";

// The settings page (UC-0803). It saves only settings that are complete,
// and only when the person allowed every address in the browser (BR-0801).

export interface Deps {
  load(): Promise<Settings>;
  save(settings: Settings): Promise<void>;
  /** Asks the browser, and so the person, for access to these sites. */
  allow(origins: string[]): Promise<boolean>;
  test(what: "jira" | "gitlab" | "factory", settings: Settings): Promise<TestAnswer>;
}

type Child = Node | string;

function h<K extends keyof HTMLElementTagNameMap>(tag: K, attrs: Record<string, string> = {}, ...children: Child[]): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(attrs)) {
    node.setAttribute(key, value);
  }
  node.append(...children);
  return node;
}

function field(name: string, label: string, hint: string, attrs: Record<string, string> = {}): { row: HTMLElement; input: HTMLInputElement } {
  const input = h("input", { id: name, name, type: "text", autocomplete: "off", spellcheck: "false", ...attrs });
  const row = h("div", { class: "field" }, h("label", { for: name }, label), input);
  if (hint !== "") {
    input.setAttribute("aria-describedby", `${name}-hint`);
    row.append(h("p", { class: "hint", id: `${name}-hint` }, hint));
  }
  return { row, input };
}

export async function mount(root: HTMLElement, deps: Deps): Promise<void> {
  const saved = { ...defaults, ...(await deps.load()) };

  const jiraUrl = field("jiraUrl", "Address of Jira", "The address you open Jira at, such as https://jira.example.com. The panel shows on its tickets.", {
    placeholder: "https://jira.example.com",
    inputmode: "url",
  });
  const gitlabUrl = field("gitlabUrl", "Address of GitLab", "Your self-hosted GitLab. You must be signed in to it in this browser.", {
    placeholder: "https://gitlab.example.com",
    inputmode: "url",
  });
  const project = field("project", "Default project", "The path of the GitLab project that implements a ticket, such as shop/orders.", { placeholder: "group/project" });
  const ref = field("ref", "Branch", "Empty means the default branch of the project. The job that runs the factory starts only there.", { placeholder: "default branch" });
  const factoryUrl = field("factoryUrl", "Address of the factory web API", "Where factory-api listens, such as http://127.0.0.1:8321.", {
    placeholder: "http://127.0.0.1:8321",
    inputmode: "url",
  });
  jiraUrl.input.value = saved.jiraUrl;
  gitlabUrl.input.value = saved.gitlabUrl;
  project.input.value = saved.project;
  ref.input.value = saved.ref;
  factoryUrl.input.value = saved.factoryUrl;

  const comment = h("input", { type: "checkbox", id: "comment", name: "comment" });
  comment.checked = saved.comment;
  const intentAs = h(
    "select",
    { id: "intentAs", name: "intentAs" },
    h("option", { value: "variable" }, "The variable FACTORY_INTENT (any version)"),
    h("option", { value: "input" }, "The input intent (GitLab 18.1 or later)"),
  );
  intentAs.value = saved.intentAs;

  // The target: one of two.
  const radio = (value: Settings["target"], title: string, text: string) => {
    const input = h("input", { type: "radio", name: "target", value, id: `target-${value}` });
    input.checked = saved.target === value;
    return { input, label: h("label", { class: "choice", for: `target-${value}` }, input, h("span", {}, h("strong", {}, title), h("small", {}, text))) };
  };
  const toGitLab = radio("gitlab", "GitLab pipeline", "Starts a pipeline with the ticket as the request. The graph shows its jobs and the steps of the factory.");
  const toFactory = radio("factory", "Factory web API", "Sends the ticket to a factory-api, which runs the factory itself.");

  // The rules: a GitLab project for a Jira project.
  const rules = h("div", { class: "rules" });
  const addRule = (rule: ProjectRule) => {
    const input = (name: string, value: string, placeholder: string, label: string) => {
      const node = h("input", { type: "text", name, placeholder, "aria-label": label, autocomplete: "off", spellcheck: "false" });
      node.value = value;
      return node;
    };
    const remove = h("button", { type: "button", class: "quiet", "aria-label": "Remove the rule" }, "Remove");
    const row = h(
      "div",
      { class: "rule" },
      input("rule-key", rule.key, "SHOP", "Key of the Jira project"),
      input("rule-project", rule.project, "group/project", "Path of the GitLab project"),
      input("rule-ref", rule.ref, "default branch", "Branch"),
      remove,
    );
    remove.addEventListener("click", () => row.remove());
    rules.append(row);
  };
  saved.projects.forEach(addRule);
  const add = h("button", { type: "button", class: "quiet", id: "add-rule" }, "Add a project");
  add.addEventListener("click", () => addRule({ key: "", project: "", ref: "" }));

  const read = (): Settings =>
    tidy({
      jiraUrl: jiraUrl.input.value,
      target: toFactory.input.checked ? "factory" : "gitlab",
      gitlabUrl: gitlabUrl.input.value,
      project: project.input.value,
      ref: ref.input.value,
      projects: [...rules.querySelectorAll(".rule")].map((row) => ({
        key: row.querySelector<HTMLInputElement>('[name="rule-key"]')!.value,
        project: row.querySelector<HTMLInputElement>('[name="rule-project"]')!.value,
        ref: row.querySelector<HTMLInputElement>('[name="rule-ref"]')!.value,
      })),
      intentAs: intentAs.value === "input" ? "input" : "variable",
      factoryUrl: factoryUrl.input.value,
      comment: comment.checked,
    });

  /** A button that says whether the person is signed in at the address of a field. */
  const tester = (what: "jira" | "gitlab" | "factory", into: { row: HTMLElement; input: HTMLInputElement }, name: string) => {
    const button = h("button", { type: "button", class: "quiet", "data-test": what }, "Test");
    const result = h("p", { class: "result", role: "status", "data-result": what });
    button.addEventListener("click", async () => {
      const settings = read();
      const base = address(into.input.value);
      result.className = "result";
      if (base === null) {
        result.className = "result bad";
        result.textContent = `Give the address of ${name} first.`;
        return;
      }
      const site = new URL(base);
      if (!(await deps.allow([`${site.protocol}//${site.hostname}/*`]))) {
        result.className = "result bad";
        result.textContent = "The extension cannot reach this address without your consent.";
        return;
      }
      result.textContent = "Testing…";
      const answer = await deps.test(what, settings);
      result.className = answer.ok ? "result ok" : "result bad";
      result.textContent = answer.ok ? answer.text : answer.problem.message;
    });
    into.input.after(button);
    into.row.classList.add("with-test");
    into.row.append(result);
  };
  tester("jira", jiraUrl, "Jira");
  tester("gitlab", gitlabUrl, "GitLab");
  tester("factory", factoryUrl, "the factory web API");

  const gitlabGroup = h(
    "section",
    { class: "group", "data-for": "gitlab" },
    h("h2", {}, "GitLab"),
    gitlabUrl.row,
    h("div", { class: "pair" }, project.row, ref.row),
    h(
      "div",
      { class: "field" },
      h("label", {}, "Projects for other Jira projects"),
      h("p", { class: "hint" }, "A ticket of a Jira project that is listed here goes to its GitLab project. Every other ticket goes to the default project."),
      rules,
      add,
    ),
    h(
      "div",
      { class: "field" },
      h("label", { for: "intentAs" }, "The request goes to the pipeline as"),
      intentAs,
      h("p", { class: "hint" }, "A variable may be expanded by GitLab: a ticket with a dollar sign is safer as an input."),
    ),
  );
  const factoryGroup = h("section", { class: "group", "data-for": "factory" }, h("h2", {}, "Factory web API"), factoryUrl.row);
  const showTarget = () => {
    gitlabGroup.hidden = toFactory.input.checked;
    factoryGroup.hidden = !toFactory.input.checked;
  };
  toGitLab.input.addEventListener("change", showTarget);
  toFactory.input.addEventListener("change", showTarget);
  showTarget();

  const status = h("div", { class: "status", role: "status", "aria-live": "polite" });
  const say = (kind: "ok" | "bad", lines: string[]) => {
    status.className = `status ${kind}`;
    status.replaceChildren(...lines.map((line) => h("p", {}, line)));
  };
  const save = h("button", { type: "submit", class: "save" }, "Save");

  const form = h(
    "form",
    { novalidate: "" },
    h(
      "section",
      { class: "group" },
      h("h2", {}, "Jira"),
      jiraUrl.row,
      h(
        "label",
        { class: "check", for: "comment" },
        comment,
        h("span", {}, h("strong", {}, "Write the state of a run to a comment of the ticket"), h("small", {}, "One comment for each run, under your name. It is written again when the state changes.")),
      ),
    ),
    h("section", { class: "group" }, h("h2", {}, "Where a ticket goes"), h("div", { class: "choices", role: "radiogroup", "aria-label": "Where a ticket goes" }, toGitLab.label, toFactory.label)),
    gitlabGroup,
    factoryGroup,
    h("footer", { class: "bar" }, status, save),
  );
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const settings = read();
    const missing = check(settings);
    if (missing.length > 0) {
      say("bad", missing);
      return;
    }
    save.disabled = true;
    try {
      if (!(await deps.allow(origins(settings)))) {
        say("bad", ["Nothing was saved. The extension cannot work without access to these addresses."]);
        return;
      }
      await deps.save(settings);
      say("ok", ["Saved. Load the Jira page again to see the panel on a ticket."]);
    } finally {
      save.disabled = false;
    }
  });

  root.replaceChildren(
    h(
      "header",
      { class: "top" },
      h("h1", {}, "Baukasten Factory"),
      h("p", {}, "Start a run of the factory from a Jira ticket, watch it on the ticket, and read its state in the comments."),
    ),
    form,
    h(
      "p",
      { class: "foot" },
      "The extension keeps no token and no password. It acts with your sessions in this browser, and reaches only the addresses on this page.",
    ),
  );
}
