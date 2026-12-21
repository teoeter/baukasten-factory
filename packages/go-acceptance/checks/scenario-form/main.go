// Command scenario-form checks the form of acceptance scenarios. A scenario
// is a Go test in app/acceptance/, in a package outside the product, that
// calls the product and the standard library only. Each scenario file
// declares every helper, type, variable and constant it uses, so that it
// compiles alone with the product while the files of later tasks do not
// compile yet. Inside a run, the check also tells the step that writes
// scenarios to leave the rest of app/ alone. Outside a run it checks a
// finished change, which may change the code.
package main

import (
	"bytes"
	"errors"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go-acceptance/internal/protocol"
)

func main() { protocol.Main(check) }

const acceptanceDir = "app/acceptance/"

// denied are packages that count as standard library but do not belong in a
// scenario.
var denied = map[string]bool{"unsafe": true, "syscall": true}

func check(req protocol.Request) ([]protocol.Finding, error) {
	module, err := modulePath(req.Workspace)
	if err != nil {
		return nil, err
	}
	changed := map[string]bool{}
	for _, c := range req.Changed {
		changed[c] = true
	}
	declared, err := helpers(req)
	if err != nil {
		return nil, err
	}
	var findings []protocol.Finding
	for _, artifact := range req.Artifacts {
		if !strings.HasPrefix(artifact, "app/") || !strings.HasSuffix(artifact, ".go") {
			continue
		}
		if !strings.HasPrefix(artifact, acceptanceDir) {
			if req.Run != nil && !req.Run.Rework && req.Base != "" && changed[artifact] {
				findings = append(findings, protocol.Finding{
					Artifact: artifact, Rule: "outside-acceptance",
					Message: "This step writes scenarios only. Undo the change to " + artifact + ": the code is written in a later step.",
				})
			}
			continue
		}
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(artifact)))
		if err != nil {
			return nil, err
		}
		findings = append(findings, scenarioFile(artifact, src, module, declared)...)
	}
	return findings, nil
}

// helpers maps each top-level name of app/acceptance/ to the file that
// declares it: functions without a receiver and the names of type, var and
// const declarations. A file that does not parse declares nothing.
func helpers(req protocol.Request) (map[string]string, error) {
	declared := map[string]string{}
	add := func(name *ast.Ident, artifact string) {
		if name.Name == "_" || name.Name == "init" {
			return
		}
		if _, seen := declared[name.Name]; !seen {
			declared[name.Name] = artifact
		}
	}
	for _, artifact := range req.Artifacts {
		if !strings.HasPrefix(artifact, acceptanceDir) || !strings.HasSuffix(artifact, ".go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(artifact)))
		if err != nil {
			return nil, err
		}
		file, err := parser.ParseFile(token.NewFileSet(), artifact, src, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					add(d.Name, artifact)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						add(s.Name, artifact)
					case *ast.ValueSpec:
						for _, name := range s.Names {
							add(name, artifact)
						}
					}
				}
			}
		}
	}
	return declared, nil
}

// modulePath reads the module path of the product. It is app when there is
// no go.mod.
func modulePath(workspace string) (string, error) {
	data, err := os.ReadFile(filepath.Join(workspace, "app", "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return "app", nil
	}
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "module") {
			continue
		}
		if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], `"`), nil
		}
	}
	return "app", nil
}

func scenarioFile(artifact string, src []byte, module string, declared map[string]string) []protocol.Finding {
	var findings []protocol.Finding
	add := func(line int, rule, message string) {
		findings = append(findings, protocol.Finding{Artifact: artifact, Line: line, Rule: rule, Message: message})
	}
	if !strings.HasSuffix(artifact, "_test.go") {
		add(0, "not-a-test-file", "app/acceptance/ holds scenarios only. Move the code into the test file that needs it.")
		return findings
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, artifact, src, parser.ParseComments)
	if err != nil {
		add(0, "syntax", "The file does not parse: "+err.Error())
		return findings
	}
	if formatted, err := format.Source(src); err == nil && !bytes.Equal(formatted, src) {
		add(0, "gofmt", "The file is not formatted. Run gofmt -w on it.")
	}
	if !strings.HasSuffix(file.Name.Name, "_test") {
		add(fset.Position(file.Name.Pos()).Line, "package-name", "A scenario sees the product from outside. Name the package acceptance_test.")
	}
	for _, spec := range file.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if !allowedImport(p, module) {
			add(fset.Position(spec.Pos()).Line, "import", "A scenario calls the product and the standard library only. Remove the import of "+p+".")
		}
	}
	scenarios := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isScenario(fn) {
			continue
		}
		scenarios++
		if fn.Body == nil || len(fn.Body.List) == 0 {
			add(fset.Position(fn.Pos()).Line, "empty-scenario", fn.Name.Name+" has no body, so it cannot fail. Write the scenario.")
		}
	}
	if scenarios == 0 {
		add(0, "no-scenario", "The file has no scenario.")
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if name, ok := skipCall(call); ok {
				add(fset.Position(call.Pos()).Line, "skipped-scenario", name+" keeps a scenario from running. Remove it.")
			}
		}
		return true
	})
	for _, id := range foreignNames(file) {
		if other, ok := declared[id.Name]; ok && other != artifact {
			add(fset.Position(id.Pos()).Line, "shared-helper", id.Name+" is declared in "+other+". Each scenario file compiles alone, so declare what it uses in this file, under a name that starts with its use case, such as uc001Page.")
		}
	}
	return findings
}

// foreignNames returns the identifiers of a file that refer to no name the
// file declares, in the order of the source. The parser resolves each name
// to a declaration of the file, its top level or a local scope, so a local
// or a parameter that hides a name of another file is not among them. Keys
// of map and array literals are names too, though the parser does not list
// them; keys of other literals may be field names, so they are left out.
func foreignNames(file *ast.File) []*ast.Ident {
	ids := slices.Clone(file.Unresolved)
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		switch lit.Type.(type) {
		case *ast.MapType, *ast.ArrayType:
		default:
			return true
		}
		for _, elt := range lit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok && id.Obj == nil && !slices.Contains(ids, id) {
					ids = append(ids, id)
				}
			}
		}
		return true
	})
	slices.SortFunc(ids, func(a, b *ast.Ident) int { return int(a.Pos() - b.Pos()) })
	return ids
}

// isScenario tells a function Test* with a *testing.T parameter.
func isScenario(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return false
	}
	star, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "testing" && sel.Sel.Name == "T"
}

// skipCall tells a call of Skip, Skipf or SkipNow and names it.
func skipCall(call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	switch sel.Sel.Name {
	case "Skip", "Skipf", "SkipNow":
	default:
		return "", false
	}
	if id, ok := sel.X.(*ast.Ident); ok {
		return id.Name + "." + sel.Sel.Name, true
	}
	return sel.Sel.Name, true
}

// allowedImport tells the standard library, or the product without its
// internal packages. A path whose first element is the product's or app is
// never the standard library.
func allowedImport(p, module string) bool {
	if denied[p] {
		return false
	}
	if p == module || strings.HasPrefix(p, module+"/") {
		return !hasInternal(strings.TrimPrefix(p, module))
	}
	first, _, _ := strings.Cut(p, "/")
	moduleFirst, _, _ := strings.Cut(module, "/")
	if first == "app" || first == moduleFirst {
		return false
	}
	return !strings.Contains(first, ".")
}

func hasInternal(rest string) bool {
	for _, element := range strings.Split(rest, "/") {
		if element == "internal" {
			return true
		}
	}
	return false
}
