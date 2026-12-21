import type { Approvals, ApprovalFile, Wait } from "../api/types";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { clock, money } from "../ui/format";
import type { Deciding } from "./useDecide";
import { baseOf, count, countWord, kindOf, questionOf, score as two, shortDigest, tallyOf, waited } from "./words";

interface ApprovalPanelProps {
  wait: Wait;
  /** Undefined while the web API is asked for the files. */
  approvals: Approvals | undefined;
  /** The steps of the decision, kept by the view so that the sheet of the files shares them. */
  deciding: Deciding;
  /** The name of the person of this browser. Empty when nobody is named. */
  person: string;
  now: Date;
  /** The addresses of the decision before and of the next one. Empty when this is the only one. */
  before: string;
  next: string;
}

/** Every file of an approval, once. */
export function filesOf(approvals: Approvals | undefined): ApprovalFile[] {
  const seen = new Set<string>();
  const out: ApprovalFile[] = [];
  for (const check of approvals?.checks ?? []) {
    for (const file of check.files) {
      if (!seen.has(file.path)) {
        seen.add(file.path);
        out.push(file);
      }
    }
  }
  return out;
}

/**
 * The panel of an approval: the question, what the approval covers, and the
 * two answers. When a person approved before and a file changed since, it
 * shows the files that changed and both digests.
 */
export function ApprovalPanel({ wait, approvals, deciding, person, now, before, next }: ApprovalPanelProps) {
  const files = filesOf(approvals);
  const decided = approvals?.checks.find((c) => c.decided && !c.decided.holds)?.decided ?? undefined;
  const again = decided !== undefined;
  // The person who decides now is the one who approved before.
  const mine = again && person !== "" && decided.by === person;
  const changed = files.filter((f) => f.changed_since);
  const kind = kindOf(wait);
  const to = `/inbox/${wait.id}/files`;
  const as = person ? ` as ${person}` : "";
  const noAgent = approvals ? !approvals.agent : !wait.agent;

  return (
    <aside className="side" aria-label="The decision">
      <div className="side-top">
        <Chip tone={kind.tone}>
          {kind.text} · {again ? "asks again" : `waits ${waited(wait.since, now)}`}
        </Chip>
        {before && (
          <Link to={before} className="round" label="The decision before">
            ‹
          </Link>
        )}
        {next && (
          <Link to={next} className="round" label="The next decision">
            ›
          </Link>
        )}
      </div>
      <h2 className="ask">
        {again ? `${countWord(changed.length, "file")} changed after ${mine ? "you" : decided.by} approved. Approve again?` : questionOf({ ...wait, asks_again: false })}
      </h2>
      {again ? (
        <p className="lead">
          {mine ? "Your approval" : "The approval"} of {clock(decided.at)} was for the {count(files.length, "file")} as they were then. It does not count for the new content.
        </p>
      ) : (
        approvals?.checks.map((c) => c.description).filter(Boolean)[0] && <p className="lead">{approvals.checks.map((c) => c.description).filter(Boolean)[0]}</p>
      )}

      {again && changed.length > 0 && (
        <div className="changed">
          {changed.map((f) => (
            <Link key={f.path} to={`${to}?path=${encodeURIComponent(f.path)}`}>
              <span>
                <span className="mono">{baseOf(f.path)}</span> <span className="mu small">{f.changed_at ? `Changed at ${clock(f.changed_at)}` : "Changed"}</span>
              </span>{" "}
              <span className="plus-minus">
                <span className="plus">+{f.added}</span> {f.removed > 0 && <span className="minus">−{f.removed}</span>}
              </span>
            </Link>
          ))}
        </div>
      )}

      {approvals && (
        <div>
          {again ? (
            <>
              <div className="rw">
                <span className="mu">Unchanged</span>{" "}
                <strong>{count(files.length - changed.length, "file")}</strong>
              </div>
              <div className="rw">
                <span className="mu">{mine ? "Digest you approved" : "Digest that was approved"}</span>{" "}
                <strong>{shortDigest(decided.digest)}</strong>
              </div>
              <div className="rw">
                <span className="mu">Digest now</span>{" "}
                <strong>{shortDigest(approvals.checks[0]?.digest ?? "")}</strong>
              </div>
            </>
          ) : (
            <div className="rw">
              <span className="mu">You approve</span>{" "}
              <strong>{count(files.length, "file")}, as they are now</strong>
            </div>
          )}
          <div className="rw">
            <span className="mu">Checks before you</span>{" "}
            <strong style={approvals.before.passed === approvals.before.total ? { color: "var(--oktx)" } : undefined}>
              {tallyOf(approvals.before)}
              {again ? " again" : ""}
            </strong>
          </div>
          {!again && approvals.scores.length > 0 && (
            <div className="rw">
              <span className="mu">Scores of the judges</span>{" "}
              <strong>{approvals.scores.map(two).join(" · ")}</strong>
            </div>
          )}
          {!again && (
            <div className="rw">
              <span className="mu">Cost</span>{" "}
              <strong>
                {money(approvals.cost_usd)} in {count(approvals.sessions, "session")}
              </strong>
            </div>
          )}
        </div>
      )}
      {!again && approvals && (
        <p className="mu small">
          {count(files.filter((f) => f.state === "new").length, "new file")} and {count(files.filter((f) => f.state === "changed").length, "changed file")}. <Link to={to}>Read the files and the diff</Link>
        </p>
      )}

      <div className="act">
        {deciding.stage === "open" && (
          <>
            {deciding.problem && (
              <p className="problem" role="alert">
                {deciding.problem}
              </p>
            )}
            <div className="pair">
              <button type="button" className="b b-bad" onClick={deciding.askReject} disabled={!approvals}>
                Reject
              </button>
              <button type="button" className="b b1 main" onClick={deciding.askApprove} disabled={!approvals}>
                Approve{again ? " again" : ""}
                {as}
              </button>
            </div>
            <p className="mu">{person ? "Only a signed-in person can answer." : "Nobody is named for this browser, so the web API will not record an answer. Set user.name in git for this workspace."}</p>
          </>
        )}
        {deciding.stage === "confirm" && (
          <div role="alertdialog" aria-label="Confirm the approval" className="act" style={{ paddingTop: 0 }}>
            <div className="say">
              <strong>
                Approve {count(files.length, "file")}
                {as}?
              </strong>{" "}
              The approval holds for the files as they are now. If one changes, the gate asks again.
            </div>
            <div className="pair">
              <button type="button" className="b b2" onClick={deciding.cancel} disabled={deciding.pending}>
                No
              </button>
              <button type="button" className="b b-ok main" onClick={deciding.approve} disabled={deciding.pending}>
                Yes, approve
              </button>
            </div>
          </div>
        )}
        {deciding.stage === "reject" && (
          <>
            <label htmlFor="why">Why may it not pass?</label>
            <textarea id="why" className="f" rows={3} value={deciding.reason} onChange={(event) => deciding.setReason(event.target.value)} placeholder="UC-002 misses the refund." />
            <p className="mu">
              The reason becomes a finding.{" "}
              {noAgent
                ? `No agent works at ${wait.step}, so nothing can repair the change there: this rejection fails the run.`
                : `The agent of ${wait.step} works again with it, and the new result waits for an approval again.`}
            </p>
            {deciding.missing && (
              <div role="alert" className="alert">
                A rejection needs a reason. Nothing was recorded.
              </div>
            )}
            <div className="pair">
              <button type="button" className="b b2" onClick={deciding.cancel} disabled={deciding.pending}>
                Cancel
              </button>
              <button type="button" className="b b-stop main" onClick={deciding.reject} disabled={deciding.pending}>
                {noAgent ? "Reject, fail the run" : "Reject, send it back"}
              </button>
            </div>
          </>
        )}
        {(deciding.stage === "approved" || deciding.stage === "rejected") && (
          <div role="status" className="done">
            <div className={deciding.stage === "approved" ? "said-ok" : "said-bad"}>{saidOf(deciding, wait, noAgent, again)}</div>
            {deciding.reply && !deciding.reply.continued && <p className="mu">{deciding.reply.message}</p>}
            <div className="pair">
              <Link to="/inbox/record" className="b b2">
                See the record
              </Link>
              {next ? (
                <Link to={next} className="b b1">
                  Next decision
                </Link>
              ) : (
                <Link to="/inbox" className="b b1">
                  Back to the inbox
                </Link>
              )}
            </div>
          </div>
        )}
      </div>
    </aside>
  );
}

/** What the panel says when the decision is recorded. */
export function saidOf(deciding: Deciding, wait: Wait, noAgent: boolean, again: boolean): string {
  const went = deciding.reply?.continued ?? true;
  if (deciding.stage === "approved") {
    return `Approved${again ? " again" : ""}. ${went ? `The gate of ${wait.step} opens and the run goes on.` : "The approval is recorded. The run did not go on yet."}`;
  }
  if (!went) {
    return "Rejected. The rejection is recorded. The run did not go on yet.";
  }
  return noAgent ? `Rejected. The run fails at ${wait.step} with your reason.` : `Rejected. The agent of ${wait.step} works again with your reason.`;
}
