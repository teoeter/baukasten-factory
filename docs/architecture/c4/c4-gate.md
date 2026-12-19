# C4 level 4: the gate

This view is for a person who changes the engine or writes a check and wants to know how a gate decides. It shows the plan of a gate, the checks in it, the outcome of each check, its findings, the three runners, and the verdict. It is level 4 of the C4 model, the code. Two class diagrams show the types of `internal/gate` and `internal/check`, and two sequence diagrams show one gate and one check, in the order the code runs them.

## Types of the plan and the verdict

```mermaid
classDiagram
  class Plan {
    +Address Address
    +Checks []PlannedCheck
    +Change Change
    +ValidatorsOnly bool
    +Run RunInfo
    +Task Task
  }
  class PlannedCheck {
    +Spec Spec, embedded
    +OnFail string
    +OnEmpty string
  }
  class Spec {
    +Package string
    +PackageDir string
    +ID string
    +Check Component
  }
  class Change {
    +Request string
    +Base string
    +Touched(files) []string
    +Diff(files) string, error
    +Stat() string, error
  }
  class Result {
    +Loop string
    +Step string
    +Status string
    +Checks []CheckResult
    +Passed() bool
  }
  class CheckResult {
    +Package string
    +Check string
    +Type string
    +OnFail string
    +Status Status
    +Score float64
    +Threshold float64
    +Model string
    +Findings []Finding
    +Error string
  }
  class Finding {
    +Artifact string
    +Line int
    +Rule string
    +Criterion string
    +Message string
  }
  class Observer {
    <<interface>>
    +CheckStarted(index int)
    +CheckFinished(index int, result CheckResult)
  }
  Plan "1" *-- "*" PlannedCheck : checks in run order
  PlannedCheck *-- Spec : embeds
  Plan o-- Change : what the gate knows of the change
  Plan ..> Result : Run gives
  Result "1" *-- "*" CheckResult : one per planned check
  CheckResult "1" *-- "*" Finding : findings
  Observer ..> CheckResult : hears each one
```

Packages: `internal/gate` holds Plan, PlannedCheck, Change, Result, CheckResult and Observer. `internal/check` holds Spec and Finding.

## Types of a check and its runners

```mermaid
classDiagram
  class Runners {
    +Validator Runner
    +Judge Runner
    +Approval Runner
  }
  class Runner {
    <<interface>>
    +Run(ctx, req Request) Outcome
  }
  class Request {
    +Workspace string
    +Loop string
    +Step string
    +Spec Spec
    +Artifacts []string
    +Change ChangeContext
    +Run RunInfo
    +Task TaskContext
  }
  class Outcome {
    +Passed bool
    +Pending bool
    +Score float64
    +Findings []Finding
    +Model string
    +Err error
  }
  class Finding {
    +Artifact string
    +Line int
    +Rule string
    +Criterion string
    +Message string
  }
  class ValidatorRunner {
    +Run(ctx, req Request) Outcome
  }
  class JudgeRunner {
    +Judge Judge
    +Run(ctx, req Request) Outcome
  }
  class ApprovalRunner {
    +Run(ctx, req Request) Outcome
  }
  class Judge {
    <<interface>>
    +Evaluate(ctx, req JudgeRequest) JudgeVerdict, error
  }
  class JudgeRequest {
    +Rubric string
    +Artifacts []Artifact
    +ChangeRequest string
    +Diff string
    +Model string
  }
  class JudgeVerdict {
    +Score float64
    +Findings []JudgeFinding
    +Model string
  }
  class Approval {
    +Decision string
    +Digest string
    +By string
    +At Time
    +Reason string
  }
  Runners --> Runner : one per kind of check
  Runner <|.. ValidatorRunner
  Runner <|.. JudgeRunner
  Runner <|.. ApprovalRunner
  Runner ..> Request : takes
  Runner ..> Outcome : returns
  Outcome "1" *-- "*" Finding : findings
  JudgeRunner --> Judge : asks for a verdict
  Judge ..> JudgeRequest : scores
  Judge ..> JudgeVerdict : returns
  ApprovalRunner ..> Approval : reads the recorded decision
```

Packages: `internal/gate` holds Runners. `internal/check` holds every other type of this diagram.

## Sequence: run one gate

```mermaid
sequenceDiagram
  actor req as Requester
  participant cli as gate command
  participant ops as Session
  participant gat as gate
  participant vc as Version control
  participant run as check runner
  req->>cli: factory gate with a loop and a step
  cli->>ops: Open the workspace and the factory file
  ops-->>cli: Session with the factory and the installed packages
  cli->>cli: the factory has the gate
  cli->>gat: Resolve the address with the installed packages
  gat->>gat: collect the checks of every entry of extends for the address, in lockfile order
  gat->>gat: a check reached twice runs once, block wins over warn, fail wins over skip
  gat->>gat: sort validators, then judges, then approvals
  gat-->>cli: Plan
  cli->>ops: Change with the request and the base
  ops->>gat: LoadChange
  gat->>vc: the files that differ from the base, and the files not tracked
  vc-->>gat: file names
  gat-->>cli: Change
  cli->>gat: Run the plan with the three runners
  loop each planned check, in plan order
    alt a judge after a blocking validator failed, or an approval after any blocking check failed
      gat->>gat: record the check as skipped
    else the check may run
      gat->>gat: match the artifact patterns below the workspace
      gat->>gat: keep the changed files when only says changed
      alt no file and on_empty says skip, or the check reads the request and the gate has none
        gat->>gat: record the check as skipped
      else no file
        gat->>gat: record the check as failed, with a finding that names the patterns
      else files to read
        opt the check reads the diff
          gat->>vc: the diff of the files
        end
        gat->>run: Run the Request of the check
        run-->>gat: Outcome
        gat->>gat: status error, pending, pass or fail, and warn under on_fail warn
      end
    end
  end
  gat->>gat: fail on a blocking failure, else pending on a missing blocking approval, else pass
  gat-->>cli: Result
  cli-->>req: the verdict and each check, with exit code 0, 1 or 3
```

This sequence shows [UC-0102](../../requirements/use-cases/UC-0102-run-the-gate-of-a-step.md) and the rules [BR-0002](../../requirements/business-rules/BR-0002-a-step-gets-the-union.md), [BR-0101](../../requirements/business-rules/BR-0101-a-gate-with-no-checks-passes.md), [BR-0102](../../requirements/business-rules/BR-0102-validators-then-judges-then-approvals.md), [BR-0103](../../requirements/business-rules/BR-0103-judges-run-only-after-validators-pass.md), [BR-0104](../../requirements/business-rules/BR-0104-a-check-without-a-verdict-fails.md), [BR-0105](../../requirements/business-rules/BR-0105-a-check-without-files-fails.md), [BR-0106](../../requirements/business-rules/BR-0106-the-stricter-setting-wins.md), [BR-0107](../../requirements/business-rules/BR-0107-a-check-gets-the-files-its-patterns-match.md), [BR-0109](../../requirements/business-rules/BR-0109-a-check-under-warn-never-fails-a-gate.md), [BR-0110](../../requirements/business-rules/BR-0110-a-check-that-reads-the-request-needs-one.md) and [BR-0405](../../requirements/business-rules/BR-0405-an-approval-is-asked-for-after-the-checks-pass.md). Code path: `gateCmd` in `internal/cli/cli.go`, `gate.Resolve` in `internal/gate/resolve.go`, `gate.LoadChange` in `internal/gate/change.go`, `gate.RunObserved` and `runOne` in `internal/gate/run.go`. A gate with no checks runs the loop zero times and passes. The sequence leaves out the mode in which a gate runs its validators only (the field `ValidatorsOnly` of the plan, [UC-0104](../../requirements/use-cases/UC-0104-run-the-gates-without-a-model.md)): the judges and the approvals are skipped with the note "left out: only the validators were asked for", and the validators run as usual.

## Sequence: one check, by its runner

```mermaid
sequenceDiagram
  participant gat as gate
  participant vr as ValidatorRunner
  participant vp as validator program
  participant jr as JudgeRunner
  participant jm as Judge model
  participant ar as ApprovalRunner
  participant af as approvals folder
  alt a validator
    gat->>vr: Run with the Request
    vr->>vp: start run.exec in the package directory, with the request as JSON on stdin
    vp-->>vr: the verdict as JSON on stdout
    vr-->>gat: Outcome, or an error on a time out, a failed program or a verdict that is not valid
  else a judge
    gat->>jr: Run with the Request
    jr->>jr: read the rubric from the package and each artifact from the workspace
    jr->>jm: Evaluate the JudgeRequest through the Judge backend
    jm-->>jr: JudgeVerdict with a score and findings
    jr-->>gat: Outcome that passes when the score reaches the threshold, or an error for a score outside 0 to 1
  else an approval
    gat->>ar: Run with the Request
    ar->>ar: ArtifactDigest of the artifacts
    ar->>af: LoadApproval for the loop, the step, the package and the check
    af-->>ar: Approval, or none
    ar-->>gat: pass when approved for this digest, fail when rejected, else pending
  end
```

This sequence shows the checks of [UC-0102](../../requirements/use-cases/UC-0102-run-the-gate-of-a-step.md) and of [UC-0401](../../requirements/use-cases/UC-0401-approve-or-reject-a-change-at-a-gate.md), and the rules [BR-0104](../../requirements/business-rules/BR-0104-a-check-without-a-verdict-fails.md), [BR-0108](../../requirements/business-rules/BR-0108-a-judge-passes-at-its-threshold.md) and [BR-0401](../../requirements/business-rules/BR-0401-an-approval-holds-for-its-content-only.md). Code path: `ValidatorRunner.Run` in `internal/check/validator.go`, `JudgeRunner.Run` in `internal/check/judge.go`, `ApprovalRunner.Run` in `internal/check/approval.go`. The default Judge backend is `Judge` of `internal/check/claudecli`.

## Elements

| Element | Kind | What it does |
|---|---|---|
| Plan | struct, `internal/gate` | The checks that the installed contracts attach to one gate, in run order, with what the gate knows of the change, of the run and of the task. `Resolve` builds it. |
| PlannedCheck | struct, `internal/gate` | One check in the plan, with `on_fail` and `on_empty` of the entry of `extends` that put it there. |
| Spec | struct, `internal/check` | Which check it is: the package, its directory, the component id and the component. |
| Change | struct, `internal/gate` | The request and the base commit of the change, and which files it touched. It gives the diff of a set of files. |
| Result | struct, `internal/gate` | The verdict of one gate, `pass`, `fail` or `pending`, with the result of each check. |
| CheckResult | struct, `internal/gate` | The result of one check: its status (`pass`, `fail`, `warn`, `skipped`, `error`, `pending`), the score and threshold of a judge, and the findings. |
| Finding | struct, `internal/check` | One problem a check reports. A validator sets the rule and the line, a judge sets the criterion. |
| Observer | interface, `internal/gate` | Hears each check start and end while the gate runs. The runner uses it to emit events. |
| Runners | struct, `internal/gate` | The runner for each kind of check: validator, judge and approval. |
| Runner | interface, `internal/check` | Runs one kind of check for a Request and returns an Outcome. |
| Request | struct, `internal/check` | One check at one gate: the files it reads, and what the gate tells it of the change, the run and the task. |
| Outcome | struct, `internal/check` | What a runner returns: passed, pending, a score, findings, the model, or an error that means no verdict. |
| ValidatorRunner | struct, `internal/check` | Starts the program of a validator, sends it the request as JSON and reads its verdict. |
| JudgeRunner | struct, `internal/check` | Reads the rubric and the files, asks the Judge for a verdict and applies the threshold. |
| ApprovalRunner | struct, `internal/check` | Compares the recorded decision of a person with the digest of the files as they are now. |
| Judge | interface, `internal/check` | Scores files against a rubric. The backend calls a model. |
| JudgeRequest | struct, `internal/check` | What a judge scores: the rubric, the files, and the request and the diff when the contract asks for them. |
| JudgeVerdict | struct, `internal/check` | The reply of a judge: a score from 0 to 1 and findings. |
| Approval | struct, `internal/check` | One decision of a person, `approved` or `rejected`, bound to the digest of the files. |

## Decisions

- [ADR-0004](../adr/ADR-0004-packages-combine-by-addition.md): why the plan is the union of every contract, in lockfile order.
- [ADR-0007](../adr/ADR-0007-gates-fail-closed.md): why a check with no verdict or no files fails, and why validators run before judges.
- [ADR-0008](../adr/ADR-0008-a-validator-speaks-json.md): why a validator is a program that reads and writes JSON.
- [ADR-0009](../adr/ADR-0009-agents-and-judges-run-on-claude-code.md): why a judge is behind the interface Judge.
- [ADR-0014](../adr/ADR-0014-an-approval-is-a-check-bound-to-content.md): why an approval is a check, runs last and holds only for its digest.
