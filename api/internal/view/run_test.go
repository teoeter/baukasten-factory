package view

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/core/journal"
)

func stepOf(t *testing.T, r *Run, loop, step string) RunStep {
	t.Helper()
	for _, s := range r.Steps {
		if s.Loop == loop && s.Step == step {
			return s
		}
	}
	t.Fatalf("the run has no step %s/%s", loop, step)
	return RunStep{}
}

func TestRunSaysWhereEachStepStands(t *testing.T) {
	r, err := Workspace{Dir: fixture.Workspace(t)}.Run(fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"outer/specify":   StatePassed,
		"inner/implement": StatePassed,
		// The first step that did not pass, in a run at work.
		"inner/verify": StateWorks,
		// The step whose loop holds the step at work.
		"outer/build":  StateLoop,
		"outer/review": StateTodo,
	}
	for _, s := range r.Steps {
		if got := s.State; got != want[s.Loop+"/"+s.Step] {
			t.Errorf("%s/%s is %q, want %q", s.Loop, s.Step, got, want[s.Loop+"/"+s.Step])
		}
	}
	if r.StepsPassed != 2 || r.StepsTotal != 5 {
		t.Errorf("%d of %d steps passed", r.StepsPassed, r.StepsTotal)
	}
}

func TestRunOfARunThatIsNotAtWorkHasNoStepAtWork(t *testing.T) {
	ws := fixture.Workspace(t)
	rec := fixture.Record()
	rec.Status, rec.Message = journal.Stopped, "interrupted at step inner/verify"
	fixture.Save(t, ws, rec)

	r, err := Workspace{Dir: ws}.Run(fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}

	if got := stepOf(t, r, "inner", "verify").State; got != StateTodo {
		t.Errorf("verify is %q in a stopped run, want todo", got)
	}
	if got := stepOf(t, r, "outer", "build").State; got != StateTodo {
		t.Errorf("build is %q in a stopped run, want todo", got)
	}
}

func TestRunSumsTheSessionsOfAStep(t *testing.T) {
	r, err := Workspace{Dir: fixture.Workspace(t)}.Run(fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}

	specify := stepOf(t, r, "outer", "specify")
	if specify.Attempts != 2 || specify.MaxAttempts != 3 {
		t.Errorf("specify: attempt %d of %d", specify.Attempts, specify.MaxAttempts)
	}
	if specify.Sessions != 2 || specify.Turns != 20 || specify.DurationMS != 51000 {
		t.Errorf("specify: %d sessions, %d turns, %d ms", specify.Sessions, specify.Turns, specify.DurationMS)
	}
	if specify.CostUSD < 0.2599 || specify.CostUSD > 0.2601 {
		t.Errorf("specify cost %v, want 0.26", specify.CostUSD)
	}
	if specify.Passes != 0 {
		t.Errorf("specify is in no loop that a step runs, passes %d", specify.Passes)
	}
	if specify.Report != "I wrote one use case." {
		t.Errorf("report of specify: %q", specify.Report)
	}

	implement := stepOf(t, r, "inner", "implement")
	if implement.Passes != 2 {
		t.Errorf("implement started over for each of two tasks, passes %d", implement.Passes)
	}
	if len(implement.Refused) != 1 || implement.Refused[0] != "Bash(go install *)" {
		t.Errorf("refused at implement: %v", implement.Refused)
	}

	// Verify works in its second pass. The record has only the attempt of
	// the first: an attempt is recorded when it ends.
	if verify := stepOf(t, r, "inner", "verify"); verify.Passes != 2 {
		t.Errorf("verify works in its second pass, passes %d", verify.Passes)
	}

	// The step that runs the loop: as many passes as its loop, the time of
	// its loop, and no session of its own.
	build := stepOf(t, r, "outer", "build")
	if build.Passes != 2 || build.Sessions != 0 || build.DurationMS != 187000 {
		t.Errorf("build: %d passes, %d sessions, %d ms", build.Passes, build.Sessions, build.DurationMS)
	}
}

func TestRunGivesTheChecksOfAGateWithTheirLastResult(t *testing.T) {
	r, err := Workspace{Dir: fixture.Workspace(t)}.Run(fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}

	verify := stepOf(t, r, "inner", "verify")
	want := CheckState{Package: "demo", Check: "format", Type: "validator", Status: "pass"}
	if len(verify.Checks) != 1 || verify.Checks[0] != want {
		t.Fatalf("checks of verify: %+v", verify.Checks)
	}
	// A check that did not run yet has no status.
	review := stepOf(t, r, "outer", "review")
	if len(review.Checks) != 1 || review.Checks[0].Check != "wording" || review.Checks[0].Status != "" {
		t.Fatalf("checks of review: %+v", review.Checks)
	}
}

func TestRunGivesTheTaskAtWorkAndTheLimit(t *testing.T) {
	r, err := Workspace{Dir: fixture.Workspace(t)}.Run(fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}

	if r.Task == nil || *r.Task != (Task{Step: "outer/build", ID: "T2", Title: "Refuse to cancel a dispatched order", Index: 2, Total: 3}) {
		t.Fatalf("task: %+v", r.Task)
	}
	// 10 for the run and 8 for each of its 3 tasks.
	if r.LimitUSD != 34 {
		t.Errorf("limit %v, want 34", r.LimitUSD)
	}
	if r.Title != "Cancel an order" {
		t.Errorf("title %q", r.Title)
	}
	if r.DurationMS != 372000 {
		t.Errorf("duration %d ms", r.DurationMS)
	}
}

func TestRunGivesWhatHappenedTheNewestFirst(t *testing.T) {
	r, err := Workspace{Dir: fixture.Workspace(t)}.Run(fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}

	if len(r.Events) != 7 {
		t.Fatalf("%d events: %+v", len(r.Events), r.Events)
	}
	// The oldest is the start of the run, under the name of the person.
	if start := r.Events[6]; start.Kind != EventStarted || start.Detail != "ana" || !start.At.Equal(fixture.Start) {
		t.Errorf("oldest event: %+v", start)
	}
	first := r.Events[0]
	if first.Kind != EventGate || first.Step != "implement" || first.Status != "pass" || !first.At.Equal(fixture.Start.Add(5*time.Minute)) {
		t.Errorf("newest event: %+v", first)
	}
	if e := r.Events[1]; e.Kind != EventRefused || e.Detail != "Bash(go install *)" || e.Step != "implement" {
		t.Errorf("second event: %+v", e)
	}
	last := r.Events[5]
	if last.Kind != EventGate || last.Status != "fail" || last.Attempt != 1 || last.MaxAttempts != 3 {
		t.Errorf("oldest event: %+v", last)
	}
}

func TestRunTakesLatestForTheNewestRun(t *testing.T) {
	r, err := Workspace{Dir: fixture.Workspace(t)}.Run("latest")
	if err != nil {
		t.Fatal(err)
	}
	if r.ID != fixture.RunID {
		t.Fatalf("latest is %s", r.ID)
	}
}

func TestRunThatIsNotThereIsNotFound(t *testing.T) {
	ws := Workspace{Dir: fixture.Workspace(t)}
	for _, id := range []string{"20260101-000000-ffff", "../x", ""} {
		if _, err := ws.Run(id); !errors.Is(err, ErrNotFound) {
			t.Errorf("run %q: %v, want not found", id, err)
		}
	}
	if _, err := (Workspace{Dir: fixture.Empty(t)}).Run("latest"); !errors.Is(err, ErrNotFound) {
		t.Errorf("latest of a workspace without a run: %v, want not found", err)
	}
}

func TestRunsListsTheNewestFirst(t *testing.T) {
	runs, err := Workspace{Dir: fixture.Workspace(t)}.Runs()
	if err != nil {
		t.Fatal(err)
	}

	if len(runs) != 2 || runs[0].ID != fixture.RunID || runs[1].ID != fixture.OlderRunID {
		t.Fatalf("runs: %+v", runs)
	}
	older := runs[1]
	if older.Status != "completed" || older.StepsPassed != 5 || older.Title != "Let a customer see the state of an order" {
		t.Errorf("older run: %+v", older)
	}
	// 10 for the run: it had no tasks.
	if older.LimitUSD != 10 {
		t.Errorf("limit of the older run %v", older.LimitUSD)
	}
}

func TestRunsOfAWorkspaceWithoutARunIsAnEmptyList(t *testing.T) {
	runs, err := Workspace{Dir: fixture.Empty(t)}.Runs()
	if err != nil {
		t.Fatal(err)
	}
	if runs == nil || len(runs) != 0 {
		t.Fatalf("runs: %#v", runs)
	}
}

func TestStampChangesWhenTheRecordIsWrittenAgain(t *testing.T) {
	dir := fixture.Workspace(t)
	ws := Workspace{Dir: dir}
	before, err := ws.Stamp("latest")
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := ws.Stamp(fixture.RunID); again != before {
		t.Fatalf("the stamp of the same record differs: %q and %q", before, again)
	}

	rec := fixture.Record()
	rec.UpdatedAt = rec.UpdatedAt.Add(time.Second)
	fixture.Save(t, dir, rec)

	after, err := ws.Stamp("latest")
	if err != nil {
		t.Fatal(err)
	}
	if after == before {
		t.Fatal("the record was written again and the stamp is the same")
	}
	if _, err := ws.Stamp("20260101-000000-ffff"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the stamp of a run that is not there: %v", err)
	}
}

func TestARecordThatCannotBeReadIsAnErrorAndNotAMissingRun(t *testing.T) {
	dir := fixture.Workspace(t)
	broken := filepath.Join(dir, ".factory", "runs", fixture.RunID, "run.json")
	if err := os.WriteFile(broken, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Workspace{Dir: dir}.Run(fixture.RunID)

	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want the error of the record", err)
	}
}
