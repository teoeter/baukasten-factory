import type { DecisionLog } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { Sheet } from "../ui/Sheet";
import { count, decisionOf, followedOf, shortDigest, sumOf, when } from "./words";

interface RecordSheetProps {
  log: DecisionLog;
  now: Date;
  onClose: () => void;
}

/**
 * The record of decisions: every approval and rejection with its person, its
 * time, its run and gate, the digest of its files, and what followed.
 */
export function RecordSheet({ log, now, onClose }: RecordSheetProps) {
  return (
    <Sheet label="The record of decisions" eyebrow="Inbox · record" title="Every decision, and what it was for" size="mid" onClose={onClose}>
      <p className="lead" style={{ maxWidth: 820 }}>
        Each decision is kept with the name of the person, the time, and a digest of the files it covers. The records are in .factory/approvals, a protected path: no agent can write there.
      </p>
      {log.decisions.length === 0 ? (
        <p className="lead" role="status">
          No decision was recorded in this workspace.
        </p>
      ) : (
        <div className="bx">
          <table className="t">
            <thead>
              <tr>
                <th scope="col">When</th>
                <th scope="col">Who</th>
                <th scope="col">Decision</th>
                <th scope="col">Run and gate</th>
                <th scope="col">Files and digest</th>
                <th scope="col">Reason, and what followed</th>
              </tr>
            </thead>
            <tbody>
              {log.decisions.map((d) => {
                const said = decisionOf(d);
                return (
                  <tr key={`${d.at} ${d.run} ${d.check}`}>
                    <td className="nowrap">{when(d.at, now)}</td>
                    <td>{d.by}</td>
                    <td>
                      <Chip tone={said.tone}>{said.text}</Chip>
                    </td>
                    <td>
                      {d.run ? <Link to={`/runs/${d.run}`}>{d.title || d.run}</Link> : "No run"}
                      <div className="mu">
                        {d.step} · {d.check}
                      </div>
                    </td>
                    <td className="nowrap">
                      {count(d.files, "file")}
                      <div className="mu">{shortDigest(d.digest)}</div>
                    </td>
                    <td>{followedOf(d)}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
      <div className="record-foot">
        <span className="mu">{log.decisions.length > 0 ? sumOf(log) : "A decision shows here as soon as a person approves or rejects at a gate."}</span>
        <Link to="/inbox" className="b b2">
          Back to the inbox
        </Link>
      </div>
    </Sheet>
  );
}
