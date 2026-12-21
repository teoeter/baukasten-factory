package report

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/progress"
)

// Lines is the sink for a log: it prints one line per event of a run, and
// the report of every gate. It is what a pipe, a CI job and `--json` get.
type Lines struct {
	W io.Writer
}

func (l Lines) Handle(event progress.Event) {
	switch e := event.(type) {
	case progress.RunStarted:
		l.printf("run %s", e.Run.ID)
	case progress.LoopStarted:
		if e.Pass > 1 {
			l.printf("loop %s: pass %d of %d, sent back by gate %s", e.Loop, e.Pass, e.MaxPasses, e.Addr)
		}
	case progress.TaskStarted:
		if e.Resumed {
			l.printf("task %s (%d of %d): continues: %s", e.ID, e.Index, e.Total, e.Title)
			return
		}
		l.printf("task %s (%d of %d): started: %s", e.ID, e.Index, e.Total, e.Title)
	case progress.TaskFinished:
		l.printf("task %s (%d of %d): %s", e.ID, e.Index, e.Total, e.Status)
	case progress.NoGuidance:
		l.printf("step %s: no guidance installed, no agent started", e.Addr)
	case progress.ToolsDenied:
		l.printf("step %s: the runner settings deny tools that the guidance of this step needs: %s", e.Addr, strings.Join(e.Tools, ", "))
	case progress.AgentStarted:
		l.printf("step %s: agent started, attempt %d of %d", e.Addr, e.Attempt, e.MaxAttempts)
	case progress.AgentFinished:
		if e.Err != nil {
			l.printf("step %s: agent failed: %v", e.Addr, e.Err)
			return
		}
		l.printf("step %s: agent finished: %d turn(s), $%.2f, %s", e.Addr, e.Turns, e.CostUSD, e.Duration.Round(time.Second))
		if n := len(e.Refused); n > 0 {
			l.printf("step %s: %d tool call(s) outside the step's tools were refused; run.json names them", e.Addr, n)
		}
	case progress.ActionFinished:
		if e.Err != nil {
			l.printf("step %s: action %s/%s %s: %v", e.Addr, e.Package, e.Action, e.Status, e.Err)
			return
		}
		l.printf("step %s: action %s/%s %s", e.Addr, e.Package, e.Action, e.Status)
	case progress.GateFinished:
		Text(l.W, e.Result)
		if e.Next == progress.NextBack {
			l.printf("loop %s: goes back to step %s, sent back by gate %s", e.Addr.Loop, e.Back, e.Addr)
		}
	case progress.RunFailed:
		l.printf("run failed: %s", e.Message)
	}
}

func (l Lines) printf(format string, args ...any) {
	fmt.Fprintf(l.W, format+"\n", args...)
}
