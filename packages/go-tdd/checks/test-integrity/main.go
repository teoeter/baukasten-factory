// Command test-integrity checks that the tests in app/ were not made weaker:
// no test is skipped, kept out of the build or left without a body, and no
// test that the base of the change had is gone. The instructions tell an agent never
// to delete, skip or weaken a test. This check is what holds it to that.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go-tdd/internal/protocol"
)

// module is where a workspace keeps the product's Go module.
const module = "app"

func main() { protocol.Main(check) }

func check(req protocol.Request) ([]protocol.Finding, error) {
	var findings []protocol.Finding
	// The tests that exist now, by the directory of their file. A test may
	// move between the files of one directory.
	now := map[string][]string{}

	for _, artifact := range req.Artifacts {
		if !strings.HasSuffix(artifact, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(artifact)))
		if err != nil {
			return nil, err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, artifact, src, parser.ParseComments)
		if err != nil {
			findings = append(findings, protocol.Finding{Artifact: artifact, Rule: "syntax", Message: "The file does not parse: " + err.Error()})
			continue
		}
		line := func(pos token.Pos) int { return fset.Position(pos).Line }

		if pos := buildConstraint(file); pos.IsValid() {
			findings = append(findings, protocol.Finding{
				Artifact: artifact,
				Line:     line(pos),
				Rule:     "build-constraint",
				Message:  "A build constraint can keep the tests of this file from running. Remove it.",
			})
		}
		for _, fn := range tests(file) {
			now[path.Dir(artifact)] = append(now[path.Dir(artifact)], fn.Name.Name)
			if fn.Body != nil && len(fn.Body.List) == 0 {
				findings = append(findings, protocol.Finding{
					Artifact: artifact,
					Line:     line(fn.Pos()),
					Rule:     "empty-test",
					Message:  fn.Name.Name + " has no body, so it cannot fail. Write the test.",
				})
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && slices.Contains([]string{"Skip", "Skipf", "SkipNow"}, sel.Sel.Name) {
				findings = append(findings, protocol.Finding{
					Artifact: artifact,
					Line:     line(call.Pos()),
					Rule:     "skipped-test",
					Message:  sel.Sel.Name + " keeps a test from running. Remove the call and make the test pass.",
				})
			}
			return true
		})
	}

	base := req.Base
	if base == "" {
		base = "HEAD"
	}
	for file, names := range committed(req.Workspace, base) {
		for _, name := range names {
			if !slices.Contains(now[path.Dir(file)], name) {
				findings = append(findings, protocol.Finding{
					Artifact: file,
					Rule:     "removed-test",
					Message:  fmt.Sprintf("%s was in this file when the change started and is now in no test file of %s/. Restore it under its name. Only a person removes a test.", name, path.Dir(file)),
				})
			}
		}
	}
	return findings, nil
}

// tests returns the test functions of a file. TestMain sets tests up and is
// not one of them.
func tests(file *ast.File) []*ast.FuncDecl {
	var found []*ast.FuncDecl
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") && fn.Name.Name != "TestMain" {
			found = append(found, fn)
		}
	}
	return found
}

// buildConstraint returns where a file's build constraint is, if it has one.
func buildConstraint(file *ast.File) token.Pos {
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			break
		}
		for _, c := range group.List {
			if constraint.IsGoBuild(c.Text) || constraint.IsPlusBuild(c.Text) {
				return c.Pos()
			}
		}
	}
	return token.NoPos
}

// committed returns the test functions of every test file that the commit
// base has under app/, keyed by the file's path in the workspace. base is
// where the change started, or HEAD when the factory knows no base. It is
// empty when the workspace is not in a git repository or has no such commit:
// then there is nothing to compare with.
func committed(workspace, base string) map[string][]string {
	found := map[string][]string{}
	// Without --full-name, git prints the paths relative to the workspace,
	// also when the repository starts above it.
	listed, err := git(workspace, "ls-tree", "-r", "-z", "--name-only", base, "--", module)
	if err != nil {
		return found
	}
	for _, file := range strings.Split(string(listed), "\x00") {
		if !strings.HasSuffix(file, "_test.go") {
			continue
		}
		src, err := git(workspace, "show", base+":./"+file)
		if err != nil {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, fn := range tests(parsed) {
			found[file] = append(found[file], fn.Name.Name)
		}
	}
	return found
}

func git(dir string, args ...string) ([]byte, error) {
	var out bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdout = &out
	err := cmd.Run()
	return out.Bytes(), err
}
