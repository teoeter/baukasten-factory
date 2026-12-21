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
- `core/ops/approve.go` (`Approve`): records the digest of the files that the gate will see, and each file with a digest of its own, so that a face can say which file changed. A face can give the digest that the person saw in `Decision.Expect`: when the files have another digest now, nothing is recorded and the answer is a `StaleError` (ADR-0041). Tests: `core/ops/decisions_test.go::TestTheFileOfADecisionNamesEachFileWithItsOwnDigest`, `core/ops/decisions_test.go::TestADecisionForFilesThatChangedSinceThePersonReadThemIsNotRecorded`.
- `api/internal/runs/decide.go` (`Decide`): the web API gives the digest that the web UI showed. Test: `api/internal/server/decide_test.go::TestAnApprovalForFilesThatChangedMeanwhileIsNotRecorded`.
- `core/runner/runner.go`: a result changed after a rejection needs a new approval. Test: `core/runner/runner_test.go::TestARejectionGoesBackToTheWorkAndTheNewResultNeedsApprovalAgain`.

## Applies to
- UC-0102
- UC-0401
- UC-0406
- UC-0407
