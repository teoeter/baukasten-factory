# C4 level 4: the record of a run

This view is for a person who changes the engine, or who reads a run, and wants to know what the record of a run holds, what the runner reports while it works, and what a continued run reads from the record. It is level 4 of the C4 model, the code. Two class diagrams show the types of `core/journal`, `core/progress` and `core/report`, and two sequence diagrams show how a run stops and how it continues, in the order the code runs them.

## Types of the record of a run

```mermaid
classDiagram
  class Run {
    +ID string
    +Request string
    +RequestFile string
    +Status string
    +Reason string
    +Message string
    +StartedAt Time
    +UpdatedAt Time
    +CostUSD float64
    +Origin Origin
    +Ledger Ledger
    +Steps []Step
    +Attempts []Attempt
    +Working Attempt
    +Acts []Act
    +Returns []Return
    +Dir() string
    +Save() error
    +Step(addr Address) Step
    +ReadFile(rel string) []byte, error
    +WriteFile(rel string, content string) error
    +Console(dir string) []ConsoleLine, bool, error
    +RequestStop(req StopRequest) error
    +StopRequested() StopRequest, error
    +RequestPrompt(dir string, req PromptRequest) error
    +PromptRequests(dir string) []PromptRequest, error
  }
  class Act {
    +What string
    +By string
    +At Time
    +Step string
    +Work bool
  }
  class Return {
    +Seq int
    +From string
    +To string
    +Why string
    +Task string
    +At Time
  }
  class ConsoleLine {
    +N int
    +At Time
    +Kind string
    +By string
    +Tool string
    +Detail string
    +Output string
    +Cut bool
    +Failed bool
    +Refused bool
    +DurationMS int64
  }
  class StopRequest {
    +By string
    +At Time
    +Now bool
  }
  class PromptRequest {
    +By string
    +At Time
    +Text string
  }
  class Origin {
    +Commit string
    +Dirty bool
    +Lock string
    +Engine string
  }
  class Ledger {
    +Step string
    +File string
    +SHA256 string
    +Tasks []LedgerTask
  }
  class LedgerTask {
    +ID string
    +Title string
    +Status string
    +Base string
    +Head string
  }
  class Step {
    +Loop string
    +Step string
    +Status string
    +Attempts int
    +WorkDone bool
    +Report string
  }
  class Attempt {
    +Seq int
    +Loop string
    +Step string
    +Attempt int
    +Task string
    +StartedAt Time
    +Agent AgentRecord
    +Actions []ActionRecord
    +Gate Result
    +DurationMS int64
    +Dir string
  }
  class AgentRecord {
    +SessionID string
    +Model string
    +CostUSD float64
    +Turns int
    +DurationMS int64
    +Denied []string
    +Error string
  }
  class ActionRecord {
    +Package string
    +Action string
    +Status string
    +Findings []Finding
    +Error string
    +DurationMS int64
  }
  class Result {
    +Loop string
    +Step string
    +Status string
    +Checks []CheckResult
  }
  class SummaryInput {
    +Run Run
    +Stat string
    +StatErr error
  }
  Run o-- Origin : what the run started from
  Run o-- Ledger : the task file, in task mode
  Ledger "1" *-- "*" LedgerTask : where each task stands
  Run "1" *-- "*" Step : the state of every step, in walk order
  Run "1" *-- "*" Attempt : everything that happened, oldest first
  Run o-- Attempt : the attempt whose session runs now
  Run "1" *-- "*" Act : who started, stopped, continued and left the run
  Run "1" *-- "*" Return : each time a failed gate sent the run back
  Attempt "1" *-- "*" ConsoleLine : the console of its session, in a file
  Run o-- StopRequest : a request to stop, in a file
  Attempt "1" *-- "*" PromptRequest : the prompts that people asked of its session, in a file
  Attempt o-- AgentRecord : the session, when one ran
  Attempt "1" *-- "*" ActionRecord : the actions, in order
  Attempt o-- Result : the verdict, when the gate ran
  SummaryInput --> Run : the run to sum up
```

Packages: `core/journal` holds Run, Origin, Ledger, LedgerTask, Step, Attempt, AgentRecord, ActionRecord, Act, Return, ConsoleLine, StopRequest and PromptRequest. `core/gate` holds Result. `core/report` holds SummaryInput. `Run.Save` writes `run.json` under `.factory/runs/<run id>/`. Each attempt has a directory of its own there, with `system.md`, `task.md`, `report.md` and `gate.json`, and with `console.jsonl` when an agent session ran: one line for each tool call (ADR-0038), and one for each prompt of a person and for what the agent said first after it. A line without a `Kind` is a tool call. A prompt that a person asks of a session is a line of `prompts.jsonl` in the directory of the attempt, which the program that runs the session reads (ADR-0045). A request to stop the run is the file `stop.json` beside `run.json`, until the run acted on it (ADR-0039). The run also keeps `summary.md` and, in task mode, `tasks.yaml` and one `handoff.md` per task.

An Act says what a person did to the run: `started`, `stopped`, `continued` or `left`. `Work` is set on a continuation that started with the work of the step the run failed at, and not with its gate (ADR-0040). A run whose newest act is `left` no longer waits for a person: `ops.WaitOf` reads that (BR-0216).

A Return says a failed gate sent the run back to an earlier step of its loop (ADR-0061). `Seq` is the attempt whose gate failed. `From` is the step of that gate and `To` the step the run went back to. `Why` is `check`, when a check failed that the runner settings name a step for, or `attempts`, when the step could not repair its findings. The steps from `To` up to `From` then start over: their state in `Steps` is reset, and what happened before stays in `Attempts`.

The decisions of a person are not part of the record of a run. They are below `.factory/approvals/`: one file for each approval check of a gate, which the gate reads (ADR-0014), and the log `decisions.jsonl`, which gets one line for each decision and is only read by people (ADR-0041). `core/check` holds Approval, ApprovedFile and Decided.

## Types of the events of a run

```mermaid
classDiagram
  class Event {
    <<interface>>
  }
  class Sink {
    <<interface>>
    +Handle(event Event)
  }
  class Lines {
    +W Writer
    +Handle(event Event)
  }
  class RunState {
    +ID string
    +Request string
    +Status string
    +Reason string
    +Message string
    +CostUSD float64
    +Dir string
    +Steps []Step
    +Attempts []Attempt
  }
  class RunStarted {
    +Run RunState
    +Factory string
    +Tree []Node
    +BudgetUSD float64
    +Resumed bool
  }
  class GateFinished {
    +Addr Address
    +Result Result
    +Attempt int
    +MaxAttempts int
    +Next Next
  }
  class RunFailed {
    +Message string
  }
  class RunFinished {
    +Run RunState
  }
  Sink ..> Event : handles in order
  Sink <|.. Lines
  Event <|.. RunStarted
  Event <|.. GateFinished
  Event <|.. RunFailed
  Event <|.. RunFinished
  RunStarted *-- RunState : a copy of the record
  RunFinished *-- RunState : a copy of the record
```

Packages: `core/progress` holds Event, Sink, RunState, RunStarted, GateFinished, RunFailed and RunFinished. `core/report` holds Lines. `progress.Snapshot` makes a RunState from a Run. The diagram shows four of the events: `core/progress` has eighteen.

## Sequence: stop a run

```mermaid
sequenceDiagram
  actor req as Requester
  participant cli as produce command
  participant run as Runner
  participant ag as Coding agent
  participant gat as gate
  participant rec as Run record
  participant snk as Sink
  req->>cli: factory produce with a request and a step to stop after
  cli->>rec: Create the record of a new run, save run.json
  cli->>run: Run the record with the Options
  alt the gate of the step to stop after passes
    run->>rec: step passed, run stopped after the step as asked, save
  else a person asked the run to stop after its step, and the gate of that step passes
    run->>rec: read stop.json, step passed, run stopped after the step, the act of the person, remove stop.json, save
  else a person asked the run to stop now
    run->>rec: the watch finds stop.json within a second
    run->>ag: the session is cut off
    run->>rec: add the attempt with the error, run stopped at the step, the act of the person, save
  else the requester interrupts during an agent session
    req->>cli: Ctrl-C
    cli->>run: the context is cancelled
    run->>ag: the session is cut off
    run->>rec: add the attempt with the error, run stopped at the step, save
  else the requester interrupts during a gate
    req->>cli: Ctrl-C
    cli->>run: the context is cancelled
    run->>gat: the checks are cut off
    run->>rec: run stopped at the gate, without the attempt, save
  end
  run->>rec: save
  run->>snk: RunFinished with a Snapshot of the record
  run-->>cli: no error
  cli-->>req: where the run stands, read from the record
```

This sequence shows [UC-0304](../../requirements/use-cases/UC-0304-stop-and-continue-a-run.md), main flow and flow 1a, and [UC-0310](../../requirements/use-cases/UC-0310-stop-a-run-after-its-current-step.md): `factory stop` and the web API write `stop.json` with `ops.Stop`, from another program than the one that runs the run. Code path: `produceCmd` in `cli/internal/cli/produce.go`, `Session.Start` and `journal.Create`, then `Runner.Run`, `execution.step` and `execution.session` in `core/runner/runner.go`. A stopped run has the status `stopped`, and the command ends with exit code 0.

## Sequence: continue a run

```mermaid
sequenceDiagram
  actor req as Requester
  participant cli as produce command
  participant ops as ops
  participant rec as Run record
  participant run as Runner
  participant led as ledger
  participant gat as gate
  participant snk as Sink
  req->>cli: factory produce, resume with a run id or latest
  cli->>ops: LoadRun with the id
  alt latest
    ops->>rec: Latest, the newest directory under .factory/runs
  else a run id
    ops->>rec: Load the id
  end
  rec->>rec: read run.json
  alt no run has that id, or the workspace has no run
    rec-->>cli: error, the run does not exist
  else the run exists
    rec-->>cli: Run
  end
  cli->>ops: Resumable, the status is not completed
  alt the status is completed
    ops-->>cli: false, a configuration error, nothing to resume
  else not completed
    ops-->>cli: true
    cli->>run: Run the record
  end
  run->>run: resumed when the record has attempts
  run->>rec: each step that did not pass and was not skipped goes back to todo, with no attempts
  run->>rec: run status running, save
  run->>snk: RunStarted with a Snapshot of the record, Resumed
  loop each step, in the order of the factory
    alt the record says passed or skipped
      run->>run: leave the step out
    else the record says the work was done
      run->>gat: run the gate first, with the request and the base commit of the record
    else a step that runs a loop, with a ledger in the record
      run->>rec: ReadFile tasks.yaml, the copy of the task file
      run->>led: Parse the copy
      run->>run: leave out the tasks that passed, a task that ran before goes on with its base
    else a plain step
      run->>rec: the reports of the steps that passed, and in a task the handoffs it needs
      run->>run: do the work, then run the gate with the base commit of the record
    end
  end
  run->>rec: the new attempts and their cost in the same record, save
  run->>snk: RunFinished
```

This sequence shows [UC-0304](../../requirements/use-cases/UC-0304-stop-and-continue-a-run.md), flows 4a, 4b, 5a, 5b and 7a, and the rules [BR-0202](../../requirements/business-rules/BR-0202-the-work-is-repeated-up-to-the-attempt-limit.md) and [BR-0206](../../requirements/business-rules/BR-0206-a-run-continues-at-the-first-step-not-passed.md). Code path: `ops.LoadRun` and `ops.Resumable` in `core/ops/ops.go`, `journal.Load` and `journal.Latest`, `Runner.Run`, `execution.step` and `execution.reports` in `core/runner/runner.go`, `execution.tasksOf`, `runTasks` and `promptTask` in `core/runner/tasks.go`. A gate that runs first also reads the approvals a person gave in the meantime, from `.factory/approvals/`.

## Elements

| Element | Kind | What it does |
|---|---|---|
| Run | struct, `core/journal` | The record of one change going through the factory: the request, the status and why, the cost, the origin, the ledger, the state of every step and every attempt. `Create`, `Load`, `Latest` and `All` make or read it. |
| Origin | struct, `core/journal` | What the run started from: the commit, whether the workspace had other changes, the hash of `apm.lock.yaml` and the version of the engine. |
| Lock | file `.factory/lock`, `core/journal/lock.go` | Held by the runner from the start of a run until it ends, stops or waits. It holds the id of the run. The operating system frees it when the program ends, so a record that says `running` and has no holder is a run that was interrupted. `Acquire`, `AtWork` and `Gate` take it, ask for it and guard the count of the runs at once: ADR-0065. |
| Home | file `.factory/home.json`, `core/ops/runworkspace.go` | In the run store of a run workspace: the path of its home workspace and when it was made. A workspace without the file is its own home: ADR-0064. |
| WorkspaceRemoved | field of Run, `workspace_removed` | When the run workspace of the run was removed and its record moved to the home workspace. Such a run cannot be continued: ADR-0067. |
| Ledger | struct, `core/journal` | The task file a step works through and where each task stands. |
| LedgerTask | struct, `core/journal` | Where one task stands: `todo`, `running`, `passed` or `failed`, with its base and its head. |
| Step | struct, `core/journal` | Where one step stands: its status, its attempts since it last started over, whether its work was done, and the report that passed its gate. |
| Attempt | struct, `core/journal` | One pass through a step: the session, the actions and the verdict of the gate, with the directory of its files. |
| AgentRecord | struct, `core/journal` | What one session cost and how it ended. |
| ActionRecord | struct, `core/journal` | How one action ended: `done`, `failed` or `skipped`, with its findings. |
| Result | struct, `core/gate` | The verdict of a gate, kept in the attempt and in `gate.json`. |
| SummaryInput | struct, `core/report` | What `report.Summary` needs to write the summary of a run: the record and what changed. |
| Event | interface, `core/progress` | One thing that happened in a run. |
| Sink | interface, `core/progress` | Receives the events of one run, in order. `report.Lines`, the live view of `cli/internal/ui` and the run screen of `cli/internal/tui` implement it. |
| Lines | struct, `core/report` | The sink for a log: one line per event and the report of every gate. |
| RunState | struct, `core/progress` | A copy of the record of a run at one moment, which a sink may keep. |
| RunStarted | struct, `core/progress` | Opens a run, with what was recorded before and whether the run was resumed. |
| GateFinished | struct, `core/progress` | The verdict of a gate, the attempt, and what comes next: the next step, a retry, the loop again, or the end. |
| RunFailed | struct, `core/progress` | Says why the run failed. |
| RunFinished | struct, `core/progress` | Closes a run, whatever its end: completed, failed, stopped or waiting for an approval. |

## Decisions

- [ADR-0013](../adr/ADR-0013-the-run-record-is-files.md): why the record of a run is files under `.factory/runs/`, and why a continued run reads it.
- [ADR-0021](../adr/ADR-0021-the-engine-owns-the-task-ledger.md): why the ledger and the copy of the task file are in the record.
- [ADR-0025](../adr/ADR-0025-the-runner-reports-through-events.md): why the runner emits events to a Sink, and the views only read them.
- [ADR-0027](../adr/ADR-0027-the-summary-is-an-engine-command.md): why the engine writes the summary of a run from its record.
- [ADR-0014](../adr/ADR-0014-an-approval-is-a-check-bound-to-content.md): why a run that waits for an approval continues with the gate of the waiting step.
