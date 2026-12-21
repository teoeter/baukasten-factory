import { expect, test } from "vitest";
import { address, below, check, defaults, origins, safeLink, targetLabel, targetOf, tidy, type Settings } from "./settings";

const valid: Settings = {
  ...defaults,
  jiraUrl: "https://jira.example.com",
  gitlabUrl: "https://gitlab.example.com",
  project: "shop/orders",
};

test("the settings hold no secret", () => {
  // BR-0802. A new field is a choice or an address, never a token.
  expect(Object.keys(defaults).sort()).toEqual(
    ["comment", "factoryUrl", "gitlabUrl", "intentAs", "jiraUrl", "project", "projects", "ref", "target"].sort(),
  );
});

test("settings without an address say what is missing", () => {
  expect(check({ ...valid, gitlabUrl: "" })).toEqual(["The address of GitLab is missing."]);
  expect(check({ ...valid, jiraUrl: "jira.example.com" })).toEqual(["The address of Jira must start with http:// or https://."]);
  expect(check({ ...valid, project: "" })).toEqual(["Name a GitLab project: the default project, or a project for a Jira project."]);
  expect(check({ ...valid, target: "factory" })).toEqual(["The address of the factory web API is missing."]);
  expect(check(valid)).toEqual([]);
});

test("a rule without a key or a project is not valid", () => {
  expect(check({ ...valid, projects: [{ key: "SHOP", project: "", ref: "" }] })).toEqual([
    "A rule needs the key of a Jira project and the path of a GitLab project.",
  ]);
});

test("the settings ask only for the addresses that they name", () => {
  // BR-0801. The address of the web API is not asked for while GitLab is the target.
  const settings = { ...valid, factoryUrl: "http://127.0.0.1:8321" };
  expect(origins(settings)).toEqual(["https://jira.example.com/*", "https://gitlab.example.com/*"]);
  // A pattern of the browser names no port.
  expect(origins({ ...settings, target: "factory" })).toEqual(["https://jira.example.com/*", "http://127.0.0.1/*"]);
  expect(origins(defaults)).toEqual([]);
});

test("a rule for the project of a ticket wins over the default project", () => {
  const settings = { ...valid, ref: "main", projects: [{ key: "OPS", project: "ops/infra", ref: "develop" }] };
  expect(targetOf(settings, "OPS")).toEqual({ project: "ops/infra", ref: "develop" });
  expect(targetOf(settings, "ops")).toEqual({ project: "ops/infra", ref: "develop" });
  expect(targetOf(settings, "SHOP")).toEqual({ project: "shop/orders", ref: "main" });
  expect(targetOf({ ...settings, project: "" }, "SHOP")).toBeNull();
});

test("the panel names where a ticket goes", () => {
  expect(targetLabel(valid, "SHOP")).toBe("shop/orders · default branch");
  expect(targetLabel({ ...valid, ref: "develop" }, "SHOP")).toBe("shop/orders · develop");
  expect(targetLabel({ ...valid, target: "factory", factoryUrl: "http://127.0.0.1:8321" }, "SHOP")).toBe("Factory web API · 127.0.0.1:8321");
  expect(targetLabel({ ...valid, project: "" }, "SHOP")).toBe("");
});

test("an address keeps its path and loses the slash at its end", () => {
  expect(address(" https://host.example/jira/ ")).toBe("https://host.example/jira");
  expect(address("https://host.example")).toBe("https://host.example");
  expect(address("ftp://host.example")).toBeNull();
  expect(address("not an address")).toBeNull();
});

test("the settings are kept tidy", () => {
  const kept = tidy({
    ...valid,
    jiraUrl: "https://jira.example.com/",
    project: "/shop/orders/",
    projects: [
      { key: " ops ", project: "ops/infra/", ref: " develop " },
      { key: "", project: "", ref: "" },
    ],
  });
  expect(kept.jiraUrl).toBe("https://jira.example.com");
  expect(kept.project).toBe("shop/orders");
  expect(kept.projects).toEqual([{ key: "OPS", project: "ops/infra", ref: "develop" }]);
});

test("a page is a page of Jira by its site and its path", () => {
  expect(below("https://jira.example.com", "https://jira.example.com/browse/SHOP-12")).toBe(true);
  expect(below("https://host.example/jira", "https://host.example/jira/browse/SHOP-12")).toBe(true);
  expect(below("https://host.example/jira", "https://host.example/jiraffe/browse/SHOP-12")).toBe(false);
  expect(below("https://jira.example.com", "https://jira.example.com.elsewhere.example/browse/SHOP-12")).toBe(false);
  expect(below("https://jira.example.com", "not an address")).toBe(false);
});

test("only an http address becomes a link", () => {
  expect(safeLink("https://gitlab.example.com/shop/orders/-/pipelines/41")).toBe("https://gitlab.example.com/shop/orders/-/pipelines/41");
  expect(safeLink("javascript:alert(1)")).toBe("");
  expect(safeLink("")).toBe("");
});
