---
id: BR-0404
title: The factory does not push and opens no merge request
---
# BR-0404 The factory does not push and opens no merge request

## Statement
Neither the engine nor the release action pushes a branch or opens a merge request.

## Rationale
The person reviews in the merge request, not in the factory, and the handoff happens in the pipeline. The engine and the packages other than the pipeline name no forge, so another forge is another package.

## Enforced by
- By convention: no code of the engine and no action calls a push or a forge. The release action only commits.
- `packages/gitlab-pipeline/ci/factory-produce.gitlab-ci.yml`: the pipeline job pushes the branch of the run, outside the factory.

## Applies to
- UC-0402
- UC-0403
- UC-0404
