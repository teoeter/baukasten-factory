import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { Chip } from "./Chip";

afterEach(cleanup);

test("a chip shows its words in the class of its tone", () => {
  render(
    <>
      <Chip tone="ok">Passed</Chip>
      <Chip tone="bad">Failed</Chip>
      <Chip tone="wait">Waits for a person</Chip>
      <Chip tone="rest">To do</Chip>
    </>,
  );

  expect(screen.getByText("Passed").className).toBe("c cp");
  expect(screen.getByText("Failed").className).toBe("c cf");
  expect(screen.getByText("Waits for a person").className).toBe("c cw");
  expect(screen.getByText("To do").className).toBe("c cr");
});
