package ops

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/teoeter/baukasten-factory/core/internal/runcfg"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// RunsLimitError says the limit of the runs at once is reached (BR-0223).
type RunsLimitError struct {
	// AtWork is how many runs are at work in the home workspace and its
	// run workspaces.
	AtWork int
	// Limit is max_runs of the runner settings of the home workspace.
	Limit int
}

func (e *RunsLimitError) Error() string {
	runs := fmt.Sprintf("%d runs are at work", e.AtWork)
	if e.AtWork == 1 {
		runs = "1 run is at work"
	}
	return fmt.Sprintf("%s and the limit of the runs at once is %d: wait until a run has ended, or raise max_runs in the runner settings of the home workspace", runs, e.Limit)
}

// Free says why no run can start or continue in the workspace of s now: a
// run is at work there (BR-0222), or the limit of the runs at once is
// reached (BR-0223). It is nil when one can. It takes no lock and writes
// nothing, so a run that is refused leaves no record.
func (s *Session) Free() error { return s.free(false, nil) }

// free asks the question of Free. With own it asks for a run workspace of
// the workspace that is still to be made, in which no run is at work. cfg
// is the runner settings when the caller has read them.
func (s *Session) free(own bool, cfg *runcfg.Config) error {
	if !own {
		if id, held := journal.AtWork(s.Workspace); held {
			return &AtWorkError{Run: id, Start: true}
		}
	}
	if cfg == nil {
		var err error
		if cfg, err = s.Config(""); err != nil {
			// Settings that do not load stop the run where it reads them.
			return nil
		}
	}
	home, _ := Home(s.Workspace)
	limit := s.maxRuns(home, cfg)
	if n := countAtWork(home); n >= limit {
		return &RunsLimitError{AtWork: n, Limit: limit}
	}
	return nil
}

// maxRuns is the limit of the runs at once: the one of the home workspace
// as it is on disk, also for a run in a run workspace (ADR-0065).
func (s *Session) maxRuns(home string, cfg *runcfg.Config) int {
	if !sameFolder(home, s.Workspace) {
		if n, ok := runcfg.MaxRunsIn(filepath.Join(home, DefaultRunnerFile)); ok {
			return n
		}
	}
	return cfg.MaxRuns
}

// countAtWork counts the runs at work in a home workspace and its run
// workspaces.
func countAtWork(home string) int {
	n := 0
	if _, held := journal.AtWork(home); held {
		n++
	}
	places, _ := RunWorkspaces(home)
	for _, place := range places {
		if place.Missing {
			continue
		}
		if _, held := journal.AtWork(place.Dir); held {
			n++
		}
	}
	return n
}

// admit gives the runner what it asks before a run starts or continues: the
// lock of the workspace for that run, when no run is at work there and the
// limit of the runs at once is not reached (ADR-0065). The runner holds the
// lock until the run ends, stops or waits. Two programs that ask at the
// same moment pass one after the other, through the gate of the home
// workspace. On a system without such locks every run is let through, and
// the rules hold only inside one program.
func (s *Session) admit(cfg *runcfg.Config) func(runID string) (release func(), err error) {
	return func(runID string) (func(), error) {
		home, _ := Home(s.Workspace)
		gate, err := journal.Gate(home)
		if err != nil {
			return nil, err
		}
		defer gate.Release()
		if err := s.free(false, cfg); err != nil {
			return nil, err
		}
		lock, err := journal.Acquire(s.Workspace, runID)
		var held *journal.HeldError
		switch {
		case errors.Is(err, journal.ErrNoLocks):
			return func() {}, nil
		case errors.As(err, &held):
			return nil, &AtWorkError{Run: held.Run, Start: true}
		case err != nil:
			return nil, err
		}
		return lock.Release, nil
	}
}
