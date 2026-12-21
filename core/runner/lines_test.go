package runner

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/report"
)

// updateLines writes the files under testdata/ again:
// go test ./runner -run TestTheLinesOfARunAreWhatTheExtensionReads -update
var updateLines = flag.Bool("update", false, "write the logs under testdata/ again")

// The browser extension reads the steps of a run from the log of a pipeline
// job, which holds these lines (ADR-0057). Its parser is tested against the
// same two files: extension/src/gitlab/log.test.ts. A change of a line fails
// this test until the files are written again, and then the test of the
// parser until the parser follows.
func TestTheLinesOfARunAreWhatTheExtensionReads(t *testing.T) {
	t.Run("a run with two tasks that passes", func(t *testing.T) {
		fx := setupTasks(t, contractYAML, passing, twoTasks)
		var out bytes.Buffer
		fx.runner.Events = report.Lines{W: &out}

		fx.start(Options{})

		sameLines(t, "lines.log", fx, out.String())
	})
	t.Run("a run whose second task fails its gate", func(t *testing.T) {
		fx := setupTasks(t, contractYAML, passing, twoTasks)
		failingT2(t, fx)
		var out bytes.Buffer
		fx.runner.Events = report.Lines{W: &out}

		// The run fails, and the lines say so.
		_ = fx.runner.Run(t.Context(), fx.run, Options{})

		sameLines(t, "lines-failed.log", fx, out.String())
	})
}

// sameLines compares got with the file name under testdata/. The id of a
// run holds the time of its start, so a fixed id takes its place.
func sameLines(t *testing.T, name string, fx *fixture, got string) {
	t.Helper()
	got = strings.ReplaceAll(got, fx.run.ID, "20261219-101500-a1b2")
	path := filepath.Join("testdata", name)
	if *updateLines {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v. Write the file with: go test ./runner -run TestTheLinesOfARunAreWhatTheExtensionReads -update", err)
	}
	if got != string(want) {
		t.Errorf("the lines of the run are not those of %s.\nThe browser extension reads these lines (extension/src/gitlab/log.ts).\nWrite the file again with -update, then make the parser follow.\ngot:\n%s\nwant:\n%s", path, got, want)
	}
}
