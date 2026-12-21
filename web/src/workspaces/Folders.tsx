import { useState } from "react";
import { ApiError, makeFolder } from "../api/client";
import { useFolders } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { inWorkspace } from "../ui/place";
import { crumbsOf, folderMarks, openingOf } from "./words";

interface FoldersProps {
  /** The name of the person. Nobody named opens no folder. */
  person: string;
  /** Opens a folder as a workspace. What it rejects with is said here. */
  onOpen: (path: string) => Promise<void>;
  /** Changes when the list of the workspaces changed: the folders are asked for again, so that their marks are true. */
  again?: number;
}

function said(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  return `The web API did not answer: ${error instanceof Error ? error.message : String(error)}`;
}

/**
 * The file view: the folders of one folder of the machine of the web API,
 * the way into a folder and up again, and the button that opens the folder
 * as a workspace. It shows folders only, below the root that the operator
 * allows (BR-0710).
 */
export function Folders({ person, onOpen, again = 0 }: FoldersProps) {
  // Empty means the folder where the web API started.
  const [path, setPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");
  // The name of a new folder while the person writes it. Undefined means the line for it is closed.
  const [naming, setNaming] = useState<string | undefined>();
  const [making, setMaking] = useState(false);
  const folders = useFolders(path, again);
  const move = (to: string) => {
    setProblem("");
    setNaming(undefined);
    setPath(to);
  };

  if (folders.state === "loading") {
    return <p className="lead">Loading the folders.</p>;
  }
  if (folders.state !== "ready") {
    return (
      <div className="folders">
        <p className="problem" role="alert">
          {folders.message}
        </p>
        {path !== "" && (
          <button type="button" className="b b2" onClick={() => move("")}>
            Back to the first folder
          </button>
        )}
      </div>
    );
  }

  const at = folders.value;
  const crumbs = crumbsOf(at);
  const open = () => {
    setBusy(true);
    setProblem("");
    onOpen(at.path).then(
      () => setBusy(false),
      (error: unknown) => {
        setBusy(false);
        setProblem(said(error));
      },
    );
  };

  const make = () => {
    setMaking(true);
    setProblem("");
    makeFolder(at.path, naming ?? "").then(
      (made) => {
        setMaking(false);
        // The file view moves into the new folder: it is the one to open.
        move(made.path);
      },
      (error: unknown) => {
        setMaking(false);
        setProblem(said(error));
      },
    );
  };

  return (
    <div className="folders">
      <div className="folders-head">
        <nav className="crumbs" aria-label="The folder that the file view shows">
          {crumbs.map((c, i) => (
            <span key={c.path} className="crumb-step">
              {i > 0 && (
                <span className="mu" aria-hidden="true">
                  /
                </span>
              )}
              <button type="button" className="crumb" aria-current={i === crumbs.length - 1 ? "location" : undefined} onClick={() => move(c.path)}>
                {c.name}
              </button>
            </span>
          ))}
        </nav>
        {naming === undefined && (
          <button type="button" className="b b2" disabled={!person} onClick={() => setNaming("")}>
            New folder
          </button>
        )}
        {at.workspace ? (
          <Link to={inWorkspace(at.workspace, "/")} className="b b2">
            Go to this workspace
          </Link>
        ) : (
          <button type="button" className="b b1" disabled={busy || !person} onClick={open}>
            {busy ? "Opening the folder" : "Open this folder as a workspace"}
          </button>
        )}
      </div>
      <p className="mu small">
        {openingOf(at)}
        {!person && !at.workspace ? " Nobody is named for this browser, so no folder is opened." : ""}
      </p>
      {naming !== undefined && (
        <form
          className="folder-new"
          onSubmit={(event) => {
            event.preventDefault();
            make();
          }}
        >
          <label htmlFor="folder-new-name">Name of the new folder in {at.path}</label>
          <input id="folder-new-name" className="f" type="text" value={naming} autoFocus autoComplete="off" spellCheck={false} onChange={(event) => setNaming(event.target.value)} />
          <button type="submit" className="b b1" disabled={making || naming.trim() === ""}>
            {making ? "Making the folder" : "Make the folder"}
          </button>
          <button type="button" className="b b2" disabled={making} onClick={() => setNaming(undefined)}>
            Cancel
          </button>
        </form>
      )}
      {problem && (
        <p className="problem" role="alert">
          {problem}
        </p>
      )}
      <ul className="folder-list" aria-label={`Folders in ${at.path}`}>
        {at.parent && (
          <li className="folder up">
            <button type="button" className="folder-name" onClick={() => move(at.parent)}>
              Up to {at.parent}
            </button>
          </li>
        )}
        {at.folders.map((f) => (
          <li className="folder" key={f.path}>
            <button type="button" className="folder-name" onClick={() => move(f.path)}>
              {f.name}
            </button>
            {folderMarks(f).map((m) => (
              <span key={m.text}>
                {" "}
                <Chip tone={m.tone}>{m.text}</Chip>
              </span>
            ))}
          </li>
        ))}
        {at.folders.length === 0 && <li className="folder mu">This folder holds no folder.</li>}
      </ul>
    </div>
  );
}
