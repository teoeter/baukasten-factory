import type { Costs } from "../api/types";
import { Link } from "../ui/Link";
import { money } from "../ui/format";
import { againstOf, standOf, sumOf } from "./words";

interface AllRunsProps {
  costs: Costs;
  /** The id of the run that the map shows. */
  shown: string;
}

/**
 * What all runs of the workspace spent, and each run against its cost
 * limit. A run leads to its costs on the map, and a run that stopped at its
 * limit leads to its decision.
 */
export function AllRuns({ costs, shown }: AllRunsProps) {
  const sum = sumOf(costs);
  const atLimit = costs.runs.find((r) => r.wait === "budget");

  return (
    <>
      <div>
        <div className="eyebrow">All runs</div>
        <h2>{money(costs.cost_usd)} spent</h2>
      </div>
      {costs.runs.length === 0 ? (
        <p className="lead">No run was recorded in this workspace yet.</p>
      ) : (
        <p className="lead">
          {sum.text}
          {sum.waits && atLimit && (
            <>
              {" "}
              <Link to={`/inbox/${atLimit.id}`}>{sum.waits}</Link>.
            </>
          )}
        </p>
      )}
      <ul className="spent" aria-label="Each run against its cost limit">
        {costs.runs.map((run) => {
          const share = run.limit_usd > 0 ? Math.min(run.cost_usd / run.limit_usd, 1) : 0;
          return (
            <li key={run.id} aria-current={run.id === shown ? "true" : undefined}>
              <div className="spent-top">
                <Link to={`/costs/${run.id}`}>{run.title || run.id}</Link> <strong>{againstOf(run)}</strong>
              </div>{" "}
              <div className="spent-bar" aria-hidden="true">
                <div className={run.wait === "budget" ? "full" : undefined} style={{ width: `${Math.round(share * 100)}%` }} />
              </div>{" "}
              <div className="mu">
                {run.wait ? <Link to={`/inbox/${run.id}`}>{standOf(run)}</Link> : standOf(run)}
              </div>
            </li>
          );
        })}
      </ul>
    </>
  );
}
