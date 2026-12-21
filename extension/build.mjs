// Builds the extension into dist/. Chrome loads a content script as one
// file without imports, the service worker as a module, and the settings
// page as a page. So the build has three parts, and Vite builds each.
import { rm } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { build } from "vite";

const root = fileURLToPath(new URL(".", import.meta.url));
const shared = { root, configFile: false, logLevel: "warn" };

await rm(new URL("dist", import.meta.url), { recursive: true, force: true });

// The settings page, and the files of public/: the manifest and the icons.
await build({
  ...shared,
  base: "./",
  build: { outDir: "dist", emptyOutDir: false, rollupOptions: { input: `${root}options.html` } },
});

// The service worker.
await build({
  ...shared,
  publicDir: false,
  build: {
    outDir: "dist",
    emptyOutDir: false,
    rollupOptions: {
      input: `${root}src/background/main.ts`,
      output: { format: "es", entryFileNames: "background.js", codeSplitting: false },
    },
  },
});

// The panel on the Jira page.
await build({
  ...shared,
  publicDir: false,
  build: {
    outDir: "dist",
    emptyOutDir: false,
    rollupOptions: {
      input: `${root}src/content/main.ts`,
      output: { format: "iife", entryFileNames: "content.js", codeSplitting: false },
    },
  },
});

console.log("extension: built into dist/");
