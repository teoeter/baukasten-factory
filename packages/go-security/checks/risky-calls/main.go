// Command risky-calls checks Go product code for a few calls that open a
// hole: a program run from a variable or through a shell, weak random numbers
// near a secret, a TLS check that is switched off, text/template for HTML,
// SQL built from values, and the package unsafe. An agent that writes such a
// call can still repair it, so the check holds it to the repair before the
// commit.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"go-security/internal/protocol"
)

func main() { protocol.Main(check) }

var shells = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "/bin/sh": true, "/bin/bash": true, "cmd": true,
}

var secretWord = regexp.MustCompile(`(?i)(token|secret|password|session|nonce|salt)`)

var sqlMethods = map[string]int{
	"Query": 0, "QueryRow": 0, "Exec": 0, "Prepare": 0,
	"QueryContext": 1, "QueryRowContext": 1, "ExecContext": 1, "PrepareContext": 1,
}

func check(req protocol.Request) ([]protocol.Finding, error) {
	var findings []protocol.Finding
	for _, artifact := range req.Artifacts {
		if !strings.HasSuffix(artifact, ".go") || strings.HasSuffix(artifact, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(artifact)))
		if err != nil {
			return nil, err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, artifact, src, 0)
		if err != nil {
			// A file that does not parse is the business of the compiler.
			continue
		}
		findings = append(findings, scan(artifact, fset, file)...)
	}
	return findings, nil
}

// imports maps the local name of each import to its path.
func imports(file *ast.File) map[string]string {
	names := map[string]string{}
	for _, spec := range file.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(p)
		if isVersion(name) {
			name = path.Base(path.Dir(p))
		}
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name == "_" || name == "." {
			continue
		}
		names[name] = p
	}
	return names
}

// isVersion tells a major version element such as v2.
func isVersion(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	_, err := strconv.Atoi(s[1:])
	return err == nil
}

// importSpec finds the import of a path.
func importSpec(file *ast.File, p string) *ast.ImportSpec {
	for _, spec := range file.Imports {
		if got, err := strconv.Unquote(spec.Path.Value); err == nil && got == p {
			return spec
		}
	}
	return nil
}

// pkgCall returns the package path and the function name of a call such as
// run.Command(...), or "" when the call is not made on an imported package.
// An identifier that the parser resolved to a local declaration is not a package.
func pkgCall(call *ast.CallExpr, names map[string]string) (string, string) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Obj != nil {
		return "", ""
	}
	return names[id.Name], sel.Sel.Name
}

func scan(artifact string, fset *token.FileSet, file *ast.File) []protocol.Finding {
	var findings []protocol.Finding
	add := func(pos token.Pos, rule, message string) {
		findings = append(findings, protocol.Finding{
			Artifact: artifact, Line: fset.Position(pos).Line, Rule: rule, Message: message,
		})
	}
	names := imports(file)

	if spec := importSpec(file, "unsafe"); spec != nil {
		add(spec.Pos(), "unsafe-import", "The package unsafe goes around the type system. Remove it.")
	}
	if text := importSpec(file, "text/template"); text != nil && importSpec(file, "net/http") != nil {
		add(text.Pos(), "text-template-http", "text/template does not escape HTML. Use html/template for what a browser gets.")
	}
	if spec := importSpec(file, "math/rand"); spec != nil {
		weakRandom(file, spec, add)
	} else if spec := importSpec(file, "math/rand/v2"); spec != nil {
		weakRandom(file, spec, add)
	}
	_, hasSQL := hasImport(names, "database/sql")

	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			key, ok := n.Key.(*ast.Ident)
			val, isIdent := n.Value.(*ast.Ident)
			if ok && key.Name == "InsecureSkipVerify" && isIdent && val.Name == "true" {
				add(n.Pos(), "tls-skip-verify", "The TLS certificate is not checked. Remove InsecureSkipVerify.")
			}
		case *ast.CallExpr:
			pkg, fn := pkgCall(n, names)
			if pkg == "os/exec" && (fn == "Command" || fn == "CommandContext") {
				execCall(n, fn, add)
			}
			if hasSQL {
				sqlCall(n, names, add)
			}
		}
		return true
	})
	return findings
}

func hasImport(names map[string]string, p string) (string, bool) {
	for name, got := range names {
		if got == p {
			return name, true
		}
	}
	return "", false
}

func weakRandom(file *ast.File, spec *ast.ImportSpec, add func(token.Pos, string, string)) {
	var found string
	ast.Inspect(file, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && found == "" && secretWord.MatchString(id.Name) {
			found = id.Name
		}
		return found == ""
	})
	if found != "" {
		p, _ := strconv.Unquote(spec.Path.Value)
		add(spec.Pos(), "weak-random", p+" is used in a file that handles "+found+". Use crypto/rand for a value that nobody must guess.")
	}
}

func execCall(call *ast.CallExpr, fn string, add func(token.Pos, string, string)) {
	index := 0
	if fn == "CommandContext" {
		index = 1
	}
	if len(call.Args) <= index {
		return
	}
	lit, ok := call.Args[index].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		add(call.Pos(), "exec-variable-command", "The program that is run comes from a variable. Name the program in the code and pass what varies as an argument.")
		return
	}
	if program, err := strconv.Unquote(lit.Value); err == nil && shells[program] {
		add(call.Pos(), "exec-shell", "The call runs a shell. Run the program itself, so that no input is read as a command.")
	}
}

func sqlCall(call *ast.CallExpr, names map[string]string, add func(token.Pos, string, string)) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	index, ok := sqlMethods[sel.Sel.Name]
	if !ok || len(call.Args) <= index {
		return
	}
	if builtFromValues(call.Args[index], names) {
		add(call.Pos(), "sql-concat", "The SQL text is built from values. Write placeholders in the text and pass the values as arguments.")
	}
}

// builtFromValues tells a + expression with a part that is not a literal, or
// a call of fmt.Sprintf. A + of literals only is a constant.
func builtFromValues(e ast.Expr, names map[string]string) bool {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return builtFromValues(e.X, names)
	case *ast.BinaryExpr:
		return e.Op == token.ADD && !allLiterals(e)
	case *ast.CallExpr:
		pkg, fn := pkgCall(e, names)
		return pkg == "fmt" && fn == "Sprintf"
	}
	return false
}

func allLiterals(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.BasicLit:
		return true
	case *ast.ParenExpr:
		return allLiterals(e.X)
	case *ast.BinaryExpr:
		return e.Op == token.ADD && allLiterals(e.X) && allLiterals(e.Y)
	}
	return false
}
