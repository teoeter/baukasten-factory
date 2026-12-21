package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// maxFile is how much of a file FileChange gives.
const maxFile = 400_000

// FileChange is what a run did to one file of the workspace.
type FileChange struct {
	// Path is the file, relative to the workspace, with slashes.
	Path string
	// State is new, changed or unchanged, as gate.Change.State says it. It
	// is empty when the run started from no commit.
	State string
	// Added and Removed count the lines of the diff.
	Added, Removed int
	// Diff is the changes against the commit the run started from, as git
	// writes them. A new file is given whole, each line added. It is empty
	// for a file that did not change, and without a commit.
	Diff string
	// Content is the whole file as it is now. Cut says that it was longer.
	Content string
	Cut     bool
	// Binary says that the file is not text. Content and Diff are empty.
	Binary bool
}

// FileChange reads one file of the workspace and what changed in it since
// the commit that run started from. It reads only. A path that leaves the
// workspace is refused.
func (s *Session) FileChange(run *journal.Run, path string) (*FileChange, error) {
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
	if path == "" || !filepath.IsLocal(filepath.FromSlash(clean)) {
		return nil, fmt.Errorf("%q is not a file inside the workspace", path)
	}
	raw, err := os.ReadFile(filepath.Join(s.Workspace, filepath.FromSlash(clean)))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", clean, err)
	}
	out := &FileChange{Path: clean}

	base := ""
	if run != nil && run.Origin != nil {
		base = run.Origin.Commit
	}
	change, err := gate.LoadChange(s.Workspace, "", base)
	if err != nil {
		return nil, err
	}
	out.State = change.State(clean)

	if !utf8.Valid(raw) {
		out.Binary = true
		return out, nil
	}
	if len(raw) > maxFile {
		raw, out.Cut = raw[:maxFile], true
	}
	out.Content = string(raw)
	if out.State == gate.FileNew || out.State == gate.FileChanged {
		if out.Diff, err = change.Diff([]string{clean}); err != nil {
			return nil, err
		}
		out.Added, out.Removed = countLines(out.Diff)
	}
	return out, nil
}

// countLines counts the added and the removed lines of a diff as git writes
// it. The two lines that name the file are not counted.
func countLines(diff string) (added, removed int) {
	for _, line := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
		case strings.HasPrefix(line, "+"):
			added++
		case strings.HasPrefix(line, "-"):
			removed++
		}
	}
	return added, removed
}
