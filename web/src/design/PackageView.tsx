import { useState } from "react";
import { removePackage } from "../api/client";
import type { Factory, OnePackage, PackagesChanged } from "../api/types";
import { usePackage } from "../api/useLive";
import { FactoryMap } from "../map/FactoryMap";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { count } from "../ui/format";
import { Outcome, problemsOf } from "./GatePanel";
import { bricksOf, detailOf, kindOf, marksOf, notesOf, removalOf, worstOf } from "./words";

interface PackageViewProps {
  name: string;
  factory: Factory;
  again: number;
  /** Hears that the packages changed. */
  onChanged: () => void;
}

/** One module on the map: its bricks marked and the others dimmed, and beside it what it is and what it did in the runs. */
export function PackageView({ name, factory, again, onChanged }: PackageViewProps) {
  // A module that was removed is gone from the web API: the view keeps what
  // happened and does not ask for the module again.
  const [removed, setRemoved] = useState<{ done: PackagesChanged; at: number } | undefined>();
  const module = usePackage(name, removed ? removed.at : again);
  const requiring = module.state === "ready" ? module.value.required_by : [];

  return (
    <>
      <main className="stage stg">
        <div className="col head">
          <div className="eyebrow">
            <Link to="/design">‹ Design</Link> · module
          </div>
          <h1 className="title">Where {name} sits</h1>
          <div className="chips">
            {removed ? (
              <Chip tone="bad">Removed</Chip>
            ) : (
              module.state === "ready" && (
                <>
                  <Chip tone="ok">Loaded</Chip> <Chip tone="rest">On {count(module.value.steps.length, "block")}</Chip>{" "}
                  {requiring.map((r) => (
                    <Chip key={r} tone="wait">
                      {r} requires it
                    </Chip>
                  ))}
                </>
              )
            )}
          </div>
        </div>
        <div className="map-area">
          {factory.valid ? (
            <FactoryMap steps={factory.steps} marks={marksOf(factory.steps)} notes={notesOf(factory.steps)} bricks={bricksOf(factory.steps, name)} />
          ) : (
            <div className="col pn notice notice-bad" role="alert">
              <h2>The factory is not valid, so the map cannot be drawn</h2>
              <ul>
                {factory.errors.map((e) => (
                  <li key={e}>{e}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
        <div className="col now">
          <span>
            <strong>Marked</strong>
            {"  "}The bricks of this module. The others are dimmed.
          </span>
          <Link to="/design" className="b b2">
            Back to all modules
          </Link>
        </div>
      </main>
      <aside className="side" aria-label={`The module ${name}`}>
        <div>
          <div className="eyebrow">Module</div>
          <h2>{name}</h2>
        </div>
        {removed ? (
          <div className="put">
            <Outcome done={removed.done} what={`${name} is removed from the factory.`} />
          </div>
        ) : (
          <>
            {module.state === "loading" && <p className="lead">Loading the module.</p>}
            {module.state === "missing" && (
              <p className="problem" role="alert">
                No package {name} is installed. <Link to="/design">Go to all modules.</Link>
              </p>
            )}
            {module.state === "failed" && (
              <p className="problem" role="alert">
                {module.message}
              </p>
            )}
            {module.state === "ready" && (
              <Panel
                module={module.value}
                onRemoved={(done) => {
                  setRemoved({ done, at: again });
                  onChanged();
                }}
              />
            )}
          </>
        )}
      </aside>
    </>
  );
}

function Panel({ module, onRemoved }: { module: OnePackage; onRemoved: (done: PackagesChanged) => void }) {
  const [asked, setAsked] = useState(false);
  const [pending, setPending] = useState(false);
  const [problems, setProblems] = useState<string[]>([]);
  const worst = worstOf(module.checks);
  const breaks = removalOf(module);

  const remove = () => {
    setPending(true);
    setProblems([]);
    removePackage(module.name).then(onRemoved, (error: unknown) => {
      setPending(false);
      setProblems(problemsOf(error));
    });
  };

  return (
    <>
      {module.description && <p className="what">{module.description}</p>}
      <div>
        <div className="h3">{module.contract ? `Its ${count(module.components.length, "brick")}` : "No contract"}</div>
        {!module.contract && (
          <p className="lead" style={{ marginTop: 8 }}>
            This module ships no contract, so it adds nothing to a block.
          </p>
        )}
        <div className="rows">
          {module.components.map((c) => (
            <div className="rw" key={c.id} title={c.description}>
              <span>{c.id}</span> <span className="mu">{kindOf(c)}</span> <span>{c.steps.map((s) => s.step).join(", ") || "no block"}</span>
            </div>
          ))}
        </div>
      </div>
      <section className="put" aria-label="In the runs">
        {module.runs === 0 || module.checks.length === 0 ? (
          <p className="mu">
            <strong>In the runs</strong>
            {"  "}
            {module.runs === 0 ? "No run was recorded, so the runs have no numbers for this module yet." : `No check of this module gave a verdict in ${count(module.runs, "run")}.`}
          </p>
        ) : worst ? (
          <>
            <div className="rw" style={{ border: 0, padding: 0 }}>
              <span>In the runs</span>{" "}
              <span className="problem" style={{ fontWeight: 700 }}>
                {worst.check} failed {worst.failed} of {worst.ran}
              </span>
            </div>
            <div className="spent-bar">
              <div className="full" style={{ width: `${Math.round((worst.failed / worst.ran) * 100)}%` }} />
            </div>
            {detailOf(module, worst) && <p className="mu">{detailOf(module, worst)}</p>}
          </>
        ) : (
          <p className="mu">
            <strong>In the runs</strong>
            {"  "}None of its checks failed in {count(module.runs, "run")}.
          </p>
        )}
      </section>
      <p className="small mu">
        Installed in <span className="mono">{module.dir}</span>.{module.requires.length > 0 && ` It requires ${module.requires.join(", ")}.`}
      </p>
      <div className="act">
        {problems.length > 0 && (
          <ul className="problem" role="alert">
            {problems.map((p) => (
              <li key={p}>{p}</li>
            ))}
          </ul>
        )}
        {asked ? (
          <>
            <p className="say">{breaks || `Remove ${module.name} from the factory?`} The package manager removes it, and the change is committed.</p>
            <div className="pair">
              <button type="button" className="b b-bad main" disabled={pending} onClick={remove}>
                {pending ? "Removing" : `Yes, remove ${module.name}`}
              </button>
              <button type="button" className="b b2" disabled={pending} onClick={() => setAsked(false)}>
                Keep it
              </button>
            </div>
          </>
        ) : (
          <>
            <div className="pair">
              <button type="button" className="b b-bad" onClick={() => setAsked(true)}>
                Remove it
              </button>
            </div>
            {breaks && <p className="mu">{breaks}</p>}
          </>
        )}
      </div>
    </>
  );
}
