package ops

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/teoeter/baukasten-factory/core/journal"
)

// lockFile is the file of the package manager that names every installed
// package and its version.
const lockFile = "apm.lock.yaml"

// Origin says what a new run starts from: the commit of the workspace, the
// installed packages and the engine. changed lists the files of the
// workspace that differ from the commit, named from the workspace. A folder
// that is all new is named alone, with a slash at its end. It is empty when
// the workspace is not in a git repository or the repository has no commit:
// then there is nothing to compare with.
func Origin(workspace string) (start journal.Origin, changed []string) {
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
	// With -z git quotes no name and ends each entry with a zero byte.
	status, err := git(workspace, "status", "--porcelain", "-z", "--", ".", ":(exclude).factory")
	if err != nil {
		return start, nil
	}
	// Git names a file from the root of the repository. The workspace can
	// be a folder below it.
	prefix, _ := git(workspace, "rev-parse", "--show-prefix")
	prefix = strings.TrimRight(prefix, "\n")
	entries := strings.Split(status, "\x00")
	for i := 0; i < len(entries); i++ {
		entry := entries[i]
		if len(entry) <= 3 {
			continue
		}
		name := strings.TrimPrefix(entry[3:], prefix)
		if name == "" {
			name = "./" // the workspace itself is all new
		}
		changed = append(changed, name)
		if strings.ContainsAny(entry[:2], "RC") {
			i++ // the name before the move follows as an entry of its own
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
