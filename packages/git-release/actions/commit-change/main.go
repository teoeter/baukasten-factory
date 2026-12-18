// Command commit-change commits the change of a run on the branch
// factory/<run id>. The message carries the request, the summary of the run
// and trailers that say where the change came from: the records under
// .factory/ are not committed, so the message is all a pipeline learns about
// the run. It does not push: the pipeline, or the developer, does.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"git-release/internal/protocol"
)

func main() { protocol.ActionMain(act) }

// outside are the records of the factory. They stay out of the commit, also
// when .gitignore does not name them.
const outside = ":(exclude).factory"

// run is the part of run.json that the commit needs.
type run struct {
	ID          string `json:"id"`
	Request     string `json:"request"`
	RequestFile string `json:"request_file"`
	Origin      *struct {
		Commit string `json:"commit"`
		Lock   string `json:"lock"`
		Engine string `json:"engine"`
	} `json:"origin"`
	Attempts []struct {
		Agent *struct {
			Model string `json:"model"`
		} `json:"agent"`
	} `json:"attempts"`
}

// act commits the change of the run on its own branch.
func act(req protocol.Request) ([]protocol.Finding, error) {
	if req.Run == nil {
		return fail("commit-change works inside a run only.")
	}
	raw, err := os.ReadFile(filepath.Join(req.Run.Dir, "run.json"))
	if err != nil {
		return nil, err
	}
	var r run
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("reading run.json: %w", err)
	}
	if r.ID == "" {
		r.ID = req.Run.ID
	}
	branch := "factory/" + r.ID
	g := gitIn(req.Workspace)

	current, err := g("branch", "--show-current")
	if err != nil {
		return fail("git branch failed: " + err.Error())
	}
	status, err := g("status", "--porcelain", "--", ".", outside)
	if err != nil {
		return fail("git status failed: " + err.Error())
	}
	if current == branch && status == "" {
		// A resumed run that committed before.
		return nil, nil
	}
	if r.Origin != nil && r.Origin.Commit != "" && current != branch {
		head, err := g("rev-parse", "HEAD")
		if err != nil {
			return fail("git rev-parse failed: " + err.Error())
		}
		if head != r.Origin.Commit {
			return fail(fmt.Sprintf("The branch moved since the run started (from %s to %s). Commit the change by hand, or start the run again from the new commit.", short(r.Origin.Commit), short(head)))
		}
	}
	if status == "" {
		return nil, nil
	}

	if current != branch {
		args := []string{"switch", "-c", branch}
		if _, err := g("rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
			args = []string{"switch", branch}
		}
		if _, err := g(args...); err != nil {
			return fail("git switch failed: " + err.Error())
		}
	}
	// git add refuses an exclude that names an ignored path, so the exclude
	// is given only when .gitignore does not keep the records out already.
	add := []string{"add", "--all", "--", "."}
	if _, err := g("check-ignore", "--quiet", ".factory"); err != nil {
		add = append(add, outside)
	}
	if _, err := g(add...); err != nil {
		return fail("git add failed: " + err.Error())
	}

	file, err := os.CreateTemp("", "commit-change-*.txt")
	if err != nil {
		return nil, err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(message(r, req.Run.Dir))
	if cerr := file.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	// whitespace keeps the lines that start with #: the headings of the
	// summary and of the request.
	if _, err := g("commit", "--quiet", "--cleanup=whitespace", "-F", file.Name()); err != nil {
		return fail("git commit failed: " + err.Error())
	}
	return nil, nil
}

// message is the commit message: the request, the summary of the run and
// the trailers.
func message(r run, dir string) string {
	request := strings.TrimSpace(r.Request)
	first, rest, _ := strings.Cut(request, "\n")
	first = title(first)
	parts := []string{first}
	if subject := []rune(first); len(subject) > 72 {
		// The subject is cut, so the body starts with the whole line.
		parts = []string{strings.TrimSpace(string(subject[:72])), first}
	}
	if rest = strings.TrimSpace(rest); rest != "" {
		parts = append(parts, rest)
	}
	if summary := summary(dir); summary != "" {
		parts = append(parts, summary)
	}

	trailers := []string{"Factory-Run: " + r.ID}
	add := func(key, value string) {
		if value != "" {
			trailers = append(trailers, key+": "+value)
		}
	}
	add("Factory-Request-File", r.RequestFile)
	if o := r.Origin; o != nil {
		if o.Engine != "unknown" {
			add("Factory-Engine", o.Engine)
		}
		add("Factory-Lock", o.Lock)
	}
	add("Factory-Models", strings.Join(models(r), ", "))
	parts = append(parts, strings.Join(trailers, "\n"))
	return strings.Join(parts, "\n\n") + "\n"
}

// title is the first line of a request without the marks of a Markdown
// heading and without the "Intent: " that an intent's heading starts with.
func title(line string) string {
	line = strings.TrimLeft(strings.TrimSpace(line), "# ")
	return strings.TrimSpace(strings.TrimPrefix(line, "Intent: "))
}

// models are the models of the agent sessions, each once, sorted.
func models(r run) []string {
	var all []string
	for _, a := range r.Attempts {
		if a.Agent == nil {
			continue
		}
		for _, m := range strings.Split(a.Agent.Model, ",") {
			if m = strings.TrimSpace(m); m != "" {
				all = append(all, m)
			}
		}
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// summary is summary.md of the run from "## Checks" to its end. The request
// and what changed are left out: the message says the first and the commit
// the second. A run whose checks have not run yet has no "## Checks": then
// the summary starts at the first section after "## What changed". Both are
// looked for after "## What changed" only, so a heading in the request does
// not move the cut. Empty when there is no summary.
func summary(dir string) string {
	raw, err := os.ReadFile(filepath.Join(dir, "summary.md"))
	if err != nil {
		return ""
	}
	lines := strings.Split(string(raw), "\n")
	changed := slices.Index(lines, "## What changed")
	if changed < 0 {
		return ""
	}
	after := lines[changed+1:]
	start := slices.Index(after, "## Checks")
	if start < 0 {
		start = slices.IndexFunc(after, func(l string) bool { return strings.HasPrefix(l, "## ") })
	}
	if start < 0 {
		return ""
	}
	return strings.TrimSpace(strings.Join(after[start:], "\n"))
}

// gitIn returns a function that runs git in dir. Its error is the last line
// git printed that is not a hint.
func gitIn(dir string) func(args ...string) (string, error) {
	return func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			last := lastLine(stderr.String())
			if last == "" {
				last = lastLine(string(out))
			}
			if last == "" {
				last = err.Error()
			}
			return "", errors.New(last)
		}
		return strings.TrimSpace(string(out)), nil
	}
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for _, line := range slices.Backward(lines) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "hint:") {
			return line
		}
	}
	return ""
}

func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

func fail(message string) ([]protocol.Finding, error) {
	return []protocol.Finding{{Message: message}}, nil
}
