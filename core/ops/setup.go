package ops

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/teoeter/baukasten-factory/core/internal/apm"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// IgnoreFile is the file of version control that names what it ignores, and
// runStore the line that has it ignore the records of the runs.
const (
	IgnoreFile = ".gitignore"
	runStore   = ".factory/"
)

// Setup says what a workspace has of what a factory needs, so that a face
// can ask a person to set it up (UC-0710).
type Setup struct {
	// Repository says the workspace is under version control.
	Repository bool
	// Manifest says apm.yml, the file of the package manager, is there.
	Manifest bool
	// Named are the packages that apm.yml names, as it writes them: a path
	// from the workspace, or a reference of the package manager.
	Named []string
	// Installed says the package manager ran: the lock file and the folder
	// of the installed packages are there.
	Installed bool
}

// SetupOf reads what a workspace has. It reads only.
func SetupOf(workspace string) Setup {
	out := Setup{Repository: inRepository(workspace)}
	out.Named, out.Manifest = apm.Named(workspace)
	out.Installed = isThere(filepath.Join(workspace, PackagesLockFile)) && isThere(filepath.Join(workspace, apm.ModulesDir))
	return out
}

func isThere(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Prepare makes the ground that a factory stands on, before the package
// manager installs the packages: a repository when the workspace is in
// none, and a line in the ignore file when version control does not ignore
// the run store (ADR-0070). It gives the files that it wrote, for the
// commit of the set up. It refuses while a run is at work.
func Prepare(workspace string) ([]string, error) {
	runs, err := journal.All(workspace)
	if err != nil {
		return nil, err
	}
	for _, run := range runs {
		if run.Status == journal.Running {
			return nil, &AtWorkError{Run: run.ID, Packages: true}
		}
	}
	if !inRepository(workspace) {
		if out, err := gitAll(workspace, "init", "--quiet"); err != nil {
			return nil, &CommitError{File: workspace, Packages: true, Output: out}
		}
	}
	// check-ignore ends with 0 when a path is ignored.
	if _, err := git(workspace, "check-ignore", "--quiet", runStore); err == nil {
		return nil, nil
	}
	path := filepath.Join(workspace, IgnoreFile)
	had, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	text := string(had)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	text += "# The records of the runs of the factory\n" + runStore + "\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return nil, err
	}
	return []string{IgnoreFile}, nil
}
