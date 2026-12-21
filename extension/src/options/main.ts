import type { Request, TestAnswer } from "../background/messages";
import { load, save } from "../settings/store";
import { mount } from "./options";
import "./options.css";

void mount(document.getElementById("app")!, {
  load,
  save,
  // The browser asks the person. It must follow a click: the caller is a click handler.
  allow: (origins) => (origins.length === 0 ? Promise.resolve(true) : chrome.permissions.request({ origins })),
  test: (what, settings) => chrome.runtime.sendMessage({ type: "test", what, settings } satisfies Request) as Promise<TestAnswer>,
});
