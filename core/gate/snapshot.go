package gate

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// identity names the factory as the author of a snapshot, so that taking
// one does not depend on the git settings of the machine.
var identity = []string{
	"GIT_AUTHOR_NAME=factory", "GIT_AUTHOR_EMAIL=factory@localhost",
	"GIT_COMMITTER_NAME=factory", "GIT_COMMITTER_EMAIL=factory@localhost",
}

// Snapshot records the files of the working tree, files that git does not
// track included, as a commit whose parent is parent, and points ref at it.
// It leaves the index, HEAD and every branch as they are. Files that git
// ignores and the run records under .factory/ are left out. An empty
// parent gives a commit without one. A ref outside refs/factory/ is an
// error, so a snapshot never moves a branch.
func Snapshot(workspace, parent, ref string) (string, error) {
	if !strings.HasPrefix(ref, "refs/factory/") {
		return "", fmt.Errorf("a snapshot is kept under refs/factory/, not as %q", ref)
	}
	tree, err := workTree(workspace)
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", "--no-gpg-sign", tree, "-m", "factory snapshot " + ref}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	out, err := gitEnv(workspace, identity, args...)
	if err != nil {
		return "", fmt.Errorf("taking a snapshot of the workspace: %w", err)
	}
	commit := strings.TrimSpace(out)
	if _, err := gitOutput(workspace, "update-ref", ref, commit); err != nil {
		return "", fmt.Errorf("keeping the snapshot as %s: %w", ref, err)
	}
	return commit, nil
}

// Scope is what changed in the working tree since a snapshot: the files
// that differ from it, files that git does not track included. A file that
// was new before the snapshot is not part of it.
type Scope struct {
	// Base is the snapshot.
	Base  string
	files map[string]bool
}

// LoadScope compares the working tree with the snapshot base. An empty
// base gives a nil scope, which touched nothing.
func LoadScope(workspace, base string) (*Scope, error) {
	if base == "" {
		return nil, nil
	}
	tree, err := workTree(workspace)
	if err != nil {
		return nil, err
	}
	out, err := gitOutput(workspace, "diff", "--relative", "--name-only", "--no-renames", "-z", base, tree, "--")
	if err != nil {
		return nil, fmt.Errorf("finding the files the task changed: %w", err)
	}
	return &Scope{Base: base, files: nameSet(out)}, nil
}

// Touched returns the files of the scope among files, in the order given.
// The list is empty, and not nil, when there are none.
func (s *Scope) Touched(files []string) []string {
	out := []string{}
	if s == nil {
		return out
	}
	for _, f := range files {
		if s.files[f] {
			out = append(out, f)
		}
	}
	return out
}

// Files returns every file of the scope, sorted. Deleted files are in it.
func (s *Scope) Files() []string {
	if s == nil {
		return []string{}
	}
	return sorted(s.files)
}

// ChangedBetween returns the files that differ between the snapshots from
// and to, sorted and relative to the workspace.
func ChangedBetween(workspace, from, to string) ([]string, error) {
	out, err := gitOutput(workspace, "diff", "--relative", "--name-only", "--no-renames", "-z", from, to, "--")
	if err != nil {
		return nil, fmt.Errorf("finding the files the task changed: %w", err)
	}
	return sorted(nameSet(out)), nil
}

// sorted returns the names of a set in order, as a list that is not nil.
func sorted(set map[string]bool) []string {
	names := slices.Sorted(maps.Keys(set))
	if names == nil {
		return []string{}
	}
	return names
}

// workTree writes the files of the working tree as a git tree through an
// index of its own, so the index of the repository stays as it is. The
// index starts from HEAD, so files that git tracks but ignores stay in the
// tree, and so do the files outside a workspace that is a subdirectory.
func workTree(workspace string) (string, error) {
	dir, err := os.MkdirTemp("", "factory-index-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}
	if _, err := gitOutput(workspace, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err == nil {
		if _, err := gitEnv(workspace, env, "read-tree", "HEAD"); err != nil {
			return "", fmt.Errorf("reading the files of the workspace: %w", err)
		}
	}
	// git add stops with an error when a pathspec names a path that git
	// ignores, an exclude too. So .factory is excluded only when git does
	// not ignore it already.
	add := []string{"add", "--all", "--", "."}
	if _, err := gitOutput(workspace, "check-ignore", "--quiet", ".factory"); err != nil {
		add = append(add, ":(exclude).factory")
	}
	if _, err := gitEnv(workspace, env, add...); err != nil {
		return "", fmt.Errorf("reading the files of the workspace: %w", err)
	}
	out, err := gitEnv(workspace, env, "write-tree")
	if err != nil {
		return "", fmt.Errorf("reading the files of the workspace: %w", err)
	}
	return strings.TrimSpace(out), nil
}
