import { useState } from "react";
import { ApiError, decide } from "../api/client";
import type { Approvals, DecideReply } from "../api/types";

/** Where a person stands with one approval: at the question, asked to confirm, writing a reason, or done. */
export type Stage = "open" | "confirm" | "reject" | "approved" | "rejected";

export interface Deciding {
  stage: Stage;
  reason: string;
  /** A rejection was asked for without a reason. */
  missing: boolean;
  /** The web API works on the decision. */
  pending: boolean;
  /** Why the web API did not record the decision. Empty when it did, or was not asked. */
  problem: string;
  /** What the web API recorded. */
  reply: DecideReply | undefined;
  askApprove: () => void;
  askReject: () => void;
  cancel: () => void;
  setReason: (reason: string) => void;
  approve: () => void;
  reject: () => void;
}

/**
 * The steps of one approval or rejection. Nothing is sent before the person
 * confirms, and a rejection without a reason is not sent at all. The digest
 * of each check goes with the decision, so that the web API records nothing
 * for files that changed since they were shown. onDecided hears that the
 * decision was recorded, and onStale that the files changed.
 */
export function useDecide(approvals: Approvals | undefined, onDecided: () => void, onStale: () => void): Deciding {
  const [stage, setStage] = useState<Stage>("open");
  const [reason, setReason] = useState("");
  const [missing, setMissing] = useState(false);
  const [pending, setPending] = useState(false);
  const [problem, setProblem] = useState("");
  const [reply, setReply] = useState<DecideReply | undefined>();

  const send = (reject: boolean) => {
    if (!approvals || pending) {
      return;
    }
    const digests: Record<string, string> = {};
    for (const check of approvals.checks) {
      digests[check.check] = check.digest;
    }
    setPending(true);
    setProblem("");
    decide(approvals.run, { reject, reason: reject ? reason.trim() : "", digests }).then(
      (got) => {
        setPending(false);
        setReply(got);
        setStage(reject ? "rejected" : "approved");
        onDecided();
      },
      (error: unknown) => {
        setPending(false);
        setStage("open");
        setProblem(error instanceof ApiError ? error.message : `The web API did not answer: ${String(error)}`);
        if (error instanceof ApiError && error.status === 409) {
          onStale();
        }
      },
    );
  };

  return {
    stage,
    reason,
    missing,
    pending,
    problem,
    reply,
    askApprove: () => {
      setProblem("");
      setStage("confirm");
    },
    askReject: () => {
      setProblem("");
      setMissing(false);
      setStage("reject");
    },
    cancel: () => {
      setMissing(false);
      setStage("open");
    },
    setReason: (text: string) => {
      setReason(text);
      setMissing(false);
    },
    approve: () => send(false),
    reject: () => {
      if (!reason.trim()) {
        setMissing(true);
        return;
      }
      send(true);
    },
  };
}
