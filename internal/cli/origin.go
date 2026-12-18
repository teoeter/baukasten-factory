package cli

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/teoeter/baukasten-factory/internal/journal"
)

// lockFile is the file of the package manager that names every installed
// package and its version.
const lockFile = "apm.lock.yaml"

// origin says what a new run starts from: the commit of the workspace, the
// installed packages and the engine. changed lists the files of the
// workspace that differ from the commit, as git names them. It is empty when
// the workspace is not in a git repository or the repository has no commit:
// then there is nothing to compare with.
func origin(workspace string) (start journal.Origin, changed []string) {
	start.Engine = engineVersion()
	if lock, err := os.ReadFile(filepath.Join(workspace, lockFile)); err == nil {
		start.Lock = fmt.Sprintf("sha256:%x", sha256.Sum256(lock))
	}

	head, err := git(workspace, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil {
		return start, nil
	}
	start.Commit = strings.TrimSpace(head)
	// The records of runs and approvals are not part of the work.
	status, err := git(workspace, "status", "--porcelain", "--", ".", ":(exclude).factory")
	if err != nil {
		return start, nil
	}
	for _, line := range strings.Split(strings.TrimRight(status, "\n"), "\n") {
		if len(line) > 3 {
			changed = append(changed, line[3:])
		}
	}
	start.Dirty = len(changed) > 0
	return start, changed
}

// engineVersion is the version the factory command was built as.
func engineVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "unknown"
	}
	return info.Main.Version
}

func git(dir string, args ...string) (string, error) {
	var out bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdout = &out
	err := cmd.Run()
	return out.String(), err
}
