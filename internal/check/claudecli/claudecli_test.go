package claudecli

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
)

var request = check.JudgeRequest{
	Rubric:    "# Rubric\nNo implementation terms.",
	Artifacts: []check.Artifact{{Path: "specs/a.md", Content: "The customer pays."}},
}

// stub replaces the CLI and records how it was called.
type stub struct {
	out   string
	err   error
	bin   string
	args  []string
	stdin string
}

func (s *stub) judge() Judge {
	return Judge{exec: func(_ context.Context, bin string, args []string, stdin string) ([]byte, error) {
		s.bin, s.args, s.stdin = bin, args, stdin
		return []byte(s.out), s.err
	}}
}

func TestEvaluateReturnsTheStructuredVerdict(t *testing.T) {
	s := &stub{out: `{"is_error":false,"result":"ignored","structured_output":{"score":0.9,"findings":[{"artifact":"specs/a.md","criterion":"c","message":"m"}]}}`}

	verdict, err := s.judge().Evaluate(context.Background(), request)

	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if verdict.Score != 0.9 || len(verdict.Findings) != 1 || verdict.Findings[0].Message != "m" {
		t.Errorf("verdict = %+v", verdict)
	}
}

func TestEvaluateCallsTheCLIInHeadlessStructuredMode(t *testing.T) {
	s := &stub{out: `{"is_error":false,"structured_output":{"score":1,"findings":[]}}`}

	if _, err := s.judge().Evaluate(context.Background(), request); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	if s.bin != "claude" {
		t.Errorf("bin = %q, want claude", s.bin)
	}
	for _, flag := range []string{"-p", "--no-session-persistence", "--json-schema", "--system-prompt"} {
		if !slices.Contains(s.args, flag) {
			t.Errorf("args lack %s: %v", flag, s.args)
		}
	}
	if i := slices.Index(s.args, "--output-format"); i < 0 || s.args[i+1] != "json" {
		t.Errorf("args lack --output-format json: %v", s.args)
	}
	if i := slices.Index(s.args, "--tools"); i < 0 || s.args[i+1] != "" {
		t.Errorf("args lack --tools \"\": %v", s.args)
	}
	if slices.Contains(s.args, "--model") {
		t.Errorf("args set --model without a model in the request: %v", s.args)
	}
	if !strings.Contains(s.stdin, "No implementation terms.") || !strings.Contains(s.stdin, "specs/a.md") || !strings.Contains(s.stdin, "The customer pays.") {
		t.Errorf("prompt lacks the rubric or the artifact:\n%s", s.stdin)
	}
}

func TestEvaluatePassesTheModelAndBinaryWhenSet(t *testing.T) {
	s := &stub{out: `{"is_error":false,"structured_output":{"score":1,"findings":[]}}`}
	judge := s.judge()
	judge.Bin = "/opt/claude"
	withModel := request
	withModel.Model = "haiku"

	if _, err := judge.Evaluate(context.Background(), withModel); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	if s.bin != "/opt/claude" {
		t.Errorf("bin = %q", s.bin)
	}
	if i := slices.Index(s.args, "--model"); i < 0 || s.args[i+1] != "haiku" {
		t.Errorf("args lack --model haiku: %v", s.args)
	}
}

func TestEvaluateFailsClosed(t *testing.T) {
	cases := []struct {
		name    string
		stub    *stub
		wantErr string
	}{
		{"CLI could not run", &stub{err: errors.New("executable not found")}, "executable not found"},
		{"output is not JSON", &stub{out: "Welcome to Claude"}, "not JSON"},
		{"CLI reports an error", &stub{out: `{"is_error":true,"result":"rate limited"}`}, "rate limited"},
		{"no structured output", &stub{out: `{"is_error":false,"result":"some prose"}`}, "no structured verdict"},
		{"null structured output", &stub{out: `{"is_error":false,"structured_output":null}`}, "no structured verdict"},
		{"verdict of the wrong shape", &stub{out: `{"is_error":false,"structured_output":{"score":"high"}}`}, "verdict"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.stub.judge().Evaluate(context.Background(), request)

			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %v, want one containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestEvaluateNamesTheModelThatJudged(t *testing.T) {
	reported := &stub{out: `{"is_error":false,"structured_output":{"score":0.9,"findings":[]},"modelUsage":{"claude-sonnet-5-5":{"costUSD":0.02}}}`}
	silent := &stub{out: `{"is_error":false,"structured_output":{"score":0.9,"findings":[]}}`}
	asked := request
	asked.Model = "haiku"

	if verdict, err := reported.judge().Evaluate(context.Background(), asked); err != nil || verdict.Model != "claude-sonnet-5-5" {
		t.Errorf("model = %q, err = %v; want the model the CLI reports", verdict.Model, err)
	}
	if verdict, err := silent.judge().Evaluate(context.Background(), asked); err != nil || verdict.Model != "haiku" {
		t.Errorf("model = %q, err = %v; want the model that was asked for when the CLI names none", verdict.Model, err)
	}
}

func TestThePromptPutsTheRequestAndTheDiffBeforeTheArtifacts(t *testing.T) {
	req := request
	req.ChangeRequest = "Add a refund."
	req.Diff = "+refund"

	got := Prompt(req)

	i, j, k := strings.Index(got, "# Change request"), strings.Index(got, "# Diff"), strings.Index(got, "# Artifacts")
	if i < 0 || j < 0 || k < 0 || !(i < j && j < k) {
		t.Errorf("headings out of order (%d, %d, %d):\n%s", i, j, k, got)
	}
	if !strings.Contains(got, "# Change request\n\n````\nAdd a refund.\n````\n") || !strings.Contains(got, "# Diff\n\n````diff\n+refund\n````\n") {
		t.Errorf("sections are not fenced as asked:\n%s", got)
	}
}

func TestThePromptLeavesOutWhatTheJudgeDidNotAskFor(t *testing.T) {
	got := Prompt(request)

	if strings.Contains(got, "# Change request") || strings.Contains(got, "# Diff") {
		t.Errorf("prompt has a section nobody asked for:\n%s", got)
	}
	want := "# Rubric\n\n# Rubric\nNo implementation terms.\n\n# Artifacts\n\n## File: specs/a.md\n\n````\nThe customer pays.\n````\n"
	if got != want {
		t.Errorf("prompt = %q, want %q", got, want)
	}
}
