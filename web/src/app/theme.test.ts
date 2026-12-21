import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { useTheme } from "./theme";

afterEach(() => {
  cleanup();
  window.localStorage.clear();
  document.documentElement.className = "";
});

test("the theme is light until the person chooses", () => {
  const { result } = renderHook(() => useTheme());

  expect(result.current[0]).toBe("light");
  expect(document.documentElement.classList.contains("dk")).toBe(false);
});

test("the switch puts the dark theme on the root and keeps the choice in the browser", () => {
  const { result } = renderHook(() => useTheme());

  act(() => result.current[1]());

  expect(result.current[0]).toBe("dark");
  expect(document.documentElement.classList.contains("dk")).toBe(true);
  expect(window.localStorage.getItem("factory.theme")).toBe("dark");

  act(() => result.current[1]());

  expect(result.current[0]).toBe("light");
  expect(document.documentElement.classList.contains("dk")).toBe(false);
  expect(window.localStorage.getItem("factory.theme")).toBe("light");
});

test("the choice that was kept is the theme at the start", () => {
  window.localStorage.setItem("factory.theme", "dark");

  const { result } = renderHook(() => useTheme());

  expect(result.current[0]).toBe("dark");
  expect(document.documentElement.classList.contains("dk")).toBe(true);
});
