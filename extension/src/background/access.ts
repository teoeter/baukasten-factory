import { origins, used, type Settings } from "../settings/settings";

// What the browser lets the extension reach: the panel on the pages of
// Jira, and the header Origin on the requests of the extension that change
// something. Both follow the settings, and only for the addresses that the
// person allowed (BR-0801).

/** A rule of declarativeNetRequest, as plain data. */
export interface OriginRule {
  id: number;
  priority: number;
  action: { type: "modifyHeaders"; requestHeaders: { header: string; operation: "set"; value: string }[] };
  condition: { urlFilter: string; initiatorDomains: string[]; resourceTypes: string[]; requestMethods: string[] };
}

/**
 * The rules that set Origin to the address of a site on the requests of
 * this extension that change something there. GitLab and Jira may refuse a
 * request whose Origin is not their own (ADR-0056). A rule matches only
 * requests that the extension itself sends.
 */
export function originRules(settings: Settings, extensionId: string): OriginRule[] {
  const sites = used(settings);
  const bases = [sites.gitlab, settings.comment ? sites.jira : ""].filter((base) => base !== "");
  const seen = new Set<string>();
  const rules: OriginRule[] = [];
  for (const base of bases) {
    const origin = new URL(base).origin;
    if (seen.has(origin)) {
      continue;
    }
    seen.add(origin);
    rules.push({
      id: rules.length + 1,
      priority: 1,
      action: { type: "modifyHeaders", requestHeaders: [{ header: "Origin", operation: "set", value: origin }] },
      condition: { urlFilter: `|${origin}/`, initiatorDomains: [extensionId], resourceTypes: ["xmlhttprequest"], requestMethods: ["post", "put"] },
    });
  }
  return rules;
}

const panelId = "panel";

/** Makes the browser follow the settings. Called when the extension starts and when the settings change. */
export async function apply(settings: Settings): Promise<void> {
  const allowed: string[] = [];
  for (const pattern of origins(settings)) {
    if (await chrome.permissions.contains({ origins: [pattern] })) {
      allowed.push(pattern);
    }
  }

  // The panel, on the pages of Jira.
  const registered = await chrome.scripting.getRegisteredContentScripts({ ids: [panelId] });
  if (registered.length > 0) {
    await chrome.scripting.unregisterContentScripts({ ids: [panelId] });
  }
  const jira = used(settings).jira;
  if (jira !== "") {
    const site = new URL(jira);
    const pattern = `${site.protocol}//${site.hostname}/*`;
    if (allowed.includes(pattern)) {
      await chrome.scripting.registerContentScripts([
        { id: panelId, matches: [pattern], js: ["content.js"], runAt: "document_idle", persistAcrossSessions: true },
      ]);
    }
  }

  // The header Origin, only for the sites that the person allowed.
  const before = await chrome.declarativeNetRequest.getDynamicRules();
  const rules = originRules(settings, chrome.runtime.id).filter((rule) => {
    const site = new URL(rule.action.requestHeaders[0].value);
    return allowed.includes(`${site.protocol}//${site.hostname}/*`);
  });
  await chrome.declarativeNetRequest.updateDynamicRules({
    removeRuleIds: before.map((rule) => rule.id),
    addRules: rules as unknown as chrome.declarativeNetRequest.Rule[],
  });
}
