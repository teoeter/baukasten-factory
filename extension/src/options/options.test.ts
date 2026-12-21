import { beforeEach, expect, test, vi } from "vitest";
import { defaults, type Settings } from "../settings/settings";
import { mount, type Deps } from "./options";

let root: HTMLElement;
const valid: Settings = { ...defaults, jiraUrl: "https://jira.example.com", gitlabUrl: "https://gitlab.example.com", project: "shop/orders" };

function deps(saved: Settings, allowed = true) {
  return {
    load: vi.fn(async () => saved),
    save: vi.fn(async (_: Settings) => {}),
    allow: vi.fn(async (_: string[]) => allowed),
    test: vi.fn(async () => ({ ok: true as const, text: "Signed in to GitLab as ana." })),
  } satisfies Deps;
}

const input = (name: string) => root.querySelector<HTMLInputElement>(`[name="${name}"]`)!;
const fill = (name: string, value: string) => {
  input(name).value = value;
};
const submit = async () => {
  root.querySelector("form")!.dispatchEvent(new Event("submit", { cancelable: true }));
  await new Promise((done) => setTimeout(done));
};
const status = () => [...root.querySelectorAll(".status p")].map((p) => p.textContent);

beforeEach(() => {
  document.body.innerHTML = "";
  root = document.body.appendChild(document.createElement("div"));
});

test("the saved settings fill the form", async () => {
  await mount(root, deps({ ...valid, ref: "develop", projects: [{ key: "OPS", project: "ops/infra", ref: "" }], comment: false }));

  expect(input("jiraUrl").value).toBe("https://jira.example.com");
  expect(input("gitlabUrl").value).toBe("https://gitlab.example.com");
  expect(input("project").value).toBe("shop/orders");
  expect(input("ref").value).toBe("develop");
  expect(input("rule-key").value).toBe("OPS");
  expect(input("comment").checked).toBe(false);
  expect(root.querySelector<HTMLInputElement>("#target-gitlab")!.checked).toBe(true);
});

test("the settings are saved when the person allowed every address", async () => {
  const d = deps(defaults);
  await mount(root, d);
  fill("jiraUrl", "https://jira.example.com/");
  fill("gitlabUrl", "https://gitlab.example.com");
  fill("project", "/shop/orders/");

  await submit();

  // BR-0801: the browser is asked for the two addresses in use, and no others.
  expect(d.allow).toHaveBeenCalledWith(["https://jira.example.com/*", "https://gitlab.example.com/*"]);
  expect(d.save).toHaveBeenCalledWith({ ...valid });
  expect(status()).toEqual(["Saved. Load the Jira page again to see the panel on a ticket."]);
});

test("nothing is saved when the person does not allow an address", async () => {
  const d = deps(valid, false);
  await mount(root, d);

  await submit();

  expect(d.save).not.toHaveBeenCalled();
  expect(status()).toEqual(["Nothing was saved. The extension cannot work without access to these addresses."]);
});

test("settings that lack something are not saved, and the page says what", async () => {
  const d = deps(defaults);
  await mount(root, d);
  fill("jiraUrl", "https://jira.example.com");

  await submit();

  expect(d.allow).not.toHaveBeenCalled();
  expect(d.save).not.toHaveBeenCalled();
  expect(status()).toEqual(["The address of GitLab is missing.", "Name a GitLab project: the default project, or a project for a Jira project."]);
});

test("only the fields of the chosen target show", async () => {
  const d = deps(valid);
  await mount(root, d);
  const group = (name: string) => root.querySelector<HTMLElement>(`[data-for="${name}"]`)!;
  expect(group("gitlab").hidden).toBe(false);
  expect(group("factory").hidden).toBe(true);

  const factory = root.querySelector<HTMLInputElement>("#target-factory")!;
  factory.checked = true;
  factory.dispatchEvent(new Event("change"));
  fill("factoryUrl", "http://127.0.0.1:8321");

  expect(group("gitlab").hidden).toBe(true);
  expect(group("factory").hidden).toBe(false);
  await submit();
  expect(d.allow).toHaveBeenCalledWith(["https://jira.example.com/*", "http://127.0.0.1/*"]);
  expect(d.save.mock.calls[0][0]).toMatchObject({ target: "factory", factoryUrl: "http://127.0.0.1:8321" });
});

test("a project for a Jira project can be added and removed", async () => {
  const d = deps(valid);
  await mount(root, d);

  root.querySelector<HTMLElement>("#add-rule")!.click();
  root.querySelector<HTMLElement>("#add-rule")!.click();
  const rows = root.querySelectorAll(".rule");
  rows[0].querySelector<HTMLInputElement>('[name="rule-key"]')!.value = "ops";
  rows[0].querySelector<HTMLInputElement>('[name="rule-project"]')!.value = "ops/infra";
  rows[1].querySelector<HTMLElement>("button")!.click();
  await submit();

  expect(d.save.mock.calls[0][0].projects).toEqual([{ key: "OPS", project: "ops/infra", ref: "" }]);
});

test("a test says who is signed in, after the person allowed the address", async () => {
  const d = deps(valid);
  await mount(root, d);

  root.querySelector<HTMLElement>('[data-test="gitlab"]')!.click();
  await new Promise((done) => setTimeout(done));

  expect(d.allow).toHaveBeenCalledWith(["https://gitlab.example.com/*"]);
  expect(d.test).toHaveBeenCalledWith("gitlab", valid);
  expect(root.querySelector('[data-result="gitlab"]')?.textContent).toBe("Signed in to GitLab as ana.");
  expect(root.querySelector('[data-result="gitlab"]')?.className).toBe("result ok");
});

test("a test without an address asks for it", async () => {
  const d = deps(defaults);
  await mount(root, d);

  root.querySelector<HTMLElement>('[data-test="jira"]')!.click();
  await new Promise((done) => setTimeout(done));

  expect(d.test).not.toHaveBeenCalled();
  expect(root.querySelector('[data-result="jira"]')?.textContent).toBe("Give the address of Jira first.");
});
