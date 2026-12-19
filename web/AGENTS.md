# AGENTS.md: web

The web UI of the factory: React and TypeScript, built with Vite, tested with Vitest. For now a scaffold that shows no data of a run (ADR-0031).

## Boundaries

- No Go module imports or builds this package. It has no Go.
- The interface to the engine does not exist yet. Do not add a server, an API call or a command of the engine from here. That needs a use case and an ADR first (ADR-0031).
- Use npm and keep `package-lock.json`. Add a dependency only when the standard library of the browser and React cannot do it.
- Components are function components with types. Every component has a test next to it, `<Name>.test.tsx`.

## Commands

```sh
npm ci                 # once, installs the dependencies from the lock file
npm run dev            # serves the page with hot reload
npm run check          # typecheck, test and build: what CI runs
```

`make check-web` at the root runs `npm run check` when `node_modules/` is there.
