import { useState } from "react";
import { ApiError, closeWorkspace, openWorkspace } from "../api/client";
import type { Place } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link, navigate } from "../ui/Link";
import { inWorkspace } from "../ui/place";
import { Folders } from "./Folders";
import { marksOf } from "./words";

interface WorkspacesProps {
  /** The workspaces that the web API serves, in the order of its list. */
  places: Place[];
  /** The name of the person. Nobody named opens and closes nothing. */
  person: string;
  /** Called when the list changed: a workspace was opened or closed. */
  onChanged: () => void;
}

/**
 * The view of the workspaces: every workspace that the web API serves, with
 * the way into it and to a new run in it, and the file view that opens a
 * folder of the machine as one more workspace (UC-0709).
 */
export function Workspaces({ places, person, onChanged }: WorkspacesProps) {
  const [problem, setProblem] = useState("");
  const [closing, setClosing] = useState("");
  // How often a workspace was closed here: the file view then marks its folder as not served.
  const [closed, setClosed] = useState(0);

  const open = async (path: string) => {
    const place = await openWorkspace(path);
    onChanged();
    navigate(inWorkspace(place.id, "/"));
  };
  const close = (place: Place) => {
    setClosing(place.id);
    setProblem("");
    closeWorkspace(place.id).then(
      () => {
        setClosing("");
        setClosed((n) => n + 1);
        onChanged();
      },
      (error: unknown) => {
        setClosing("");
        setProblem(error instanceof ApiError ? error.message : `The web API did not answer: ${error instanceof Error ? error.message : String(error)}`);
      },
    );
  };

  return (
    <main className="stage stg">
      <div className="col head">
        <div className="eyebrow">Workspaces</div>
        <h1 className="title">Choose where the factory works</h1>
        <p className="what">A workspace is the folder of a project. A run changes the project of its workspace, and a new run gets a folder of its own beside it.</p>
      </div>
      <section className="col pn places" aria-labelledby="places-served">
        <h2 id="places-served">Served</h2>
        {places.length === 0 && <p className="lead">No workspace is served yet. Open a folder below.</p>}
        {places.length > 0 && (
          <ul className="place-list" aria-label="Workspaces that the web API serves">
            {places.map((p) => (
              <li className="place" key={p.id}>
                <div className="place-name">
                  <strong>{p.name}</strong> <span className="mu">{p.path}</span>
                </div>
                <div className="chips">
                  {marksOf(p).map((m) => (
                    <span key={m.text}>
                      <Chip tone={m.tone}>{m.text}</Chip>{" "}
                    </span>
                  ))}
                </div>
                <div className="place-acts">
                  <Link to={inWorkspace(p.id, "/")} className="b b2" label={`Open ${p.name}`}>
                    Open
                  </Link>
                  <Link to={inWorkspace(p.id, "/new")} className="b b1" label={`New run in ${p.name}`}>
                    New run
                  </Link>
                  {!p.named && (
                    <button type="button" className="b b2" disabled={closing !== "" || !person} aria-label={`Close ${p.name}`} onClick={() => close(p)}>
                      {closing === p.id ? "Closing" : "Close"}
                    </button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
        {problem && (
          <p className="problem" role="alert">
            {problem}
          </p>
        )}
        {places.some((p) => !p.named) && <p className="mu small">Closing a workspace removes no file. The web API only stops serving the folder, and you can open it again.</p>}
      </section>
      <section className="col pn places" aria-labelledby="places-open">
        <h2 id="places-open">Open a folder</h2>
        <Folders person={person} onOpen={open} again={closed} />
      </section>
    </main>
  );
}
