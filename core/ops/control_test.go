package ops

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/runner"
)

// held starts a run whose session waits, and returns when the session waits.
// done gets the error of the runner when the run ended.
func held(t *testing.T) (s *Session, run *journal.Run, worker *factorytest.Agent, done chan error) {
	t.Helper()
	s = open(t, factorytest.Workspace(t, factorytest.Passing))
	worker = &factorytest.Agent{Hold: make(chan struct{})}
	run, err := s.Start("Customers can cancel an order.", true, now)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Runner(engine(worker), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.StopEvery = 5 * time.Millisecond
	done = make(chan error, 1)
	go func() { done <- r.Run(context.Background(), run, runner.Options{By: "ben"}) }()
	for !worker.Holding() {
		time.Sleep(time.Millisecond)
	}
	return s, run, worker, done
}

func ended(t *testing.T, done chan error) {
	t.Helper()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the run did not end")
	}
}

func TestStopAfterTheStepLetsTheSessionEndAndStopsTheRun(t *testing.T) {
	s, run, worker, done := held(t)
	// Another program asks: it reads the record from disk.
	other, err := LoadRun(s.Workspace, run.ID)
	if err != nil {
		t.Fatal(err)
	}

	if err := Stop(other, "ana", false, now); err != nil {
		t.Fatal(err)
	}
	close(worker.Hold)
	ended(t, done)

	if run.Status != journal.Stopped || run.Message != "stopped after step outer/specify, as ana asked" || worker.Sessions() != 1 {
		t.Fatalf("status %q, message %q, %d session(s): want the run stopped after specify", run.Status, run.Message, worker.Sessions())
	}
	last := run.Acts[len(run.Acts)-1]
	if last.What != journal.ActStopped || last.By != "ana" || last.Step != "outer/specify" {
		t.Errorf("last act = %+v, want the stop of ana", last)
	}
}

func TestStopNowEndsTheSessionThatRuns(t *testing.T) {
	s, run, worker, done := held(t)
	other, err := LoadRun(s.Workspace, run.ID)
	if err != nil {
		t.Fatal(err)
	}

	if err := Stop(other, "ana", true, now); err != nil {
		t.Fatal(err)
	}
	ended(t, done)

	if run.Status != journal.Stopped || run.Message != "stopped at step outer/specify, as ana asked" || worker.Sessions() != 1 {
		t.Fatalf("status %q, message %q, %d session(s): want the run stopped at specify", run.Status, run.Message, worker.Sessions())
	}
}

func TestStopRefusesARunThatIsNotAtWork(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))
	run, err := s.Start("Customers can cancel an order.", true, now)
	if err != nil {
		t.Fatal(err)
	}
	run.Status = journal.Completed

	err = Stop(run, "ana", false, now)

	var notAtWork *NotAtWorkError
	if !errors.As(err, &notAtWork) || notAtWork.Status != journal.Completed {
		t.Fatalf("err = %v, want that the run is not at work", err)
	}
	if req, _ := run.StopRequested(); req != nil {
		t.Errorf("a request was written: %+v", req)
	}
}

func TestConsoleReadsTheSessionAtWorkAndTheSessionsThatEnded(t *testing.T) {
	s, run, worker, done := held(t)
	during, err := LoadRun(s.Workspace, run.ID)
	if err != nil {
		t.Fatal(err)
	}

	attempt, live, err := AttemptOf(during, 0)
	if err != nil || !live || attempt.Seq != 1 || attempt.Step != "specify" {
		t.Fatalf("attempt = %+v, live %v, %v: want the attempt at work", attempt, live, err)
	}
	lines, kept, err := Console(during, attempt)
	if err != nil || !kept || len(lines) != 1 || lines[0].Tool != "Read" {
		t.Fatalf("console = %+v, kept %v, %v: want the one line of the session at work", lines, kept, err)
	}

	close(worker.Hold)
	ended(t, done)

	attempt, live, err = AttemptOf(run, 1)
	if err != nil || live || attempt.Agent == nil {
		t.Fatalf("attempt = %+v, live %v, %v: want the attempt that ended", attempt, live, err)
	}
	if lines, _, _ = Console(run, attempt); len(lines) != 2 || lines[1].Tool != "Write" {
		t.Errorf("console = %+v, want both lines", lines)
	}
	if _, _, err := AttemptOf(run, 99); err == nil {
		t.Error("an attempt that the run does not have gave no error")
	}
}
