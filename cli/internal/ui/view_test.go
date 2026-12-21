package ui

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

var update = flag.Bool("update", false, "write the golden files anew")

// golden compares got with the file of that name under testdata.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from its golden file.\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

// squash drops the indentation and the padding of every line, so a test can
// say what a line reads without counting spaces.
func squash(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			lines = append(lines, strings.Join(fields, " "))
		}
	}
	return lines
}

func has(lines []string, want string) bool {
	for _, line := range lines {
		if line == want {
			return true
		}
	}
	return false
}

func wantLines(t *testing.T, text string, want ...string) {
	t.Helper()
	lines := squash(text)
	for _, w := range want {
		if !has(lines, w) {
			t.Errorf("no line reads %q in:\n%s", w, text)
		}
	}
}

// reviewGate is the gate result of a real run: a failed judge with eight
// findings, a passed judge with eight notes, three checks without findings.
func reviewGate(t *testing.T) gate.Result {
	t.Helper()
	raw, err := os.ReadFile("testdata/review-gate.json")
	if err != nil {
		t.Fatal(err)
	}
	var result gate.Result
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

// midRun is a run in its inner loop: specify passed, implement passed, the
// agent of verify works on its second attempt.
func midRun() *Model {
	m := started()
	m.Factory = "go-factory"
	m.Request = "Build a web application for a to-do list. It is an HTTP server with a main program. A user can add a task."
	work(m, specify, 0, "use-case-template", "rule-references")
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3}, at(10))
	work(m, implement, 10)
	m.Apply(progress.AgentStarted{Addr: verify, Attempt: 2, MaxAttempts: 3}, at(20))
	m.Apply(progress.AgentActivity{Addr: verify, Turns: 3, Tool: "Bash", Detail: "go -C app test ./..."}, at(28))
	return m
}

func TestTheViewShowsTheFactoryAsATreeWithWhatEachStepIsDoing(t *testing.T) {
	m := midRun()

	got := m.View(80, 40, at(110), Plain())

	wantLines(t, got,
		"factory · go-factory run 20261217-064647-e1ad",
		"Build a web application for a to-do list. It is an HTTP server with a main…",
		"✓ specify 2 checks ✓ 4 turns $0.25 10s",
		"◐ build inner loop",
		"│ ✓ implement no checks 4 turns $0.25 10s",
		"│ ⠋ verify agent · attempt 2 of 3 3 turns 1m 30s",
		"│ ⎿ Bash go -C app test ./...",
		"○ review",
		"━━━━━━━━━╸────────────── 2 of 5 steps · $0.50 of $10.00 · 1m 50s",
	)
	golden(t, "running-80", got)
	golden(t, "running-60", m.View(60, 40, at(110), Plain()))
	golden(t, "running-120", m.View(120, 40, at(110), Plain()))
}

func TestARunningGateListsItsChecks(t *testing.T) {
	m := started()
	m.Apply(progress.GateStarted{Addr: specify, Checks: planned("go-test", "use-case-tests", "wording")}, at(0))
	m.Apply(progress.CheckStarted{Addr: specify, Index: 0}, at(0))
	m.Apply(progress.CheckFinished{Addr: specify, Index: 0, Result: passed(specify, "go-test").Checks[0]}, at(4))
	m.Apply(progress.CheckStarted{Addr: specify, Index: 1}, at(4))

	got := m.View(80, 40, at(5), Plain())

	wantLines(t, got,
		"⠋ specify gate · 1 of 3 checks 5s",
		"✓ demo/go-test",
		"⠋ demo/use-case-tests validator",
		"○ demo/wording",
	)
}

func TestAGateWithManyChecksFoldsThePassedOnes(t *testing.T) {
	m := started()
	ids := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	m.Apply(progress.GateStarted{Addr: specify, Checks: planned(ids...)}, at(0))
	for i := 0; i < 5; i++ {
		m.Apply(progress.CheckFinished{Addr: specify, Index: i, Result: passed(specify, ids[i]).Checks[0]}, at(1))
	}
	m.Apply(progress.CheckStarted{Addr: specify, Index: 5}, at(1))

	got := m.View(80, 40, at(2), Plain())

	wantLines(t, got, "✓ 5 passed", "⠋ demo/f validator", "○ demo/g", "○ demo/h")
	if has(squash(got), "✓ demo/a") {
		t.Errorf("a passed check is listed on its own in a gate of eight:\n%s", got)
	}
}

func TestEveryStateOfAStepHasItsRow(t *testing.T) {
	m := started()
	set := func(addr factory.Address, change func(*Row)) { change(m.Row(addr)) }
	set(specify, func(r *Row) { r.Phase, r.ChecksPassed, r.Warnings, r.Tries, r.Sessions = Passed, 3, 1, 2, 2 })
	set(build, func(r *Row) { r.Phase, r.Attempt, r.MaxAttempts = Loop, 2, 3 })
	set(implement, func(r *Row) { r.Phase, r.Reason = Failed, "gate failed · 3 of 3 attempts" })
	set(verify, func(r *Row) { r.Phase = Passed })
	set(review, func(r *Row) { r.Phase = Awaiting })

	wantLines(t, m.View(100, 40, at(0), Plain()),
		"✓ specify 3 checks ✓ · 1 warning · 2 attempts",
		"◐ build inner loop · pass 2 of 3",
		"│ ✗ implement gate failed · 3 of 3 attempts",
		"│ ✓ verify nothing installed",
		"⏸ review waits for approval",
	)

	set(specify, func(r *Row) { r.Phase = Skipped })
	set(implement, func(r *Row) { r.Phase = Interrupted })
	set(verify, func(r *Row) { r.Phase, r.Sessions = Passed, 1 })
	set(review, func(r *Row) { r.Phase, r.ChecksPassed = Passed, 1 })
	wantLines(t, m.View(100, 40, at(0), Plain()),
		"– specify skipped",
		"│ ■ implement interrupted",
		"│ ✓ verify no checks",
		"✓ review 1 check ✓",
	)
}

func TestANarrowTerminalDropsColumnsBeforeItCutsNames(t *testing.T) {
	m := midRun()

	wide := squash(m.View(72, 40, at(110), Plain()))
	medium := squash(m.View(60, 40, at(110), Plain()))
	small := squash(m.View(48, 40, at(110), Plain()))
	tiny := squash(m.View(36, 40, at(110), Plain()))

	if !has(wide, "✓ specify 2 checks ✓ 4 turns $0.25 10s") {
		t.Errorf("72 columns: want every column:\n%s", strings.Join(wide, "\n"))
	}
	if !has(medium, "✓ specify 2 checks ✓ $0.25 10s") || !has(medium, "━━━━━╸──────── 2 of 5 · $0.50 of $10.00 · 1m 50s") {
		t.Errorf("60 columns: want no turns and a short footer:\n%s", strings.Join(medium, "\n"))
	}
	if !has(small, "✓ specify 2 checks ✓ 10s") || !has(small, "2 of 5 · $0.50 of $10.00 · 1m 50s") {
		t.Errorf("48 columns: want no turns, no cost and no bar:\n%s", strings.Join(small, "\n"))
	}
	if !has(tiny, "✓ specify 10s") || !has(tiny, "│ ⠋ verify 1m 30s") {
		t.Errorf("36 columns: want glyph, name and time:\n%s", strings.Join(tiny, "\n"))
	}
}

func TestAShortTerminalFoldsTheStepsThatAreDoneAndTheStepsToCome(t *testing.T) {
	m := &Model{}
	var nodes []progress.Node
	run := newRun()
	run.Steps = nil
	for i := 0; i < 12; i++ {
		addr := factory.Address{Loop: "outer", Step: fmt.Sprintf("step-%02d", i)}
		nodes = append(nodes, progress.Node{Addr: addr})
		run.Steps = append(run.Steps, journal.Step{Loop: addr.Loop, Step: addr.Step, Status: journal.StepTodo})
	}
	m.Apply(progress.RunStarted{Run: run, Factory: "demo", Tree: nodes}, at(0))
	for i := 0; i < 5; i++ {
		m.Rows[i].Phase = Passed
	}
	m.Apply(progress.AgentStarted{Addr: m.Rows[5].Addr, Attempt: 1, MaxAttempts: 3}, at(0))

	got := m.View(80, 12, at(1), Plain())

	wantLines(t, got, "✓ 5 steps passed", "⠋ step-05 agent 1s", "○ 6 steps to go")
	if n := strings.Count(got, "\n"); n > 11 {
		t.Errorf("the view has %d lines in a terminal of 12:\n%s", n+1, got)
	}
}

func TestAFailedGateIsADigestWithTheFailedCheckFirst(t *testing.T) {
	m := started()
	e := progress.GateFinished{Addr: review, Result: reviewGate(t), Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}

	got := m.Notice(e, 80, Plain())

	wantLines(t, got,
		"✗ gate outer/review failed · attempt 1 of 3 · findings go back to the agent",
		"✗ spec-as-code/business-wording judge · 0.52, needs 0.80 · 8 findings",
		"specs/use-cases/UC-003-see-all-tasks.md",
		"… 2 more in 1 file",
		"✓ code-review/code-quality judge · 0.88, needs 0.75 · 8 notes",
		"✓ 3 more checks passed",
		"all findings in full: factory status --findings",
	)
	lines := squash(got)
	if at := indexOf(lines, "✗ spec-as-code/business-wording judge · 0.52, needs 0.80 · 8 findings"); at != 1 {
		t.Errorf("the failed check is line %d of the digest, want it right under the verdict:\n%s", at, got)
	}
	golden(t, "digest-80", got)
	golden(t, "digest-60", m.Notice(e, 60, Plain()))
}

func indexOf(lines []string, want string) int {
	for i, line := range lines {
		if line == want {
			return i
		}
	}
	return -1
}

func TestTheDigestSaysWhatFollowsTheGate(t *testing.T) {
	m := started()
	result := failed(build, "built")

	loop := m.Notice(progress.GateFinished{Addr: build, Result: result, Attempt: 1, MaxAttempts: 3, Next: progress.NextLoop}, 100, Plain())
	end := m.Notice(progress.GateFinished{Addr: build, Result: result, Attempt: 3, MaxAttempts: 3, Next: progress.NextEnd}, 100, Plain())
	pass := m.Notice(progress.GateFinished{Addr: build, Result: passed(build, "built")}, 100, Plain())

	back := m.Notice(progress.GateFinished{Addr: review, Result: failed(review, "wording"), Attempt: 1, MaxAttempts: 3, Next: progress.NextBack, Back: specify}, 100, Plain())

	wantLines(t, loop, "✗ gate outer/build failed · pass 1 of 3 · the inner loop runs again", "specs/a.md", "3: not good")
	wantLines(t, back, "✗ gate outer/review failed · attempt 1 of 3 · the run goes back to step outer/specify")
	wantLines(t, end, "✗ gate outer/build failed · pass 3 of 3")
	if pass != "" {
		t.Errorf("a passed gate has a notice:\n%s", pass)
	}
}

func TestAPassedGateWithAWarningAndACheckThatCouldNotRunAreShown(t *testing.T) {
	m := started()
	result := passed(specify, "format")
	result.Checks = append(result.Checks, gate.CheckResult{
		Package: "demo", Check: "style", Type: "validator", OnFail: "warn", Status: check.StatusWarn,
		Findings: []check.Finding{{Artifact: "specs/a.md", Message: "long sentences"}},
	})
	warned := m.Notice(progress.GateFinished{Addr: specify, Result: result, Attempt: 1, MaxAttempts: 3}, 80, Plain())

	broken := failed(specify, "format")
	broken.Checks[0].Status, broken.Checks[0].Findings = check.StatusError, nil
	broken.Checks[0].Error = "exec: \"go\": executable file not found in $PATH"
	errored := m.Notice(progress.GateFinished{Addr: specify, Result: broken, Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}, 80, Plain())

	wantLines(t, warned, "⚠ gate outer/specify passed with 1 warning", "⚠ demo/style validator · 1 finding", "long sentences", "✓ 1 more check passed")
	wantLines(t, errored, "✗ demo/format validator · could not run", `exec: "go": executable file not found in $PATH`)
}

func TestTheOtherEventsThatAPersonShouldSeeAreNotices(t *testing.T) {
	m := started()
	notice := func(e progress.Event) string { return m.Notice(e, 80, Plain()) }

	wantLines(t, notice(progress.AgentFinished{Addr: verify, Attempt: 1, MaxAttempts: 3, Err: errors.New("claude session ended with an error: error_max_budget_usd")}),
		"✗ agent of inner/verify failed · attempt 1 of 3 · the retry gets the error",
		"claude session ended with an error: error_max_budget_usd")
	wantLines(t, notice(progress.AgentFinished{Addr: review, Attempt: 2, MaxAttempts: 3, Refused: []string{"Bash: sed -i s/a/b/ specs/a.md", "WebFetch", "Bash: curl x", "Bash: curl y", "Bash: curl z"}}),
		"⚠ outer/review · 5 tool calls refused",
		"Bash: sed -i s/a/b/ specs/a.md",
		"… 2 more in run.json")
	wantLines(t, m.Notice(progress.ToolsDenied{Addr: review, Tools: []string{"Bash(go *)", "WebFetch"}}, 120, Plain()),
		"⚠ outer/review · runner.yaml denies tools that its guidance needs: Bash(go *), WebFetch")
	wantLines(t, notice(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 2, MaxPasses: 3}),
		"↻ inner loop · pass 2 of 3 · sent back by gate outer/build")

	for _, quiet := range []progress.Event{
		// A session that the person cut off did not fail, and gets no retry.
		progress.AgentFinished{Addr: verify, Attempt: 1, MaxAttempts: 3, Err: errors.New("signal: killed"), Stopped: true},
		progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3},
		progress.AgentFinished{Addr: verify, Attempt: 1, MaxAttempts: 3},
		progress.NoGuidance{Addr: verify},
		progress.AgentStarted{Addr: verify},
	} {
		if got := notice(quiet); got != "" {
			t.Errorf("%T has a notice:\n%s", quiet, got)
		}
	}
}

func TestFindingsInFullAreWrappedAndGroupedByFileAndCriterion(t *testing.T) {
	got := Findings(reviewGate(t), 80, Plain())

	wantLines(t, got,
		"✗ spec-as-code/business-wording judge · 0.52, needs 0.80",
		"specs/use-cases/UC-003-see-all-tasks.md",
		"● 1. No implementation terms",
		`Main flow step 2: "The shop shows all tasks on one page" uses "page", a`,
		"✓ code-review/code-quality judge · 0.88, needs 0.75",
	)
	golden(t, "findings-80", got)
}

// ended plays a run to its end and returns the model with the record.
func ended(status, reason, message string, steps map[factory.Address]string) *Model {
	m := midRun()
	end := newRun()
	end.Status, end.Reason, end.Message, end.CostUSD = status, reason, message, 0.73
	for i := range end.Steps {
		if s, ok := steps[end.Steps[i].Address()]; ok {
			end.Steps[i].Status = s
		}
	}
	m.Apply(progress.RunFinished{Run: end}, at(120))
	return m
}

func all(status string) map[factory.Address]string {
	return map[factory.Address]string{specify: status, implement: status, verify: status, build: status, review: status}
}

func TestACompletedRunEndsWithItsTotals(t *testing.T) {
	m := ended(journal.Completed, "", "", all(journal.StepPassed))
	m.Base = "/ws"

	got := m.View(80, 40, at(130), Plain())

	wantLines(t, got,
		"│ ✓ implement no checks 4 turns $0.25 10s",
		"✓ completed 5 steps · 2 agent sessions · $0.73 · 2m 00s",
		"record .factory/runs/20261217-064647-e1ad",
	)
	for _, gone := range []string{"⎿", "━", "⠋"} {
		if strings.Contains(got, gone) {
			t.Errorf("the last frame still has %q:\n%s", gone, got)
		}
	}
	golden(t, "completed-80", got)
}

func TestARunThatWaitsForApprovalSaysWhatToTypeNext(t *testing.T) {
	steps := all(journal.StepPassed)
	steps[review] = journal.StepAwaiting
	m := ended(journal.Awaiting, "", "gate outer/review waits for approval", steps)
	pending := gate.Result{Loop: "outer", Step: "review", Status: gate.StatusPending, Checks: []gate.CheckResult{{
		Package: "sign-off", Check: "release-sign-off", Type: "approval", OnFail: "block", Status: check.StatusPending,
		Findings: []check.Finding{{Message: "waiting for a person to approve 12 file(s)"}},
	}}}
	m.Final.Attempts = []journal.Attempt{{Seq: 1, Loop: "outer", Step: "review", Gate: &pending, Dir: "009-outer-review"}}

	got := m.View(80, 40, at(130), Plain())

	wantLines(t, got,
		"⏸ review waits for approval",
		"⏸ waits for approval at outer/review · $0.73 so far",
		"sign-off/release-sign-off · waiting for a person to approve 12 file(s)",
		"next factory approve",
		"then factory produce --resume 20261217-064647-e1ad",
		`reject factory approve --reject --reason "..."`,
	)
	golden(t, "awaiting-80", got)
}

func TestAFailedRunEndsWithTheFindingsAndTheNextStep(t *testing.T) {
	steps := map[factory.Address]string{specify: journal.StepPassed, implement: journal.StepPassed, verify: journal.StepFailed}
	m := ended(journal.Failed, journal.ReasonGate, "step inner/verify did not pass its gate in 3 attempt(s)", steps)
	m.Base = "/ws"
	result := failed(verify, "go-test")
	m.Final.Attempts = []journal.Attempt{{Seq: 11, Loop: "inner", Step: "verify", Gate: &result, Dir: "011-inner-verify"}}

	got := m.View(80, 40, at(130), Plain())

	wantLines(t, got,
		"✗ demo/go-test validator",
		"● format",
		"line 3: not good",
		"✗ failed at inner/verify · $0.73",
		"step inner/verify did not pass its gate in 3 attempt(s)",
		"record .factory/runs/20261217-064647-e1ad/011-inner-verify",
		"next repair the findings, then",
		"factory produce --resume 20261217-064647-e1ad",
	)
	golden(t, "failed-80", got)
}

func TestTheOtherWaysARunFailsNameWhatToDo(t *testing.T) {
	steps := map[factory.Address]string{specify: journal.StepPassed, implement: journal.StepFailed}

	tampered := ended(journal.Failed, journal.ReasonIntegrity, "the agent of step inner/implement changed protected files: factory.yaml. Restore them, for example with `apm install`, before you trust a gate again", steps)
	broke := ended(journal.Failed, journal.ReasonBudget, "the run's budget of $10.00 is used up ($10.02 spent) before step inner/implement", steps)

	wantLines(t, tampered.View(100, 40, at(130), Plain()),
		"│ ✗ implement changed protected files 4 turns $0.25 10s",
		"next restore the files, for example with `apm install`, then")
	wantLines(t, broke.View(100, 40, at(130), Plain()),
		"│ ✗ implement budget used up 4 turns $0.25 10s",
		"the run's budget of $10.00 is used up ($10.02 spent) before step inner/implement",
		"next raise budget_usd in runner.yaml, then")
}

func TestAStoppedRunSaysHowToGoOn(t *testing.T) {
	asked := ended(journal.Stopped, "", "stopped after step outer/specify, as asked", map[factory.Address]string{specify: journal.StepPassed})
	wantLines(t, asked.View(80, 40, at(130), Plain()),
		"■ stopped after step outer/specify, as asked · $0.73",
		"next factory produce --resume 20261217-064647-e1ad")

	cut := ended(journal.Stopped, "", "interrupted at step inner/verify", map[factory.Address]string{specify: journal.StepPassed, implement: journal.StepPassed})
	wantLines(t, cut.View(80, 40, at(130), Plain()),
		"│ ■ verify interrupted 3 turns 1m 40s",
		"■ interrupted at step inner/verify · $0.73")
}

func TestAfterCtrlCTheFooterSaysTheRunIsStopping(t *testing.T) {
	m := midRun()
	m.Stopping = true

	wantLines(t, m.View(80, 40, at(110), Plain()), "━━━━━━━━━╸────────────── stopping…")
}

func TestNoLineIsWiderThanTheTerminal(t *testing.T) {
	long := midRun()
	long.Apply(progress.AgentActivity{Addr: verify, Turns: 4, Tool: "Bash", Detail: strings.Repeat("go test ./... && ", 20)}, at(30))
	long.Rows[0].Addr.Step = "a-step-with-a-very-long-name-indeed"
	gateEvent := progress.GateFinished{Addr: review, Result: reviewGate(t), Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}
	failedRun := ended(journal.Failed, journal.ReasonGate, "step inner/verify did not pass its gate in 3 attempt(s)", map[factory.Address]string{verify: journal.StepFailed})
	result := reviewGate(t)
	failedRun.Final.Attempts = []journal.Attempt{{Seq: 7, Loop: "inner", Step: "verify", Gate: &result, Dir: "007-inner-verify"}}

	for width := 20; width <= 130; width += 3 {
		texts := map[string]string{
			"running view": long.View(width, 40, at(110), Plain()),
			"digest":       long.Notice(gateEvent, width, Plain()),
			"findings":     Findings(reviewGate(t), width, Plain()),
			"failed view":  failedRun.View(width, 40, at(130), Plain()),
			"refused":      long.Notice(progress.AgentFinished{Addr: review, Refused: []string{strings.Repeat("Bash: sed -i ", 30)}}, width, Plain()),
		}
		for name, text := range texts {
			for _, line := range strings.Split(text, "\n") {
				if w := ansi.StringWidth(line); w > width {
					t.Errorf("%s at %d columns has a line of %d: %q", name, width, w, line)
				}
			}
		}
	}
}

func TestColourChangesNoCharacterOfTheView(t *testing.T) {
	m := midRun()
	e := progress.GateFinished{Addr: review, Result: reviewGate(t), Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}

	if plain, coloured := m.View(80, 40, at(110), Plain()), m.View(80, 40, at(110), Colours()); ansi.Strip(coloured) != plain || coloured == plain {
		t.Errorf("the coloured view differs from the plain one in more than colour, or has none:\n%q\n%q", coloured, plain)
	}
	if plain, coloured := m.Notice(e, 80, Plain()), m.Notice(e, 80, Colours()); ansi.Strip(coloured) != plain {
		t.Errorf("the coloured digest differs from the plain one in more than colour")
	}
}

func TestTheSpinnerMovesWithTheClock(t *testing.T) {
	m := midRun()

	a, b := m.View(80, 40, at(110), Plain()), m.View(80, 40, at(110.1), Plain())

	if !strings.Contains(a, "⠋ verify") || !strings.Contains(b, "⠙ verify") {
		t.Errorf("the spinner did not move from ⠋ to ⠙ in a tenth of a second:\n%s\n%s", a, b)
	}
}

func TestAViewThatIsHaltedKeepsTheTreeAsItStands(t *testing.T) {
	m := midRun()

	m.Halt(at(120))
	got := m.View(80, 40, at(500), Plain())

	wantLines(t, got, "○ build inner loop", "│ ■ verify agent · attempt 2 of 3 3 turns 1m 40s")
	for _, gone := range []string{"⎿", "━", "⠋"} {
		if strings.Contains(got, gone) {
			t.Errorf("the halted view still has %q:\n%s", gone, got)
		}
	}
}

func TestTheGateOfAStepThatRunsALoopListsItsChecksUnderTheLoop(t *testing.T) {
	m := started()
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3}, at(0))
	work(m, implement, 0)
	m.Apply(progress.GateStarted{Addr: build, Checks: planned("built")}, at(10))
	m.Apply(progress.CheckStarted{Addr: build, Index: 0}, at(10))

	lines := squash(m.View(80, 40, at(11), Plain()))

	row, last, checks := indexOf(lines, "⠋ build gate · 0 of 1 check 1s"), indexOf(lines, "│ ○ verify"), indexOf(lines, "⠋ demo/built validator")
	if row < 0 || !(row < last && last < checks) {
		t.Errorf("build is line %d, its last step line %d, its check line %d; want them in that order:\n%s", row, last, checks, strings.Join(lines, "\n"))
	}
}

func TestAStepThatRanALoopTwiceSaysPassesNotAttempts(t *testing.T) {
	m := started()
	r := m.Row(build)
	r.Phase, r.ChecksPassed, r.Tries = Passed, 2, 2

	wantLines(t, m.View(80, 40, at(0), Plain()), "✓ build 2 checks ✓ · 2 passes")
}

func TestAStepThatTookNoTimeToSpeakOfShowsNone(t *testing.T) {
	m := started()
	r := m.Row(review)
	r.Phase, r.Elapsed = Passed, 3*time.Millisecond

	wantLines(t, m.View(80, 40, at(0), Plain()), "✓ review nothing installed")
}
