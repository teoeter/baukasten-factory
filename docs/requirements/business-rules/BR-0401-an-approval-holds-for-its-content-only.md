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
- `core/check/approval.go` (`ArtifactDigest`, `ApprovalRunner`): a decision carries a digest of the names and contents of the files, and a decision whose digest differs from the files as they are now leaves the check pending. Tests: `core/check/approval_test.go::TestAnApprovalDoesNotCoverLaterChanges`, `core/check/approval_test.go::TestTheDigestCoversNamesAndContent`.
- `core/ops/approve.go` (`Approve`): records the digest of the files that the gate will see. No test of this package checks the digest.
- `core/runner/runner.go`: a result changed after a rejection needs a new approval. Test: `core/runner/runner_test.go::TestARejectionGoesBackToTheWorkAndTheNewResultNeedsApprovalAgain`.

## Applies to
- UC-0102
- UC-0401
