import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { screenIs } from "./testing";
import { phone, useMedia } from "./useMedia";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function Probe() {
  return <p>{useMedia(phone) ? "narrow" : "wide"}</p>;
}

test("a browser that cannot say is taken as wide", () => {
  render(<Probe />);

  expect(screen.getByText("wide")).toBeDefined();
});

test("the hook says what the screen is and follows it when it changes", () => {
  const turn = screenIs(true);
  render(<Probe />);
  expect(screen.getByText("narrow")).toBeDefined();

  act(() => turn(false));

  expect(screen.getByText("wide")).toBeDefined();
});
