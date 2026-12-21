package journal

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/fgc/factory"
)

func newRun(t *testing.T) *Run {
	t.Helper()
	run, err := Create(t.TempDir(), "Build it.", []factory.Address{{Loop: "outer", Step: "specify"}}, time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func TestTheConsoleOfAnAttemptKeepsOneLineForEachToolCall(t *testing.T) {
	run := newRun(t)
	at := time.Date(2026, 12, 20, 9, 0, 5, 0, time.UTC)
	first := ConsoleLine{N: 1, At: at, Tool: "Read", Detail: "app/a.go", Output: "package a", DurationMS: 12}
	second := ConsoleLine{N: 2, At: at.Add(time.Second), Tool: "Bash", Detail: "go install x", Output: "denied", Failed: true}
	for _, line := range []ConsoleLine{first, second} {
		if err := run.AppendConsole("001-outer-specify", line); err != nil {
			t.Fatal(err)
		}
	}

	lines, kept, err := run.Console("001-outer-specify")
	if err != nil {
		t.Fatal(err)
	}
	if !kept || len(lines) != 2 || lines[0] != first || lines[1] != second {
		t.Fatalf("console = %+v, kept %v: want the two lines", lines, kept)
	}

	// The runner marks the refused calls when the session ended.
	second.Refused = true
	if err := run.WriteConsole("001-outer-specify", []ConsoleLine{first, second}); err != nil {
		t.Fatal(err)
	}
	lines, _, err = run.Console("001-outer-specify")
	if err != nil || len(lines) != 2 || !lines[1].Refused {
		t.Fatalf("console = %+v, %v: want the second line refused", lines, err)
	}
}

func TestAnAttemptWithoutAConsoleSaysThatNoneWasKept(t *testing.T) {
	run := newRun(t)

	lines, kept, err := run.Console("001-outer-specify")

	if err != nil || kept || lines != nil {
		t.Fatalf("console = %+v, kept %v, %v: want none", lines, kept, err)
	}

	// A session that made no tool call has a console without lines.
	if err := run.WriteConsole("001-outer-specify", nil); err != nil {
		t.Fatal(err)
	}
	lines, kept, err = run.Console("001-outer-specify")
	if err != nil || !kept || len(lines) != 0 {
		t.Fatalf("console = %+v, kept %v, %v: want a console without lines", lines, kept, err)
	}
}

func TestALineThatIsNotWholeYetIsLeftOut(t *testing.T) {
	run := newRun(t)
	if err := run.AppendConsole("001-outer-specify", ConsoleLine{N: 1, Tool: "Read"}); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(run.Dir(), "001-outer-specify", ConsoleFile), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(`{"n":2,"tool":"Ba`); err != nil {
		t.Fatal(err)
	}
	file.Close()

	lines, _, err := run.Console("001-outer-specify")

	if err != nil || len(lines) != 1 {
		t.Fatalf("console = %+v, %v: want the one whole line", lines, err)
	}
}

func TestARequestToStopIsWrittenReadAndRemoved(t *testing.T) {
	run := newRun(t)
	if req, err := run.StopRequested(); err != nil || req != nil {
		t.Fatalf("request = %+v, %v: want none before anybody asked", req, err)
	}
	want := StopRequest{By: "ana", At: time.Date(2026, 12, 20, 9, 1, 0, 0, time.UTC), Now: true}

	if err := run.RequestStop(want); err != nil {
		t.Fatal(err)
	}

	got, err := run.StopRequested()
	if err != nil || got == nil || *got != want {
		t.Fatalf("request = %+v, %v: want %+v", got, err, want)
	}
	if err := run.ClearStop(); err != nil {
		t.Fatal(err)
	}
	if err := run.ClearStop(); err != nil {
		t.Fatalf("removing a request that is not there: %v", err)
	}
	if req, _ := run.StopRequested(); req != nil {
		t.Fatalf("request = %+v, want none after it was removed", req)
	}
}

func TestTheRecordKeepsWhoDidWhatAndTheAttemptAtWork(t *testing.T) {
	run := newRun(t)
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	run.Acts = []Act{{What: ActStarted, By: "ana", At: at}, {What: ActStopped, By: "ben", At: at.Add(time.Minute), Step: "outer/specify"}}
	run.Working = &Attempt{Seq: 1, Loop: "outer", Step: "specify", Attempt: 1, StartedAt: at, Dir: "001-outer-specify"}
	if err := run.Save(); err != nil {
		t.Fatal(err)
	}

	got, err := Load(filepath.Dir(filepath.Dir(filepath.Dir(run.Dir()))), run.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Acts) != 2 || got.Acts[1] != run.Acts[1] {
		t.Errorf("acts = %+v, want the two acts", got.Acts)
	}
	if got.Working == nil || got.Working.Dir != "001-outer-specify" || !got.Working.StartedAt.Equal(at) {
		t.Errorf("working = %+v, want the attempt at work", got.Working)
	}
}
