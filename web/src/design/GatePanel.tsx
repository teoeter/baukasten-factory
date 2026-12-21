import { useEffect, useState } from "react";
import { ApiError, addPackages, packSkill } from "../api/client";
import type { FactoryStep, Packed, PackagesChanged } from "../api/types";
import { keyOf } from "../api/types";
import { commitOf, rowsOf } from "./words";

/** The brick that a person chose to put on a block: a skill of the workspace, or a package of a marketplace. */
export type Choice = { kind: "skill"; name: string } | { kind: "offer"; name: string; marketplace: string };

interface GatePanelProps {
  step: FactoryStep;
  /** Every step, in the order of the map: the arrows go to the one before and the one after. */
  steps: FactoryStep[];
  choice: Choice | undefined;
  onSelect: (key: string) => void;
  /** Hears that the packages changed. */
  onChanged: () => void;
}

/** What went wrong with a request, as sentences for a person. */
export function problemsOf(error: unknown): string[] {
  if (error instanceof ApiError) {
    return error.errors.length > 0 ? error.errors : [error.message];
  }
  return [`The web API did not answer: ${error instanceof Error ? error.message : String(error)}`];
}

/** The panel beside the map: the gate of one block, what is on it now, and the brick to put on it. */
export function GatePanel({ step, steps, choice, onSelect, onChanged }: GatePanelProps) {
  const at = steps.findIndex((s) => keyOf(s) === keyOf(step));
  const rows = rowsOf(step);
  return (
    <aside className="side" aria-label={`The gate of ${step.step}`}>
      <div className="side-head">
        <div>
          <div className="eyebrow">Gate of</div>
          <h2>{step.step}</h2>
        </div>
        <div className="side-nav">
          <button type="button" className="round" aria-label="The block before" disabled={at <= 0} onClick={() => onSelect(keyOf(steps[at - 1]))}>
            ‹
          </button>
          <button type="button" className="round" aria-label="The next block" disabled={at < 0 || at >= steps.length - 1} onClick={() => onSelect(keyOf(steps[at + 1]))}>
            ›
          </button>
        </div>
      </div>
      {step.description && <p className="what">{step.description}</p>}
      <div>
        <div className="h3">On this block now</div>
        {rows.length === 0 ? (
          <p className="lead" style={{ marginTop: 8 }}>
            No package extends this block. {step.runs_loop ? "It runs a loop, and its gate follows the gates of that loop." : "A skill gives it its first agent."}
          </p>
        ) : (
          <div className="rows">
            {rows.map((r) => (
              <div className="rw" key={`${r.module}/${r.id}`}>
                <span>{r.id}</span> <span className="mu">{r.type}</span> <span>{r.module}</span>
              </div>
            ))}
          </div>
        )}
      </div>
      {choice?.kind === "skill" && <PackCard step={step} skill={choice.name} onChanged={onChanged} />}
      {choice?.kind === "offer" && <OfferCard name={choice.name} marketplace={choice.marketplace} onChanged={onChanged} />}
      {!choice && <p className="lead mu">Choose a brick below the map to put it on this block.</p>}
    </aside>
  );
}

/** What a change of the packages says when it is done. */
export function Outcome({ done, what }: { done: PackagesChanged; what: string }) {
  return (
    <>
      {done.valid ? (
        <p className="said" role="status">
          {what} The factory and its contracts are valid. {commitOf(done)}
        </p>
      ) : (
        <div role="alert">
          <p className="problem">
            {what} The factory is not valid now, so no run starts. {commitOf(done)}
          </p>
          <ul className="problem">
            {done.errors.map((e) => (
              <li key={e}>{e}</li>
            ))}
          </ul>
        </div>
      )}
      {done.warnings.length > 0 && (
        <ul className="problem" aria-label="What the package manager warned of">
          {done.warnings.map((w) => (
            <li key={w}>The package manager warned: {w}</li>
          ))}
        </ul>
      )}
    </>
  );
}

/** Packs a skill of the workspace onto the block, after the person saw the entry of the contract. */
function PackCard({ step, skill, onChanged }: { step: FactoryStep; skill: string; onChanged: () => void }) {
  const [preview, setPreview] = useState<Packed | undefined>();
  const [problems, setProblems] = useState<string[]>([]);
  const [pending, setPending] = useState(false);
  const [done, setDone] = useState<Packed | undefined>();

  useEffect(() => {
    let alive = true;
    packSkill(step, skill, true).then(
      (seen) => alive && setPreview(seen),
      (error: unknown) => alive && setProblems(problemsOf(error)),
    );
    return () => {
      alive = false;
    };
    // The panel is made again for another block or another skill.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const pack = () => {
    setPending(true);
    setProblems([]);
    packSkill(step, skill, false).then(
      (packed) => {
        setPending(false);
        setDone(packed);
      },
      (error: unknown) => {
        setPending(false);
        setProblems(problemsOf(error));
      },
    );
  };

  return (
    <section className="put" aria-label={`Put ${skill} on this block`}>
      <div className="h3">Put {skill} on this block</div>
      <div className="pair">
        <button type="button" className="sg sgo" aria-pressed="true">
          The agent loads it
        </button>
        <button type="button" className="sg" disabled title="Not offered: a judge needs a sample that must pass and one that must fail, and packing writes none. Write a judge with its rubric and its samples in a package.">
          A judge scores with it
        </button>
      </div>
      <p className="mu">
        The agent of {step.step} loads the skill before it works. It adds no check to the gate. A judge is not packed: it needs a sample that must pass and one that must fail.
      </p>
      {(done ?? preview) && <pre aria-label="The entry of the contract">{(done ?? preview)?.entry}</pre>}
      {problems.length > 0 && (
        <ul className="problem" role="alert">
          {problems.map((p) => (
            <li key={p}>{p}</li>
          ))}
        </ul>
      )}
      {done ? (
        <>
          <Outcome done={done} what={`Packed into ${done.folder}/ and on ${step.step}.`} />
          <button type="button" className="b b2" onClick={onChanged}>
            Show it on the map
          </button>
        </>
      ) : (
        <button type="button" className="b b1" disabled={pending || !preview} onClick={pack}>
          {pending ? "Packing" : "Pack it and add it"}
        </button>
      )}
    </section>
  );
}

/** A package of a marketplace brings its own contract: it is added as a package, not packed. */
function OfferCard({ name, marketplace, onChanged }: { name: string; marketplace: string; onChanged: () => void }) {
  const [problems, setProblems] = useState<string[]>([]);
  const [pending, setPending] = useState(false);
  const [done, setDone] = useState<PackagesChanged | undefined>();

  const add = () => {
    setPending(true);
    setProblems([]);
    addPackages([{ name, marketplace }]).then(
      (changed) => {
        setPending(false);
        setDone(changed);
      },
      (error: unknown) => {
        setPending(false);
        setProblems(problemsOf(error));
      },
    );
  };

  return (
    <section className="put" aria-label={`Add ${name} to the factory`}>
      <div className="h3">{name} is a package</div>
      <p className="mu">It brings its own contract, which says which blocks its bricks go on. So it is added to the factory as it is, and not packed onto this block. Its blocks show when it is in the factory.</p>
      {problems.length > 0 && (
        <ul className="problem" role="alert">
          {problems.map((p) => (
            <li key={p}>{p}</li>
          ))}
        </ul>
      )}
      {done ? (
        <>
          <Outcome done={done} what={`${name} is in the factory.`} />
          <button type="button" className="b b2" onClick={onChanged}>
            Show it on the map
          </button>
        </>
      ) : (
        <button type="button" className="b b1" disabled={pending} onClick={add}>
          {pending ? "Adding" : `Add ${name} to the factory`}
        </button>
      )}
    </section>
  );
}
