---
id: BR-0401
title: An approval holds only for the content it was given for
---
# BR-0401 An approval holds only for the content it was given for

## Statement
An approval counts only while the files of its check have the content that it was given for.

## Rationale
Not recorded.

## Enforced by
- `internal/check/approval.go` (`ArtifactDigest`, `ApprovalRunner`): a decision carries a digest of the names and contents of the files, and a decision whose digest differs from the files as they are now leaves the check pending. Tests: `internal/check/approval_test.go::TestAnApprovalDoesNotCoverLaterChanges`, `internal/check/approval_test.go::TestTheDigestCoversNamesAndContent`.
- `internal/ops/approve.go` (`Approve`): records the digest of the files that the gate will see. Test: `internal/ops/ops_test.go::TestApproveRecordsTheDecisionOfAPerson`.
- `internal/runner/runner.go`: a result changed after a rejection needs a new approval. Test: `internal/runner/runner_test.go::TestARejectionGoesBackToTheWorkAndTheNewResultNeedsApprovalAgain`.

## Applies to
None.
