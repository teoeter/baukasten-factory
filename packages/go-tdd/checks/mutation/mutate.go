package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"sort"
)

// Mutant is one file of the product with one small change.
type Mutant struct {
	File     string // the artifact, such as app/list.go
	Line     int
	Operator string // what changed, for a person: "`<` becomes `<=`"
	Source   []byte // the whole file with the change
}

// candidate is one place where the code can change. apply makes the change
// and returns the function that puts the node back.
type candidate struct {
	pos      token.Pos
	rank     int // the row of the table, to order matches at one position
	operator string
	apply    func() (undo func())
}

var swaps = map[token.Token]struct {
	to   token.Token
	rank int
}{
	token.LSS: {token.LEQ, 0}, token.LEQ: {token.LSS, 0},
	token.GTR: {token.GEQ, 0}, token.GEQ: {token.GTR, 0},
	token.EQL: {token.NEQ, 1}, token.NEQ: {token.EQL, 1},
	token.LAND: {token.LOR, 2}, token.LOR: {token.LAND, 2},
	token.ADD: {token.SUB, 3}, token.SUB: {token.ADD, 3},
}

// Mutants returns one mutant for each place in a function body where the code
// can change, in the order of the file.
func Mutants(file string, src []byte) ([]Mutant, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var cands []candidate
	for _, d := range f.Decls {
		// func main of a command only wires the parts together. A test
		// cannot call it, so its mutants would only survive.
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil && !isMain(f, fn) {
			cands = append(cands, collect(fn.Body)...)
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].pos != cands[j].pos {
			return cands[i].pos < cands[j].pos
		}
		return cands[i].rank < cands[j].rank
	})
	var out []Mutant
	for _, c := range cands {
		undo := c.apply()
		var buf bytes.Buffer
		err := format.Node(&buf, fset, f)
		undo()
		if err != nil {
			return nil, fmt.Errorf("%s: print the mutant: %w", file, err)
		}
		out = append(out, Mutant{File: file, Line: fset.Position(c.pos).Line, Operator: c.operator, Source: buf.Bytes()})
	}
	return out, nil
}

// isMain says whether fn is the func main of package main.
func isMain(f *ast.File, fn *ast.FuncDecl) bool {
	return f.Name.Name == "main" && fn.Recv == nil && fn.Name.Name == "main"
}

func collect(body *ast.BlockStmt) []candidate {
	var cands []candidate
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if s, ok := swaps[n.Op]; ok {
				from, to := n.Op, s.to
				cands = append(cands, candidate{
					pos: n.Pos(), rank: s.rank,
					operator: fmt.Sprintf("`%s` becomes `%s`", from, to),
					apply: func() func() {
						n.Op = to
						return func() { n.Op = from }
					},
				})
			}
		case *ast.IfStmt:
			cands = append(cands, candidate{
				pos: n.Cond.Pos(), rank: 4, operator: "the condition is negated",
				apply: func() func() {
					orig := n.Cond
					n.Cond = &ast.UnaryExpr{Op: token.NOT, X: &ast.ParenExpr{X: orig}}
					return func() { n.Cond = orig }
				},
			})
		case *ast.ReturnStmt:
			for _, r := range n.Results {
				id, ok := r.(*ast.Ident)
				if !ok || (id.Name != "true" && id.Name != "false") {
					continue
				}
				from := id.Name
				to := "true"
				if from == "true" {
					to = "false"
				}
				cands = append(cands, candidate{
					pos: id.Pos(), rank: 5,
					operator: fmt.Sprintf("`%s` becomes `%s`", from, to),
					apply: func() func() {
						id.Name = to
						return func() { id.Name = from }
					},
				})
			}
		case *ast.BlockStmt:
			cands = append(cands, removals(&n.List)...)
		case *ast.CaseClause:
			cands = append(cands, removals(&n.Body)...)
		case *ast.CommClause:
			cands = append(cands, removals(&n.Body)...)
		}
		return true
	})
	return cands
}

// removals makes a candidate of each statement of a list that can go.
func removals(list *[]ast.Stmt) []candidate {
	var cands []candidate
	for i, s := range *list {
		if !removable(s) {
			continue
		}
		cands = append(cands, candidate{
			pos: s.Pos(), rank: 6, operator: "the statement is removed",
			apply: func() func() {
				(*list)[i] = &ast.EmptyStmt{Semicolon: s.Pos(), Implicit: true}
				return func() { (*list)[i] = s }
			},
		})
	}
	return cands
}

func removable(s ast.Stmt) bool {
	switch s := s.(type) {
	case *ast.ExprStmt:
		_, ok := s.X.(*ast.CallExpr)
		return ok
	case *ast.AssignStmt:
		return s.Tok == token.ASSIGN
	case *ast.IncDecStmt:
		return true
	}
	return false
}
