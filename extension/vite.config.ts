import { defineConfig } from "vitest/config";

// The tests. The build has three parts of its own: see build.mjs.
export default defineConfig({
  test: {
    environment: "jsdom",
    // A test that shows a time of day must give the same text on every machine.
    env: { TZ: "UTC" },
  },
});
