// Command secret-scan checks that no file holds a secret: no private key, no
// access token of a known format, and no string literal in the product code
// that is assigned to a name like password or token. The instructions tell an
// agent to read secrets from the environment. A secret that reaches a
// commit stays in the history, so this check holds the agent to it before
// the commit.
package main

import (
	"bufio"
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"go-security/internal/protocol"
)

func main() { protocol.Main(check) }

// The two parts of a private key header. They are built from pieces so that
// no line of this source matches the rule it implements.
const (
	beginMark = "-----" + "BEGIN "
	endMark   = "PRIVATE " + "KEY-----"
)

// binarySniff is how many bytes of a file are looked at for a NUL byte.
const binarySniff = 8000

var tokenRules = []struct {
	rule, message string
	re            *regexp.Regexp
}{
	{"aws-access-key", "An AWS access key is in the file. Remove it and read it from the environment.", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"github-token", "A GitHub token is in the file. Remove it and read it from the environment.", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}\b`)},
	{"api-key", "An API key is in the file. Remove it and read it from the environment.", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`)},
	{"slack-token", "A Slack token is in the file. Remove it and read it from the environment.", regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`)},
}

var secretName = regexp.MustCompile(`(?i)(password|passwd|secret|token|api_?key|private_?key)`)

func check(req protocol.Request) ([]protocol.Finding, error) {
	var findings []protocol.Finding
	for _, artifact := range req.Artifacts {
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(artifact)))
		if err != nil {
			return nil, err
		}
		if bytes.IndexByte(src[:min(len(src), binarySniff)], 0) >= 0 {
			continue
		}
		findings = append(findings, scanLines(artifact, src)...)
		if strings.HasSuffix(artifact, ".go") && !strings.HasSuffix(artifact, "_test.go") {
			findings = append(findings, scanGo(artifact, src)...)
		}
	}
	return findings, nil
}

func scanLines(artifact string, src []byte) []protocol.Finding {
	var findings []protocol.Finding
	reader := bufio.NewReader(bytes.NewReader(src))
	for n := 1; ; n++ {
		// ReadString has no limit on the length of a line.
		text, err := reader.ReadString('\n')
		if err != nil && text == "" {
			break
		}
		if strings.Contains(text, beginMark) && strings.Contains(text, endMark) {
			findings = append(findings, protocol.Finding{
				Artifact: artifact,
				Line:     n,
				Rule:     "private-key",
				Message:  "A private key is in the file. Remove it and load the key from outside the repository.",
			})
		}
		for _, r := range tokenRules {
			if r.re.MatchString(text) {
				findings = append(findings, protocol.Finding{Artifact: artifact, Line: n, Rule: r.rule, Message: r.message})
			}
		}
	}
	return findings
}

// scanGo finds string literals that are assigned to a name that holds a
// secret. A file that does not parse gives no finding: go-test reports it.
func scanGo(artifact string, src []byte) []protocol.Finding {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, artifact, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	var findings []protocol.Finding
	report := func(name *ast.Ident, value ast.Expr) {
		if name == nil || !secretName.MatchString(name.Name) || !looksLikeSecret(value) {
			return
		}
		findings = append(findings, protocol.Finding{
			Artifact: artifact,
			Line:     fset.Position(value.Pos()).Line,
			Rule:     "hard-coded-secret",
			Message:  name.Name + " holds a secret in the code. Read it from the environment, for example with os.Getenv.",
		})
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			if len(n.Names) == len(n.Values) {
				for i, name := range n.Names {
					report(name, n.Values[i])
				}
			}
		case *ast.AssignStmt:
			if len(n.Lhs) == len(n.Rhs) {
				for i, lhs := range n.Lhs {
					if name, ok := lhs.(*ast.Ident); ok {
						report(name, n.Rhs[i])
					}
				}
			}
		case *ast.KeyValueExpr:
			if name, ok := n.Key.(*ast.Ident); ok {
				report(name, n.Value)
			}
		}
		return true
	})
	return findings
}

// looksLikeSecret reports whether an expression is a string literal of 16 or
// more characters with a letter, a digit and no space.
func looksLikeSecret(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil || len([]rune(s)) < 16 {
		return false
	}
	var letter, digit bool
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			return false
		case unicode.IsLetter(r):
			letter = true
		case unicode.IsDigit(r):
			digit = true
		}
	}
	return letter && digit
}
