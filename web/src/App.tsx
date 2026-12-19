// The web UI shows no data of a run yet. It will read the engine through an
// interface that a later decision names (ADR-0031).
export function App() {
  return (
    <main>
      <h1>Baukasten Factory</h1>
      <p>
        The web UI of the factory will show the runs of a workspace, their
        steps, gates and findings. It shows nothing yet: the interface to the
        engine needs its own use case and decision record first.
      </p>
      <p>
        Until then, use the workbench at a terminal (<code>factory</code>) or
        the commands (<code>factory status</code>, <code>factory summary</code>).
      </p>
    </main>
  );
}
