// Command mutation checks that the tests in app/ notice when the code that a
// change touched is wrong. It makes small wrong changes to that code, one at
// a time and in a copy of the module, and runs the build and the tests on
// each. Tests that pass are not shown to be tests that check, and an
// instruction to write good tests is not enforced. This check is what holds
// an agent to it.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go-tdd/internal/protocol"
)

// product is where a workspace keeps the product's Go module.
const product = "app"

const (
	maxMutants  = 40               // how many mutants one run tries
	threshold   = 0.70             // the share that must be killed
	minMutants  = 5                // with fewer tried mutants the score cannot fail a change
	perMutant   = 30 * time.Second // the deadline of the tests for one mutant
	budget      = 10 * time.Minute // after this, no new mutant is tried
	maxReported = 15               // how many survivors are named
	warmLimit   = 4 * time.Minute  // the deadline of the build and the tests before any change
)

func main() { protocol.Main(check) }

func check(req protocol.Request) ([]protocol.Finding, error) {
	start := time.Now()
	// Without a module there is nothing to build. go-test reports that.
	if !slices.Contains(req.Artifacts, product+"/go.mod") {
		return nil, nil
	}

	originals := map[string][]byte{}
	var mutants []Mutant
	for _, file := range targets(req) {
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(file)))
		if err != nil {
			return nil, err
		}
		// Code that does not parse is left out. go-test reports it.
		ms, err := Mutants(file, src)
		if err != nil {
			continue
		}
		originals[file] = src
		mutants = append(mutants, ms...)
	}
	mutants = Choose(mutants, maxMutants)
	if len(mutants) == 0 {
		return nil, nil
	}

	// The mutants go into a copy. The files of the workspace never change.
	dir, err := os.MkdirTemp("", "mutation-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err := copyModule(filepath.Join(req.Workspace, product), dir); err != nil {
		return nil, err
	}
	if findings, proceed, err := warm(dir, warmLimit); !proceed || err != nil {
		return findings, err
	}

	return judge(dir, mutants, originals, start, perMutant)
}

// judge tries the mutants in dir, a warm copy of the module, and turns
// the verdicts into findings.
func judge(dir string, mutants []Mutant, originals map[string][]byte, start time.Time, limit time.Duration) ([]protocol.Finding, error) {
	killed, slow := 0, 0
	var survivors []Mutant
	for _, m := range mutants {
		if time.Since(start) >= budget {
			break
		}
		v, err := Try(context.Background(), dir, m, originals[m.File], limit)
		if errors.Is(err, errSlowBuild) {
			slow++ // not tried: it does not count
			continue
		}
		if err != nil {
			return nil, err
		}
		switch v {
		case Killed:
			killed++
		case Survived:
			survivors = append(survivors, m)
		}
	}

	tried := killed + len(survivors)
	if tried == 0 && slow > 0 {
		return nil, fmt.Errorf("the build of every mutant took longer than %s: no mutant was tried", limit)
	}
	// One survivor of three mutants is a score of 0.67. So few mutants say
	// too little about the tests to fail a change.
	if tried < minMutants {
		return nil, nil
	}
	score := float64(killed) / float64(tried)
	if score >= threshold {
		return nil, nil
	}

	slices.SortStableFunc(survivors, func(a, b Mutant) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	var findings []protocol.Finding
	for _, m := range survivors[:min(len(survivors), maxReported)] {
		findings = append(findings, protocol.Finding{
			Artifact: m.File,
			Line:     m.Line,
			Rule:     "survived-mutant",
			Message:  fmt.Sprintf("The tests still pass when %s here. Add a test that fails for that code.", m.Operator),
		})
	}
	findings = append(findings, protocol.Finding{
		Artifact: product,
		Rule:     "mutation-score",
		Message: fmt.Sprintf("%d of %d mutants of the changed code survived: score %.2f, needs %.2f. The tests run the code and do not check what it does.",
			len(survivors), tried, score, threshold),
	})
	return findings, nil
}

// targets are the files of product code to mutate: Go files that are not
// tests and not acceptance scenarios. With a base, only the changed ones.
func targets(req protocol.Request) []string {
	var files []string
	for _, a := range req.Artifacts {
		if !strings.HasPrefix(a, product+"/") || !strings.HasSuffix(a, ".go") ||
			strings.HasSuffix(a, "_test.go") || strings.HasPrefix(a, product+"/acceptance/") {
			continue
		}
		if req.Base != "" && !slices.Contains(req.Changed, a) {
			continue
		}
		files = append(files, a)
	}
	return files
}

// warm builds the copy and runs its tests once, before any change. The
// build fills the cache, so the first mutant does not pay for a cold build
// within its own deadline. The tests must pass in the copy: a mutant can only
// be judged against tests that pass without it. proceed is false when the
// code does not build, which go-test reports, or when the tests fail in the
// copy, which the findings say.
func warm(dir string, limit time.Duration) (findings []protocol.Finding, proceed bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	for _, args := range [][]string{{"build", "./..."}, {"test", "./..."}} {
		failed, err := goRun(ctx, dir, args...)
		if ctx.Err() != nil {
			return nil, false, fmt.Errorf("`go %s` on the unchanged copy of app/ did not finish in %s", strings.Join(args, " "), limit)
		}
		if err != nil {
			return nil, false, err
		}
		if failed && args[0] == "build" {
			return nil, false, nil
		}
		if failed {
			return []protocol.Finding{{
				Artifact: product,
				Rule:     "tests-fail-in-copy",
				Message:  "The tests of app/ fail in a copy of the module, before any change. They must pass and read nothing outside app/.",
			}}, false, nil
		}
	}
	return nil, true, nil
}
