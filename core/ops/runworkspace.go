package ops

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// A run workspace is a workspace that the engine makes for one run: a
// worktree of the repository at the commit of its home workspace, with the
// installed packages of the home workspace (ADR-0064). The home workspace is
// the workspace in which the run was asked for.

// homeFile is the file in the run store of a run workspace that names its
// home workspace.
const homeFile = "home.json"

// installed are the folders that the package manager writes. Version
// control usually ignores them, so a fresh worktree does not have them.
var installed = []string{"apm_modules", ".claude"}

// lockedBy are the files that say which packages a workspace has.
var lockedBy = []string{"apm.yml", "apm.lock.yaml"}

type homeRecord struct {
	// Home is the absolute path of the home workspace.
	Home   string    `json:"home"`
	MadeAt time.Time `json:"made_at"`
}

// NoRunWorkspaceError says why no run workspace was made.
type NoRunWorkspaceError struct{ Why string }

func (e *NoRunWorkspaceError) Error() string { return "no run workspace: " + e.Why }

// Home names the home workspace of a workspace. own says the workspace is a
// run workspace. Any other workspace is its own home.
func Home(workspace string) (home string, own bool) {
	raw, err := os.ReadFile(filepath.Join(workspace, ".factory", homeFile))
	if err != nil {
		return workspace, false
	}
	var rec homeRecord
	if err := json.Unmarshal(raw, &rec); err != nil || rec.Home == "" {
		return workspace, false
	}
	return rec.Home, true
}

// RunsFolder is where the run workspaces of a workspace are made when the
// operator names no folder: beside the root of its repository, named after
// the repository with -runs at its end.
func RunsFolder(workspace string) (string, error) {
	root, _, err := repositoryOf(workspace)
	if err != nil {
		return "", err
	}
	return root + "-runs", nil
}

// RunWorkspace makes a run workspace of the workspace of s and opens it.
// folder is where run workspaces are made, and empty means RunsFolder. The
// session it returns starts its run under the id that names the folder. A
// NoRunWorkspaceError says the workspace cannot have one, and a RunsLimitError
// that the limit of the runs at once is reached.
func (s *Session) RunWorkspace(folder string, now time.Time) (*Session, error) {
	home, _ := Home(s.Workspace)
	if !sameFolder(home, s.Workspace) {
		return nil, &NoRunWorkspaceError{Why: "this workspace is a run workspace itself. Ask in its home workspace, " + home}
	}
	root, prefix, err := repositoryOf(s.Workspace)
	if err != nil {
		return nil, err
	}
	if err := lockedAsCommitted(s.Workspace); err != nil {
		return nil, err
	}
	if err := s.free(true, nil); err != nil {
		return nil, err
	}
	if folder == "" {
		folder = root + "-runs"
	}
	if folder, err = filepath.Abs(folder); err != nil {
		return nil, err
	}
	id, err := journal.NewID(now)
	if err != nil {
		return nil, err
	}
	tree := filepath.Join(folder, id)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	if out, err := gitAll(s.Workspace, "worktree", "add", "--detach", "--quiet", tree, "HEAD"); err != nil {
		return nil, fmt.Errorf("version control made no worktree at %s: %s", tree, strings.TrimSpace(out))
	}
	own, err := s.furnish(tree, filepath.Join(tree, filepath.FromSlash(prefix)), id, now)
	if err != nil {
		// What was made for a run that cannot start goes again.
		_, _ = gitAll(s.Workspace, "worktree", "remove", "--force", tree)
		_ = os.RemoveAll(tree)
		_, _ = gitAll(s.Workspace, "worktree", "prune")
		return nil, err
	}
	return own, nil
}

// furnish gives a new worktree what makes it a workspace: the installed
// packages of the home workspace and the name of its home.
func (s *Session) furnish(tree, workspace, id string, now time.Time) (*Session, error) {
	for _, dir := range installed {
		if err := copyMissing(filepath.Join(s.Workspace, dir), filepath.Join(workspace, dir)); err != nil {
			return nil, fmt.Errorf("copying %s into the run workspace: %w", dir, err)
		}
	}
	raw, err := json.MarshalIndent(homeRecord{Home: s.Workspace, MadeAt: now.UTC()}, "", "  ")
	if err != nil {
		return nil, err
	}
	store := filepath.Join(workspace, ".factory")
	if err := os.MkdirAll(store, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(store, homeFile), append(raw, '\n'), 0o644); err != nil {
		return nil, err
	}
	own, err := Open(workspace, s.factoryFile)
	if err != nil {
		return nil, err
	}
	own.runID = id
	return own, nil
}

// DropRunWorkspace removes a run workspace that holds no record of a run:
// the one that was made for a run that then could not start.
func DropRunWorkspace(own *Session) error {
	home, isOwn := Home(own.Workspace)
	if !isOwn {
		return fmt.Errorf("%s is no run workspace", own.Workspace)
	}
	if runs, err := journal.All(own.Workspace); err != nil {
		return err
	} else if len(runs) > 0 {
		return fmt.Errorf("the run workspace %s holds the record of run %s: remove it as the run workspace of that run", own.Workspace, runs[0].ID)
	}
	return removeTree(home, own.Workspace)
}

// removeTree removes the worktree that holds the run workspace.
func removeTree(home, workspace string) error {
	tree, _, err := repositoryOf(workspace)
	if err != nil {
		return err
	}
	if out, err := gitAll(home, "worktree", "remove", "--force", tree); err != nil {
		return fmt.Errorf("version control did not remove the worktree %s: %s", tree, strings.TrimSpace(out))
	}
	// Version control leaves a folder behind when it holds files that it
	// does not know.
	if err := os.RemoveAll(tree); err != nil {
		return err
	}
	_, _ = gitAll(home, "worktree", "prune")
	return nil
}

// CarryIntent brings the request of a run into the run workspace of s. When
// value names a file of the home workspace that the run workspace does not
// have, such as an intent that is not committed, the file is copied to the
// same path. It returns the value to start the run from. A request that is
// a sentence is returned as it is.
func (s *Session) CarryIntent(home *Session, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return value, nil
	}
	path := value
	if !filepath.IsAbs(path) {
		path = filepath.Join(home.Workspace, filepath.FromSlash(path))
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return value, nil
	}
	rel, err := filepath.Rel(home.Workspace, path)
	if err != nil || !filepath.IsLocal(rel) {
		return path, nil // outside the home workspace: read where it is
	}
	target := filepath.Join(s.Workspace, rel)
	if _, err := os.Stat(target); errors.Is(err, fs.ErrNotExist) {
		if err := copyFile(path, target, info.Mode().Perm()); err != nil {
			return "", err
		}
	}
	return filepath.ToSlash(rel), nil
}

// repositoryOf names the root of the repository that holds the workspace,
// and the folder of the workspace below that root, with a slash at its end
// or empty.
func repositoryOf(workspace string) (root, prefix string, err error) {
	top, err := git(workspace, "rev-parse", "--show-toplevel")
	if err != nil || strings.TrimSpace(top) == "" {
		return "", "", &NoRunWorkspaceError{Why: "a run workspace needs version control, and " + workspace + " is in no repository"}
	}
	if _, err := git(workspace, "rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
		return "", "", &NoRunWorkspaceError{Why: "a run workspace starts from a commit, and the repository has none"}
	}
	pre, err := git(workspace, "rev-parse", "--show-prefix")
	if err != nil {
		return "", "", err
	}
	return strings.TrimSpace(top), strings.TrimSpace(pre), nil
}

// lockedAsCommitted checks that the list of the packages and its lock are
// in the workspace as the commit has them (BR-0225). A run workspace gets
// the files of the commit and the installed packages of the workspace, and
// the two must fit.
func lockedAsCommitted(workspace string) error {
	for _, name := range lockedBy {
		have, err := os.ReadFile(filepath.Join(workspace, name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		committed, gitErr := git(workspace, "show", "HEAD:./"+name)
		inCommit := gitErr == nil
		if (err == nil) != inCommit || (inCommit && string(have) != committed) {
			return &NoRunWorkspaceError{Why: name + " is not in the workspace as the commit has it. A run workspace gets the files of the commit and the installed packages of the workspace: commit the change of the packages first"}
		}
	}
	return nil
}

// copyMissing copies every regular file below from that to does not have.
// It follows no link and copies none. A folder that does not exist copies
// nothing.
func copyMissing(from, to string) error {
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if _, err := os.Lstat(target); err == nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return copyFile(path, target, info.Mode().Perm())
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func copyFile(from, to string, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// SameWorkspace reports whether two paths name one workspace, also when
// one of them goes through a link.
func SameWorkspace(a, b string) bool { return sameFolder(a, b) }

// sameFolder reports whether two paths name one folder, also when one of
// them goes through a link.
func sameFolder(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// gitAll runs git and returns what it printed, with its errors.
func gitAll(dir string, args ...string) (string, error) {
	var out bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

// UnreleasedError says a run workspace was not removed because it holds
// changes that are not committed: its run did not release.
type UnreleasedError struct {
	Run     string
	Changed []string
}

func (e *UnreleasedError) Error() string {
	return fmt.Sprintf("the run workspace of run %s holds changes that are not committed, and removing it would lose them: %s. Continue the run so that it releases its change, or say that the changes can go",
		e.Run, strings.Join(e.Changed, ", "))
}

// Continuable says why a run cannot be continued although it is not
// completed: its run workspace was removed, so its files are gone.
func Continuable(run *journal.Run) error {
	if run.WorkspaceRemoved != nil {
		return fmt.Errorf("the run workspace of run %s was removed, so the files of the run are gone: start a new run from its request", run.ID)
	}
	return nil
}

// RemoveRunWorkspace removes the run workspace of a run of the home
// workspace (UC-0313). The record of every run of the run workspace and its
// decisions are moved to the home workspace first (BR-0226). The branch of
// the run stays in the repository, and branch names it when there is one.
// An AtWorkError says a run is at work there. An UnreleasedError says the
// run workspace holds changes that are not committed: discard removes it
// all the same.
func RemoveRunWorkspace(home, id string, discard bool, now time.Time) (branch string, err error) {
	run, err := LoadRun(home, id)
	if err != nil {
		return "", err
	}
	workspace := WorkspaceOf(run)
	of, own := Home(workspace)
	switch {
	case run.WorkspaceRemoved != nil:
		return "", &NoRunWorkspaceError{Why: "the run workspace of run " + run.ID + " was removed before"}
	case !own || sameFolder(workspace, home):
		return "", &NoRunWorkspaceError{Why: "run " + run.ID + " has none: it worked in " + workspace}
	case !sameFolder(of, home):
		return "", &NoRunWorkspaceError{Why: "the run workspace of run " + run.ID + " belongs to " + of}
	}
	if holder, held := journal.AtWork(workspace); held {
		return "", &AtWorkError{Run: holder, Remove: true}
	}
	if !discard {
		if _, changed := Origin(workspace); len(changed) > 0 {
			return "", &UnreleasedError{Run: run.ID, Changed: changed}
		}
	}

	records, err := journal.All(workspace)
	if err != nil {
		return "", err
	}
	store := filepath.Join(home, ".factory", "runs")
	for _, record := range records {
		if _, err := os.Stat(filepath.Join(store, record.ID)); err == nil {
			return "", fmt.Errorf("the home workspace holds a record of run %s already: nothing was removed", record.ID)
		}
	}
	decided, err := Decisions(workspace)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(store, 0o755); err != nil {
		return "", err
	}
	for _, record := range records {
		if err := moveDir(record.Dir(), filepath.Join(store, record.ID)); err != nil {
			return "", fmt.Errorf("moving the record of run %s to the home workspace: %w", record.ID, err)
		}
		moved, err := journal.Load(home, record.ID)
		if err != nil {
			return "", err
		}
		at := now.UTC()
		moved.WorkspaceRemoved = &at
		if err := moved.Save(); err != nil {
			return "", err
		}
	}
	if err := check.AppendDecisions(home, decided); err != nil {
		return "", err
	}
	if err := removeTree(home, workspace); err != nil {
		return "", err
	}
	name := "factory/" + run.ID
	if _, err := git(home, "rev-parse", "--verify", "--quiet", "refs/heads/"+name); err == nil {
		branch = name
	}
	return branch, nil
}

// moveDir moves a folder. Across two file systems it copies the folder and
// then removes it.
func moveDir(from, to string) error {
	if err := os.Rename(from, to); err == nil {
		return nil
	}
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		_ = os.RemoveAll(to)
		return err
	}
	return os.RemoveAll(from)
}
