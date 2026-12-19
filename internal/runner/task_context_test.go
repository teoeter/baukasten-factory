package runner

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/agent"
	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// seenChecks keeps every request of a validator, then lets validators decide.
type seenChecks struct {
	validators
	reqs *[]check.Request
}

func (s seenChecks) Run(ctx context.Context, req check.Request) check.Outcome {
	*s.reqs = append(*s.reqs, req)
	return s.validators.Run(ctx, req)
}

// section returns the part of text from heading up to the next heading of
// the first level.
func section(text, heading string) string {
	_, rest, ok := strings.Cut(text, heading+"\n")
	if !ok {
		return ""
	}
	if end := strings.Index(rest, "\n# "); end >= 0 {
		return rest[:end]
	}
	return rest
}

func TestASessionInsideATaskIsToldItsTaskAndTheHandoffsItNeeds(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)

	fx.start(Options{})

	first, second := fx.agent.tasks[1].Prompt, fx.agent.tasks[2].Prompt
	for _, want := range []string{"# Your task\n\nTask 1 of 2: `T1` Add a task\n", "- Due: `UC-001`.", "- Pending: `UC-002`."} {
		if !strings.Contains(first, want) {
			t.Errorf("the session of T1 lacks %q:\n%s", want, first)
		}
	}
	for _, want := range []string{"Task 2 of 2: `T2` Mark a task as done", "- Due: `UC-001`, `UC-002`.", "- Pending: none.", "# Handoffs of the tasks this one needs", "### Handoff of task T1: Add a task"} {
		if !strings.Contains(second, want) {
			t.Errorf("the session of T2 lacks %q:\n%s", want, second)
		}
	}
	if strings.Contains(fx.agent.tasks[0].Prompt, "# Your task") {
		t.Error("the session of outer/specify was told a task")
	}
}

func TestTheReportsOfAnEarlierTaskGoToTheNextTaskOnlyThroughItsHandoff(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)

	fx.start(Options{})

	reports := section(fx.agent.tasks[2].Prompt, "# Reports of earlier steps")
	if !strings.Contains(reports, "## outer/specify") || strings.Contains(reports, "## inner/implement") {
		t.Errorf("the reports of earlier steps in the session of T2:\n%s\nwant outer/specify and not the implement step of T1", reports)
	}
}

func TestTheTaskFileIsProtectedInsideATaskOnly(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)

	fx.start(Options{})

	if slices.Contains(fx.agent.tasks[0].Protected, taskFilePath) || !slices.Contains(fx.agent.tasks[1].Protected, taskFilePath) {
		t.Errorf("protected: specify %v, T1 %v; want the task file protected inside the task only", fx.agent.tasks[0].Protected, fx.agent.tasks[1].Protected)
	}
}

func TestAnAgentThatChangesTheTaskFileStopsTheRun(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step inner/implement") {
			write(t, fx.ws, taskFilePath, twoTasks+"  - id: T3\n    title: More\n")
		}
		return good(n, task)
	}

	fx.start(Options{})

	if fx.run.Reason != journal.ReasonIntegrity || !strings.Contains(fx.run.Message, taskFilePath) {
		t.Errorf("reason = %q, message = %q; want failed for integrity, naming the task file", fx.run.Reason, fx.run.Message)
	}
}

func TestAValidatorInsideATaskIsToldItsTaskAndWhatTheTaskChanged(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, "")
	var reqs []check.Request
	fx.runner.Runners.Validator = seenChecks{passing, &reqs}
	commitTasks(t, fx, twoTasks)

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	var atVerify []*check.TaskContext
	for _, r := range reqs {
		switch r.Loop + "/" + r.Step {
		case "inner/verify":
			atVerify = append(atVerify, r.Task)
		default:
			if r.Task != nil {
				t.Errorf("the check at %s/%s was told task %s", r.Loop, r.Step, r.Task.ID)
			}
		}
	}
	if len(atVerify) != 2 || atVerify[0] == nil || atVerify[1] == nil {
		t.Fatalf("tasks at inner/verify = %v, want T1 and T2", atVerify)
	}
	t1, t2 := atVerify[0], atVerify[1]
	if t1.ID != "T1" || t1.Index != 1 || t1.Total != 2 || t1.Base != fx.run.Ledger.Task("T1").Base ||
		!slices.Equal(t1.Due, []string{"UC-001"}) || !slices.Equal(t1.Pending, []string{"UC-002"}) || !slices.Equal(t1.Changed, []string{"app/code.txt"}) {
		t.Errorf("T1 = %+v, want app/code.txt changed, UC-001 due and UC-002 pending", t1)
	}
	if t2.ID != "T2" || !slices.Equal(t2.Needs, []string{"T1"}) || len(t2.Changed) != 0 || len(t2.Pending) != 0 {
		t.Errorf("T2 = %+v, want nothing changed and nothing pending", t2)
	}
}

func TestAnActionInsideATaskIsToldItsTask(t *testing.T) {
	fx := setupTasks(t, withAction(implement, "    artifacts: [\"app/*.txt\"]\n"+runTrue), passing, twoTasks)
	acts := &fakeActions{}
	fx.runner.Actions = acts

	fx.start(Options{})

	if len(acts.reqs) != 2 || acts.reqs[0].Task == nil || acts.reqs[0].Task.ID != "T1" || acts.reqs[1].Task == nil || acts.reqs[1].Task.ID != "T2" {
		t.Fatalf("actions ran %d time(s), tasks %+v; want T1 then T2", len(acts.reqs), acts.reqs)
	}
	if acts.reqs[0].Task.Changed == nil {
		t.Error("the action was given no list of changed files")
	}
}
