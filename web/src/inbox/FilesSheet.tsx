import { useState } from "react";
import type { Approvals, FileView, Wait } from "../api/types";
import type { Loaded } from "../api/useLive";
import { Chip } from "../ui/Chip";
import { Link } from "../ui/Link";
import { Sheet } from "../ui/Sheet";
import { filesOf, saidOf } from "./ApprovalPanel";
import type { Deciding } from "./useDecide";
import { baseOf, checkName, count, dirOf, groupOf, readOf, shortDigest, stateOf } from "./words";

interface FilesSheetProps {
  wait: Wait;
  approvals: Approvals;
  deciding: Deciding;
  person: string;
  /** The file that is shown, and the files that the person opened. */
  selected: string;
  opened: string[];
  onOpen: (path: string) => void;
  /** The file that is shown, as the web API gives it. */
  file: Loaded<FileView>;
  next: string;
  onClose: () => void;
}

/**
 * The files of an approval: every file that the approval covers by folder,
 * the changes of one file or the whole file, the checks that read it, and
 * how many of the files the person opened. The approval covers all of them.
 */
export function FilesSheet({ wait, approvals, deciding, person, selected, opened, onOpen, file, next, onClose }: FilesSheetProps) {
  const [whole, setWhole] = useState(false);
  const files = filesOf(approvals);
  const groups = [...new Set(files.map((f) => groupOf(f.path)))];
  const seen = files.filter((f) => opened.includes(f.path)).length;
  const digest = shortDigest(approvals.checks[0]?.digest ?? "");
  const as = person ? ` as ${person}` : "";
  const openedText = `You opened ${seen} of ${count(files.length, "file")}`;
  const shown = file.state === "ready" && file.value.path === selected ? file.value : undefined;
  const again = approvals.checks.some((c) => c.decided && !c.decided.holds);

  return (
    <Sheet
      label="The files of the approval"
      eyebrow={`${wait.step} · approval of ${approvals.checks.map((c) => checkName(c.check)).join(", ")}`}
      title="Read what you approve"
      size="wide"
      onClose={onClose}
    >
      <div className="files">
        <div className="files-list">
          {groups.map((group) => (
            <div key={group} className="files-group">
              <div className="eyebrow">{group}</div>
              {files
                .filter((f) => groupOf(f.path) === group)
                .map((f) => (
                  <button key={f.path} type="button" className={`fi${f.path === selected ? " fio" : ""}`} aria-pressed={f.path === selected} onClick={() => onOpen(f.path)}>
                    <span className={`fi-box${opened.includes(f.path) ? " on" : ""}`} aria-hidden="true">
                      {opened.includes(f.path) ? "✓" : ""}
                    </span>{" "}
                    <span className="fi-name">
                      <span className="mono">{baseOf(f.path)}</span>{" "}
                      <span className="mu">
                        {stateOf(f.state)}
                        {dirOf(f.path) ? ` · in ${dirOf(f.path)}` : ""}
                        {f.changed_since ? " · changed since the approval" : ""}
                      </span>
                    </span>{" "}
                    <span className="plus-minus">
                      <span className="plus">+{f.added}</span> {f.removed > 0 && <span className="minus">−{f.removed}</span>}
                    </span>
                  </button>
                ))}
            </div>
          ))}
        </div>
        <div className="file">
          <div className="file-head">
            <strong>{selected}</strong>
            {shown && <Chip tone={shown.state === "new" ? "ok" : shown.state === "changed" ? "wait" : "rest"}>{stateOf(shown.state)}</Chip>}
            <div className="seg" role="group" aria-label="What to show of the file">
              <button type="button" className={`sg${whole ? "" : " sgo"}`} aria-pressed={!whole} onClick={() => setWhole(false)}>
                Changes
              </button>
              <button type="button" className={`sg${whole ? " sgo" : ""}`} aria-pressed={whole} onClick={() => setWhole(true)}>
                Whole file
              </button>
            </div>
          </div>
          <div className="file-body" tabIndex={0} role="region" aria-label="The file">
            {file.state === "loading" && <div className="file-note">Loading the file.</div>}
            {(file.state === "failed" || file.state === "missing") && (
              <div className="file-note" role="alert">
                {file.message}
              </div>
            )}
            {shown && <FileLines file={shown} whole={whole} />}
          </div>
          <div className="file-checks">
            {shown && shown.checks.length > 0 ? (
              <>
                <span className="mu">The gate already checked this file:</span>
                {shown.checks.map((c) => {
                  const said = readOf(c);
                  return (
                    <span key={`${c.package}/${c.check}`}>
                      {" "}
                      <Chip tone={said.tone}>{said.text}</Chip>
                    </span>
                  );
                })}
              </>
            ) : (
              shown && <span className="mu">No check of a gate read this file.</span>
            )}
          </div>
        </div>
      </div>
      <div className="sheet-foot">
        {deciding.stage === "confirm" ? (
          <>
            <div role="alertdialog" aria-label="Confirm the approval" className="say" style={{ fontSize: 15, lineHeight: 1.5 }}>
              <strong>
                Approve {count(files.length, "file")}
                {as}?
              </strong>{" "}
              {seen < files.length ? `You opened ${seen} of them. The approval counts for all ${files.length}.` : "You opened all of them."}
            </div>
            <button type="button" className="b b2" onClick={deciding.cancel} disabled={deciding.pending}>
              No
            </button>
            <button type="button" className="b b-ok" onClick={deciding.approve} disabled={deciding.pending}>
              Yes, approve
            </button>
          </>
        ) : deciding.stage === "approved" || deciding.stage === "rejected" ? (
          <>
            <div role="status">
              <div className={deciding.stage === "approved" ? "said-ok" : "said-bad"}>{saidOf(deciding, wait, !approvals.agent, again)}</div>
              <div className="mu" style={{ marginTop: 2 }}>
                Recorded{person ? ` for ${person}` : ""}, digest {shortDigest(deciding.reply?.recorded[0]?.digest ?? approvals.checks[0]?.digest ?? "")}.
              </div>
            </div>
            <Link to="/inbox/record" className="b b2">
              See the record
            </Link>
            <Link to={next || "/inbox"} className="b b1">
              {next ? "Next decision" : "Back to the inbox"}
            </Link>
          </>
        ) : (
          <>
            <div>
              <div className="opened">
                <span className="bricks" role="img" aria-label={openedText}>
                  {files.map((f) => (
                    <span key={f.path} className={opened.includes(f.path) ? "on" : ""} />
                  ))}
                </span>
                <strong>{openedText}</strong>
              </div>
              {deciding.problem ? (
                <div className="problem" role="alert">
                  {deciding.problem}
                </div>
              ) : (
                <div className="mu">
                  Your approval is bound to these {count(files.length, "file")} as they are now, digest {digest}. If one changes, the gate asks again.
                </div>
              )}
            </div>
            <button
              type="button"
              className="b b-bad"
              onClick={() => {
                deciding.askReject();
                onClose();
              }}
            >
              Reject with a reason
            </button>
            <button type="button" className="b b1" onClick={deciding.askApprove}>
              Approve{again ? " again" : ""}
              {as}
            </button>
          </>
        )}
      </div>
    </Sheet>
  );
}

/** The lines of a file: its changes against the commit of the run, or the whole file. */
function FileLines({ file, whole }: { file: FileView; whole: boolean }) {
  if (file.binary) {
    return <div className="file-note">This file is not text. The web UI shows no changes for it.</div>;
  }
  if (whole || file.diff.length === 0) {
    const lines = file.content.replace(/\n$/, "").split("\n");
    return (
      <>
        {!whole && <div className="file-note">{file.state === "unchanged" ? "This file did not change in the run. Here is the whole file." : "The run started from no commit, so there is nothing to compare with. Here is the whole file."}</div>}
        {lines.map((text, i) => (
          <div key={i} className="dl">
            <span aria-hidden="true">{i + 1}</span>{" "}
            <span aria-hidden="true" />
            <span>{text || " "}</span>
          </div>
        ))}
        {file.cut && <div className="file-note">The file is longer. It is cut here.</div>}
      </>
    );
  }
  return (
    <>
      {file.diff.map((line, i) =>
        line.sign === "@" ? (
          <div key={i} className="dl gap">
            <span aria-hidden="true" />
            <span aria-hidden="true" />
            <span>…</span>
          </div>
        ) : (
          <div key={i} className={`dl${line.sign === "+" ? " add" : line.sign === "-" ? " rem" : ""}`}>
            <span aria-hidden="true">{line.n > 0 ? line.n : ""}</span>{" "}
            <span>{line.sign === "+" ? "+" : line.sign === "-" ? "−" : ""}</span>{" "}
            <span>{line.text || " "}</span>
          </div>
        ),
      )}
    </>
  );
}
