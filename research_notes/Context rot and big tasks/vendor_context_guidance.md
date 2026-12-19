# Vendor guidance on context management for long-running agent work (state: December 2026)

Scope note. Notes are organised per vendor under three headings, as the reader asked: (1) dealing with context rot in a factory, (2) splitting tasks, (3) long-running tasks (handoff files, progress files, checkpoints, resuming, when to start fresh). The year of each source is given. Pages without a date (product docs) were read on 2026-12-19 and reflect the docs as of that day. "[marketing]" marks vendor claims that no one outside the vendor checked. Explaining context rot itself is deliberately left out.

## Anthropic (engineering posts, Claude Code docs, Claude API docs)

### Takeaway
Anthropic's guidance has moved in two steps. In 2025 the message was "context is scarce": compaction, note files, sub-agents, and fresh sessions with a structured handoff (initializer agent, feature list JSON, progress file, git). By late 2026 the message is "the model and harness handle the window": 1M windows, auto-compaction tuned to about 400K, and an explicit statement that "manage context aggressively" and "use subagents to protect your context" are old advice. Two things stay constant. Fresh sessions per unrelated task with a written spec or definition of done. Durable state kept outside the window in files and git, which a new session reads first.

### Cited Findings

**(1) Dealing with context rot**
- 2025: treat context as "a finite resource with diminishing marginal returns" and aim for "the smallest possible set of high-signal tokens." — [Anthropic, Effective context engineering, 29 Sep 2025](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- 2025, compaction: keep "architectural decisions, unresolved bugs, and implementation details" and drop redundant tool outputs. After compaction Claude Code continued with the summary "plus the five most recently accessed files." To tune a compaction prompt, "Start by maximizing recall," then "iterate to improve precision." — [same](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- 2025: tool-result clearing is "one of the safest lightest touch forms of compaction." — [same](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- 2025, just-in-time retrieval: keep "lightweight identifiers (file paths, stored queries, web links, etc.)" and load data with tools at run time. Hybrid approach: "CLAUDE.md files are naively dropped into context up front," while glob and grep retrieve files just in time. — [same](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- 2025, measured numbers on an internal agentic-search evaluation: memory tool plus context editing "improved performance by 39% over baseline", context editing alone gave "a 29% improvement", and in a 100-turn web-search evaluation context editing cut token use "by 84%". [Vendor-internal evaluation, not independently replicated.] — [Claude blog, Context management, 29 Sep 2025](https://claude.com/blog/context-management)
- 2026, API: server-side compaction "keeps the active context small, because response quality degrades as a conversation grows." There are two modes: compaction on demand (beta header `compact-2026-09-04`, top-level `compaction` parameter), and compaction at a token threshold. Anthropic says to "Use on-demand compaction wherever it is available". Options include keeping recent turns word for word, compacting in the background, and writing your own summarization prompt. Context editing clears old tool results or thinking blocks by rule. — [Claude API docs, Compaction overview](https://platform.claude.com/docs/en/build-with-claude/compaction)
- 2026, Claude Code defaults: on models with a native 1M window, the `auto` auto-compact window is 400K ("On `auto` at 400K, compaction runs at about 367K tokens"), so "long sessions use fewer tokens". It is configurable via `/autocompact`, the `--autocompact` flag, the `autoCompactWindow` setting, or `CLAUDE_CODE_AUTO_COMPACT_WINDOW` for scripts. The minimum is 100K. Opus 4.6 and Sonnet 4.6 without 1M compact at 200K. — [Claude Code docs, Model configuration](https://code.claude.com/docs/en/model-config)
- 2026, what survives compaction in Claude Code: project-root CLAUDE.md, auto memory, skill descriptions and the plan-mode plan are reloaded from disk. The paths of "up to five of the most recently modified files" are kept, but not their contents. Path-scoped rules and nested CLAUDE.md are "summarized away" (advice: "If a rule must persist across compaction, drop the `paths:` frontmatter or move it to the project-root CLAUDE.md"). Invoked skill bodies are re-added up to a cap, and "Truncation keeps the start of the file, so put the most important instructions near the top of `SKILL.md`." SessionStart hooks matching the `compact` source can re-inject context. — [Claude Code docs, Explore the context window](https://code.claude.com/docs/en/context-window)
- 2026: "Keep CLAUDE.md short", because every line "takes a little of Claude's attention on every task". "Only write down what Claude can't find by reading the repo." If a rule keeps being ignored, "the file has grown long enough that the line gets lost, or the line is a rule that can't have exceptions, in which case it belongs in a hook." Skills are "lighter on context than CLAUDE.md": only name and description load until needed (progressive disclosure). Connected MCP servers add tool names even when unused. — [Claude Code docs, Best practices](https://code.claude.com/docs/en/best-practices)
- 2026: "`/clear` between unrelated tasks… the next task doesn't keep paying for the previous one's history." On steering: "after two failed corrections run `/clear` and write a better prompt instead of a third." — [same](https://code.claude.com/docs/en/best-practices)
- 2026, the "What you can stop doing" table. Old advice: "The context window is your main constraint, manage it aggressively". Why it no longer applies: "Most current models have a 1M-token window and compaction happens on its own, so running out is rare. `/clear` between tasks is still worth doing, because a focused context gets you better answers and costs less." The table also retires "Use subagents to protect your context window" and "Tell Claude to keep going, loop until done". — [same](https://code.claude.com/docs/en/best-practices)
- 2026, keep noisy output out of context: "The test harness should not print thousands of useless bytes." Print a few lines, log the details to files, tag errors so grep finds them, and precompute summary statistics. Offer a `--fast` option that runs a 1% or 10% deterministic random sample, because "Claude can't tell time and, left alone, will happily spend hours running tests." — [Anthropic, Building a C compiler with a team of parallel Claudes, 5 Feb 2026](https://www.anthropic.com/engineering/building-c-compiler)
- 2026: "irreversible decisions to selectively retain or discard context can lead to failures." Managed Agents therefore keeps the full session log as a durable "context object that lives outside Claude's context window", which the harness can re-read in slices (`getEvents()`). — [Anthropic, Scaling Managed Agents, 8 Apr 2026](https://www.anthropic.com/engineering/managed-agents)

**(2) Splitting tasks**
- 2025: each sub-agent "might explore extensively, using tens of thousands of tokens or more," but returns "a condensed, distilled summary of its work (often 1,000-2,000 tokens)." — [Effective context engineering, 2025](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- 2025: the harness rule is "only one feature at a time" per session, which the post calls "critical". — [Anthropic, Effective harnesses for long-running agents, 26 Nov 2025](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- 2026, spec in one session, build in another: "Once `SPEC.md` exists, start a fresh session to build from it, so the build begins with a clean context and a written definition of done." — [Claude Code best practices](https://code.claude.com/docs/en/best-practices)
- 2026, subagent costs: "a fresh subagent first has to gather context your conversation already had, so it can end up slower". "Handing the same task to a subagent doesn't make the answer any better. A fresh reviewer does help, because it hasn't seen your reasoning." Recommended uses: parallel work, keeping long output (full test runs, wide searches) out of the main context, reviewers restricted to `tools: Read, Grep, Glob`, `model: haiku` for simple jobs, and "Ask for short summaries back". — [same](https://code.claude.com/docs/en/best-practices)
- 2026, scripted fan-out: `claude -p` "runs once and exits" for CI and loops. Use `--bare` (skips repo and home hooks, skills, MCP and CLAUDE.md; hooks passed via `--settings` "don't run under `--bare`"), plus `--allowedTools`, `--permission-mode dontAsk`, `--max-turns`, and `--output-format json`. The example loops over files with "Reply OK or FAIL" and `--max-turns 20`: "Try it on three files first… then run the rest." — [same](https://code.claude.com/docs/en/best-practices)
- 2026, agent teams (experimental, `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`): each teammate has its own context window. "The lead's conversation history does not carry over." Guidance: "Start with 3-5 teammates," "Having 5-6 tasks per teammate," "Three focused teammates often outperform five scattered ones," and give each teammate its own set of files. Tasks should be "self-contained units that produce a clear deliverable". Teams are for parallel and independent work. "For sequential tasks, same-file edits, or work with many dependencies, a single session or subagents are more effective." Headless limit: "In non-interactive mode with the `-p` flag, including Agent SDK sessions, Claude doesn't spawn teammates." Hooks `TaskCompleted` and `TeammateIdle` can enforce quality gates (exit 2). — [Claude Code docs, Agent teams](https://code.claude.com/docs/en/agent-teams)
- 2026, C compiler: 16 parallel agents. Tasks were claimed by writing lock files to `current_tasks/` in a shared bare git repo ("git's synchronization forces the second agent to pick a different one"). Parallelism works for independent failing tests. One giant task (compiling the Linux kernel) "stalled because all agents hit the same bug" until GCC was used as an oracle to split the work. There were specialised role agents for dedupe, performance, code quality and docs. — [Building a C compiler, 2026](https://www.anthropic.com/engineering/building-c-compiler)
- 2026, planner, generator and evaluator harness: the planner turns a short prompt into a spec and should "stay focused on product context and high level technical design". Sprint contracts settle "done" "before any code was written". Example: 16 features across ten sprints, with 27 evaluator criteria in sprint 3. On Opus 4.6 the sprints were dropped and the evaluator became a single pass at the end, "worth the cost when the task sits beyond what the current model does reliably solo." — [Anthropic, Harness design for long-running application development, 24 Mar 2026](https://www.anthropic.com/engineering/harness-design-long-running-apps)

**(3) Long-running tasks: handoff, progress, checkpoints, resume, fresh start**
- 2025, the two-agent pattern. "The very first agent session uses a specialized prompt" (the initializer), and "Every subsequent session asks the model to make incremental progress, then leave structured updates." Both have the same tools and harness and differ only in prompt. — [Effective harnesses, 26 Nov 2025](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- 2025, artifacts the initializer writes:
  - A feature list in JSON ("over 200 features" in the example, all starting "failing"). JSON was chosen because "the model is less likely to inappropriately change or overwrite JSON files compared to Markdown files". Later agents may only change `passes`, and "It is unacceptable to remove or edit tests."
  - `claude-progress.txt`.
  - `init.sh`, which starts the dev server.
  - A git repo, with commits carrying "descriptive commit messages" so bad changes can be reverted. — [same](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- 2025, start-of-session routine:
  1. `pwd`
  2. Read the git log and the progress file.
  3. Read the feature list and pick the highest-priority unfinished feature.
  4. Run `init.sh` and a basic end-to-end test first, to fix existing breakage.
  The routine ends with an end-to-end test through browser automation "as a human user would", which "dramatically improved performance". Failure modes it counters: one-shotting the whole app, declaring done early, marking features done "without proper testing". — [same](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- 2025: "compaction isn't sufficient". It "doesn't always pass perfectly clear instructions to the next agent." — [same](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)
- 2026, reset vs. compaction depends on the model. A reset "provides a clean slate, at the cost of the handoff artifact having enough state", while compaction "doesn't give the agent a clean slate."
  - Sonnet 4.5 showed "context anxiety", so resets were needed.
  - Opus 4.5 "largely removed that behavior on its own", so resets were dropped for "one continuous session with automatic compaction".
  - Agents talked to each other through files.
  - Numbers: a full harness run took 6 h at $200, against 20 min and $9 solo. A later DAW run took 3 h 50 min at $124.70.
  - Principle: each harness component encodes an assumption about model limits and should be re-tested when the model changes. — [Harness design, 24 Mar 2026](https://www.anthropic.com/engineering/harness-design-long-running-apps)
- 2026, same point from Managed Agents: Sonnet 4.5 "would wrap up tasks prematurely as it sensed its context limit approaching". On Opus 4.5 "The resets had become dead weight." A crashed harness resumes from the durable session log (`wake(sessionId)`). — [Scaling Managed Agents, 8 Apr 2026](https://www.anthropic.com/engineering/managed-agents)
- 2026, the fresh-session loop at scale. A bash `while true` loop reruns Claude Code with `AGENT_PROMPT.md`, and "each agent is dropped into a fresh container with no context." Agents "maintain extensive READMEs and progress files that should be updated frequently with the current status" and keep "a running doc of failed approaches and remaining tasks." Totals: "Nearly 2,000 Claude Code sessions" over two weeks, "just under $20,000", 2B input and 140M output tokens, a 100K-line compiler. Lesson: "the task verifier is nearly perfect, otherwise Claude will solve the wrong problem". CI was added so new commits could not break old features. — [Building a C compiler, 5 Feb 2026](https://www.anthropic.com/engineering/building-c-compiler)
- 2026, Claude Code checklist before leaving a run unattended:
  1. "Does it know what done looks like?" (goal condition, spec file, or failing test)
  2. "Can it check its own work?"
  3. "What's it allowed to touch?"
  4. "What stops it?" (`--max-turns`, `--max-budget-usd`)
  5. "Where does the result go, and who signs off?"
  To stop early wrap-up, `/goal` makes a separate model check a condition after every turn ("long background runs, where Claude sometimes ends a turn with a progress summary while items are still open"). A `Stop` hook can also send Claude back with exit code 2. Multi-day work: `/rename` then `claude --resume <name>`. — [Claude Code best practices](https://code.claude.com/docs/en/best-practices)
- 2026: idle sessions past ~200K tokens are compacted before the 1-hour cache expires, and "If you don't need the history at all, a fresh session still costs less." — [same](https://code.claude.com/docs/en/best-practices)

### Inferences
- For a factory that starts a fresh `claude -p` per step, Anthropic's own material supports the design: a fresh session per unit of work, with state in repo files (spec, JSON feature list, progress log, git history) and a deterministic start-of-session routine. Within a step, rely on auto-compaction and do not build a custom reset unless the model shows early wrap-up.
- Steps run under `-p` cannot use agent teams. Parallelism has to come from the engine running several headless sessions, each in its own worktree with disjoint files, which is the C-compiler pattern.
- Any rule that must hold for the whole step belongs in the root CLAUDE.md, an appended system prompt, a hook, or the top of a skill. Path-scoped rules and prompt text in the conversation can be lost at compaction.

### Gaps
- The Claude Agent SDK pages on sessions, resume and fork were not fetched separately. The resume claims above come from the Claude Code best-practices page.
- Apart from the 2025 39%/29%/84% figures, no Anthropic numbers were found that measure compaction against a fresh session plus handoff on coding tasks.

## OpenAI (Codex, Codex CLI, cookbook, engineering posts)

### Takeaway
OpenAI puts its weight on durable plans inside the repo: ExecPlans / PLANS.md (living, self-contained, restartable "from only the ExecPlan"), a short AGENTS.md used as a map to a versioned `docs/` system of record, and models trained to compact across many windows. For long runs, Codex adds `/goal` and Persistent mode with a verifiable stopping condition and a budget.

### Cited Findings

**(1) Dealing with context rot**
- 2026, harness engineering: "give Codex a map, not a 1,000-page instruction manual". Their AGENTS.md is about 100 lines and points into a structured `docs/` directory, which is "the system of record". Failure modes of one giant file: it crowds out the task, too many "important" rules make none important, it goes stale, and it is hard to verify. "anything it can't access in-context while running effectively doesn't exist." Linters and CI check that docs are fresh and cross-linked, and a recurring "doc-gardening" agent opens fix-up PRs. — [OpenAI, Harness engineering, 11 Feb 2026](https://openai.com/index/harness-engineering/)
- Codex best practices (undated docs): keep "one chat per coherent unit of work". "Using one chat for an entire project… leads to bloated context and worse results over time." "A short, accurate `AGENTS.md` is more useful than a long file full of vague rules." Add rules "only after you notice repeated mistakes", and if the file grows, "keep the main file concise and reference task-specific markdown files". `/compact` exists, and "Codex also compacts chats automatically." — [Codex best practices](https://learn.chatgpt.com/guides/best-practices)
- 2025, model-level compaction: GPT-5.1-Codex-Max is the first OpenAI model "trained to work across multiple context windows". Codex "automatically compacts its session when it approaches its context window limit," which gives a fresh window and repeats until the task is done. — [OpenAI, GPT-5.1-Codex-Max, 19 Nov 2025](https://openai.com/index/gpt-5-1-codex-max/)
- API: server-side compaction via `compact_threshold` on `/responses` and a standalone `/responses/compact` endpoint (seen via search snippet; page not fetched in full). — [OpenAI API docs, Compaction](https://developers.openai.com/api/docs/guides/compaction.md)
- Codex CLI thresholds are user-reported, not official: an effective 272K window with a 0.95 compaction threshold (about 258K usable), and compaction firing at about 215K–243K for one model. The config key `model_auto_compact_token_limit` is said to override this. — [GitHub issue 9429](https://github.com/openai/codex/issues/9429), [community thread](https://community.openai.com/t/why-does-codex-report-a-258-400-token-context-window-for-gpt-5-6-sol/1394346), [GitHub issue 32486](https://github.com/openai/codex/issues/32486)

**(2) Splitting tasks**
- ExecPlan rule: each milestone must be "independently verifiable and incrementally implement the overall goal". When implementing, "do not prompt the user for "next steps"; simply proceed to the next milestone", and commit frequently. — [OpenAI Cookbook, Using PLANS.md for multi-hour problem solving (archived recipe, undated)](https://developers.openai.com/cookbook/articles/codex_exec_plans)
- A PLANS.md in an OpenAI repo requires plans for multi-step or multi-file work, new features, refactors, or tasks expected to take more than about an hour (via search snippet). — [openai-agents-python PLANS.md](https://github.com/openai/openai-agents-python/blob/main/PLANS.md)
- Subagents: "Keep the main agent focused on the core problem, and use subagents for tasks like exploration, tests, or triage." Use `/fork` "only when the work truly branches". For complex work, use Plan mode first. — [Codex best practices](https://learn.chatgpt.com/guides/best-practices)
- Parallel chats: "Avoid letting two chats change the same files," and use git worktrees. — [Codex docs, Long-running work](https://learn.chatgpt.com/docs/long-running-work.md)
- Plans are checked into the repo: active plans, completed plans and a tech-debt tracker are "versioned and co-located". — [Harness engineering, 2026](https://openai.com/index/harness-engineering/)

**(3) Long-running tasks**
- ExecPlan requirements:
  - "Every ExecPlan must be fully self-contained", with "all knowledge and instructions needed for a novice to succeed."
  - "it should always be possible to restart from _only_ the ExecPlan and no other work."
  - Mandatory living sections: Progress (with timestamps, and it "must always reflect the actual current state of the work"), Surprises & Discoveries, Decision Log, and Outcomes & Retrospective.
  - AGENTS.md points to `.agent/PLANS.md`.
  - "ExecPlan" is an arbitrary term ("Codex has not been trained on it").
  - The sample PLANS.md "has enabled Codex to work for more than seven hours from a single prompt" [marketing]. — [Cookbook, PLANS.md](https://developers.openai.com/cookbook/articles/codex_exec_plans)
- 2026: "We regularly see single Codex runs work on a single task for upwards of six hours." Over five months: about 1M lines, "roughly 1,500 pull requests", 3 to 7 engineers, "3.5 PRs per engineer per day", "0 lines of manually-written code" [marketing, internal project]. — [Harness engineering, 2026](https://openai.com/index/harness-engineering/)
- 2025: "we've observed GPT‑5.1‑Codex‑Max work on tasks for more than 24 hours" in internal evaluations [marketing]. — [GPT-5.1-Codex-Max, 2025](https://openai.com/index/gpt-5-1-codex-max/)
- Goals (Codex ≥ 0.128.0): "Goals are implemented as persisted thread state, not as global memory and not as project-level instructions."
  - Continuation happens only when "the thread is idle and the Goal is active and within budget".
  - The goal "should be complete only after the objective is checked against the relevant files". Blockers must be surfaced "rather than declare success".
  - "Reaching a budget limit is not the same as completing the objective."
  - A continuation turn with no tool call suppresses the next auto-continuation, so the agent cannot spin. — [OpenAI Cookbook, Using Goals in Codex](https://developers.openai.com/cookbook/examples/codex/using_goals_in_codex)
- Persistent mode (2026 docs): Codex keeps iterating without new prompts. It "can use substantially more tokens on some tasks". The goal text is both the first prompt and the completion criteria. Include outcome, constraints and verification, and use `/plan` first if the outcome is unclear. Pause before losing connectivity. — [Codex docs, Long-running work](https://learn.chatgpt.com/docs/long-running-work.md)

### Inferences
- PLANS.md is the most fully specified public handoff format from any vendor. A factory could make the ExecPlan sections (Progress with timestamps, Decision Log, Surprises, Outcomes) a required artifact that each fresh step reads and updates. The "restart from only the plan" test makes a good acceptance check for a handoff file.
- OpenAI's Goal semantics (a budget stop is not done, blockers surfaced, evidence against files) map directly onto a deterministic engine's step-exit criteria.

### Gaps
- No official Codex document gives the CLI auto-compaction threshold. The figures above come from users.
- `codex exec` (headless) guidance on resuming across runs was not found in the pages read.
- The 25-hour and "Sora app in 28 days" PLANS.md claims appear only in third-party blogs and are not verified.

## Cursor

### Takeaway
Cursor's multi-week experiments conclude that long autonomous runs need hierarchy (recursive planners, workers that do not coordinate with each other, structured worker-to-planner handoffs), periodic fresh starts against drift, and scratchpads that are rewritten rather than appended to. Simplicity beat elaborate coordination. Cursor publishes little about how it manages the context window itself.

### Cited Findings

**(1) Dealing with context rot**
- 2026: "We still need periodic fresh starts to combat drift and tunnel vision." — [Cursor, Scaling long-running autonomous coding, 14 Jan 2026](https://cursor.com/blog/scaling-agents)
- 2026: "freshness mechanisms" were added so the system "wouldn't drift over long periods of time", and agents summarised when nearing context limits. "A `scratchpad.md` should be frequently rewritten versus being appended to." — [Cursor, Towards self-driving codebases, 5 Feb 2026](https://cursor.com/blog/self-driving-codebases)

**(2) Splitting tasks**
- 2026, roles: planners "continuously explore the codebase and create tasks" and spawn sub-planners. Workers "just grind on their assigned task until it's done" without coordinating with each other. A judge decides whether to continue, and "the next iteration starts fresh".
  - What failed: flat coordination with locks ("Twenty agents would slow down to the effective throughput of two or three").
  - Also failed: optimistic concurrency without hierarchy ("agents became risk-averse").
  - Also failed: an integrator role ("created more bottlenecks than it solved").
  - "Many of our improvements came from removing complexity rather than adding it." "The harness and models matter, but the prompts matter more." — [Scaling agents, 2026](https://cursor.com/blog/scaling-agents)
- 2026, later design: root planner plus recursive sub-planners plus workers, with no judge. "When a planner feels its scope can be subdivided, it spawns subplanners that fully own the delegated narrow slice." Workers "write up a single handoff that the system submits to the planner", covering "important notes, concerns, deviations, findings, thoughts, and feedback."
  - "Doing all planning upfront also made it hard for the system to dynamically readjust as new issues were discovered". Upfront planning was also "bottlenecked by the slowest worker".
  - A shared coordination file failed under lock contention.
  - A single "continuous executor" doing every role showed "premature completion". — [Self-driving codebases, 2026](https://cursor.com/blog/self-driving-codebases)
- 2026: model per role. GPT-5.2 was better at planning and long autonomous work. Opus 4.5 "tends to stop earlier and take shortcuts when convenient" (Cursor's view as of Jan 2026). — [Scaling agents](https://cursor.com/blog/scaling-agents)

**(3) Long-running tasks**
- 2026, runs: about one week for a browser ("over 1 million lines of code across 1,000 files"). A Solid-to-React migration ran for over three weeks (+266K/−193K). Peak throughput was "~1,000 commits per hour across 10M tool calls", with several hundred agents. "Trillions of tokens" were used. [Vendor research results.] — [Scaling agents](https://cursor.com/blog/scaling-agents); [Self-driving codebases](https://cursor.com/blog/self-driving-codebases)
- 2026, product: long-running agents "propose a plan and wait for approval instead of immediately jumping into execution", with "multiple different agents checking each other's work".
  - This targets models that "often forget the big picture of their task, lose track of what they're doing, or stop at partial completion".
  - Runs of 25 h, 30 h, 36 h and 52 h are cited, and agents "commonly ran for more than a day".
  - PRs were "substantially larger" with "merge rates comparable to other agents", but no figures are given [marketing]. — [Cursor, Expanding our long-running agents research preview, 12 Feb 2026](https://cursor.com/blog/long-running-agents)

### Inferences
- Cursor's worker handoff (notes, concerns, deviations, findings), sent upward to the planner, is a structured report that a deterministic engine could require from every step. "Rewrite, don't append" is a concrete rule for keeping progress files readable.

### Gaps
- Cursor does not publish compaction thresholds or the format of its scratchpad and handoff files beyond the descriptions above.

## Cognition (Devin)

### Takeaway
Cognition argues for a single-threaded agent with full shared context, plus a dedicated compression model for long tasks. It warns against parallel sub-agents that make implicit, conflicting decisions. Cognition first documented "context anxiety" (Sonnet 4.5, 2025) and found the model's own notes were not enough to replace a real memory and compaction system.

### Cited Findings

**(1) Dealing with context rot**
- 2025: for long tasks, add a model "whose key purpose is to compress a history of actions & conversation" into key details, events and decisions. Cognition fine-tuned smaller models for this. — [Cognition, Don't build multi-agents, 12 Jun 2025](https://cognition.com/blog/dont-build-multi-agents)
- 2025: "Sonnet 4.5 is the first model we've seen that is aware of its own context window." "This "context anxiety" can actually hurt performance."
  - Fix: "enabling the 1M token beta but cap usage at 200k".
  - Reminders were needed "both at the beginning and the end of the prompt to keep it from prematurely wrapping up."
  - "The model treats the file system as its memory without prompting" (CHANGELOG.md, SUMMARY.md), but "the summaries weren't comprehensive enough". Relying on them caused "performance degradation and gaps in specific knowledge". — [Cognition, Rebuilding Devin for Claude Sonnet 4.5, 29 Sep 2025](https://cognition.com/blog/devin-sonnet-4-5-lessons-and-challenges)

**(2) Splitting tasks**
- 2025, principles: "Share context, and share full agent traces, not just individual messages", and "Actions carry implicit decisions, and conflicting decisions carry bad results". "The simplest way to follow the principles is to just use a single-threaded linear agent." Cognition notes that Claude Code (June 2025) "never does work in parallel with the subtask agent" and uses subagents only for well-defined questions. — [Don't build multi-agents, 2025](https://cognition.com/blog/dont-build-multi-agents)
- 2025: "you have to be very careful about when to use subagents because the context and state management gets complex quickly", but "Sonnet 4.5 seems more aware of the right types of tasks to delegate." — [Rebuilding Devin, 2025](https://cognition.com/blog/devin-sonnet-4-5-lessons-and-challenges)

**(3) Long-running tasks**
- No Cognition post gives a session-handoff format. The approach is compaction or summarisation by a dedicated model inside one agent thread. — [Don't build multi-agents](https://cognition.com/blog/dont-build-multi-agents)

### Inferences
- Cognition's principles argue against splitting one coherent change across parallel agents that make design decisions independently. Splitting is safer when the slices are independent or when the shared decisions are fixed in writing beforehand (spec, plan).

### Gaps
- No 2026 Cognition post on context was retrieved. Later Cognition positions may differ.

## Sourcegraph Amp

### Takeaway
Amp reversed itself. In October 2025 it removed compaction in favour of Handoff: extract what matters for the next task into a new focused thread. In May 2026 (the "Neo" rebuild) it removed Handoff and brought back automatic compaction at 90%, saying compaction "made it obsolete". Thread references, where one thread reads another, survive as the way to carry context across threads.

### Cited Findings
- 2025, Handoff: compaction is "lossy" and "encourages long, meandering threads". "What we want to encourage are focused threads, because we think that's how agents yield the best results." Handoff is "extracting from it what matters for your next task". The user states a goal, and Amp drafts a prompt plus a list of relevant files for a new thread, which the user can edit (e.g. `/handoff execute phase one of the created plan`). — [Amp, Handoff (No More Compaction), 23 Oct 2025](https://ampcode.com/news/handoff)
- 2026, reversal: "Compaction now runs automatically when the context window is 90% full." "So handoff is out. Compaction is in." "Handoff is gone. As described above, compaction made it obsolete." Amp "doesn't think it warrants the complexity introduced by many small, connected threads." "You can also still reference other threads and Amp will read them and extract the relevant information." — [Amp, Amp, Rebuilt (Neo), 6 May 2026](https://ampcode.com/news/neo)
- 2026: `read_thread` was rebuilt as a subagent that takes a thread and a question and checks whether later work revised or reverted what it found, because "threads outgrew" the old tool (from a search snippet of the post). — [Amp, Read Bigger Threads, 2 Jul 2026](https://ampcode.com/news/read-bigger-threads)

### Inferences
- Amp's reversal shows that, as of 2026, at least one vendor judged that model-side compaction had become good enough to drop a manual fresh-thread handoff for interactive work. A factory, though, does not choose between the two. Its step boundaries already are handoffs, so compaction only matters inside a step.

### Gaps
- Amp's manual pages on threads and subagents returned no content when fetched. Amp's guidance on recommended thread length was not found.

## Factory.ai (Droids)

### Takeaway
Factory uses incremental "anchored" summaries with explicit sections (intent, play-by-play, artifact trail, breadcrumbs) and two thresholds. Its own evaluation scores this above Anthropic's and OpenAI's compaction [vendor-run evaluation].

### Cited Findings
- 2025: a summary must keep "Session Intent", "High-Level Play-By-Play", "Artifact Trail" (files created, modified or deleted, plus test results) and "Breadcrumbs" ("File paths, function names, and key identifiers").
  - Thresholds: T_max (the "fill line") and T_retained (the "drain line"). A narrow gap means more frequent compression and cache invalidation. No numbers are given.
  - Summaries are updated incrementally: "summarize only the newly dropped span and merge it into the persisted summary."
  - Debugging sessions "benefit from higher thresholds". Over-compression can backfire when re-fetching lost artifacts costs more than it saves.
  - "A 50% increase in average context length translates directly to 50% higher inference costs." — [Factory, Compressing Context, 21 Jul 2025](https://factory.com/news/compressing-context)
- 2025: "anchored iterative summarization" with sections for session intent, file modifications, decisions and next steps. Factory reports an overall score of 3.70 against 3.44 for Anthropic's SDK compaction in its own probe-based evaluation [vendor-run; via search snippet]. — [Factory, Evaluating context compression, 16 Dec 2025](https://factory.ai/news/evaluating-compression); [Factory docs](https://docs.factory.ai/guides/power-user/evaluating-context-compression)

### Inferences
- Factory's four summary sections are a ready-made schema for a per-step handoff file (intent, what was done, artifacts touched with test results, breadcrumbs).

### Gaps
- No Factory guidance was found on fresh session vs. compaction, or on multi-session task splitting.

## GitHub Copilot coding agent

### Takeaway
GitHub's context mechanism across sessions is a shared, citation-backed repository memory, checked just in time against the current branch, with expiry. It is measured with A/B tests.

### Cited Findings
- 2026: "we store memories with citations: references to specific code locations that support each fact". Agents validate "that the information is accurate and relevant to the current branch before using it", and store a corrected memory if it is contradicted. A/B results: coding agent PR merge rate rose from 83% to 90% (+7%), and code review positive feedback from 75% to 77%, p < 0.00001 [vendor A/B]. — [GitHub blog, Building an agentic memory system for GitHub Copilot, 15 Jan 2026 (updated 12 Nov 2026)](https://blog.github.com/ai-and-ml/github-copilot/building-an-agentic-memory-system-for-github-copilot/)
- Memories are "automatically deleted after 28 days to avoid stale information" (from a search snippet of the docs; the blog post itself does not mention it). — [GitHub docs, Copilot memory](https://docs.github.com/en/copilot/concepts/agents/copilot-memory)
- 2026: Copilot Memory generally available on paid plans. "Copilot dreaming" (public preview) "reflects on past work to improve future agentic sessions" (search snippet). — [GitHub changelog, 28 Oct 2026](https://github.blog/changelog/2026-10-28-github-intelligence-puts-your-code-context-and-history-to-work)

### Inferences
- "Memory with citations, verified at read time" is a cheap guard against stale handoff notes. A factory step could check that the file paths and symbols cited in a progress file still exist before trusting them.

### Gaps
- No GitHub guidance on in-session compaction or task splitting for the coding agent was retrieved.

## Google (Gemini CLI, Jules) and Amazon Kiro

### Takeaway
Official material on context management is thin for these three. Gemini CLI has `/compress`, hierarchical GEMINI.md and checkpointing. Jules has repository memory but is reportedly being wound down. Kiro relies on spec files (requirements.md, design.md, tasks.md) with dependency-wave parallel execution, and steering files.

### Cited Findings
- Gemini CLI: core includes chat history compression. `/restore` works only if checkpointing is configured. GEMINI.md loads hierarchically. A claimed auto-compression trigger at 70% is unverified (third-party). — [Gemini CLI docs, commands](https://geminicli.com/docs/cli/commands); [Gemini CLI core](https://geminicli.com/docs/core/); [DeepWiki, unofficial](https://deepwiki.com/addyosmani/gemini-cli-tips/7.4-conversation-compression)
- Jules (2025): repository memory, so "Jules now has the ability to learn from your interactions". A report says Jules "is winding down" in favour of Antigravity, but this is unverified. — [Jules changelog, 30 Sep 2025](https://jules.google/docs/changelog/2025-09-30); [digg.com report, unverified](https://digg.com/ai/fpd6lst0)
- Kiro (docs updated 15 Dec 2026): tasks in tasks.md are "updated as in-progress or completed". "A task with sub-tasks completes only when its required sub-tasks are complete." For "run all tasks", Kiro "figures out which tasks depend on each other". "Waves execute sequentially; tasks within a wave execute concurrently." — [Kiro docs, Specs](https://kiro.dev/docs/specs/)

### Gaps
- The Kiro pages on compaction, memory and autonomous mode are linked from the specs page, but the compaction URL tried returned 404. No official Gemini CLI compression threshold was confirmed. Jules's status as of December 2026 is unconfirmed.

## Where vendors agree and disagree

### Takeaway
All vendors agree on durable state outside the context window: plan, spec, progress and memory files in the repo or a store, git commits as checkpoints, and a verifiable definition of done. They disagree on two things. Sub-agents or parallel agents versus a single thread. Compaction versus a fresh session plus handoff, where the trend by late 2026 is toward trusting model-side compaction inside a session and keeping fresh sessions for task boundaries.

### Cited Findings
- **Agreement, durable external state:** Anthropic (feature list JSON, progress file, git) — [Effective harnesses, 2025](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents). OpenAI (ExecPlan, restartable "from only the ExecPlan") — [Cookbook](https://developers.openai.com/cookbook/articles/codex_exec_plans). Cursor (rewritten scratchpad, worker handoffs) — [Self-driving codebases, 2026](https://cursor.com/blog/self-driving-codebases). GitHub (cited memories) — [GitHub blog, 2026](https://blog.github.com/ai-and-ml/github-copilot/building-an-agentic-memory-system-for-github-copilot/).
- **Agreement, short always-loaded instructions with progressive disclosure:** OpenAI (about 100-line AGENTS.md as a map) — [Harness engineering, 2026](https://openai.com/index/harness-engineering/). Anthropic ("Keep CLAUDE.md short", skills load on demand) — [Claude Code best practices](https://code.claude.com/docs/en/best-practices).
- **Agreement, verification as a stop condition:** Anthropic (`/goal`, Stop hook, "nearly perfect" verifier) — [best practices](https://code.claude.com/docs/en/best-practices), [C compiler](https://www.anthropic.com/engineering/building-c-compiler). OpenAI (goal complete "only after the objective is checked against the relevant files") — [Goals cookbook](https://developers.openai.com/cookbook/examples/codex/using_goals_in_codex). Cursor (agents checking each other) — [Long-running agents, 2026](https://cursor.com/blog/long-running-agents).
- **Agreement, fresh starts at task boundaries:** Anthropic ("start a fresh session to build from" SPEC.md; `/clear` between tasks) — [best practices](https://code.claude.com/docs/en/best-practices). OpenAI ("one chat per coherent unit of work") — [Codex best practices](https://learn.chatgpt.com/guides/best-practices). Cursor ("periodic fresh starts to combat drift") — [Scaling agents](https://cursor.com/blog/scaling-agents).
- **Disagreement, multi-agent:** Cognition prefers "a single-threaded linear agent" — [2025](https://cognition.com/blog/dont-build-multi-agents). Cursor runs hundreds of workers under recursive planners — [2026](https://cursor.com/blog/self-driving-codebases). Anthropic is in the middle: subagents only for parallel or noisy or review work, "doesn't make the answer any better", and teams only for independent work — [best practices](https://code.claude.com/docs/en/best-practices), [agent teams](https://code.claude.com/docs/en/agent-teams).
- **Disagreement, and change over time, on compaction vs. handoff:**
  - Anthropic 2025: "compaction isn't sufficient", use structured handoff across sessions. Anthropic 2026: on Opus 4.5 resets were "dead weight", so one continuous session with auto-compaction. — [Effective harnesses](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents); [Harness design](https://www.anthropic.com/engineering/harness-design-long-running-apps); [Managed Agents](https://www.anthropic.com/engineering/managed-agents)
  - Amp 2025: handoff replaces compaction. Amp 2026: compaction replaces handoff. — [Handoff](https://ampcode.com/news/handoff); [Neo](https://ampcode.com/news/neo)
  - OpenAI: models trained to compact across windows, plus a restartable plan file. — [GPT-5.1-Codex-Max](https://openai.com/index/gpt-5-1-codex-max/)
  - Cognition: a dedicated compression model, because the model's own notes are insufficient. — [Rebuilding Devin](https://cognition.com/blog/devin-sonnet-4-5-lessons-and-challenges)
  - Factory: incremental anchored summaries. — [Compressing Context](https://factory.com/news/compressing-context)
- **Disagreement on which model suits long autonomous runs:** Cursor (Jan 2026) found GPT-5.2 better and Opus 4.5 quicker to "stop earlier and take shortcuts". Anthropic (Mar 2026) found Opus 4.5 had removed the early wrap-up seen in Sonnet 4.5. — [Scaling agents](https://cursor.com/blog/scaling-agents); [Harness design](https://www.anthropic.com/engineering/harness-design-long-running-apps)

### Inferences
- For an engine that already starts a fresh headless session per pipeline step, the vendor consensus suggests:
  - Keep the step boundary as the hard context reset.
  - Make the handoff a repo-versioned, self-contained file with a fixed schema: Codex ExecPlan sections, Factory's summary sections, or Anthropic's feature-list JSON plus progress log.
  - Let the vendor's auto-compaction handle overflow inside a step.
  - Give each step a mechanically checked done condition and a turn or budget cap.
  - For BIG tasks, split into independently verifiable milestones or features, done one per session, with git commits as checkpoints and a start-of-session routine that reads state and runs a smoke test first.
- Harness elements built for an older model's limits (resets for context anxiety, "keep going" prompts, aggressive context trimming) should be re-tested on each model upgrade, as both Anthropic and Amp did.

### Gaps
- No vendor publishes a controlled comparison of "fresh session plus handoff file" against "continuous session with auto-compaction" on multi-hour coding tasks. The claims rest on internal experience and vendor case studies.
