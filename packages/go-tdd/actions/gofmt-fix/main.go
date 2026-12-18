// Command gofmt-fix formats the Go files that a change touched. A formatting
// slip is not worth an agent's attempt. The go-test check still fails on
// unformatted code, so this action is a help and not the rule.
package main

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go-tdd/internal/protocol"
)

func main() { protocol.ActionMain(act) }

// act formats the artifacts that end in .go. With a base, only the changed
// ones. A file that does not parse is left alone: go-test reports it.
func act(req protocol.Request) ([]protocol.Finding, error) {
	for _, name := range req.Artifacts {
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		if req.Base != "" && !slices.Contains(req.Changed, name) {
			continue
		}
		path := filepath.Join(req.Workspace, filepath.FromSlash(name))
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		out, err := format.Source(src)
		if err != nil || bytes.Equal(out, src) {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, out, info.Mode().Perm()); err != nil {
			return nil, err
		}
	}
	return nil, nil
}
