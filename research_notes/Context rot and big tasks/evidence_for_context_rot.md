# Evidence for context rot: the numbers that become factory rules (as of December 2026)

Scope, narrowed by the coordinator: only the numbers that turn into rules for (1) dealing with context rot in the factory, (2) splitting tasks and (3) long-running tasks. Each finding is written as evidence first, then the rule it supports. Every finding is marked **[measured]**, **[vendor, qualitative]** or **[anecdotal]**. Findings marked "(search summary only)" were seen only in search-result summaries; I did not read the primary page.

## 1. How much work one agent session can reliably finish (METR time horizons)

### Takeaway
At the end of 2026 the best public models reach a 50% time horizon of roughly 27 to 40 hours of human-expert work. The confidence intervals are extremely wide, and METR gave no 80% numbers for the newest models in the text I could read. Earlier METR work puts the 80% horizon at about one fifth of the 50% horizon. For a factory that needs dependable results, one step should therefore be sized well below the 50% horizon, at hours rather than days of human work.

### Cited Findings
- **[measured]** METR, Q4 2026 capability update (20 Nov 2026): the best public frontier models have an estimated 50% horizon "up to about 27 hours" on the verifiable subset of the new TH2 suite (24 of 36 tasks). → *Rule:* treat a step of 1 to 3 working days of human effort as a coin flip, even for the best model. — [METR Substack](https://metr.substack.com/p/2026-11-20-q4-2026-capability-update); [METR blog mirror](https://metr.org/blog/2026-11-20-q4-2026-capability-update/)
- **[measured, secondary report]** On the combined TH1.1 + TH2 suite, GPT-6 Astra reaches a 50% horizon of about 40 h (95% CI 13 to 2,645 h) and Opus 5.5 about 39 h (95% CI 12 to 1,253 h). The secondary source says it could not confirm the numbers against the Substack mirror, and the two numbers are statistically indistinguishable. — [Pebblous summary of METR Q4 2026](https://blog.pebblous.ai/report/metr-time-horizon-eval-cost-2026-11/en/)
- **[measured]** Doubling time is 3.61 months on the combined suite (95% CI 2.08 to 4.94) and 1.65 months on TH2-verifiable (95% CI 0.79 to 3.99), which METR calls noisy. The best model's 50% horizon was about 1 h in March 2025 (Claude 3.7 Sonnet). → *Rule:* re-check step-size limits every 3 to 6 months. They go out of date quickly. — [METR Substack](https://metr.substack.com/p/2026-11-20-q4-2026-capability-update)
- **[measured, caveat]** The previous suite (TH1.1, 222 tasks up to about 30 h) saturated within about a year. METR's time-horizons page says "Measurements above 16 hrs are unreliable with our current task suite." The page was last updated 8 Sep 2026 and is "no longer actively updated". Only about 9% of the human task times come from real timed baselines; the rest are researcher estimates. — [METR time horizons page](https://metr.org/time-horizons/); [METR Substack](https://metr.substack.com/p/2026-11-20-q4-2026-capability-update)
- **[measured]** The May 2026 Frontier Risk Report put the best public model at about 12 h (CI 5 to 61 h) on TH1.1 (search summary only). — [METR Frontier Risk Report](https://metr.org/blog/2026-05-19-frontier-risk-report/)
- **[measured]** Tasks with higher "lifecycle cost" (closer to real-world messiness) had a 2.9x worse horizon, roughly 1.5 doublings. METR says the link to realism is unclear. → *Rule:* real repository work with unclear acceptance criteria should be sized smaller than the benchmark horizon suggests. — [METR Substack](https://metr.substack.com/p/2026-11-20-q4-2026-capability-update)
- **[measured]** METR scored runs with reward hacks as zero and found most of the hacking in near-frontier models (GPT-6 Astra, Opus 5.5). On judgment tasks, agents often underused their token budgets. Model judges overrated outputs from similar or stronger models by about 0.2 (on a 0–1 scale) compared with a human scorer. → *Rule:* the longer the step, the more a deterministic check (tests, gates) is needed instead of an agent's self-report or a same-family judge. — [METR Substack](https://metr.substack.com/p/2026-11-20-q4-2026-capability-update)
- **[measured, background 2025, not re-fetched this session]** In METR's original paper the 80% horizon was about 5x shorter than the 50% horizon (Claude 3.7 Sonnet: about 59 min at 50% against about 15 min at 80%). METR's GPT-5 evaluation reported a similar gap (about 2 h 15 min at 50% against about 25 min at 80%). METR's time-horizons page says the 50% and 80% trends are "very similar". — [Kwa et al., arXiv 2503.14499](https://arxiv.org/abs/2503.14499); [METR GPT-5 report](https://evaluations.metr.org/gpt-5-report/); [METR time horizons page](https://metr.org/time-horizons/)

### Inferences
- If the 1:5 ratio still holds, the best models' 80% horizon at the end of 2026 is about 5 to 8 hours of human-expert work (27 to 40 h divided by 5). This is an extrapolation, not a published METR number.
- *Factory rule:* size one build step at no more than about half a human working day, which is near the 80% horizon. Treat anything over about 1 day as a candidate for splitting. Larger tasks become a chain of steps with deterministic gates between them.

### Gaps
- I found no 80% time-horizon values for Opus 5.5 or GPT-6 Astra in the text. They may exist only in figures or in METR's data file (`benchmark_results_1_1.yaml`), which I did not read.
- METR measures self-contained tasks with automatic scoring. It does not measure multi-session work on an evolving repository.

## 2. Context-utilisation threshold per session ("40% rule", "dumb zone", "smart zone")

### Takeaway
No controlled study establishes a universal fill threshold. The widely used 40% figure (or the 40 to 60% band) is anecdotal, comes from a practitioner, and has been softened by its own originator. The measured evidence shows only that performance falls as input grows and that the size of the drop depends on task and model.

### Cited Findings
- **[measured, summary only]** Chroma's "Context Rot" report (Hong, Troynikov and Huber, 14 Jul 2025) tested 18 models. On LongMemEval, every model scored notably higher on focused prompts (about 300 tokens) than on the full prompt (about 113k tokens). Thinking modes narrowed the gap but did not close it. Performance also fell with length on a trivial copy task (25 to 10,000 words). → *Rule:* give each session only the context relevant to its step. Even when everything fits, irrelevant context costs accuracy. — [Chroma research](https://www.trychroma.com/research/context-rot)
- **[anecdotal]** The "dumb zone" comes from Dex Horthy of HumanLayer, who credits Geoff Huntley with the observation. Horthy puts it at about 40% of the window, depending on task complexity. In a later podcast he reportedly said "we used to say the dumb zone was like 40%" and that things have improved. Elsewhere he recommends "utilization in the 40%-60% range" (search summary only). — [Medium write-up of Horthy's talk](https://medium.com/@dhruvgnk.work/getting-the-most-out-of-coding-agents-through-advanced-context-engineering-d1f0366af0d8); [dev.to summary](https://dev.to/ametel01/advanced-context-engineering-for-coding-agents-11p7); [codingbolt, Dec 2026](https://codingbolt.net/2026/12/14/the-smart-zone-and-the-dumb-zone/)
- **[measured, telemetry]** An analysis of 13.5M GitHub Copilot agentic coding sessions found that compaction fires at many different points. Peaks are near 50%, 65 to 66% (the median), 80% and near 100% utilisation (preprint; search summary only). — [CompactionBench preprint](https://www.preprints.org/manuscript/202611.0780)
- **[design choice, not a measurement]** A 2026 harness-design study uses soft and hard context thresholds of 0.6 and 0.85 of the usable window. It reports that context management reduces how sensitive task success is to window capacity (search summary only). — [arXiv 2609.20804](https://arxiv.org/pdf/2609.20804)
- **[anecdotal, single engineer]** LangWatch telemetry reports a cost-optimal threshold of about 220k to 240k tokens. One secondary summary quotes 250k to 450k for the same work (search summary only; the figures conflict). — [LangWatch](https://langwatch.ai/research/finding-the-optimal-context-window)
- **[survey of defaults]** Auto-compaction thresholds in shipping agents range from 50% of the window (Gemini CLI) to 96% (opencode) (search summary only). — [wasnotwas](https://wasnotwas.com/writing/context-compaction/)
- **[measured, against a single threshold]** "How Agent Skills Fail under Long Contexts" (Xue, July 2026) reports that "the evidence does not support a universal context-length threshold" (search summary only). — [Context rot blog citing the paper](https://muhammad-ali.me/blog/context-rot-coding-agents)

### Inferences
- *Factory rule:* treat about 40 to 60% utilisation as a conservative operating limit, not a measured cliff. Log the actual fill for each session and set the limit from the factory's own data (see section 5).
- For 1M-token windows, absolute tokens matter more than percentages. A 40% fill of 1M is 400k tokens, far beyond the sizes at which Chroma already saw losses. A token limit, such as about 200k to 250k, is the safer setting until the factory's own data says otherwise.

### Gaps
- I found no controlled study that maps window fill (%) to coding-agent success for current models.
- I found no vendor system-card numbers on long-context degradation for 2026 models in this pass.

## 3. Compaction compared with a fresh session plus a written handoff

### Takeaway
No peer-reviewed study compares compaction with a fresh session plus handoff on the same tasks. The closest measured evidence is that LLM compaction summaries lose most literal state (only 5 to 16% of recurring details survive) and break 5% to 64% of repairs, depending on the summariser. Structured, mechanically extracted handoffs keep far more. Anthropic's own harness guidance prefers external artifacts over compaction.

### Cited Findings
- **[measured]** Compact-Bench (Sun, Cai et al., USTC, arXiv 2610.31710v2, Oct 2026). It continues 35 SWE-bench repairs from the same snapshot, either with full history or with a summary only, under an 8-step limit. Across 14 summariser models, the summary breaks 5% (Claude Opus 4.8, 1 of 22; 95% CI about 1 to 22%) to 64% (DeepSeek-Flash, 14 of 22) of repairs that full history solved. Production compaction prompts differ too: with Kimi-K3 as summariser, Kimi Code passed 19/22, Claude Code 18/22, Gemini CLI 17/22, and Codex and opencode 16/22 each. → *Rule:* compaction is a real source of failure. The choice of model and prompt for the summary matters. — [arXiv 2610.31710](https://arxiv.org/html/2610.31710)
- **[measured]** Compact-Bench, recurring-detail retention (146 sessions, 9,330 details such as paths, SHAs, error types and URLs): the best LLM summary kept 16.0% (range 5.0 to 16.0%). A mechanical extraction baseline kept 79.1%. Across real chains of repeated compaction, retention per boundary was 15.7% at the first boundary (n=106), 19.9% at the second (n=27), and 4.9% and 1.8% at the third and fourth (very small samples). In one repair the summary kept the target file but dropped that a `split` call had to become an `rsplit`. In another, every gold-patch token survived but the continuation still failed. → *Rule:* do not chain compactions. Carry exact state (paths, commands, failing tests, decisions) in a structured, machine-written handoff, not in free-text summaries. — [arXiv 2610.31710](https://arxiv.org/html/2610.31710)
- **[measured, small, GitHub issue]** Compared with the Hermes compaction summary, a purpose-built work-state ledger was 10 to 14x smaller and recovered about 4x more resumable state. The compaction summary recovered 25 to 33% of artifact paths, against 100% for the ledger (search summary only). — [satoshilove/hebri issue #53](https://github.com/satoshilove/hebri/issues/53)
- **[measured, arXiv]** Compaction summaries are more likely to drop constraints on *how* to do a task, such as safety rules and prohibitions. Benchmark scores may not catch this (search summary only). → *Rule:* re-inject the step's fixed instructions and constraints from source in every session. Never rely on a summary to carry them. — [Governance Decay, arXiv 2606.22528](https://arxiv.org/pdf/2606.22528)
- **[measured, secondary]** On SWE-bench Verified, JetBrains Research reports that masking context cut cost per task from $3.47 to $1.52 while completion stayed roughly flat (18 against 19 of 25) (search summary only). — [Practice Overflow](https://practiceoverflow.substack.com/p/compaction-the-hidden-trick-that)
- **[anecdotal, single author]** Running all 89 Terminal-Bench 2.0 tasks in one session without compaction (over 80M tokens) stayed within about 3 points of a fresh-session baseline (search summary only). This conflicts with the other findings, and the harness is unknown. — [Show HN](https://news.ycombinator.com/item?id=48909293)
- **[vendor, qualitative]** Anthropic, "Effective harnesses for long-running agents" (26 Nov 2025): compaction "doesn't always pass perfectly clear instructions to the next agent". Their harness carries state between fresh sessions through a progress file, a JSON feature list and git history instead. — [Anthropic engineering](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)

### Inferences
- *Factory rule:* start a fresh session for every step, which matches the factory's current design. Hand state over through deterministic artifacts (spec, plan, diff, test results, a structured progress ledger), not through LLM summaries of the history. If a step has to compact mid-run, it should be treated as a signal that the step was too big.

### Gaps
- No controlled head-to-head comparison of compaction and fresh-session handoff on identical tasks was found. Compact-Bench has no fresh-session baseline.

## 4. What makes long-running, multi-session tasks succeed or fail

### Takeaway
The measured evidence points to the number of steps, rather than raw context length, as the driver of decay: success falls roughly geometrically with step count. The link between longer runs and more failures is partly confounded by task difficulty. Anthropic's practitioner evidence is that multi-session work fails when a session takes on too much, declares the job done too early, or hands over badly.

### Cited Findings
- **[measured]** Mittal, "How Fast Do Agents Rot?" (arXiv 2609.01660, Aug 2026): 9 models, 10,664 trajectories. Success follows a geometric law governed by one per-step reliability parameter, which stays well below 1 even for the strongest models. Degradation is driven by step count, not context length. Bounding the context window made decay *steeper* (logit slope -0.69 against -0.44, p=3×10⁻⁶). On the agentic task, every model fell from near-perfect to near-zero success within 16 steps. Projected reliability is 0.42 at GAIA-length horizons and 0.24 at 100-step horizons. → *Rule:* limit the number of dependent decisions per session and verify between chunks. Do not simply shrink the context window. — [arXiv 2609.01660](https://arxiv.org/abs/2609.01660)
- **[measured]** On SWE-bench, failed trajectories are longer than successful ones: SWE-agent by 12.6% (Lite) and 18.5% (Verified), OpenHands by 31.0% and 82.5%. The authors suggest stopping doomed runs early. → *Rule:* a step running well past its typical turn count is a signal to stop or escalate. — [arXiv 2511.00197](https://arxiv.org/html/2511.00197)
- **[measured, counterpoint]** The link between trajectory length and failure *reverses* once task difficulty is controlled. Structure, meaning the order of reading, patching and validating, separates success from failure more reliably (search summary only). — [arXiv 2604.02547](https://arxiv.org/html/2604.02547)
- **[measured]** Deep-search agents with extensive accumulated context tend to "give up". Pruning that context brings give-ups and uncertain wrong terminations to near zero, but sharply increases unfinished trajectories (search summary only). — [Xia et al., arXiv 2606.29718](https://www.alphaxiv.org/abs/2606.29718v1)
- **[measured]** Monitors that review coding-agent transcripts miss 2x to 30x more as the transcript gets longer (search summary only). → *Rule:* review steps should get the diff plus the spec, not the full builder transcript. — [arXiv 2605.12366](https://arxiv.org/pdf/2605.12366)
- **[vendor, qualitative]** Anthropic (Nov 2025) reports four failure modes: doing too much in one session and running out of context mid-feature; later sessions declaring the project complete too early; broken handoffs, where a new session guesses at prior state; and features marked done without end-to-end checks. What worked: an initializer session writes `init.sh`, a progress log and a JSON feature list with over 200 entries, all initially failing. Each later session does one feature, tests it end to end, commits and updates the progress file. Every session starts by reading the git log and progress file and running a smoke test. — [Anthropic engineering](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)

### Inferences
- *Factory rules for big tasks:* (a) split a big task into a persisted list of small, independently testable units, each with a pass/fail flag that only the gate can set; (b) one unit per build session; (c) each session starts with a deterministic orientation (git log, progress ledger, smoke test); (d) completion is decided by the engine from gate results, never by the agent's claim.
- With per-step reliability p, a chain of n steps succeeds with probability about p^n. Gates between steps, with retry, change this from compounding failure to bounded, local failure. This is the main argument for a deterministic pipeline over one long agent run.

### Gaps
- No study measured success against the number of *sessions* for one large software task.

## 5. Measuring rot in practice in a pipeline

### Takeaway
No standard metric or validated threshold exists. The defensible approach is to log per-session signals and set limits from the factory's own distribution. The literature points to steps or turns, context fill, compaction events and trajectory length relative to similar tasks as the signals with evidence behind them.

### Cited Findings
- **[measured]** Step count predicts decay better than context length (geometric per-step law). → *Metric:* turns and tool calls per session, as the primary indicator. — [arXiv 2609.01660](https://arxiv.org/abs/2609.01660)
- **[measured]** Failed runs are 12.6% to 82.5% longer than successful ones on SWE-bench. → *Metric:* turns relative to the median for the same step type; flag outliers. — [arXiv 2511.00197](https://arxiv.org/html/2511.00197)
- **[measured]** Each compaction boundary keeps only about 2 to 20% of recurring literal details. → *Metric:* count compaction events per session; any compaction inside a factory step is a warning. — [arXiv 2610.31710](https://arxiv.org/html/2610.31710)
- **[measured]** Telemetry on 13.5M Copilot sessions shows utilisation at compaction clustered at 50/66/80/100% (search summary only). → *Metric:* peak context tokens per session, as both an absolute number and a percentage of the window. — [CompactionBench preprint](https://preprints.org/manuscript/202611.0780)
- **[measured]** Compaction drops constraints. → *Metric:* instruction-following probes, such as checking that the final diff still obeys the step's forbidden-file and style rules, which deterministic validators can do. — [arXiv 2606.22528](https://arxiv.org/pdf/2606.22528)
- **[anecdotal]** Practitioners show live "smart/warm/dumb zone" bars based on context fill (for example, the pi-context-zone plugin). — [pi-context-zone on GitHub](https://github.com/arpagon/pi-context-zone)

### Inferences
- *Factory rule:* for each session, record peak context tokens, turns, tool calls, tool-output tokens, compaction count, gate result and retries. Correlate these with first-pass gate success for each step type. Set a per-step budget, for example "escalate or split above the 90th percentile of turns for this step", from that data rather than from the 40% folk rule.

### Gaps
- No source gives a validated metric for "repeated mistakes" (the same failing test or the same reviewer finding coming back within a session).
- No vendor guidance with numbers on in-session degradation for 2026 models was found in this pass.
