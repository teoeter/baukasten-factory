import { defaults, type Settings } from "./settings";

// The settings in the local storage of the extension. Local, not synced:
// the addresses of one machine are not those of another.

export async function load(): Promise<Settings> {
  const kept = await chrome.storage.local.get("settings");
  return { ...defaults, ...(kept.settings as Partial<Settings> | undefined) };
}

export async function save(settings: Settings): Promise<void> {
  await chrome.storage.local.set({ settings });
}
