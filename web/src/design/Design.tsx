import { useState } from "react";
import type { Factory, Market, Packages, Skill } from "../api/types";
import { keyOf, walk } from "../api/types";
import { useFactory, useMarkets, usePackages, useSkills, type Loaded } from "../api/useLive";
import { FactoryMap } from "../map/FactoryMap";
import { Chip } from "../ui/Chip";
import { Link, navigate } from "../ui/Link";
import { count } from "../ui/format";
import { GatePanel, type Choice } from "./GatePanel";
import { Marketplace } from "./Marketplace";
import { PackageView } from "./PackageView";
import { bricksOf, marketOf, marksOf, notesOf, shapeOf } from "./words";

interface DesignProps {
  /** The module that the address names. Without one the view shows all modules. */
  pkg?: string;
  sheet?: "marketplace";
}

/**
 * The design: the factory as a map with the modules on each block, the gate
 * of a block beside it, and below it the bricks that a person can put on a
 * block. One module on the map and the marketplace are parts of this view.
 */
export function Design({ pkg, sheet }: DesignProps) {
  // A change of the packages changes the factory: everything is asked again.
  const [again, setAgain] = useState(0);
  const factory = useFactory(again);
  const packages = usePackages(again);
  const changed = () => setAgain((n) => n + 1);

  if (factory.state === "loading" || packages.state === "loading") {
    return <Note title="Loading the design" text="The web UI asks the web API for the factory and its packages." />;
  }
  if (factory.state !== "ready") {
    return <Note bad title="The web API did not answer" text={`${factory.message} Start it with \`factory-api --workspace <folder>\`.`} />;
  }
  if (packages.state !== "ready") {
    return <Note bad title="The web API did not answer" text={packages.message} />;
  }
  return (
    <>
      {pkg !== undefined ? (
        <PackageView key={pkg} name={pkg} factory={factory.value} again={again} onChanged={changed} />
      ) : (
        <Blocks factory={factory.value} packages={packages.value} again={again} onChanged={changed} />
      )}
      {sheet === "marketplace" && <Marketplace factory={factory.value} packages={packages.value} onChanged={changed} onClose={() => navigate("/design")} />}
    </>
  );
}

interface BlocksProps {
  factory: Factory;
  packages: Packages;
  again: number;
  onChanged: () => void;
}

/** Every block with its modules, the gate of one block, and the bricks to put on it. */
function Blocks({ factory, packages, again, onChanged }: BlocksProps) {
  const skills = useSkills(again);
  const markets = useMarkets(again);
  const steps = walk(factory.steps);
  const [selected, setSelected] = useState(() => (factory.steps[0] ? keyOf(factory.steps[0]) : ""));
  const [choice, setChoice] = useState<Choice | undefined>();
  const step = steps.find((s) => keyOf(s) === selected);
  const contracts = packages.packages.filter((p) => p.contract).length;

  return (
    <>
      <main className="stage stg">
        <div className="col head">
          <div className="eyebrow">
            Design · {factory.name || "the factory"} is {factory.valid ? "valid" : "not valid"}
          </div>
          <h1 className="title">Steps are blocks. Modules are bricks.</h1>
          <div className="chips">
            <Chip tone={factory.valid ? "ok" : "bad"}>{factory.valid ? `Factory and ${count(contracts, "contract")} are valid` : "The factory is not valid"}</Chip>{" "}
            <Chip tone="rest">{count(packages.packages.length, "module")} loaded</Chip> {factory.valid && <Chip tone="rest">{shapeOf(factory)}</Chip>}
          </div>
        </div>
        <div className="map-area">
          {factory.valid ? (
            <FactoryMap
              steps={factory.steps}
              marks={marksOf(factory.steps)}
              notes={notesOf(factory.steps)}
              bricks={bricksOf(factory.steps)}
              onBrick={(name) => navigate(`/design/packages/${encodeURIComponent(name)}`)}
              selected={selected}
              onSelect={setSelected}
            />
          ) : (
            <NotValid factory={factory} packages={packages} />
          )}
        </div>
        {factory.valid && (
          <div className="col shelf">
            <Shelf skills={skills} markets={markets} choice={choice} onChoose={setChoice} />
            <div className="shelf-foot">
              <p className="mu">Choose a block on the map, then a brick here. The panel packs it and puts it on the block. More packages are in the marketplace.</p>
              <Link to="/design/marketplace" className="b b1">
                Browse the marketplace
              </Link>
            </div>
          </div>
        )}
      </main>
      {factory.valid && step && (
        <GatePanel
          key={`${selected} ${choice?.kind} ${choice?.name}`}
          step={step}
          steps={steps}
          choice={choice}
          onSelect={setSelected}
          onChanged={() => {
            setChoice(undefined);
            onChanged();
          }}
        />
      )}
    </>
  );
}

/** A factory that is not valid has no map: its errors, and its modules to repair it by. */
function NotValid({ factory, packages }: { factory: Factory; packages: Packages }) {
  const errors = factory.errors.length > 0 ? factory.errors : packages.errors;
  return (
    <div className="col pn notice notice-bad" role="alert">
      <h2>The factory is not valid, so no run starts</h2>
      <ul>
        {errors.map((e) => (
          <li key={e}>{e}</li>
        ))}
      </ul>
      {packages.packages.length === 0 && (
        <p>
          No package is installed. <Link to="/">The live view asks to set the workspace up</Link>, or <Link to="/design/marketplace">add packages of a marketplace</Link>.
        </p>
      )}
      {packages.packages.length > 0 && (
        <p>
          Its modules:{" "}
          {packages.packages.map((p, i) => (
            <span key={p.name}>
              {i > 0 && ", "}
              <Link to={`/design/packages/${encodeURIComponent(p.name)}`}>{p.name}</Link>
            </span>
          ))}
          . Open one to remove it, or <Link to="/design/marketplace">add the package that is missing</Link>.
        </p>
      )}
    </div>
  );
}

interface ShelfProps {
  skills: Loaded<{ folder: string; skills: Skill[] }>;
  markets: Loaded<Market[]>;
  choice: Choice | undefined;
  onChoose: (choice: Choice | undefined) => void;
}

/** The bricks that are not on a block yet: the skills of the workspace, and the packages of each marketplace. */
function Shelf({ skills, markets, choice, onChoose }: ShelfProps) {
  const pick = (next: Choice) => onChoose(choice?.kind === next.kind && choice.name === next.name ? undefined : next);
  const on = (kind: Choice["kind"], name: string) => choice?.kind === kind && choice.name === name;
  return (
    <>
      <div className="shelf-row">
        <strong>Your skills</strong>
        <div>
          {skills.state === "ready" &&
            skills.value.skills.map((s) => (
              <button key={s.name} type="button" className={`sg${on("skill", s.name) ? " sgo" : ""}`} aria-pressed={on("skill", s.name)} title={s.description} onClick={() => pick({ kind: "skill", name: s.name })}>
                {s.name}
              </button>
            ))}
          {skills.state === "ready" && skills.value.skills.length === 0 && <span className="mu">No skill that no package ships. A skill is a folder with a SKILL.md below {skills.value.folder}.</span>}
          {(skills.state === "failed" || skills.state === "missing") && <span className="problem">{skills.message}</span>}
        </div>
      </div>
      {markets.state === "ready" &&
        markets.value.map((m) => {
          const offers = m.packages.filter((p) => !p.installed);
          return (
            <div className="shelf-row" key={m.name}>
              <strong title={m.source}>From {marketOf(m)}</strong>
              <div>
                {offers.map((p) => (
                  <button
                    key={p.name}
                    type="button"
                    className={`sg${on("offer", p.name) ? " sgo" : ""}`}
                    aria-pressed={on("offer", p.name)}
                    title={p.description}
                    onClick={() => pick({ kind: "offer", name: p.name, marketplace: m.name })}
                  >
                    {p.name}
                  </button>
                ))}
                {m.problem && <span className="problem">{m.problem}</span>}
                {!m.problem && offers.length === 0 && <span className="mu">Every package of this marketplace is in the factory.</span>}
              </div>
            </div>
          );
        })}
      {(markets.state === "failed" || markets.state === "missing") && (
        <div className="shelf-row">
          <strong>Marketplaces</strong>
          <div>
            <span className="problem">{markets.message}</span>
          </div>
        </div>
      )}
    </>
  );
}

function Note({ title, text, bad }: { title: string; text: string; bad?: boolean }) {
  return (
    <main className="stage stg">
      <div className={`pn notice${bad ? " notice-bad" : ""}`} role={bad ? "alert" : "status"}>
        <h2>{title}</h2>
        <p>{text}</p>
      </div>
    </main>
  );
}
