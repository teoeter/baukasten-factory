import { useState, type FormEvent } from "react";
import { addPackages, connectMarketplace } from "../api/client";
import type { Factory, InstalledPackage, Market, Offer, Packages, PackagesChanged } from "../api/types";
import { keyOf, walk } from "../api/types";
import { useMarkets } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { Sheet } from "../ui/Sheet";
import { count, listOf } from "../ui/format";
import { Outcome, problemsOf } from "./GatePanel";
import { countsOf, marketOf, sitsOn } from "./words";

interface MarketplaceProps {
  factory: Factory;
  packages: Packages;
  /** Hears that the packages changed. */
  onChanged: () => void;
  onClose: () => void;
}

type Filter = "all" | "out" | "in";

/** A package of a marketplace, with the marketplace that offers it. */
interface Listed extends Offer {
  marketplace: string;
}

/**
 * The marketplace: the marketplaces that the package manager knows, their
 * packages, and adding the ones a person selects to the factory. A package
 * shows its bricks and its blocks only when it is in the factory: a
 * marketplace does not give the contract of a package.
 */
export function Marketplace({ factory, packages, onChanged, onClose }: MarketplaceProps) {
  const [again, setAgain] = useState(0);
  const markets = useMarkets(again);
  const [shown, setShown] = useState("");
  const [find, setFind] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const [picked, setPicked] = useState<Listed[]>([]);
  const [pending, setPending] = useState(false);
  const [problems, setProblems] = useState<string[]>([]);
  const [done, setDone] = useState<{ change: PackagesChanged; names: string[] } | undefined>();

  const all = markets.state === "ready" ? markets.value : [];
  const listed: Listed[] = all.filter((m) => shown === "" || m.name === shown).flatMap((m) => m.packages.map((p) => ({ ...p, marketplace: m.name })));
  const matching = listed.filter((p) => `${p.name} ${p.description}`.toLowerCase().includes(find.trim().toLowerCase()));
  const cards = matching.filter((p) => filter === "all" || (filter === "in") === p.installed);
  const isPicked = (p: Listed) => picked.some((q) => q.name === p.name && q.marketplace === p.marketplace);
  const toggle = (p: Listed) => setPicked(isPicked(p) ? picked.filter((q) => !(q.name === p.name && q.marketplace === p.marketplace)) : [...picked, p]);

  const add = () => {
    setPending(true);
    setProblems([]);
    setDone(undefined);
    const names = picked.map((p) => p.name);
    addPackages(picked.map((p) => ({ name: p.name, marketplace: p.marketplace }))).then(
      (change) => {
        setPending(false);
        setDone({ change, names });
        setPicked([]);
        setAgain((n) => n + 1);
        onChanged();
      },
      (error: unknown) => {
        setPending(false);
        setProblems(problemsOf(error));
      },
    );
  };

  return (
    <Sheet label="Add packages to the factory" eyebrow="Design · marketplace" title="Add packages to the factory" size="wide" fill onClose={onClose}>
      <div className="market">
        <div className="market-side">
          <div className="h3">Marketplaces</div>
          {markets.state === "loading" && <p className="lead">Asking the package manager.</p>}
          {(markets.state === "failed" || markets.state === "missing") && (
            <p className="problem" role="alert">
              {markets.message}
            </p>
          )}
          {markets.state === "ready" && (
            <>
              <button type="button" className={`ch${shown === "" ? " cho" : ""}`} aria-pressed={shown === ""} onClick={() => setShown("")}>
                <strong>All marketplaces</strong>{" "}
                <span className="mu">
                  {all.length} connected · {count(all.reduce((n, m) => n + m.packages.length, 0), "package")}
                </span>
              </button>
              {all.map((m) => (
                <button key={m.name} type="button" className={`ch${shown === m.name ? " cho" : ""}`} aria-pressed={shown === m.name} onClick={() => setShown(m.name)}>
                  <strong title={m.source}>{marketOf(m)}</strong>{" "}
                  <span className="mu">{m.problem || `${count(m.packages.length, "package")} · ${m.packages.filter((p) => p.installed).length} in the factory`}</span>
                </button>
              ))}
            </>
          )}
          <Connect onConnected={() => setAgain((n) => n + 1)} />
        </div>
        <div className="market-main">
          <div className="market-tools">
            <input className="f" aria-label="Find a package" placeholder="Find a package: release, review, security" value={find} onChange={(event) => setFind(event.target.value)} />
            {(
              [
                ["all", "All", matching.length],
                ["out", "Not in the factory", matching.filter((p) => !p.installed).length],
                ["in", "In the factory", matching.filter((p) => p.installed).length],
              ] as const
            ).map(([key, label, n]) => (
              <button key={key} type="button" className={`sg${filter === key ? " sgo" : ""}`} aria-pressed={filter === key} onClick={() => setFilter(key)}>
                {label} {n}
              </button>
            ))}
          </div>
          {markets.state === "ready" && all.length === 0 && <p className="lead">No marketplace is connected. Add one by its address.</p>}
          {markets.state === "ready" && all.length > 0 && cards.length === 0 && <p className="lead">No package matches.</p>}
          <div className="cards">
            {cards.map((p) => {
              const installed = packages.packages.find((i) => i.name === p.name);
              return p.installed ? (
                <InFactory key={`${p.marketplace}/${p.name}`} offer={p} installed={installed} factory={factory} />
              ) : (
                <label key={`${p.marketplace}/${p.name}`} className={`card${isPicked(p) ? " cho" : ""}`}>
                  <span className="card-top">
                    <input type="checkbox" checked={isPicked(p)} onChange={() => toggle(p)} aria-label={`Select ${p.name}`} />
                    <strong>{p.name}</strong>
                    <span className="mu">{p.version}</span>
                  </span>
                  <p>{p.description}</p>
                  <p className="sits">Its bricks and its blocks show when it is in the factory.</p>
                </label>
              );
            })}
          </div>
        </div>
      </div>
      <div className="sheet-foot">
        <div>
          {problems.length > 0 && (
            <ul className="problem" role="alert" style={{ margin: 0, paddingLeft: 18 }}>
              {problems.map((p) => (
                <li key={p}>{p}</li>
              ))}
            </ul>
          )}
          {done && <Outcome done={done.change} what={`${listOf(done.names)} ${done.names.length === 1 ? "is" : "are"} in the factory.`} />}
          {!done && problems.length === 0 && (
            <>
              <strong>{picked.length === 0 ? "No package selected" : `${count(picked.length, "package")} selected: ${picked.map((p) => p.name).join(", ")}`}</strong>
              <div className="mu">Their bricks go on the blocks that their contracts name. Each package brings its own contract, so nothing else changes.</div>
            </>
          )}
        </div>
        <Link to="/design" className="b b2">
          Back to the map
        </Link>
        <button type="button" className="b b1" disabled={pending || picked.length === 0} onClick={add}>
          {pending ? "Adding" : picked.length === 0 ? "Add to the factory" : `Add ${picked.length} to the factory`}
        </button>
      </div>
    </Sheet>
  );
}

/** A package that is in the factory: what it adds, and the blocks it sits on. */
function InFactory({ offer, installed, factory }: { offer: Listed; installed: InstalledPackage | undefined; factory: Factory }) {
  const on = new Set((installed?.steps ?? []).map(keyOf));
  return (
    <div className="card in">
      <span className="card-top">
        <strong>
          <Link to={`/design/packages/${encodeURIComponent(offer.name)}`}>{offer.name}</Link>
        </strong>
        <Chip tone="ok">Loaded</Chip>
      </span>
      <p>{installed?.description || offer.description}</p>
      {installed && installed.components.length > 0 && <p className="adds">{countsOf(installed.components)}</p>}
      {installed && factory.valid && (
        <>
          <div className="bricks" aria-hidden="true">
            {walk(factory.steps).map((s) => (
              <span key={keyOf(s)} className={on.has(keyOf(s)) ? "on" : undefined} />
            ))}
          </div>
          <p className="sits">{sitsOn(installed.steps)}</p>
        </>
      )}
    </div>
  );
}

/** Connects a marketplace by its address. */
function Connect({ onConnected }: { onConnected: (all: Market[] | undefined) => void }) {
  const [address, setAddress] = useState("");
  const [pending, setPending] = useState(false);
  const [problems, setProblems] = useState<string[]>([]);
  const [said, setSaid] = useState("");

  const connect = (event: FormEvent) => {
    event.preventDefault();
    setPending(true);
    setProblems([]);
    setSaid("");
    connectMarketplace(address.trim()).then(
      (all) => {
        setPending(false);
        setSaid(`Connected. The package manager knows ${count(all.length, "marketplace")}.`);
        setAddress("");
        onConnected(undefined);
      },
      (error: unknown) => {
        setPending(false);
        setProblems(problemsOf(error));
      },
    );
  };

  return (
    <form className="put" aria-label="Add a marketplace" onSubmit={connect} noValidate>
      <div className="h3">Add a marketplace</div>
      <input className="f" aria-label="The address of a marketplace" placeholder="https://github.com/your-team/factory-packages" value={address} onChange={(event) => setAddress(event.target.value)} />
      <p className="mu">owner/repo, host/owner/repo, or an HTTPS git address. The same as apm marketplace add. The package manager keeps it for every workspace of this machine.</p>
      {problems.length > 0 && (
        <ul className="problem" role="alert">
          {problems.map((p) => (
            <li key={p}>{p}</li>
          ))}
        </ul>
      )}
      {said && (
        <p className="said" role="status">
          {said}
        </p>
      )}
      <button type="submit" className="b b2" disabled={pending || address.trim() === ""}>
        {pending ? "Adding" : "Add the marketplace"}
      </button>
    </form>
  );
}
