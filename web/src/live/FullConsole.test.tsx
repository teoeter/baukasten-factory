import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { copyOfFactory, copyOfRun, exampleCommand, exampleConflict, exampleConsole, exampleConsoleLive, exampleConsoleNone, exampleConsolePrompted, examplePrompt } from "../api/examples";
import type { Run, Working } from "../api/types";
import { text } from "../ui/testing";
import { FullConsole } from "./FullConsole";

let sendWorking: (working: Working) => void = () => {};

beforeEach(() => {
  vi.spyOn(client, "getFactory").mockResolvedValue(copyOfFactory());
  vi.spyOn(client, "getRun").mockResolvedValue(copyOfRun());
  vi.spyOn(client, "followRun").mockImplementation((_id: string, _onRun: (run: Run) => void, onWorking?: (working: Working) => void) => {
    sendWorking = onWorking ?? (() => {});
    return () => {};
  });
  vi.spyOn(client, "getConsole").mockImplementation(async (_run, seq) => (seq === 6 ? exampleConsoleLive : seq === 5 ? exampleConsole : exampleConsoleNone));
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function show(step = "") {
  render(<FullConsole runId="latest" step={step} person="ana" dark={false} onToggleTheme={() => {}} timeZone="UTC" />);
}

// The lines of the console that are tool calls or what was said: not the cursor.
function lines(): HTMLElement[] {
  return within(screen.getByRole("log")).queryAllByRole("button");
}

test("the console in full screen shows the step at work with one line for each tool call", async () => {
  show();

  expect(await screen.findByRole("heading", { name: "Console of verify" })).toBeDefined();
  await waitFor(() => expect(lines()).toHaveLength(3));
  expect(text(lines()[0])).toContain("12:35:40 Read app/orders_test.go");
  expect(text(screen.getByText(/Inner loop · attempt/))).toBe("Inner loop · attempt 1 of 3 · $0.05 · 36s");
  expect(screen.getByRole("link", { name: "‹ Back to the map" }).getAttribute("href")).toBe("/");
  expect(screen.getByRole("link", { name: "Stop the run now" }).getAttribute("href")).toBe("/runs/20261219-123000-a1b2/stop?now=1");
});

test("a line opens to show the output of its tool call, and closes again", async () => {
  show();
  await waitFor(() => expect(lines()).toHaveLength(3));

  fireEvent.click(lines()[1]);
  expect(text(document.querySelector("pre.out"))).toContain("func TestUC002_Main(t *testing.T)");
  expect(lines()[1].getAttribute("aria-expanded")).toBe("true");

  fireEvent.click(lines()[1]);
  expect(document.querySelector("pre.out")).toBeNull();
});

test("the console shows only the lines of the kind that the person chose and that hold the text", async () => {
  show("inner/implement");
  await waitFor(() => expect(lines()).toHaveLength(4));
  expect(text(screen.getByRole("button", { name: /^All/ }))).toBe("All 4");
  expect(text(screen.getByRole("button", { name: /^Files/ }))).toBe("Files 2");
  expect(text(screen.getByRole("button", { name: /^Shell/ }))).toBe("Shell 2");

  fireEvent.click(screen.getByRole("button", { name: /^Shell/ }));
  expect(lines()).toHaveLength(2);
  expect(text(lines()[0])).toContain("Refused");

  fireEvent.change(screen.getByLabelText("Find in the console"), { target: { value: "build" } });
  expect(lines()).toHaveLength(1);
  expect(text(lines()[0])).toContain("go -C app build ./...");

  fireEvent.change(screen.getByLabelText("Find in the console"), { target: { value: "nothing like this" } });
  expect(text(screen.getByRole("log"))).toContain("No line matches");
});

test("another step is one click away, and a step without an agent says so", async () => {
  show();
  await screen.findByRole("heading", { name: "Console of verify" });

  fireEvent.click(screen.getByRole("button", { name: "implement" }));
  expect(screen.getByRole("heading", { name: "Console of implement" })).toBeDefined();
  await waitFor(() => expect(lines()).toHaveLength(4));

  fireEvent.click(screen.getByRole("button", { name: "review" }));
  expect(text(screen.getByRole("log"))).toContain("No agent at this step");
});

test("a session whose record has no console says so", async () => {
  show("outer/specify");

  await waitFor(() => expect(text(screen.getByRole("log"))).toContain("The record of this session has no console"));
});

test("a new tool call of the session at work is added as a line", async () => {
  show();
  await waitFor(() => expect(lines()).toHaveLength(3));
  const fourth = { ...exampleConsoleLive.lines[2], n: 4, detail: "go -C app test ./..." };
  vi.mocked(client.getConsole).mockResolvedValue({ ...exampleConsoleLive, total: 4, lines: [fourth] });

  sendWorking({ seq: 6, lines: 4 });

  await waitFor(() => expect(lines()).toHaveLength(4));
  expect(client.getConsole).toHaveBeenLastCalledWith("20261219-123000-a1b2", 6, 3);
  expect(text(lines()[3])).toContain("go -C app test ./...");
});

test("a question to the factory is answered in the console", async () => {
  const command = vi.spyOn(client, "runCommand").mockResolvedValue(exampleCommand.output);
  show();
  await waitFor(() => expect(lines()).toHaveLength(3));

  fireEvent.click(screen.getByRole("button", { name: "Factory command" }));
  fireEvent.click(screen.getByRole("button", { name: "gate" }));
  fireEvent.click(screen.getByRole("button", { name: "Run" }));

  await waitFor(() => expect(lines()).toHaveLength(5));
  expect(command).toHaveBeenCalledWith("20261219-123000-a1b2", "gate", "inner/verify");
  expect(text(lines()[3])).toContain("You factory gate");
  expect(text(lines()[4])).toContain("Factory gate inner/verify: PASS");
  expect(text(screen.getByRole("button", { name: /^Yours/ }))).toBe("Yours 2");

  fireEvent.click(lines()[4]);
  expect(text(document.querySelector("pre.out"))).toContain("pass demo/format (validator, block)");
});

test("what the factory refuses is its answer in the console", async () => {
  vi.spyOn(client, "runCommand").mockRejectedValue(new ApiError(409, exampleConflict));
  show();
  await waitFor(() => expect(lines()).toHaveLength(3));

  fireEvent.click(screen.getByRole("button", { name: "Factory command" }));
  fireEvent.change(screen.getByLabelText("A factory command"), { target: { value: "stop" } });
  fireEvent.click(screen.getByRole("button", { name: "Run" }));

  await waitFor(() => expect(lines()).toHaveLength(5));
  expect(text(lines()[4])).toContain("is not at work");
});

test("a prompt is sent to the session that runs, and the console shows it under the name of the person", async () => {
  const prompt = vi.spyOn(client, "promptSession").mockResolvedValue(examplePrompt);
  show();
  await waitFor(() => expect(lines()).toHaveLength(3));

  // The session at verify runs, so the person types a prompt at once.
  expect(screen.getByRole("button", { name: "Prompt the agent" }).getAttribute("aria-pressed")).toBe("true");
  expect(text(document.querySelector(".full-foot"))).toContain("is kept in the record of the run under your name");
  fireEvent.click(screen.getByRole("button", { name: "Explain what you did so far" }));
  const field = screen.getByLabelText("Prompt the agent of verify") as HTMLInputElement;
  expect(field.value).toBe("Explain what you did so far");
  fireEvent.click(screen.getByRole("button", { name: "Send to the agent" }));

  await waitFor(() => expect(text(screen.getByRole("status"))).toContain("Sent."));
  expect(prompt).toHaveBeenCalledWith("20261219-123000-a1b2", 6, "Explain what you did so far");
  expect(field.value).toBe("");

  // The session took the prompt and the agent answered: both are lines of the record.
  vi.mocked(client.getConsole).mockResolvedValue({ ...exampleConsolePrompted, lines: exampleConsolePrompted.lines.slice(3) });
  sendWorking({ seq: 6, lines: 5 });

  await waitFor(() => expect(lines()).toHaveLength(5));
  expect(text(lines()[3])).toContain("12:35:49 You Explain what you did so far");
  expect(text(lines()[4])).toContain("12:35:52 Agent So far I read the tests of task T2 and ran vet.");
  expect(text(screen.getByRole("button", { name: /^Yours/ }))).toBe("Yours 1");
  fireEvent.click(lines()[4]);
  expect(text(document.querySelector("pre.out"))).toContain("I changed no file in this session.");
});

test("a prompt of another person stands under their name", async () => {
  vi.mocked(client.getConsole).mockResolvedValue({
    ...exampleConsolePrompted,
    lines: [...exampleConsolePrompted.lines.slice(0, 3), { ...exampleConsolePrompted.lines[3], by: "ben" }, { ...exampleConsolePrompted.lines[3], n: 5, by: "ben", detail: "One more thing", failed: true }],
  });
  show();

  await waitFor(() => expect(lines()).toHaveLength(5));
  expect(text(lines()[3])).toContain("ben Explain what you did so far");
  expect(text(lines()[4])).toContain("ben One more thing (the session ended before it took this prompt)");
  expect(text(screen.getByRole("button", { name: /^Yours/ }))).toBe("Yours 0");
});

test("what the factory refuses of a prompt is said below the field, and the text stays", async () => {
  vi.spyOn(client, "promptSession").mockRejectedValue(new ApiError(409, exampleConflict));
  show();
  await waitFor(() => expect(lines()).toHaveLength(3));

  fireEvent.change(screen.getByLabelText("Prompt the agent of verify"), { target: { value: "Also fix the scenario" } });
  fireEvent.click(screen.getByRole("button", { name: "Send to the agent" }));

  expect(text(await screen.findByRole("alert"))).toContain("is not at work");
  expect((screen.getByLabelText("Prompt the agent of verify") as HTMLInputElement).value).toBe("Also fix the scenario");
  expect(lines()).toHaveLength(3);
});

test("a session that has ended offers no prompt", async () => {
  show("inner/implement");
  await waitFor(() => expect(lines()).toHaveLength(4));

  const prompt = screen.getByRole("button", { name: "Prompt the agent" }) as HTMLButtonElement;
  expect(prompt.disabled).toBe(true);
  expect(prompt.title).toContain("Only a session that runs takes a prompt.");
  expect(screen.queryByLabelText(/^Prompt the agent of/)).toBeNull();
  expect(screen.getByLabelText("A factory command")).toBeDefined();
});

test("a person who wants a factory command chooses it", async () => {
  show();
  await waitFor(() => expect(lines()).toHaveLength(3));

  fireEvent.click(screen.getByRole("button", { name: "Factory command" }));

  expect(screen.getByLabelText("A factory command")).toBeDefined();
  expect(screen.queryByLabelText("Prompt the agent of verify")).toBeNull();
  expect(screen.getByRole("button", { name: "gate" })).toBeDefined();
});
