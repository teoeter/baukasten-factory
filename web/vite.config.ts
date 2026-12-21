import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// Where `npm run dev` finds the web API. Start it with:
// bin/factory-api --workspace <folder>
const webApi = "http://127.0.0.1:8321";

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/api": webApi,
    },
  },
  test: {
    environment: "jsdom",
    // A test that shows a time of day must give the same text on every machine.
    env: { TZ: "UTC" },
  },
});
