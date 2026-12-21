package journal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// LockFile is the file in the run store that a run holds while it is at
// work (ADR-0065). The operating system frees it when the program ends, also
// when it dies, so a record that says running and has no holder is a run
// that was interrupted.
const LockFile = "lock"

// gateFile is held only while a program counts the runs at work and takes
// the lock of its run, so that two programs do not both pass a limit.
const gateFile = "admit.lock"

// ErrNoLocks says this system has no lock that ends with its program. The
// rule of one run at work is then held only inside one program.
var ErrNoLocks = errors.New("this system has no file lock that ends with its program")

// HeldError says a run is at work in the workspace: it holds the lock.
type HeldError struct {
	// Run is the id of the run that holds the lock. It is empty when the
	// file names none.
	Run string
}

func (e *HeldError) Error() string {
	if e.Run == "" {
		return "a run is at work in this workspace"
	}
	return fmt.Sprintf("run %s is at work in this workspace", e.Run)
}

// Lock is a held lock of a run store.
type Lock struct {
	once sync.Once
	file *os.File
}

// Release gives the lock back. A second call and a call on a nil lock do
// nothing.
func (l *Lock) Release() {
	if l == nil {
		return
	}
	l.once.Do(func() {
		if l.file != nil {
			unlock(l.file)
			l.file.Close()
		}
	})
}

// Acquire takes the lock of the workspace for a run, without waiting. A
// lock that another run holds gives a HeldError.
func Acquire(workspace, runID string) (*Lock, error) {
	path := filepath.Join(workspace, ".factory", LockFile)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	file, err := lockFile(path, false)
	if errors.Is(err, errHeld) {
		return nil, &HeldError{Run: holder(path)}
	}
	if err != nil {
		return nil, err
	}
	if err := file.Truncate(0); err == nil {
		_, err = file.WriteAt([]byte(runID+"\n"), 0)
	}
	if err != nil {
		unlock(file)
		file.Close()
		return nil, err
	}
	return &Lock{file: file}, nil
}

// AtWork reports whether a program holds the lock of the workspace now, and
// for which run. It takes nothing and writes nothing.
func AtWork(workspace string) (runID string, held bool) {
	path := filepath.Join(workspace, ".factory", LockFile)
	if !probe(path) {
		return "", false
	}
	return holder(path), true
}

// Gate waits for the gate of the workspace and takes it. The caller holds it
// only while it counts the runs at work and takes the lock of its run.
func Gate(workspace string) (*Lock, error) {
	path := filepath.Join(workspace, ".factory", gateFile)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	file, err := lockFile(path, true)
	if errors.Is(err, ErrNoLocks) {
		return &Lock{}, nil
	}
	if err != nil {
		return nil, err
	}
	return &Lock{file: file}, nil
}

// errHeld says another holder has the lock.
var errHeld = errors.New("held")

func holder(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}
