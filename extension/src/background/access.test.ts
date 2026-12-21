import { expect, test } from "vitest";
import { defaults } from "../settings/settings";
import { originRules } from "./access";

const settings = { ...defaults, jiraUrl: "https://jira.example.com/jira", gitlabUrl: "https://gitlab.example.com:8443", project: "shop/orders" };

test("the header Origin is set only on what the extension itself sends to GitLab and to Jira", () => {
  const rules = originRules(settings, "abcdefgh");

  expect(rules.map((rule) => rule.action.requestHeaders[0])).toEqual([
    { header: "Origin", operation: "set", value: "https://gitlab.example.com:8443" },
    { header: "Origin", operation: "set", value: "https://jira.example.com" },
  ]);
  for (const rule of rules) {
    expect(rule.condition.initiatorDomains).toEqual(["abcdefgh"]);
    expect(rule.condition.requestMethods).toEqual(["post", "put"]);
  }
  expect(rules.map((rule) => rule.condition.urlFilter)).toEqual(["|https://gitlab.example.com:8443/", "|https://jira.example.com/"]);
  expect(new Set(rules.map((rule) => rule.id)).size).toBe(2);
});

test("no rule is set for a site that the extension does not write to", () => {
  // Without the comment, nothing is written to Jira. The web API needs no rule (ADR-0058).
  expect(originRules({ ...settings, comment: false }, "abcdefgh").map((rule) => rule.condition.urlFilter)).toEqual(["|https://gitlab.example.com:8443/"]);
  expect(originRules({ ...settings, comment: false, target: "factory", factoryUrl: "http://127.0.0.1:8321" }, "abcdefgh")).toEqual([]);
});
