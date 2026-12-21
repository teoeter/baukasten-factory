import { useState } from "react";
import { ApiError, setUpWorkspace } from "../api/client";
import { useSetup } from "../api/useLive";
import { Link } from "../ui/Link";
import { workspacesAt } from "../ui/place";
import { actionOf, leadOf, nobody, titleOf, working } from "./words";

interface SetUpProps {
  /** The errors of the factory, as the view got them. They show while the web API says nothing about the set up. */
  errors: string[];
  /** The name of the person. Nobody named sets up nothing. */
  person: string;
  /** Called when the factory is valid after a set up: the view asks for the factory again. */
  onDone: () => void;
}

/**
 * The question of a workspace whose factory is not valid (UC-0710). A
 * workspace without packages is asked whose packages it takes, and is set
 * up with them. Packages that are named and not installed are installed.
 * A factory that is installed and not valid lists its errors.
 */
export function SetUp({ errors, person, onDone }: SetUpProps) {
  const [again, setAgain] = useState(0);
  const setup = useSetup(again);
  // The served workspace whose packages are taken. Empty means the first.
  const [chosen, setChosen] = useState("");
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");

  if (setup.state === "loading") {
    return (
      <div className="pn notice" role="status">
        <h2>Loading the workspace</h2>
        <p>The web UI asks the web API what the workspace has.</p>
      </div>
    );
  }
  if (setup.state !== "ready") {
    // A web API that says nothing about the set up still gave the errors of the factory.
    return <Errors title="The factory of this workspace is not valid" text="Repair what is listed here. `factory validate` checks the same." errors={errors} />;
  }

  const has = setup.value;
  if (has.state === "not_valid") {
    return (
      <Errors title={titleOf(has)} text={leadOf(has)} errors={has.errors.length > 0 ? has.errors : errors}>
        <p>
          <Link to="/design">Open the design view</Link> to remove a package or to add the one that is missing.
        </p>
      </Errors>
    );
  }
  if (has.state === "ready") {
    return (
      <div className="pn notice setup" role="status">
        <h2>{titleOf(has)}</h2>
        <p>{leadOf(has)}</p>
        <div className="setup-acts">
          <button type="button" className="b b1" onClick={onDone}>
            Show the factory
          </button>
        </div>
      </div>
    );
  }

  const like = has.state === "empty" ? (has.like.find((s) => s.workspace === chosen) ?? has.like[0]) : undefined;
  const action = actionOf(has, busy);
  const start = () => {
    setBusy(true);
    setProblem("");
    setUpWorkspace(like?.workspace).then(
      (done) => {
        setBusy(false);
        if (done.valid) {
          onDone();
        } else {
          // The state is asked again: it lists the errors now.
          setAgain((n) => n + 1);
        }
      },
      (error: unknown) => {
        setBusy(false);
        setProblem(error instanceof ApiError ? error.message : `The web API did not answer: ${error instanceof Error ? error.message : String(error)}`);
        setAgain((n) => n + 1);
      },
    );
  };

  return (
    <section className="pn notice setup" aria-labelledby="setup-title">
      <h2 id="setup-title">{titleOf(has)}</h2>
      <p>{leadOf(has)}</p>
      {has.state === "empty" && has.like.length > 0 && (
        <fieldset className="setup-like" disabled={busy}>
          <legend>Take the packages of</legend>
          {has.like.map((s) => (
            <label className="setup-source" key={s.workspace}>
              <input type="radio" name="setup-like" checked={s.workspace === like?.workspace} onChange={() => setChosen(s.workspace)} />
              <span>
                <strong>{s.name}</strong> <span className="mu">{s.path}</span>
                <span className="setup-packages">{s.packages.join(", ")}</span>
              </span>
            </label>
          ))}
        </fieldset>
      )}
      {has.state === "empty" && has.like.length === 0 && (
        <p>
          <Link to={workspacesAt}>Open a workspace that has a factory</Link>, then set this one up with its packages. Or <Link to="/design/marketplace">add packages of a marketplace</Link> one by one. At a terminal, the guide "Start a new factory" lists the steps.
        </p>
      )}
      {action && (
        <div className="setup-acts">
          <button type="button" className="b b1" disabled={busy || !person} onClick={start}>
            {action}
          </button>
        </div>
      )}
      {busy && (
        <p className="mu" role="status">
          {working}
        </p>
      )}
      {action && !person && <p className="mu small">{nobody}</p>}
      {problem && (
        <p className="problem" role="alert">
          {problem}
        </p>
      )}
    </section>
  );
}

/** The notice of a factory that is not valid, with every error. */
function Errors({ title, text, errors, children }: { title: string; text: string; errors: string[]; children?: React.ReactNode }) {
  return (
    <div className="pn notice notice-bad" role="alert">
      <h2>{title}</h2>
      <p>{text}</p>
      {errors.length > 0 && (
        <ul>
          {errors.map((line) => (
            <li key={line}>{line}</li>
          ))}
        </ul>
      )}
      {children}
    </div>
  );
}
