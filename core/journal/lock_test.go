package journal

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

func needsLocks(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("this system has no lock that ends with its program")
	}
}

func TestAWorkspaceGivesItsLockToOneRun(t *testing.T) {
	needsLocks(t)
	ws := t.TempDir()
	lock, err := Acquire(ws, "run-a")
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()

	_, err = Acquire(ws, "run-b")
	var held *HeldError
	if !errors.As(err, &held) {
		t.Fatalf("a second run got %v, want a HeldError", err)
	}
	if held.Run != "run-a" {
		t.Errorf("the lock is held by %q, want run-a", held.Run)
	}
}

func TestALockIsFreeAgainAfterItsRelease(t *testing.T) {
	needsLocks(t)
	ws := t.TempDir()
	lock, err := Acquire(ws, "run-a")
	if err != nil {
		t.Fatal(err)
	}
	lock.Release()
	lock.Release() // a second release does nothing

	again, err := Acquire(ws, "run-b")
	if err != nil {
		t.Fatalf("after the release: %v", err)
	}
	again.Release()

	var none *Lock
	none.Release() // a nil lock does nothing
}

func TestAtWorkNamesTheRunThatHoldsTheLock(t *testing.T) {
	needsLocks(t)
	ws := t.TempDir()
	if id, held := AtWork(ws); held || id != "" {
		t.Fatalf("a workspace without a run store is at work: %q", id)
	}
	lock, err := Acquire(ws, "run-a")
	if err != nil {
		t.Fatal(err)
	}
	if id, held := AtWork(ws); !held || id != "run-a" {
		t.Errorf("AtWork = %q, %v; want run-a, true", id, held)
	}
	// Asking takes nothing: the holder keeps the lock, and a second ask
	// gives the same answer.
	if id, held := AtWork(ws); !held || id != "run-a" {
		t.Errorf("a second AtWork = %q, %v; want run-a, true", id, held)
	}
	lock.Release()
	if id, held := AtWork(ws); held {
		t.Errorf("after the release the workspace is at work: %q", id)
	}
}

// The helper takes the lock and ends without a release, as a program that
// dies does.
func TestTheLockOfAProgramThatEndedIsFree(t *testing.T) {
	needsLocks(t)
	if ws := os.Getenv("JOURNAL_LOCK_HELPER"); ws != "" {
		if _, err := Acquire(ws, "dead"); err != nil {
			os.Exit(3)
		}
		os.Exit(0)
	}
	ws := t.TempDir()
	helper := exec.Command(os.Args[0], "-test.run=^TestTheLockOfAProgramThatEndedIsFree$")
	helper.Env = append(os.Environ(), "JOURNAL_LOCK_HELPER="+ws)
	if out, err := helper.CombinedOutput(); err != nil {
		t.Fatalf("the helper: %v\n%s", err, out)
	}
	if id, held := AtWork(ws); held {
		t.Fatalf("the lock of the program that ended is held by %q", id)
	}
	lock, err := Acquire(ws, "run-b")
	if err != nil {
		t.Fatalf("the lock of a program that ended is not free: %v", err)
	}
	lock.Release()
}

func TestTheGateLetsOneProgramCountAtATime(t *testing.T) {
	needsLocks(t)
	ws := t.TempDir()
	gate, err := Gate(ws)
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	go func() {
		second, err := Gate(ws)
		if err == nil {
			second.Release()
		}
		close(entered)
	}()
	select {
	case <-entered:
		t.Fatal("a second program passed the gate while the first held it")
	default:
	}
	gate.Release()
	<-entered
}
