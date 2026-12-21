package ops

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/teoeter/baukasten-factory/core/internal/assembly"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// SaveError says why a settings file cannot be saved. Nothing was written.
type SaveError struct {
	Message string
}

func (e *SaveError) Error() string { return e.Message }

// ownFiles are the files at the root of a workspace that SaveFile does not
// write: each has an operation of its own, or the engine reads it as its
// own.
var ownFiles = []string{assembly.DefaultFactoryFile, DefaultRunnerFile, PackagesFile, PackagesLockFile}

// SaveFile writes a settings file at the root of the workspace for the
// person by, with the content that the caller gives, and commits it alone
// with the person as author (ADR-0053). The engine knows nothing about the
// content: the caller checks it before.
//
// It writes nothing over a file that has changes that are not committed, or
// while a run of the workspace is at work. When the commit fails, the file
// is put back. Outside a repository, and for a file that version control
// ignores, it writes the file and makes no commit.
//
// A nil content means the file as it is in the workspace: a person edited
// it by hand and now keeps it. Its changes are then the person's own, so
// they are committed, and they stay when the commit fails.
func SaveFile(workspace, file string, content []byte, by, subject string) (Saved, error) {
	workspace, err := filepath.Abs(workspace)
	if err != nil {
		return Saved{}, err
	}
	saved := Saved{File: file}
	switch {
	case file == "" || file != filepath.Base(file) || strings.HasPrefix(file, "."):
		return saved, &SaveError{Message: fmt.Sprintf("%q is not a settings file: name a file at the root of the workspace, such as notifications.json", file)}
	case slices.Contains(ownFiles, file):
		return saved, &SaveError{Message: fmt.Sprintf("%s is not saved this way: the factory reads it as its own. Change it by hand, or with the command that writes it", file)}
	}
	runs, err := journal.All(workspace)
	if err != nil {
		return saved, err
	}
	for _, run := range runs {
		if run.Status == journal.Running {
			return saved, &AtWorkError{Run: run.ID, File: file}
		}
	}

	target := filepath.Join(workspace, file)
	before, err := os.ReadFile(target)
	existed := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return saved, err
	}
	own := content == nil
	if own && !existed {
		return saved, &SaveError{Message: fmt.Sprintf("the workspace has no file %s to save", file)}
	}
	// check-ignore ends with 0 when the file is ignored.
	_, ignored := git(workspace, "check-ignore", "--quiet", "--", file)
	tracked := inRepository(workspace) && ignored != nil
	changed := false
	if tracked {
		status, err := git(workspace, "status", "--porcelain", "--", file)
		changed = err == nil && strings.TrimSpace(status) != ""
	}
	switch {
	case own && !changed:
		// The file is as the last commit has it, or no commit keeps it.
		return saved, nil
	case own:
	case changed:
		return saved, &UncommittedError{File: file, Settings: true}
	case existed && bytes.Equal(content, before):
		return saved, nil
	default:
		if err := os.WriteFile(target, content, 0o644); err != nil {
			return saved, err
		}
		if !tracked {
			return saved, nil
		}
	}

	commit, err := commitFiles(workspace, []string{file}, by, subject, "The factory wrote "+file+".")
	if err != nil {
		// Nothing is saved by half: the file and the index are as before.
		_, _ = git(workspace, "reset", "--quiet", "--", file)
		if own {
			// The edit of the person stays.
			return saved, err
		}
		if existed {
			_ = os.WriteFile(target, before, 0o644)
		} else {
			_ = os.Remove(target)
		}
		return saved, err
	}
	saved.Commit = commit
	return saved, nil
}
