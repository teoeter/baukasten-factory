import { defaults, type Settings } from "../settings/settings";
import { load } from "../settings/store";
import { problemOf } from "../workflow/model";
import { apply } from "./access";
import type { Answer, Request, TestAnswer } from "./messages";
import { start, status, test, watch, type Deps, type Kept, type Store } from "./runs";

// The service worker: the listeners, and nothing that decides. It is the
// only part of the extension that calls GitLab, the web API and the
// comments of Jira (ADR-0056).

/** Each run under a key of its own, so that two tickets never write over each other. */
const prefix = "run:";
const runs: Store = {
  async get(key) {
    return ((await chrome.storage.local.get(prefix + key)) as Record<string, Kept | undefined>)[prefix + key];
  },
  async set(key, kept) {
    await chrome.storage.local.set({ [prefix + key]: kept });
  },
  async remove(key) {
    await chrome.storage.local.remove(prefix + key);
  },
  async all() {
    const everything = (await chrome.storage.local.get(null)) as Record<string, unknown>;
    const found: Record<string, Kept> = {};
    for (const [name, value] of Object.entries(everything)) {
      if (name.startsWith(prefix)) {
        found[name.slice(prefix.length)] = value as Kept;
      }
    }
    return found;
  },
};

const deps: Deps = {
  // The cookies of the browser go with each request: the session of the person.
  fetch: (input, init) => fetch(input, init),
  settings: load,
  runs,
  now: () => new Date(),
};

/** The alarm that reads the runs at work while no ticket is open (ADR-0060). */
const alarm = "watch";

async function handle(request: Request, sender: chrome.runtime.MessageSender): Promise<Answer | TestAnswer> {
  if (sender.id !== chrome.runtime.id) {
    return { ok: false, problem: { message: "Only the extension itself may ask." } };
  }
  switch (request.type) {
    case "start": {
      const answer = await start(deps, request.ticket);
      if (answer.ok) {
        await chrome.alarms.create(alarm, { periodInMinutes: 1 });
      }
      return answer;
    }
    case "status":
      return status(deps, request.key);
    case "test":
      // Settings that are not saved yet come only from the settings page.
      if (!sender.url?.startsWith(chrome.runtime.getURL(""))) {
        return { ok: false, problem: { message: "Only the settings page may test an address." } };
      }
      return test(deps, request.what, request.settings);
    case "options":
      await chrome.runtime.openOptionsPage();
      return { ok: true, workflow: null };
  }
}

chrome.runtime.onMessage.addListener((request: Request, sender, respond) => {
  handle(request, sender).then(respond, (thrown: unknown) => respond({ ok: false, problem: problemOf(thrown) }));
  // The answer comes later.
  return true;
});

chrome.alarms.onAlarm.addListener((fired) => {
  if (fired.name !== alarm) {
    return;
  }
  void watch(deps).then((working) => {
    if (working === 0) {
      void chrome.alarms.clear(alarm);
    }
  });
});

/** Makes the browser follow the settings, one call after the other: two at once would register the panel twice. */
let following: Promise<void> = Promise.resolve();
function follow(settings?: Settings): Promise<void> {
  following = following.then(async () => apply(settings ?? (await load()))).catch((thrown: unknown) => console.warn("Baukasten Factory:", thrown));
  return following;
}

chrome.runtime.onInstalled.addListener((details) => {
  void follow();
  // A run that was at work when the browser closed is read again.
  void chrome.alarms.create(alarm, { periodInMinutes: 1 });
  if (details.reason === "install") {
    void chrome.runtime.openOptionsPage();
  }
});
chrome.runtime.onStartup.addListener(() => {
  void follow();
  void chrome.alarms.create(alarm, { periodInMinutes: 1 });
});
chrome.storage.onChanged.addListener((changes, area) => {
  if (area === "local" && changes.settings) {
    void follow({ ...defaults, ...(changes.settings.newValue as Partial<Settings> | undefined) });
  }
});
chrome.permissions.onAdded.addListener(() => void follow());
chrome.permissions.onRemoved.addListener(() => void follow());
chrome.action.onClicked.addListener(() => void chrome.runtime.openOptionsPage());
