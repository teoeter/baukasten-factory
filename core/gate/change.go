package gate

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// maxDiff is how much of a diff a check is given.
const maxDiff = 200_000

// Change is what a gate knows about the change whose result it checks: the
// request it came from and the commit it started from.
type Change struct {
	// Request is the text of the change request. Empty when the gate runs
	// outside a run and nobody gave one.
	Request string
	// Base is the commit the change started from. Empty when there is none
	// to compare with: every file then counts as changed.
	Base string

	workspace string
	touched   map[string]bool // tracked files that differ from Base
	untracked map[string]bool // files Base does not have
}

// LoadChange asks git which files of the workspace differ from base.
func LoadChange(workspace, request, base string) (*Change, error) {
	c := &Change{Request: request, Base: base, workspace: workspace}
	if base == "" {
		return c, nil
	}
	tracked, err := gitOutput(workspace, "diff", "--relative", "--name-only", "--no-renames", "-z", base, "--")
	if err != nil {
		return nil, fmt.Errorf("finding the files the change touched: %w", err)
	}
	others, err := gitOutput(workspace, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, fmt.Errorf("finding the files the change touched: %w", err)
	}
	c.touched = nameSet(tracked)
	c.untracked = nameSet(others)
	return c, nil
}

// Touched returns the files the change touched, in the order given. Without
// a base every file counts.
func (c *Change) Touched(files []string) []string {
	if c == nil || c.Base == "" {
		return files
	}
	var out []string
	for _, f := range files {
		if c.touched[f] || c.untracked[f] {
			out = append(out, f)
		}
	}
	return out
}

// States of a file in a change.
const (
	FileNew       = "new"
	FileChanged   = "changed"
	FileUnchanged = "unchanged"
)

// State says what the change did to one file: it is new, it changed, or it
// is as the base has it. It is empty without a base: then there is nothing
// to compare with.
func (c *Change) State(file string) string {
	switch {
	case c == nil || c.Base == "":
		return ""
	case c.untracked[file]:
		return FileNew
	case c.touched[file]:
		if _, err := gitOutput(c.workspace, "cat-file", "-e", c.Base+":./"+file); err != nil {
			// The base does not have the file: it was added and staged.
			return FileNew
		}
		return FileChanged
	}
	return FileUnchanged
}

// Diff returns what the change did to the files: the git diff of the tracked
// ones, then each new file whole. It is cut at maxDiff bytes.
func (c *Change) Diff(files []string) (string, error) {
	if c == nil || c.Base == "" || len(files) == 0 {
		return "", nil
	}
	var tracked, fresh []string
	for _, f := range files {
		if c.untracked[f] {
			fresh = append(fresh, f)
		} else if c.touched[f] {
			tracked = append(tracked, f)
		}
	}
	var b strings.Builder
	if len(tracked) > 0 {
		args := append([]string{"diff", "--relative", "--no-color", "--no-ext-diff", c.Base, "--"}, tracked...)
		out, err := gitOutput(c.workspace, args...)
		if err != nil {
			return "", fmt.Errorf("reading the diff of the change: %w", err)
		}
		b.WriteString(out)
	}
	for _, f := range fresh {
		data, err := os.ReadFile(filepath.Join(c.workspace, filepath.FromSlash(f)))
		if err != nil {
			return "", fmt.Errorf("reading the new file %s: %w", f, err)
		}
		fmt.Fprintf(&b, "diff --git a/%s b/%s\nnew file\n--- /dev/null\n+++ b/%s\n", f, f, f)
		text := strings.TrimSuffix(string(data), "\n")
		if text != "" || len(data) > 0 {
			for _, line := range strings.Split(text, "\n") {
				b.WriteString("+" + line + "\n")
			}
		}
	}
	out := b.String()
	if len(out) > maxDiff {
		out = out[:maxDiff] + "\n[diff cut here]\n"
	}
	return out, nil
}

func nameSet(out string) map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Split(out, "\x00") {
		if name != "" {
			set[name] = true
		}
	}
	return set
}

// gitOutput runs git in dir and returns its stdout. A failure carries stderr.
func gitOutput(dir string, args ...string) (string, error) {
	return gitEnv(dir, nil, args...)
}

// gitEnv runs git in dir with env added to the environment, and returns
// its stdout. A failure carries stderr.
func gitEnv(dir string, env []string, args ...string) (string, error) {
	var out, errOut bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}

// Stat says what the change did, as git prints it: the diff stat of the
// tracked files, then one line `new: <path>` per new file, sorted. It is
// empty without a base, and safe on nil.
func (c *Change) Stat() (string, error) {
	if c == nil || c.Base == "" {
		return "", nil
	}
	out, err := gitOutput(c.workspace, "diff", "--relative", "--stat", "--no-color", "--no-ext-diff", "--no-renames", c.Base, "--")
	if err != nil {
		return "", fmt.Errorf("reading what the change did: %w", err)
	}
	var b strings.Builder
	b.WriteString(out)
	fresh := make([]string, 0, len(c.untracked))
	for name := range c.untracked {
		fresh = append(fresh, name)
	}
	slices.Sort(fresh)
	for _, name := range fresh {
		fmt.Fprintf(&b, "new: %s\n", name)
	}
	return b.String(), nil
}
