# C4 level 4: the runner and the task ledger

This view is for a person who changes the engine and wants to know how `factory produce` does the work of a step and how it works through a task file. It shows the runner, the interface of the agent, what one session is told and returns, a snapshot of the protected paths, and a task with its status. It is level 4 of the C4 model, the code. Two class diagrams show the types of `core/runner`, `core/agent`, `core/internal/guard`, `core/internal/prompt` and `core/internal/ledger`, with the types of other packages that hold a task. Two sequence diagrams show one step and one pass of a loop per task, in the order the code runs them.

## Types of the runner and one session

```mermaid
classDiagram
  class Runner {
    +Workspace string
    +Factory Factory
    +Packages []Package
    +Config Config
    +Agent Agent
    +Runners Runners
    +Actions ActionRunner
    +Protected []string
    +Events Sink
    +Summarise func
    +Run(ctx, run, opts Options) error
  }
  class Options {
    +From Address
    +Until Address
  }
  class Agent {
    <<interface>>
    +Run(ctx, task Task) Result, error
  }
  class Task {
    +Workspace string
    +System string
    +Prompt string
    +Model string
    +Tools []string
    +DenyTools []string
    +Protected []string
    +BudgetUSD float64
    +Timeout Duration
    +OnActivity func
  }
  class Result {
    +SessionID string
    +Report string
    +Model string
    +CostUSD float64
    +Turns int
    +Denied []string
    +Duration Duration
  }
  class Activity {
    +Turns int
    +Tool string
    +Detail string
  }
  class Snapshot {
    <<map>>
    +path string to hash string
  }
  class Input {
    +Addr Address
    +Description string
    +Request string
    +Brief Brief
    +Plan Plan
    +Protected []string
    +Tools []string
    +Attempt int
    +MaxAttempts int
    +Reports []Report
    +Findings string
    +Rework string
    +Task TaskBrief
  }
  class Report {
    +Step string
    +Text string
  }
  Runner ..> Options : narrows a run
  Runner --> Agent : starts one session per attempt
  Agent ..> Task : takes
  Agent ..> Result : returns
  Task ..> Activity : OnActivity hears
  Runner ..> Snapshot : takes one before and one after a session or an action
  Runner ..> Input : fills for each attempt
  Input ..> Task : System and Task write its texts
  Input "1" *-- "*" Report : reports of the steps that passed
```

Packages: `core/runner` holds Runner and Options. `core/agent` holds Agent, Task, Result and Activity. `core/internal/guard` holds Snapshot. `core/internal/prompt` holds Input and Report.

## Types of a task and its status

```mermaid
classDiagram
  class Task {
    +ID string
    +Title string
    +Covers []string
    +Files []string
    +Needs []string
  }
  class Ledger {
    +Step string
    +File string
    +SHA256 string
    +Tasks []LedgerTask
    +Task(id string) LedgerTask
    +Passed() map[string]bool
    +Done() bool
  }
  class LedgerTask {
    +ID string
    +Title string
    +Status string
    +Base string
    +Head string
  }
  class TaskBrief {
    +ID string
    +Title string
    +Index int
    +Total int
    +Covers []string
    +Files []string
    +Due []string
    +Pending []string
    +Handoffs []Handoff
  }
  class Handoff {
    +Task string
    +Text string
  }
  class TaskContext {
    +ID string
    +Title string
    +Covers []string
    +Files []string
    +Needs []string
    +Index int
    +Total int
    +Base string
    +Changed []string
    +Due []string
    +Pending []string
  }
  Ledger "1" *-- "*" LedgerTask : one entry per task, in run order
  LedgerTask ..> Task : the same id
  TaskBrief ..> Task : what a session is told of it
  TaskBrief "1" *-- "*" Handoff : handoffs of the tasks it needs
  TaskContext ..> Task : what a check or an action is told of it
```

Abbreviated field types of `Runner`: `Actions` is `action.Runner` (the class `ActionRunner` stands for it, not for the `Runner` of this diagram), `Config` is `*runcfg.Config`, and `Runners` is `gate.Runners`.

Packages: `core/internal/ledger` holds Task. `core/journal` holds Ledger and LedgerTask. `core/internal/prompt` holds TaskBrief and Handoff. `core/check` holds TaskContext. The status of a LedgerTask is `todo`, `running`, `passed` or `failed`.

## Sequence: one step of a run

```mermaid
sequenceDiagram
  participant run as Runner
  participant cfg as Config
  participant stp as step
  participant pr as prompt
  participant rec as Run record
  participant grd as guard
  participant ag as Coding agent
  participant gat as gate
  participant snk as Sink
  run->>cfg: For the address
  cfg-->>run: Settings with attempts, model, tools, budget and protect
  run->>gat: Resolve the address with the installed packages
  gat-->>run: Plan
  loop until the gate passes or waits, or the run ends
    opt the attempts are used up
      run->>rec: fail with reason gate
    end
    run->>stp: Resolve the brief of the step
    stp-->>run: Brief with instructions, skills, tools and actions
    alt no instruction and no skill
      run->>snk: NoGuidance
    else guidance
      run->>run: budget left of the run, or fail with reason budget
      run->>cfg: Grant the tools of the step and of the brief
      cfg-->>run: tools, and the ones the settings deny
      run->>pr: System and Task from the Input, with the findings of the last gate
      pr-->>run: system prompt and task
      run->>rec: write system.md and task.md of the attempt, save run.json
      run->>grd: Take a snapshot of the protected paths
      run->>snk: AgentStarted
      run->>ag: Run the Task
      ag-->>run: Result with the report, the cost and the turns
      run->>grd: Take a snapshot again, and Diff the two
      run->>rec: add the cost, write report.md
      alt a protected file changed
        run->>rec: fail with reason integrity, without a retry
      else the session ended with an error
        run->>snk: AgentFinished with the error
        run->>run: try again, with the error as the findings
      else the session finished
        run->>snk: AgentFinished
      end
    end
    Note over run,gat: only the branch where the session finished goes on to the actions and the gate. The run ends in the first branch, and the loop starts over in the second
    opt the step has actions
      run->>run: run each action between two snapshots of the protected paths
    end
    run->>gat: LoadChange from the commit the run started from
    run->>snk: GateStarted
    run->>gat: RunObserved the Plan
    gat-->>run: Result
    run->>rec: write gate.json, add the attempt
    run->>snk: GateFinished, with what comes next
    alt pass
      run->>rec: step passed, write summary.md, save
    else pending
      run->>rec: step and run await approval, save
    else fail, and the loop goes back
      Note over run,cfg: a failed check that back_to names a step for, or a step with no attempt left or no agent, while the loop has a return left of max_returns
      run->>rec: add the return, put the steps from the earlier step up to this one back to the start, save
      run->>run: go on at the earlier step, with the report of the gate as the rework of each step
    else fail at a step with no agent
      run->>rec: fail with reason gate
    else fail
      run->>run: the report of the gate becomes the findings of the next attempt
    end
  end
```

This sequence shows [UC-0301](../../requirements/use-cases/UC-0301-produce-a-change-from-a-request.md) and the rules [BR-0005](../../requirements/business-rules/BR-0005-a-step-without-guidance-starts-no-agent.md), [BR-0201](../../requirements/business-rules/BR-0201-findings-go-back-to-the-work.md), [BR-0202](../../requirements/business-rules/BR-0202-the-work-is-repeated-up-to-the-attempt-limit.md), [BR-0203](../../requirements/business-rules/BR-0203-a-failed-gate-without-an-agent-ends-the-run.md), [BR-0204](../../requirements/business-rules/BR-0204-a-run-stops-at-its-cost-limit.md), [BR-0205](../../requirements/business-rules/BR-0205-a-denied-tool-stays-denied.md), [BR-0301](../../requirements/business-rules/BR-0301-no-agent-changes-what-judges-it.md), [BR-0302](../../requirements/business-rules/BR-0302-a-change-to-a-protected-file-ends-the-run.md), [BR-0303](../../requirements/business-rules/BR-0303-an-agent-cannot-change-what-its-step-protects.md), [BR-0219](../../requirements/business-rules/BR-0219-a-failed-check-sends-the-run-back-to-the-step-that-its-settings-name.md), [BR-0220](../../requirements/business-rules/BR-0220-a-step-that-cannot-repair-its-findings-sends-its-loop-back.md) and [BR-0221](../../requirements/business-rules/BR-0221-a-loop-goes-back-at-most-as-often-as-its-settings-allow.md). Code path: `execution.loop`, `step`, `work`, `session` and `act` in `core/runner/runner.go`, and `backFrom` and `goBack` in `core/runner/back.go`. A step that runs a loop does that loop as its work, in place of the brief and the session. When a loop goes back, `step` leaves the return for `loop`, which goes on at the earlier step.

## Sequence: one pass of the loop per task

```mermaid
sequenceDiagram
  participant run as Runner
  participant gat as gate
  participant led as ledger
  participant rec as Run record
  participant vc as Version control
  participant pr as prompt
  participant snk as Sink
  Note over run: the step names task files and runs a loop, and starts its work for the first time in the run
  run->>gat: Artifacts that match the tasks glob
  gat-->>run: task files
  opt the run started from a commit
    run->>gat: LoadChange, and keep the task files the change touched
  end
  run->>run: no file runs the loop without tasks, more than one file that the change touched fails the run with reason tasks, else take the last file
  run->>led: Parse the task file
  led->>led: the schema, unique ids, needs that name tasks, no cycle, then Order
  led-->>run: tasks in run order
  run->>rec: copy the file to tasks.yaml, record a Ledger with every task todo, save
  loop each task that has not passed, in run order
    alt the task is todo
      run->>run: restart the steps of the loop
      opt the run started from a commit
        run->>gat: Snapshot as the base of the task
        gat->>vc: commit the working tree under refs/factory
      end
      run->>rec: task running with its base, save
    else the task failed before
      run->>rec: task running, save
    end
    run->>led: Due for the task, with the tasks that passed
    led-->>run: due and pending references
    run->>snk: TaskStarted
    run->>run: run the steps of the loop, each as in the sequence above
    Note over run,pr: each session is told the task, its due references and the handoffs of the tasks it needs
    alt the pass did not pass
      run->>rec: task failed when the run failed, save
    else the pass passed
      opt the run started from a commit
        run->>gat: Snapshot as the head of the task
        gat->>vc: commit the working tree under refs/factory
        run->>gat: ChangedBetween the base and the head
      end
      run->>pr: HandoffText with the files and the reports of the loop
      run->>rec: write the handoff of the task
      run->>rec: task passed with its head
      run->>snk: TaskFinished
      run->>rec: save
    end
  end
```

This sequence shows [UC-0302](../../requirements/use-cases/UC-0302-build-a-change-task-by-task.md) and the rules [BR-0202](../../requirements/business-rules/BR-0202-the-work-is-repeated-up-to-the-attempt-limit.md), [BR-0206](../../requirements/business-rules/BR-0206-a-run-continues-at-the-first-step-not-passed.md), [BR-0501](../../requirements/business-rules/BR-0501-only-the-engine-records-task-status.md) and [BR-0502](../../requirements/business-rules/BR-0502-tasks-run-one-after-another.md). Code path: `execution.tasksOf`, `runTasks`, `end` and `writeHandoff` in `core/runner/tasks.go`, `ledger.Parse` and `ledger.Due`. A pass that stops or waits for a person keeps its task running. After the last task the step runs its own gate, as in the first sequence.

## Elements

| Element | Kind | What it does |
|---|---|---|
| Runner | struct, `core/runner` | Holds what a run needs: the factory, the installed packages, the settings, the agent, the runners of the checks, the protected paths and the sink of the events. `Run` moves a run through the factory. |
| Options | struct, `core/runner` | Narrows a run: the step to start at and the step to stop after. |
| Agent | interface, `core/agent` | Runs one session of a coding agent for a Task and returns a Result. The default backend is `Agent` of `core/agent/claudecli`. |
| Task | struct, `core/agent` | The work of one step for one attempt: the system prompt, the task, the model, the allowed and the denied tools, the protected paths, the budget and the time limit. It also holds a channel of the prompts that people give the session while it runs, and what hears a prompt that the session took and the answer of the agent (ADR-0045). |
| Prompt | struct, `core/agent` | What a person tells the agent of a session that runs: the name, the time and the text. The runner reads the prompts from the record of the attempt once a second and hands each to the session. |
| Result | struct, `core/agent` | What a session gave besides the files: the report, the cost, the turns, the refused tool calls and the time. A session that a person prompted can have more than one turn: the report is then the last message of each turn, and the cost and the turns are those of all turns. |
| Activity | struct, `core/agent` | The newest tool call of a running session, for the person who watches. |
| Snapshot | map type, `core/internal/guard` | A hash of every file under the protected paths. `Take` makes one, `Diff` names the files that differ between two. |
| Input | struct, `core/internal/prompt` | Everything one attempt at a step is told. `System` and `Task` write the two texts of a session from it. |
| Report | struct, `core/internal/prompt` | The last message of the agent of a step that passed. |
| Task | struct, `core/internal/ledger` | One task of a task file: its id, title, references, files and the tasks it needs. `Parse` and `Order` check the file and give the run order, `Due` the due and pending references. |
| Ledger | struct, `core/journal` | The task file a step works through, with its hash and where each task stands. Only the engine writes it. |
| LedgerTask | struct, `core/journal` | Where one task stands, with the snapshots at its start and at its end. |
| TaskBrief | struct, `core/internal/prompt` | What a session inside a task is told of the task, with the handoffs of the tasks it needs. |
| Handoff | struct, `core/internal/prompt` | What the engine wrote when a task passed: the files it changed and the reports of its loop. |
| TaskContext | struct, `core/check` | What a check or an action inside a task is told of the task, with its changed files. |

## Decisions

- [ADR-0009](../adr/ADR-0009-agents-and-judges-run-on-claude-code.md): why the runner starts the agent through the interface Agent.
- [ADR-0010](../adr/ADR-0010-findings-go-back-to-the-work.md): why the report of a failed gate goes back to the work of its step, in a plain step and in a step that runs a loop.
- [ADR-0061](../adr/ADR-0061-a-failed-gate-can-send-its-loop-back-to-an-earlier-step.md): why a failed gate can send its loop back to an earlier step, and what bounds it.
- [ADR-0011](../adr/ADR-0011-gate-integrity.md): why the runner takes a Snapshot before and after each session and each action.
- [ADR-0012](../adr/ADR-0012-runner-settings-in-their-own-file.md): where the attempts, the budget, the tools and `protect` of a step come from.
- [ADR-0020](../adr/ADR-0020-deterministic-work-is-an-action.md): why the actions of a step run after its agent and before its gate.
- [ADR-0021](../adr/ADR-0021-the-engine-owns-the-task-ledger.md): why the engine copies the task file, records the status of each task and writes the handoffs.
- [ADR-0022](../adr/ADR-0022-one-agent-writes-at-a-time.md): why the tasks run one after another.
- [ADR-0025](../adr/ADR-0025-the-runner-reports-through-events.md): why the runner sends events to a Sink and prints nothing.
- [ADR-0054](../adr/ADR-0054-an-attempt-is-a-fresh-session-that-may-get-prompts-of-a-person.md): why each attempt is a new session that starts from its Input, and that a person may prompt it meanwhile.
- [ADR-0045](../adr/ADR-0045-a-person-can-prompt-a-running-agent.md): how a prompt of a person reaches the session, and what the console keeps of it.
