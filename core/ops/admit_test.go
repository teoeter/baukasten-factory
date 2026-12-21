package ops

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/runner"
)

func needsLocks(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("this system has no lock that ends with its program")
	}
}

// atWork starts a run whose agent waits, and returns when its session is
// at work. The run ends when release is called.
func atWork(t *testing.T, s *Session) (run *journal.Run, release func()) {
	t.Helper()
	worker := &factorytest.Agent{Hold: make(chan struct{})}
	run, err := s.Start("Customers can cancel an order.", true, now)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Runner(engine(worker), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- r.Run(context.Background(), run, runner.Options{}) }()
	for deadline := time.Now().Add(10 * time.Second); !worker.Holding(); {
		select {
		case err := <-done:
			t.Fatalf("the run ended before its session was at work: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the session of the run did not start")
		}
		time.Sleep(5 * time.Millisecond)
	}
	released := false
	release = func() {
		if released {
			return
		}
		released = true
		close(worker.Hold)
		if err := <-done; err != nil {
			t.Errorf("the run that was at work: %v", err)
		}
	}
	t.Cleanup(release)
	return run, release
}

func TestASecondRunInTheSameWorkspaceIsRefused(t *testing.T) {
	needsLocks(t)
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)
	first, release := atWork(t, s)

	_, err := open(t, ws).Start("Customers can change an order.", true, now.Add(time.Minute))

	var busy *AtWorkError
	if !errors.As(err, &busy) || busy.Run != first.ID || !busy.Start {
		t.Fatalf("a second run got %v, want an AtWorkError for the start that names %s", err, first.ID)
	}
	if runs, _ := journal.All(ws); len(runs) != 1 {
		t.Errorf("%d runs recorded, want only the run at work", len(runs))
	}

	release()
	if _, err := open(t, ws).Start("Customers can change an order.", true, now.Add(time.Minute)); err != nil {
		t.Errorf("after the first run ended: %v", err)
	}
}

func TestAContinuedRunIsRefusedWhileAnotherRunIsAtWork(t *testing.T) {
	needsLocks(t)
	s, waiting := awaiting(t)
	first, _ := atWork(t, s)

	r, err := s.Runner(engine(&factorytest.Agent{}), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	err = r.Run(context.Background(), waiting, runner.Options{})

	var busy *AtWorkError
	if !errors.As(err, &busy) || busy.Run != first.ID {
		t.Fatalf("the continued run got %v, want an AtWorkError that names %s", err, first.ID)
	}
	if waiting.Status != journal.Awaiting {
		t.Errorf("the refused run has the status %q, want it unchanged", waiting.Status)
	}
}

func TestARunThatWaitsHoldsNoLock(t *testing.T) {
	needsLocks(t)
	s, waiting := awaiting(t)

	if id, held := journal.AtWork(s.Workspace); held {
		t.Fatalf("run %s holds the lock while it waits for a person", id)
	}
	if err := s.Free(); err != nil {
		t.Errorf("a workspace whose run waits is not free: %v", err)
	}
	if _, err := s.Start("Customers can change an order.", true, now.Add(time.Minute)); err != nil {
		t.Errorf("a second run beside %s, which waits: %v", waiting.ID, err)
	}
}

const twoAtOnce = "apiVersion: factory-runner/v1alpha1\nkind: Runner\nmax_runs: 2\n"

func TestARunOverTheLimitOfTheRunsAtOnceIsRefused(t *testing.T) {
	needsLocks(t)
	ws := homeRepo(t)
	home := open(t, ws)
	atWork(t, ownOf(t, home, now))
	folder := t.TempDir()

	_, err := home.RunWorkspace(folder, now.Add(time.Minute))

	var limit *RunsLimitError
	if !errors.As(err, &limit) || limit.AtWork != 1 || limit.Limit != 1 {
		t.Fatalf("err %v, want a RunsLimitError for one run at work and the limit one", err)
	}
	if n := worktrees(t, ws); n != 2 {
		t.Errorf("the repository has %d worktrees, want the checkout and the one run workspace", n)
	}
	// The run in the home workspace itself is over the limit too.
	if _, err := home.Start("Customers can change an order.", true, now.Add(time.Minute)); !errors.As(err, &limit) {
		t.Errorf("a run in the home workspace got %v, want a RunsLimitError", err)
	}
}

func TestTwoRunsWorkAtOnceEachInARunWorkspace(t *testing.T) {
	needsLocks(t)
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	factorytest.Write(t, ws, "runner.yaml", twoAtOnce)
	repository(t, ws)
	home := open(t, ws)

	one := ownOf(t, home, now)
	first, releaseFirst := atWork(t, one)
	two := ownOf(t, home, now.Add(time.Minute))
	second, releaseSecond := atWork(t, two)

	for _, own := range []*Session{one, two} {
		if _, held := journal.AtWork(own.Workspace); !held {
			t.Errorf("no run is at work in %s", own.Workspace)
		}
	}
	var limit *RunsLimitError
	if _, err := home.RunWorkspace(t.TempDir(), now.Add(2*time.Minute)); !errors.As(err, &limit) || limit.AtWork != 2 || limit.Limit != 2 {
		t.Errorf("a third run got %v, want a RunsLimitError for two runs at work and the limit two", err)
	}

	releaseFirst()
	releaseSecond()
	for _, run := range []*journal.Run{first, second} {
		if run.Status != journal.Completed {
			t.Errorf("run %s is %s (%s), want completed", run.ID, run.Status, run.Message)
		}
	}
	if runs, _ := journal.All(ws); len(runs) != 0 {
		t.Errorf("the home workspace holds %d record(s), want none", len(runs))
	}
}

func TestARunThatWaitsDoesNotCountAgainstTheLimit(t *testing.T) {
	needsLocks(t)
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	repository(t, ws)
	home := open(t, ws)
	waiting := through(t, ownOf(t, home, now), now)
	if waiting.Status != journal.Awaiting {
		t.Fatalf("the first run is %s, want a run that waits for an approval", waiting.Status)
	}

	second := through(t, ownOf(t, home, now.Add(time.Minute)), now.Add(time.Minute))

	if second.Status != journal.Awaiting {
		t.Errorf("the second run is %s (%s), want it to work up to its approval", second.Status, second.Message)
	}
	if n := worktrees(t, ws); n != 3 {
		t.Errorf("the repository has %d worktrees, want the checkout and both run workspaces", n)
	}
}

func TestTwoStartsAtTheSameMomentDoNotBothPassTheLimit(t *testing.T) {
	needsLocks(t)
	ws := homeRepo(t)
	home := open(t, ws)
	var owns []*Session
	for i := range 6 {
		owns = append(owns, ownOf(t, home, now.Add(time.Duration(i)*time.Minute)))
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	passed, refused := 0, 0
	var releases []func()
	for _, own := range owns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cfg, err := own.Config("")
			if err != nil {
				t.Error(err)
				return
			}
			release, err := own.admit(cfg)("run")
			mu.Lock()
			defer mu.Unlock()
			var limit *RunsLimitError
			switch {
			case err == nil:
				passed++
				releases = append(releases, release)
			case errors.As(err, &limit):
				refused++
			default:
				t.Errorf("an unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()
	for _, release := range releases {
		release()
	}

	if passed != 1 || refused != len(owns)-1 {
		t.Errorf("%d starts passed and %d were refused, want one to pass the limit of one", passed, refused)
	}
}
