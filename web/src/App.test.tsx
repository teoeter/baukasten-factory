import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { App } from "./App";

afterEach(cleanup);

test("the page says what the web UI will be and where to look until then", () => {
  render(<App />);

  expect(screen.getByRole("heading", { name: "Baukasten Factory" })).toBeDefined();
  expect(screen.getByText(/shows nothing yet/)).toBeDefined();
  expect(screen.getByText("factory status")).toBeDefined();
});
