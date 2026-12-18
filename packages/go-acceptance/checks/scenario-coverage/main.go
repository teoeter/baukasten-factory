// Command scenario-coverage checks that every flow of a changed use case has
// a scenario, and that every scenario names a flow that exists. The main flow
// of UC-001 is TestUC001_Main. Its alternative flow 2a is TestUC001_Alt2a.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"go-acceptance/internal/protocol"
)

func main() { protocol.Main(check) }

const (
	useCaseDir    = "specs/use-cases/"
	acceptanceDir = "app/acceptance/"
	flowsHeading  = "## Alternative flows"
)

var (
	fileID     = regexp.MustCompile(`^UC-(\d{3})`)
	flowItem   = regexp.MustCompile(`^- (\d+[a-z])\.`)
	scenarioID = regexp.MustCompile(`^TestUC(\d{3})_`)
)

// useCaseFile is one use case file with the ids of its flows.
type useCaseFile struct {
	file string
	id   string
	alts []string
}

func check(req protocol.Request) ([]protocol.Finding, error) {
	changed := map[string]bool{}
	for _, c := range req.Changed {
		changed[c] = true
	}
	var cases []useCaseFile
	var scenarioFiles []string
	for _, artifact := range req.Artifacts {
		switch {
		case strings.HasPrefix(artifact, useCaseDir):
			m := fileID.FindStringSubmatch(path.Base(artifact))
			if m == nil {
				continue
			}
			src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(artifact)))
			if err != nil {
				return nil, err
			}
			cases = append(cases, useCaseFile{file: artifact, id: m[1], alts: alternatives(string(src))})
		case strings.HasPrefix(artifact, acceptanceDir) && strings.HasSuffix(artifact, "_test.go"):
			scenarioFiles = append(scenarioFiles, artifact)
		}
	}

	exists := map[string]bool{}
	for _, uc := range cases {
		exists[scenarioName(uc.id, "Main")] = true
		for _, alt := range uc.alts {
			exists[scenarioName(uc.id, "Alt"+alt)] = true
		}
	}

	have := map[string]bool{}
	var findings []protocol.Finding
	for _, artifact := range scenarioFiles {
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(artifact)))
		if err != nil {
			return nil, err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, artifact, src, 0)
		if err != nil {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				continue
			}
			name := fn.Name.Name
			have[name] = true
			if scenarioID.MatchString(name) && !exists[name] {
				findings = append(findings, protocol.Finding{
					Artifact: artifact, Line: fset.Position(fn.Pos()).Line, Rule: "unknown-flow",
					Message: name + " names a flow that no use case has. Rename it, or remove it.",
				})
			}
		}
	}

	for _, uc := range cases {
		if req.Base != "" && !changed[uc.file] {
			continue
		}
		if name := scenarioName(uc.id, "Main"); !have[name] {
			findings = append(findings, protocol.Finding{
				Artifact: uc.file, Rule: "missing-scenario",
				Message: fmt.Sprintf("The main flow of UC-%s has no scenario. Write %s in %s.", uc.id, name, acceptanceDir),
			})
		}
		for _, alt := range uc.alts {
			if name := scenarioName(uc.id, "Alt"+alt); !have[name] {
				findings = append(findings, protocol.Finding{
					Artifact: uc.file, Rule: "missing-scenario",
					Message: fmt.Sprintf("Alternative flow %s of UC-%s has no scenario. Write %s in %s.", alt, uc.id, name, acceptanceDir),
				})
			}
		}
	}
	return findings, nil
}

func scenarioName(id, flow string) string { return "TestUC" + id + "_" + flow }

// alternatives lists the ids of the alternative flows: the list items of the
// section that starts at "## Alternative flows" and ends at the next "## ".
func alternatives(src string) []string {
	var ids []string
	inSection := false
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "## ") {
			inSection = line == flowsHeading
			continue
		}
		if !inSection {
			continue
		}
		if m := flowItem.FindStringSubmatch(line); m != nil {
			ids = append(ids, m[1])
		}
	}
	return ids
}
