package ops

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/teoeter/baukasten-factory/core/journal"
)

// Place is a run workspace of a home workspace.
type Place struct {
	// Dir is the run workspace.
	Dir string
	// RunID is the id of the run it was made for: the name of its folder.
	RunID string
	// Missing says version control lists the worktree and its folder is
	// gone: a person removed it without the factory.
	Missing bool
}

// Listed is one run of a home workspace or of one of its run workspaces.
type Listed struct {
	Run *journal.Run
	// Workspace is the workspace that the run works in.
	Workspace string
	// Own says that workspace is a run workspace.
	Own bool
	// AtWork says a program holds the run now.
	AtWork bool
	// Interrupted says the record says running and no program holds the
	// run: the program that ran it ended.
	Interrupted bool
}

// runID is the form of the id of a run, which names the folder of its run
// workspace.
var runID = regexp.MustCompile(`^\d{8}-\d{6}-[0-9a-f]{4}$`)

// RunWorkspaces lists the run workspaces of a home workspace: each worktree
// of its repository whose run store names it as its home. A workspace
// outside version control has none.
func RunWorkspaces(home string) ([]Place, error) {
	out, err := git(home, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, nil // no repository, so no worktrees
	}
	prefix, err := git(home, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, nil
	}
	prefix = strings.TrimSpace(prefix)
	places := []Place{}
	for _, line := range strings.Split(out, "\n") {
		tree, ok := strings.CutPrefix(line, "worktree ")
		if !ok {
			continue
		}
		dir := filepath.Join(tree, filepath.FromSlash(prefix))
		if sameFolder(dir, home) {
			continue
		}
		if _, err := os.Stat(tree); err != nil {
			// The folder is gone, and with it the file that named its
			// home. Only its name says that it held a run.
			if id := filepath.Base(tree); runID.MatchString(id) {
				places = append(places, Place{Dir: dir, RunID: id, Missing: true})
			}
			continue
		}
		if of, own := Home(dir); own && sameFolder(of, home) {
			places = append(places, Place{Dir: dir, RunID: filepath.Base(tree)})
		}
	}
	return places, nil
}

// Runs lists the runs of a home workspace and of each of its run
// workspaces, the newest first. missing names the run workspaces whose
// folder is gone.
func Runs(home string) (runs []Listed, missing []Place, err error) {
	places, err := RunWorkspaces(home)
	if err != nil {
		return nil, nil, err
	}
	_, own := Home(home)
	runs = []Listed{}
	add := func(dir string, own bool) error {
		records, err := journal.All(dir)
		if err != nil {
			return err
		}
		holder, held := journal.AtWork(dir)
		for _, run := range records {
			working := held && holder == run.ID
			runs = append(runs, Listed{
				Run: run, Workspace: dir, Own: own, AtWork: working,
				Interrupted: run.Status == journal.Running && !working && journal.Locks,
			})
		}
		return nil
	}
	if err := add(home, own); err != nil {
		return nil, nil, err
	}
	for _, place := range places {
		if place.Missing {
			missing = append(missing, place)
			continue
		}
		if err := add(place.Dir, true); err != nil {
			return nil, nil, err
		}
	}
	slices.SortStableFunc(runs, func(a, b Listed) int { return newer(b.Run, a.Run) })
	return runs, missing, nil
}

// newer orders two runs by when they started, and by their id when they
// started at the same moment. Two runs that start in the same second have
// ids that differ only in their random end.
func newer(a, b *journal.Run) int {
	if c := a.StartedAt.Compare(b.StartedAt); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

// AllRuns reads the records of a home workspace and of each of its run
// workspaces, the oldest first.
func AllRuns(home string) ([]*journal.Run, error) {
	listed, _, err := Runs(home)
	if err != nil {
		return nil, err
	}
	runs := make([]*journal.Run, 0, len(listed))
	for i := len(listed) - 1; i >= 0; i-- {
		runs = append(runs, listed[i].Run)
	}
	return runs, nil
}

// WorkspaceOf names the workspace that holds the record of a run: the
// workspace that the run works in.
func WorkspaceOf(run *journal.Run) string {
	return filepath.Dir(filepath.Dir(filepath.Dir(run.Dir())))
}
