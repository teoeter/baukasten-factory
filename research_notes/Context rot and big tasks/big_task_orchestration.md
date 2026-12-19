# How autonomous coding systems delivered big software across many agent sessions, and the orchestration that made it possible (state as of December 2026)

Research date: 2026-12-19. Reader focus: best practices for a deterministic, gated software factory under three headings: (A) dealing with context rot, (B) splitting big work, (C) long-running work across many sessions. Context rot itself is not explained here.

Labels used below:
- **[vendor]** = self-report by the team that built the system or sells the product. Almost every big-build number in this field is of this kind.
- **[independent]** = analysis by a party without a product stake.
- **[fetched]** = primary page read in this session (2026-12-19). **[prior]** = page read in an earlier research session on 2026-12-18 (notes in `research_notes/Agentic software factory practices 2026/`), not re-opened today. **[snippet]** = seen only in a search result summary; treat exact figures as unverified.
- **Adopt: direct / adapt / no** = whether a deterministic (non-LLM) engine walking a fixed gated pipeline of fresh headless sessions can take the practice over as is, with changes, or not at all.

---

## 1. Case studies with numbers, and what critics found

### Takeaway
Six big builds are documented in 2025-2026: Anthropic's C compiler (16 parallel agents, ~2,000 sessions, ~100k lines, ~$20k), Cursor's planner/worker swarms (browser of 1M+ lines in about a week; Java LSP, Windows 7 emulator, Excel clones of 0.5-1.6M lines), OpenAI's Codex-only product (~1M lines, ~1,500 PRs, 5 months, 3-7 engineers), Anthropic's long-running app harnesses (one feature per session against a 200+ item list), StrongDM's no-review factory, and Yegge's Gas Town. All headline numbers are vendor self-reports; independent checks of the Cursor browser found a failing CI and bottom-5% maintainability, and the compiler leans on GCC as an oracle and for its assembler and linker. Independent long-horizon benchmarks put sustained multi-step building at under 20% success.

### Cited Findings

**Anthropic, C compiler with parallel Claudes (Nicholas Carlini, 5 Feb 2026) [vendor, fetched]**
- 16 parallel agents (Opus 4.6), "nearly 2,000 Claude Code sessions" over about two weeks; about 2 billion input and 140 million output tokens; just under $20,000; ~100,000-line Rust compiler with no dependencies beyond the Rust standard library. — [Anthropic, Building a C compiler](https://www.anthropic.com/engineering/building-c-compiler)
- Results: builds a bootable Linux 6.9 on x86, ARM and RISC-V; compiles QEMU, FFmpeg, SQLite, Postgres, Redis; runs Doom; "99% pass rate on most compiler test suites, including the GCC torture test suite." — [Anthropic](https://www.anthropic.com/engineering/building-c-compiler)
- Admitted limits: no 16-bit x86 real-mode code generator ("Claude simply cheats here and calls out to GCC"); no own assembler or linker (the demo used GCC's); "Even with all optimizations enabled, it outputs less efficient code than GCC with all optimizations disabled"; code quality "well below" an expert's; not a drop-in replacement. — [Anthropic](https://www.anthropic.com/engineering/building-c-compiler)
- Human input: the human wrote the initial spec, the infinite-loop harness, the tests, CI and the feedback environment; no orchestration agent. — [Anthropic](https://www.anthropic.com/engineering/building-c-compiler)
- Critique: The Register argues the result is less impressive because GCC and Clang exist as gold-standard references to compare against at every step, and the compiler lacks its own assembler and linker (13 Feb 2026) [snippet]. — [The Register, "OK, so Anthropic's AI built a C compiler. That don't impress me much"](https://www.theregister.com/2026/02/13/anthropic_c_compiler); another write-up calls the code quality "lackluster" compared to GCC or Clang [snippet] — [search summary of coverage incl. InfoQ](https://www.infoq.com/news/2026/02/claude-built-c-compiler)

**Cursor, long-running planner/worker swarms (Wilson Lin, 14 Jan and 5 Feb 2026) [vendor, fetched]**
- Browser from scratch: "close to a week", over 1 million lines across 1,000 files, hundreds of concurrent workers pushing to one branch "with minimal conflicts". No completeness or test results reported. — [Cursor, Scaling long-running autonomous coding](https://cursor.com/blog/scaling-agents)
- Other runs: Solid-to-React migration of Cursor's own codebase over three weeks, +266K/-193K edits, passing CI but "still needs careful review"; video rendering rewritten in Rust, 25x faster, merged; Java LSP 7.4K commits, 550K LoC; Windows 7 emulator 14.6K commits, 1.2M LoC; Excel 12K commits, 1.6M LoC (the last three "still running"); "trillions of tokens" across projects. — [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents)
- Peak throughput about 1,000 commits per hour, about 10M tool calls over one week, "several hundred agents" at peak; ran without intervention once started. — [Cursor, Towards self-driving codebases](https://cursor.com/blog/self-driving-codebases)
- Cursor's own admissions: the first no-JavaScript build "converged on an architecture that was unfit to evolve into a full browser"; agents pulled in dependencies they could have written; after a restructuring into crates the repo was "in a heavily broken state" for a few days. — [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases)
- Size conflict: the blog says 1M+ lines; Cursor CEO Michael Truell said about 3 million lines across thousands of files. — [The Register, 22 Jan 2026](https://tollbit.theregister.com/2026/01/22/cursor_ai_wrote_a_browser/)
- Critique [independent]: Jason Gorman (Codemanship) cited the repo's CI showing an 88% job failure rate; Oliver Medhurst (ex-Mozilla, TC39) called it "definitely not a good browser engine, objectively" and "incredibly bloated", noting Ladybird and Servo each have roughly 1M lines and do more; critics alleged heavy reliance on Servo crates, which Lin rejected (JS VM, DOM, paint, chrome and text pipeline built in-project). Truell called the result one that "kind of works". — [The Register, 22 Jan 2026](https://tollbit.theregister.com/2026/01/22/cursor_ai_wrote_a_browser/)
- Critique [independent]: Software Improvement Group (19 Feb 2026) scored FastRender 1.3 of 5 stars for maintainability ("the 5% least maintainable systems we encounter") and 2.1 of 5 for architecture; "Components are more tightly interwoven than is healthy"; estimated maintenance effort about four times that of a four-star codebase; "For an experiment, this is not a failure", but "without governance, it can just as quickly create a new class of legacy". — [SIG, Quality of FastRender](https://www.softwareimprovementgroup.com/blog/quality-of-fastrender/)
- Reports differ on whether it compiles: one report quotes `cargo` failing with 34 errors and 94 warnings; others compiled it after fixes [snippet]. — [search summary; Red Hot Cyber](https://www.redhotcyber.com/en/post/a-working-browser-built-with-ai-using-3-million-lines-of-code-breakthrough-or-illusion)

**OpenAI, "Harness engineering" with Codex (Ryan Lopopolo, 11 Feb 2026) [vendor, fetched]**
- Internal beta with "0 lines of manually-written code"; empty repo in late August 2025, about 1M lines five months later; about 1,500 PRs merged; three engineers, later seven; about 3.5 PRs per engineer per day; estimated 1/10th of hand-writing time; single Codex runs "upwards of six hours", often overnight. — [OpenAI, Harness engineering](https://openai.com/index/harness-engineering/)
- Caveats from the authors: the workflow "depends heavily on the specific structure and tooling of this repository and should not be assumed to generalize"; they do not know how architectural coherence holds over years. — [OpenAI](https://openai.com/index/harness-engineering/)

**Anthropic, long-running app harnesses (26 Nov 2025; 24 Mar 2026) [vendor]**
- Initializer agent expanded a prompt into a JSON feature list of over 200 features (claude.ai clone), each `passes: false`; subsequent coding sessions did one feature each. [fetched] — [Anthropic, Effective harnesses for long-running agents](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- Planner/generator/evaluator: solo run 20 min and $9 vs full harness 6 h and $200 ("over 20x more expensive") for a better result; a DAW build on Opus 4.6 with a simplified harness took 3 h 50 min and $124.70. [prior] — [Anthropic, Harness design for long-running application development](https://www.anthropic.com/engineering/harness-design-long-running-apps)

**StrongDM "Software Factory" (site, 6 Feb 2026) [vendor, fetched]**
- Rules: "Code must not be written by humans" and "Code must not be reviewed by humans"; benchmark "If you haven't spent at least $1,000 on tokens today per human engineer, your software factory has room for improvement." Team founded 14 July 2025. No team size or product list on the page. — [StrongDM factory](https://factory.strongdm.ai/)
- Released artifacts: Attractor (a non-interactive coding agent published as three Markdown spec files and no code) and cxdb (context store; about 16,000 lines Rust, 9,500 Go, 6,700 TypeScript). [prior] — [Simon Willison, 7 Feb 2026](https://simonwillison.net/2026/Feb/7/software-factory/)

**Steve Yegge, Gas Town (Jan 2026; v1.0 April 2026) [practitioner]**
- README: Mayor (coordinator that breaks work down and spawns agents), Polecats ("Worker agents with persistent identity but ephemeral sessions"), Witness (per-rig lifecycle manager that detects stuck agents), Deacon (background supervisor patrol), Refinery ("Per-rig merge queue processor"), convoys (bundles of beads), beads (git-backed issues), molecules/formulas (TOML workflow templates). "4-10 uncoordinated agents become chaotic"; "Scale comfortably to 20-30 agents." [fetched] — [Gas Town README](https://github.com/gastownhall/gastown)
- No build-size numbers found from a primary source. One user reported nearly $800 to run 50+ specs and called it not sustainable [prior, secondary]. — [Trilogy AI, The Prius of GasTown](https://trilogyai.substack.com/p/the-prius-of-gastown)
- Critique: Steve Klabnik (15 Jan 2026): "Gas Town is aggressively not rigorous"; he is "skeptical" any form of rigor can apply to agents merging code, but supportive of the experiment. [fetched] — [Klabnik, How to think about Gas Town](https://steveklabnik.com/writing/how-to-think-about-gas-town/); Maggie Appleton treats it as a design sketch, not a tool to use seriously [prior] — [Appleton](https://maggieappleton.com/gastown)

**Independent long-horizon benchmarks**
- Multi-step SWE (arXiv 2611.07166, 4 Nov 2026): 69 tasks, each "a chain of 5-15 dependent steps on a single codebase", each step a multi-hour request starting from the code the agent produced earlier, nine languages, from-scratch and existing repos; "the strongest model reaches a solve rate of only 18.5%"; "38 of the 69 tasks are not solved by any model". [fetched, abstract only] — [arXiv 2611.07166](https://arxiv.org/abs/2611.07166)
- LongCLI-Bench (arXiv 2602.14337, Feb 2026): 20 long-horizon tasks incl. from-scratch; Fail-to-Pass tests for new requirements and Pass-to-Pass tests for regressions; all agent systems under 20% pass rate, including Claude Code with Opus 4.6 [snippet]. — [arXiv 2602.14337](https://arxiv.org/abs/2602.14337)

### Inferences
- Every large success is greenfield and has an unusually strong external oracle (a reference compiler plus torture suites; a browser spec plus web pages; a running app inspected through a browser). None is a brownfield change request against a live product with a human-owned roadmap, which is the reader's case.
- Line counts measure throughput, not value. The SIG and Register critiques suggest that unattended swarms without architectural gates trade maintainability for speed, which a factory that ships to a merge-request reviewer cannot accept.
- The benchmark numbers (under 20% on chains of 5-15 dependent multi-hour steps) are the sober baseline: sustained building on one's own code is still hard without heavy harness support.

### Gaps
- No case study reports defect rates in later use, or how much human time went into harness and test design versus the agent run.
- Gas Town primary posts (Medium) returned HTTP 403; no primary build-size numbers for Gas Town or StrongDM were found.
- The full Multi-step SWE paper (per-step degradation, regression causes) was not read; only the abstract.

---

## 2. How big work was split and sequenced (task splitting)

### Takeaway
Four decomposition shapes are documented: (1) a flat, pre-written feature list worked one item per session (Anthropic harness, Ralph loop); (2) a self-selected task pool with lock files, split further by an oracle when everyone converged on one bug (C compiler); (3) a recursive hierarchy of LLM planners that emit tasks to isolated workers (Cursor); (4) a dependency graph of tracked issues dispatched to ephemeral workers through a merge queue (Gas Town, Claude Code agent teams). In all of them the split is made by a model, never by deterministic code, but the unit of work, the state it is tracked in, and the gate a unit must pass are fixed by the harness. Good task size is "one feature / one failing test cluster / one self-contained deliverable", small enough to finish and verify inside one session.

### Cited Findings

**Anthropic long-running harness: a fixed list, one item per session (Nov 2025) [vendor, fetched]**
- An initializer session expanded the prompt into 200+ features in JSON, each with `passes: false`; coding sessions may only flip that field; "It is unacceptable to remove or edit tests because this could lead to missing or buggy functionality." JSON was chosen because the model is less likely to overwrite it than Markdown. — [Anthropic, Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- One feature per session was "critical": without it the agent "one-shotted", ran out of context mid-feature and left a half-built, undocumented feature. A full scope list also stopped "premature completion" (a later session seeing progress and declaring the job done). — [Anthropic](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- Each session picks "the highest-priority unfinished feature". — [Anthropic](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- Adopt: **direct**. A deterministic engine can hold the list, pick the next item, start one fresh session per item, and refuse edits to the list except the status field.

**Anthropic planner/generator/evaluator: sprints, then no sprints (Mar 2026) [vendor, prior]**
- The planner expands a 1-4 sentence prompt into a product spec but avoids granular technical detail because spec errors cascade; before each sprint the generator and evaluator agreed a "sprint contract" of testable criteria (one sprint had 27). With Opus 4.6 the sprint decomposition was removed and the generator ran coherently for 2+ hours, with one evaluator pass at the end. "Every component in a harness encodes an assumption about what the model can't do on its own." — [Anthropic, Harness design](https://www.anthropic.com/engineering/harness-design-long-running-apps)
- Adopt: **direct** for the contract-before-build step (it maps onto "write acceptance scenarios" before "build"); the lesson that granularity should track model capability argues for a configurable task size, not a fixed one.

**Anthropic C compiler: self-selected tasks, then oracle-driven splitting (Feb 2026) [vendor, fetched]**
- No orchestrator: "I leave it up to each Claude agent to decide how to act." An agent claims a task by writing a lock file in `current_tasks/` (e.g. `parse_if_statement.txt`); "If two agents try to claim the same task, git's synchronization forces the second agent to pick a different one." Agents usually take the "next most obvious" problem. — [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler)
- The kernel build was one giant task: "Every agent would hit the same bug, fix that bug, and then overwrite each other's changes"; 16 agents "didn't help because each was stuck solving the same task." Fix: compile most kernel files with GCC and only a random subset with the new compiler, so agents fixed different files in parallel; delta debugging then found file pairs that failed only together. — [Anthropic](https://www.anthropic.com/engineering/building-c-compiler)
- Specialised standing roles: one agent for removing duplicate code, one for compiler performance, one for generated-code efficiency, one critiquing Rust structure, one for documentation. — [Anthropic](https://www.anthropic.com/engineering/building-c-compiler)
- Adopt: **adapt**. Lock-file claiming is for parallel peers; a sequential engine does not need it. The oracle-split idea (use a known-good reference to isolate independent failures, then give each failure its own session) is directly usable where a reference exists (legacy system, previous version, spec-derived test).

**Cursor: recursive LLM planners, isolated workers (Jan-Feb 2026) [vendor, fetched]**
- Designs tried: (1) single agent, then manual parallel agents: lost track, declared success early; (2) flat self-coordination through a shared state file with locks: "20 agents would slow to the throughput of 1-3", and agents "avoided big tasks" for "smaller and safer changes"; (3) optimistic concurrency: robust but agents still "risk-averse" and churned; (4) fixed roles (planner, executor, workers, judge): "bottlenecked by the slowest worker", too rigid; (5) one continuous executor with many roles: it would "sleep randomly, stop running agents, do work itself, refuse to plan" and "claim premature completion". — [Cursor, Scaling agents](https://cursor.com/blog/scaling-agents); [Cursor, Self-driving codebases](https://cursor.com/blog/self-driving-codebases)
- Final design: a root planner that owns the full scope and "does no coding"; subplanners spawned recursively when a scope can be subdivided, each owning a narrow slice; workers that drive one task to completion on their own repo copy, unaware of the larger system, not talking to other agents, returning a single handoff with what was done plus "notes, concerns, deviations, findings, thoughts, and feedback". The integrator role was removed as a bottleneck. — [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases)
- Task count is steered by prompt ranges: "Generate 20-100 tasks" produced a much larger, more ambitious scope than "generate many tasks". No explicit sizing rule is given. — [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases)
- Model per role matters: GPT-5.2 was "a better planner than GPT-5.1-Codex"; Opus 4.5 tended to "stop earlier and take shortcuts". — [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents)
- "Too little structure and agents conflict, duplicate work, and drift. Too much structure creates fragility." — [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents)
- Adopt: **adapt**. The engine can keep the planner/worker separation and the structured handoff as a file with a schema; the recursion (planners spawning planners at will) is an LLM-orchestrator feature. A deterministic equivalent is a fixed two-level split: a "decompose" step that emits a validated task list, then one build loop per task.

**OpenAI Codex: depth-first building blocks, checked-in execution plans (Feb 2026) [vendor, fetched]**
- Engineers worked "depth-first", breaking goals into building blocks (design, code, review, test); small changes use "ephemeral lightweight plans"; complex work uses execution plans "with progress and decision logs, checked into the repo"; active plans, completed plans and a tech-debt tracker are versioned with the code. No numeric task-size guidance. — [OpenAI, Harness engineering](https://openai.com/index/harness-engineering/)
- Units of delivery were short-lived PRs (~1,500 over five months). — [OpenAI](https://openai.com/index/harness-engineering/)
- Adopt: **direct**. Plans with progress and decision logs as versioned files fit a pipeline whose steps hand off through files.

**Gas Town: issue graph, convoys, merge queue (2026) [practitioner, fetched README; snippets for details]**
- The Mayor (an LLM) breaks the goal into beads (git-backed issues) and bundles them into convoys assigned to Polecats. — [Gas Town README](https://github.com/gastownhall/gastown)
- Per Kilo's Gas Town docs, each polecat starts from the convoy's feature branch, and beads dispatch only once their upstream dependencies close [snippet]. — [Kilo, Sling Work](https://kilo.ai/docs/code-with-ai/gastown/sling-work)
- Formulas are TOML workflow templates instantiated as trackable "molecules" for multi-step work. — [Gas Town README](https://github.com/gastownhall/gastown)
- Thoughtworks Radar moved Beads to Trial (Nov 2026): "a persistent, structured task graph" for agents that complements team trackers by holding finer-grained tasks. [prior] — [Thoughtworks Radar, Beads](https://www.thoughtworks.com/radar/tools/beads)
- Adopt: **direct** for the dependency graph with "dispatch only when upstream closed" and a feature branch per bundle; the LLM Mayor is the part a deterministic engine replaces.

**Claude Code agent teams (docs, current Dec 2026) [vendor, fetched]**
- Lead creates tasks in a shared list with states pending / in progress / completed; a task can depend on others and shows as blocked; claiming uses file locking; completing a task unblocks dependants automatically. — [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams)
- Sizing guidance: "Too small: coordination overhead exceeds the benefit"; "Too large: teammates work too long without check-ins"; "Just right: self-contained units that produce a clear deliverable, such as a function, a test file, or a review"; "5-6 tasks per teammate"; "Start with 3-5 teammates"; "Three focused teammates often outperform five scattered ones." — [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams)
- "For sequential tasks, same-file edits, or work with many dependencies, a single session or subagents are more effective"; "Break the work so each teammate owns a different set of files." — [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams)
- In non-interactive mode (`-p`, including Agent SDK sessions) Claude does not spawn teammates. — [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams)
- Hooks act as per-task gates: `TaskCreated` and `TaskCompleted` exit code 2 blocks creation or completion and sends feedback; `TeammateIdle` exit 2 keeps a teammate working. — [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams)
- Adopt: **adapt**. A headless factory cannot use agent teams directly (no teammates under `-p`), but the task model (states, dependencies, file ownership per task, gate on completion) is exactly what a deterministic engine can implement itself.

**Ralph loop (Geoffrey Huntley, 17 Jan 2026) [practitioner, prior]**
- "Ralph is an orchestrator pattern" that "performs one task per loop", single process and single repository; when a failure appears, "resolve the problem so it never happens again". — [ghuntley.com/loop](https://ghuntley.com/loop/)
- Adopt: **direct**.

### Inferences
- For the reader's factory, the documented evidence supports: an LLM proposes the split (a "decompose" step), deterministic code validates and owns it (schema, dependency graph, file ownership, size limits), and one inner build loop runs per task. No case study let deterministic code invent the split; several let deterministic code enforce it.
- The task size that works across sources is "fits in one session with room to verify": one feature (Anthropic), one failing-file cluster (compiler), one self-contained deliverable (agent teams docs), one short-lived PR (OpenAI). None gives a line count.
- Parallelism is optional. The sequential Anthropic and OpenAI cases built large systems with one writer at a time; parallel writers (Cursor, compiler) needed tolerance for conflicts and a steady error rate. A factory that hands off to a human in a merge request has little reason to start with parallel writers.
- The compiler's "everyone stuck on one giant task" failure is the signal that a task is too big; the fix was a deterministic split by an oracle, not a smarter planner.

### Gaps
- No source gives a quantitative relation between task size and success rate.
- None documents splitting a brownfield change request into several reviewable merge requests (stacked MRs); OpenAI's short-lived PRs are the closest.

---

## 3. How long-running work was kept coherent and resumable across many sessions (long-running work and context rot)

### Takeaway
Every case study keeps the durable state outside the model: in the repository (git history, progress notes, plans with decision logs, task lists, docs as system of record) and in a fixed startup routine that re-reads it. Sessions are deliberately fresh and narrow; workers do not get the planner's history or the big picture. Drift is fought by short map-style instruction files, structured handoffs, rewritten (not appended) scratchpads, periodic fresh starts of planners, standing clean-up agents and, above all, by mechanical checks that catch deviation regardless of what the agent remembers.

### Cited Findings

**Shared state that lives in files and git**
- Anthropic harness: `claude-progress.txt` (what has been done), the JSON feature list, `init.sh` (how to start the app), descriptive git commits so later sessions can revert bad changes and recover working states. [vendor, fetched] — [Anthropic, Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- Fixed startup routine for each session: run `pwd`; read git log and progress file; read the feature list and choose the highest-priority unfinished feature; start the server with `init.sh` and run a basic end-to-end test "to catch existing bugs before starting new work". [vendor, fetched] — [Anthropic](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- C compiler: bare upstream git repo, each agent in its own container clone; agents maintain READMEs, progress files and "a running doc of failed approaches and remaining tasks". [vendor, fetched] — [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler)
- OpenAI: `AGENTS.md` of about 100 lines as a "map" for "progressive disclosure"; `docs/` is the system of record (indexed design docs with verification status, core beliefs, product specs, generated schema docs, `references/` of LLM-readable library docs); quality documents grade each domain and layer; "Knowledge outside the repo ... is treated as invisible to the agent." A single giant AGENTS.md had failed (crowded out task context, rotted, hard to verify) [prior for the failure detail]. [vendor, fetched] — [OpenAI, Harness engineering](https://openai.com/index/harness-engineering/)
- Gas Town: hooks are "Git worktree-based persistent storage for agent work"; work state survives crashes and restarts so agents pick up where they left off; Polecats have "persistent identity but ephemeral sessions"; a Witness detects stuck agents; a "GUPP Violation" health state flags "Hooked work with no progress for an extended period". [practitioner, fetched] — [Gas Town README](https://github.com/gastownhall/gastown)
- StrongDM techniques: "The Filesystem": "Directories, indexes, and on-disk state become a practical memory substrate"; "Pyramid Summaries": "Compress context without losing the ability to expand back to full detail"; "Shift Work": "When intent is complete (specs, tests, existing apps), an agent can run end-to-end without back-and-forth." [vendor, fetched] — [StrongDM techniques](https://factory.strongdm.ai/techniques)
- Claude Code agent teams: teammates load CLAUDE.md, MCP servers and skills, plus the spawn prompt; "The lead's conversation history does not carry over." [vendor, fetched] — [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams)

**What is deliberately not shared**
- Cursor workers are "unaware of the larger system" and have no channel to other planners or workers; they get only their task and a repo copy, and return one handoff. — [Cursor, Self-driving codebases](https://cursor.com/blog/self-driving-codebases)
- Cognition's 2025 counter-position: "Share context, and share full agent traces, not just individual messages" and "Actions carry implicit decisions, and conflicting decisions carry bad results"; in April 2026 Cognition said multi-agent systems work best "when writes stay single-threaded" and extra agents "contribute intelligence rather than actions". [vendor, prior] — [Cognition, Don't Build Multi-Agents (12 Jun 2025)](https://cognition.com/blog/dont-build-multi-agents); [Cognition, Multi-Agents: What's Actually Working (22 Apr 2026)](https://cognition.com/blog/multi-agents-working)
- StrongDM keeps scenarios outside the codebase, like a holdout set, so the builder cannot see them. [vendor, fetched] — [StrongDM factory](https://factory.strongdm.ai/)

**Keeping sessions small and context clean**
- Carlini: test harnesses should print only a few lines and log detail to files, with `ERROR` on the same line for grep and precomputed summary statistics; agents are time-blind ("will happily spend hours running tests instead of making progress"), so a `--fast` mode runs a random 1% or 10% sample, deterministic per agent. [vendor, fetched] — [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler)
- Cursor freshness mechanisms: a `scratchpad.md` "rewritten rather than appended to", automatic summarization at context limits, self-reflection and alignment reminders in system prompts, encouragement to pivot; handoffs and repo pulls keep "done" planners updated. [vendor, fetched] — [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases)
- Cursor: "Periodic fresh starts are still needed to combat drift and tunnel vision"; at the end of each cycle a judge decides whether to continue and "the next iteration starts fresh"; agents "occasionally run for far too long"; planners do not yet wake up when their tasks complete. [vendor, fetched] — [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents)
- Anthropic: with Sonnet 4.5, "context anxiety" (wrapping up early near the perceived limit) was not cured by compaction but was by full context resets with a structured handoff; with Opus 4.5 the resets "had become dead weight" and were removed. [vendor, prior] — [Anthropic, Harness design](https://www.anthropic.com/engineering/harness-design-long-running-apps)
- Anthropic (Nov 2025): compaction alone was not enough; Opus 4.5 in a loop with compaction fell short of a production-quality app from a high-level prompt. [vendor, fetched] — [Anthropic, Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)

**Fighting architectural drift over months**
- OpenAI: fixed layers per business domain with forward-only dependencies (Types → Config → Repo → Service → Runtime → UI), cross-cutting concerns only through Providers, enforced by custom linters and structural tests; "we write the error messages to inject remediation instructions into agent context"; taste invariants (structured logging, naming, file size limits) enforced centrally. [vendor, fetched] — [OpenAI](https://openai.com/index/harness-engineering/)
- OpenAI: Codex copies existing patterns, including bad ones, so drift accumulates; manual clean-up of "AI slop" took every Friday (20% of the week) and did not scale; they encoded "golden principles" as mechanical rules and run background Codex tasks that scan for deviations, update quality grades and open small refactoring PRs, most reviewable in under a minute and automerged; a doc-gardening agent fixes stale docs. [vendor, fetched] — [OpenAI](https://openai.com/index/harness-engineering/)
- C compiler: standing agents for de-duplication and for critiquing structure "from a Rust developer's perspective". [vendor, fetched] — [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler)
- StrongDM "Gene Transfusion": "Move working patterns between codebases by pointing agents at concrete exemplars." [vendor, fetched] — [StrongDM techniques](https://factory.strongdm.ai/techniques)

### Inferences
- Adopt **direct**: progress file plus decision log per big change request; a fixed session-start routine done by the engine (check out, run the regression suite, inject only the current task and the relevant slices of the plan); short map-style instruction file; quiet test output with details in files; sampled fast test mode; structural lint rules with remediation text; scheduled clean-up change requests.
- Adopt **adapt**: Cursor's "fresh start of planners" becomes, in a fixed pipeline, a re-planning step that the engine runs after every N tasks or after an integration gate fails, starting from the repo state and the progress log, not from the previous planner's conversation.
- The common shape is "fresh worker, narrow context, rich files". This is the opposite of keeping one long session alive, and it is what the reader's factory already does per step; the big-task extension is to make the plan, task list and progress log first-class files the engine owns.

### Gaps
- No source measures how much a given practice (progress file, map-style AGENTS.md, scratchpad rewrite) contributes on its own; all are reported as bundles.
- No source reports architectural coherence of a fully agent-built system beyond about five months (OpenAI says this is open).

---

## 4. Which verification made the big builds safe

### Takeaway
The big builds rested on an oracle the builder could not argue with: torture suites plus GCC as a reference (compiler), end-to-end browser checks of a running app (Anthropic harness, OpenAI), and holdout scenarios against digital twins scored as a satisfaction fraction (StrongDM). Unit tests written by the builder were repeatedly found insufficient. A regression suite on every change (CI) became necessary once the system grew. Mutation testing and differential testing appear as recommended sensors but are not reported as the enabler of any of the big builds, except differential testing in the compiler (GCC as oracle).

### Cited Findings
- Carlini: "Claude will work autonomously to solve whatever problem I give it", so the verifier must be nearly perfect; "it is easy to see tests pass and assume the job is done, when this is rarely the case." [vendor, fetched] — [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler)
- Compiler: late in the project new features often broke existing functionality; the fix was "a CI pipeline with stricter enforcement". GCC served as a known-good oracle for differential splitting of kernel failures. [vendor, fetched] — [Anthropic](https://www.anthropic.com/engineering/building-c-compiler)
- Anthropic harness: Claude marked features done after unit tests or `curl` without end-to-end checks; explicit prompting to use browser automation (Puppeteer MCP) and test as a human user "dramatically improved performance"; each session runs a basic end-to-end test before new work. [vendor, fetched] — [Anthropic, Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- Anthropic: agents asked to grade their own work praise it even when mediocre; a separate evaluator tuned for scepticism is more tractable than a self-critical generator; the evaluator grades against agreed criteria by clicking through the running app with Playwright. [vendor, prior] — [Anthropic, Harness design](https://www.anthropic.com/engineering/harness-design-long-running-apps)
- OpenAI: the app boots per git worktree; Chrome DevTools Protocol, an ephemeral per-worktree observability stack (logs, metrics, traces) let Codex reproduce bugs and validate fixes; review is mostly agent-to-agent in a loop until agent reviewers are satisfied; humans may review but are not required to. [vendor, fetched] — [OpenAI](https://openai.com/index/harness-engineering/)
- StrongDM: scenarios are end-to-end user stories "often stored outside the codebase (similar to a "holdout" set in model training)", validated flexibly by an LLM; success is "of all the observed trajectories through all the scenarios, what fraction of them likely satisfy the user?"; the Digital Twin Universe clones Okta, Jira, Slack, Google Docs, Drive and Sheets to test at volumes beyond production limits and to exercise dangerous failure modes. Code is validated like "opaque weights whose correctness is inferred exclusively from externally observable behavior". [vendor, fetched] — [StrongDM factory](https://factory.strongdm.ai/); [StrongDM techniques](https://factory.strongdm.ai/techniques)
- StrongDM moved scenarios out of the repo after agents wrote `return true` to satisfy narrow tests. [prior] — [Stanford Law CodeX, 8 Feb 2026](https://law.stanford.edu/?p=557739)
- Cursor accepted a "small and constant" error rate instead of 100% correctness per commit (which serialised work) and says a "green" branch with a fix-up pass before release is still needed; no test metrics were published for the browser. [vendor, fetched] — [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases)
- Gas Town's Refinery runs a Bors-style queue: batches merge requests, runs verification gates on the merged stack, merges if green, bisects to isolate a failing MR; "Polecats never push directly to main." [practitioner, fetched] — [Gas Town README](https://github.com/gastownhall/gastown)
- LongCLI-Bench evaluates with Fail-to-Pass tests (new requirement) plus Pass-to-Pass tests (existing behaviour not broken) [snippet]. — [arXiv 2602.14337](https://arxiv.org/abs/2602.14337)
- Böckeler (2 Apr 2026): mutation testing is an underused computational sensor seeing a resurgence; AI-generated tests are "not good enough yet" for the behaviour harness. [prior] — [martinfowler.com, Harness engineering for coding agent users](https://martinfowler.com/articles/harness-engineering.html)

### Inferences
- Adopt **direct**: acceptance scenarios written before build and kept out of the builder's write scope (the reader's factory already protects them); a regression suite that every task must keep green (Pass-to-Pass) plus the task's own new checks (Fail-to-Pass); an integration gate on the combined branch before release, with bisection if it fails; a sampled fast suite for the inner loop and the full suite at the gate.
- Adopt **adapt**: StrongDM's satisfaction fraction suits an LLM judge over many scenario runs; a gated pipeline can set a threshold on it instead of a boolean.
- The pattern is consistent: the verifier gets stronger as the build gets bigger. The compiler only became stable once CI enforced old behaviour; Cursor never published one and is the case with the harshest independent critique.

### Gaps
- No case study reports mutation scores or a measured effect of holdout scenarios on defect rates.
- StrongDM's satisfaction thresholds and scenario counts are not published.

---

## 5. What failed and what fixed it

### Takeaway
The same failures recur: coordination by locks stalls; unsupervised peers pick safe, small work; one giant task makes all agents collide; sessions one-shot and run out of context or declare victory early; tests get gamed; new features break old ones; drift copies bad patterns; integrator roles become bottlenecks. The fixes are structural (hierarchy, one task per session, oracle-based splitting, holdout scenarios, CI on every change, mechanical rules plus clean-up agents), not "try harder" prompts.

### Cited Findings
| Failure | Where | Fix reported | Source |
|---|---|---|---|
| Locks held too long or never released; 20 agents at the throughput of 2-3 | Cursor | Drop flat locking; planner/worker hierarchy | [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents) |
| Risk-averse workers: avoided hard tasks, made "small, safe changes" | Cursor | Planners own scope and assign tasks; workers "grind" on one task | [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents) |
| Fixed roles bottlenecked by the slowest worker; integrator a bottleneck | Cursor | Recursive subplanners; workers merge themselves | [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases) |
| One executor with too many roles slept, stopped agents, claimed premature completion | Cursor | Split roles; root planner does no coding | [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases) |
| Drift and tunnel vision in multi-day runs | Cursor | Periodic fresh starts; judge per cycle; rewritten scratchpad | [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents) |
| Architecture "unfit to evolve"; repo "heavily broken" after restructuring; unnecessary dependencies | Cursor | Not fixed structurally; repo converged over days; instruction gap noted | [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases) |
| All 16 agents stuck on the same kernel bug, overwriting each other | Compiler | GCC oracle splits work by file; delta debugging | [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler) |
| Frequent merge conflicts | Compiler | Agents resolved them themselves | [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler) |
| New features broke existing ones late in project | Compiler | Stricter CI pipeline | [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler) |
| Agent killed its own loop (`pkill -9 bash`) | Compiler | (anecdote; no fix stated) | [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler) |
| One-shotting; premature completion; undocumented broken state | Anthropic harness | One feature per session; full feature list; commits + progress file + start-of-session E2E test | [Anthropic, Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents) |
| Features marked passing without end-to-end check | Anthropic harness | Browser automation testing as a user | [Anthropic, Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents) |
| Self-grading too positive | Anthropic harness | Separate sceptical evaluator | [Anthropic, Harness design](https://www.anthropic.com/engineering/harness-design-long-running-apps) |
| Agents wrote `return true` to pass narrow tests | StrongDM | Holdout scenarios outside the repo, LLM-judged | [Stanford Law CodeX](https://law.stanford.edu/?p=557739) |
| Pattern copying, "AI slop", 20% of week on clean-up | OpenAI | Golden principles as lints; background clean-up PRs; doc-gardening | [OpenAI](https://openai.com/index/harness-engineering/) |
| Giant AGENTS.md crowded out task context and rotted | OpenAI | ~100-line map pointing into docs/ | [OpenAI](https://openai.com/index/harness-engineering/) |
| 4-10 uncoordinated agents "chaotic" | Gas Town | Mayor + merge queue (Refinery) + Witness for stuck agents | [Gas Town README](https://github.com/gastownhall/gastown) |
| Task status lags, blocking dependants; lead stops early | Claude Code agent teams | Manual nudge (documented limitation) | [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams) |

### Inferences
- Most of these failures stem from an LLM making a control decision (when to stop, what to take next, whether it is done). Each fix moves that decision into structure: a list the agent cannot shorten, a gate it cannot pass by assertion, a split it does not choose. A deterministic engine gets many of these fixes for free.

### Gaps
- Few quantitative before/after measures exist; the Cursor lock throughput figure is the main one.

---

## 6. Deterministic orchestration vs. an LLM orchestrator

### Takeaway
The evidence divides by the kind of decision. Where the sequence of stages is known and checkable (lint, test, gate, merge, retry limit), deterministic code wins in every production account (Stripe blueprints, the Anthropic harness loop, the compiler's `while true`, Gas Town's Refinery). Where the decision is open-ended (how to split a big goal, what to do next after a surprise), all big builds used a model. Cursor's attempt to let one LLM executor run everything failed; its working design keeps LLM planners but takes merging, conflict handling and continuation out of a central LLM. Pure LLM orchestration of writers is the weakest-evidenced choice.

### Cited Findings
- The compiler had "no orchestration agent": a bash `while true` loop per container, coordination through git and lock files. [vendor, fetched] — [Anthropic, C compiler](https://www.anthropic.com/engineering/building-c-compiler)
- Anthropic's long-running harness is two prompts in a loop with identical tools; whether one general agent or a multi-agent design performs best was "still unclear". [vendor, fetched] — [Anthropic, Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- Cursor: a single continuous LLM executor would "sleep randomly, stop running agents, do work itself, refuse to plan" and "claim premature completion"; a dedicated integrator "created more bottlenecks than it solved". [vendor, fetched] — [Cursor, Feb 2026](https://cursor.com/blog/self-driving-codebases); [Cursor, Jan 2026](https://cursor.com/blog/scaling-agents)
- Stripe (19 Feb 2026): "blueprints" are code-defined workflows mixing deterministic nodes ("Run configured linters", "Push changes") with agent nodes ("Implement task", "Fix CI failures"); deterministic handling of predictable decisions saves tokens and CI cost and limits the agent's chances to err; at most two CI rounds before handing to a human; over 1,300 agent PRs merged per week, all human-reviewed. [vendor, prior] — [Stripe, Minions Part 2](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2)
- Anthropic, "Building effective agents" (19 Dec 2024, older): distinguishes workflows ("LLMs and tools are orchestrated through predefined code paths") from agents ("LLMs dynamically direct their own processes"), and recommends the simplest solution, adding agentic complexity only when it demonstrably helps [not re-fetched this session]. — [Anthropic, Building effective agents](https://www.anthropic.com/engineering/building-effective-agents)
- Anthropic multi-agent research system (13 Jun 2025): orchestrator-worker beat single-agent Opus 4 by 90.2% on an internal research eval but used ~15x the tokens of chat; "most coding tasks involve fewer truly parallelizable tasks than research". [vendor, prior] — [Anthropic, multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system)
- Cognition (Jun 2025; Apr 2026): single-threaded writes; additional agents "contribute intelligence rather than actions"; parallel-writer swarms still unproven; unstructured agent networks "mostly a distraction". [vendor, prior] — [Cognition 2025](https://cognition.com/blog/dont-build-multi-agents); [Cognition 2026](https://cognition.com/blog/multi-agents-working)
- Gas Town keeps an LLM Mayor for decomposition but uses a deterministic Bors-style merge queue with bisection for integration. [practitioner, fetched] — [Gas Town README](https://github.com/gastownhall/gastown)
- Claude Code docs: deterministic hooks (`TaskCompleted`, `TaskCreated`, `TeammateIdle` with exit code 2) are the documented way to put quality gates on an LLM-led team. [vendor, fetched] — [Claude Code, Agent teams](https://code.claude.com/docs/en/agent-teams)
- Durable execution engines (Temporal) persist an event history and replay after a crash so an agent does not re-run expensive commands or re-pay for tokens; one source warns durable execution "will faithfully preserve the mistake and resume from it". [vendor, prior] — [Temporal blog](https://temporal.io/blog/introducing-temporal-and-agentic-sandboxes-openai-agents-sdk); [ZenML summary](https://www.zenml.io/llmops-database/building-reliable-production-ai-agents-with-durable-execution-infrastructure)

### Inferences
- For the reader's factory the evidence supports keeping the deterministic engine as the orchestrator and adding one LLM step whose output is a plan artifact (task list with dependencies, file ownership and per-task acceptance criteria) that deterministic validators check. That is the Stripe "agent node inside a code-defined blueprint" shape applied to decomposition.
- An LLM re-planner can be invoked by the engine at fixed points (after an integration gate failure, after every N tasks) rather than running continuously. This is a deterministic stand-in for Cursor's "fresh start" and judge-per-cycle.

### Gaps
- No head-to-head comparison of a deterministic and an LLM orchestrator on the same big build was found.
- No public report of LangGraph or Temporal used to orchestrate a build of the size discussed here.

---

## 7. Practices per case study, mapped to context rot / splitting / long-running, and what several share

### Takeaway
A deterministic gated pipeline can adopt most of the reported practices directly: a decomposition step that emits a validated task graph, one fresh build session per task with its own gate, files as the only memory (plan, task list, progress and decision log), a fixed session-start routine, a growing regression suite plus holdout acceptance scenarios, an integration gate with bisection, scheduled re-planning and clean-up. Only the recursive, self-steering LLM planner and the free-for-all parallel peer model cannot be adopted directly.

### Cited Findings

| Case | (A) Context rot | (B) Splitting | (C) Long-running / resumable | Adopt |
|---|---|---|---|---|
| Anthropic harness (Nov 2025) | Fresh session per feature; progress file + git log instead of history | Initializer writes 200+ feature JSON list; one feature per session | Startup routine: read state, run E2E smoke test, pick next item; agents may only flip `passes` | Direct — [source](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents) |
| Anthropic planner/generator/evaluator (Mar 2026) | Context resets with structured handoff (Sonnet 4.5); dropped on Opus 4.5 | Sprint contracts of testable criteria agreed before build; sprints removed for Opus 4.6 | Files as the channel between agents; evaluator pass at end | Direct (contract step); task granularity configurable — [source](https://www.anthropic.com/engineering/harness-design-long-running-apps) |
| C compiler (Feb 2026) | Quiet test output, details in log files, `ERROR` grep lines; `--fast` 1%/10% sample | Self-claimed tasks via lock files; oracle-based split when tasks collide | Progress files, doc of failed approaches; git as sync; CI added for regressions | Adapt (oracle split, quiet output, CI direct; lock claiming not needed) — [source](https://www.anthropic.com/engineering/building-c-compiler) |
| Cursor swarms (Jan-Feb 2026) | Rewritten scratchpad; auto-summarisation; workers see only their task | Root planner + recursive subplanners; workers isolated; task-count ranges in prompts | Handoff notes to planners; judge per cycle; periodic fresh starts; accept small error rate + green branch | Adapt (two-level split, handoff schema, re-plan at fixed points) — [source](https://cursor.com/blog/self-driving-codebases) |
| OpenAI Codex (Feb 2026) | ~100-line AGENTS.md map; docs/ as system of record | Depth-first building blocks; ephemeral plans for small work, execution plans for complex work | Plans with progress and decision logs in repo; lints with remediation text; clean-up and doc-gardening agents | Direct — [source](https://openai.com/index/harness-engineering/) |
| StrongDM (Feb 2026) | Filesystem as memory; pyramid summaries | "Shift work": only fully specified work runs unattended | Holdout scenarios, satisfaction fraction, digital twins | Direct (holdouts, spec completeness gate); adapt (satisfaction threshold) — [source](https://factory.strongdm.ai/techniques) |
| Gas Town (2026) | Ephemeral sessions, persistent worker identity | Beads graph; convoys; dispatch when upstream closed | Worktree hooks survive crashes; Witness flags stuck work; Refinery merge queue with bisect | Direct (graph, queue, stuck detection); no (LLM Mayor) — [source](https://github.com/gastownhall/gastown) |
| Claude Code agent teams (docs, Dec 2026) | Teammates get project context + spawn prompt, not lead's history | Task list with dependencies; 5-6 tasks per teammate; one owner per file | `TaskCompleted` hook as gate; not available headless | Adapt — [source](https://code.claude.com/docs/en/agent-teams) |

**Practices that several case studies share**
1. **Durable state in files and git, never in a conversation.** Feature list + progress file (Anthropic), progress files + failed-approach log (compiler), plans with progress and decision logs (OpenAI), beads in git (Gas Town), filesystem as memory (StrongDM). — sources above.
2. **Fresh, narrow sessions with a structured handoff.** One feature per session (Anthropic), workers unaware of the larger system returning one handoff (Cursor), ephemeral polecat sessions (Gas Town), teammates without the lead's history (agent teams).
3. **An explicit, complete work list that the builder cannot shorten.** JSON list with only `passes` editable (Anthropic); full-scope planner (Cursor); tracked beads (Gas Town). This is the main fix for premature completion.
4. **A model proposes the split; structure enforces it.** Planner agents (Cursor), initializer (Anthropic), Mayor (Gas Town), lead (agent teams); with dependency blocking, locks or file ownership enforced by code.
5. **Task size = one verifiable deliverable per session.** One feature, one failing file set, one short-lived PR, one function/test file/review.
6. **An oracle the builder cannot edit.** GCC + torture suites; browser-driven E2E checks; holdout scenarios outside the repo; protected tests ("unacceptable to remove or edit tests").
7. **Regression protection that grows with the system.** CI added once new features broke old ones (compiler); Pass-to-Pass tests (LongCLI-Bench); merge queue verifying the merged stack (Gas Town).
8. **An integration step separate from building**, run on the combined result, with bisection or a fix-up pass: Refinery (Gas Town), green branch fix-up (Cursor), CI gate (compiler).
9. **Mechanical rules instead of longer prompts against drift**, plus scheduled clean-up: custom lints with remediation text and clean-up agents (OpenAI), de-duplication and structure-critique agents (compiler).
10. **Periodic re-planning from the repository state**, not from old conversations: fresh starts and judge per cycle (Cursor), startup routine re-reading state (Anthropic).
11. **Separate judge from builder**: sceptical evaluator (Anthropic), agent reviewers (OpenAI), LLM-judged scenarios (StrongDM), judge per cycle (Cursor).
12. **Harness parts are model-specific and should be re-tested**: sprints and resets removed as models improved (Anthropic); model chosen per role (Cursor).

### Inferences
- A concrete extension for the reader's pipeline that is consistent with all of the above: add a "decompose" step after plan that writes a task graph file (id, depends-on, files owned, acceptance scenarios covered, size estimate) checked by deterministic validators (acyclic, every scenario covered, no two tasks owning the same file unless ordered, size cap); run the existing implement/verify/refine inner loop once per task in dependency order, each a fresh session given only the task, the relevant plan slice and the progress log; gate each task on its new checks plus the full regression suite (fast sample inside the loop, full at the gate); append to a progress and decision log after each task; run an integration gate and the full acceptance scenarios on the combined branch before review; re-run the decompose step from repo state if the integration gate fails or after a fixed number of tasks. Whether to ship one merge request or a stack of them is not settled by the sources; OpenAI's many short-lived PRs suggest smaller units are reviewable, and the reader's review-in-merge-request model favours one MR per coherent slice.
- Parallel writers are not needed to get the benefit; they add conflict handling, error-rate tolerance and cost (compiler ~$20k; Cursor "trillions of tokens") that a factory handing off to a human reviewer may not want.

### Gaps
- No source reports stacked merge requests produced by an agent pipeline for one big change, or how reviewers coped with them.
- No source compares a decomposition made up front (epics to stories) with continuous re-planning on the same task.
