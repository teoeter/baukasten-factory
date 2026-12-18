package factorytest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// pipelineDir holds the GitLab CI files of the gitlab-pipeline package.
const pipelineDir = "../../packages/gitlab-pipeline/ci"

// TestTheGitLabPipelineIsSound reads the pipeline files of the
// gitlab-pipeline package. They cannot run here, so this checks what can be
// checked: that they are YAML, that the parts fit together, and that no text
// a person typed is pasted into a command without quotes.
func TestTheGitLabPipelineIsSound(t *testing.T) {
	parts := []string{
		"factory-tools.gitlab-ci.yml",
		"factory-produce.gitlab-ci.yml",
		"factory-gates.gitlab-ci.yml",
		"factory-merge-request.gitlab-ci.yml",
	}
	files := map[string]map[string]any{}
	for _, name := range append([]string{"factory.gitlab-ci.yml"}, parts...) {
		data, err := os.ReadFile(filepath.Join(pipelineDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatalf("%s is not YAML with a mapping at its top: %v", name, err)
		}
		if doc == nil {
			t.Fatalf("%s is empty", name)
		}
		files[name] = doc
	}

	tools, ok := files["factory-tools.gitlab-ci.yml"][".factory-tools"].(map[string]any)
	if !ok {
		t.Fatal("factory-tools.gitlab-ci.yml has no hidden job .factory-tools")
	}
	if _, ok := tools["before_script"]; !ok {
		t.Error(".factory-tools has no before_script")
	}

	jobs := map[string]string{
		"factory-produce":       "factory-produce.gitlab-ci.yml",
		"factory-gates":         "factory-gates.gitlab-ci.yml",
		"factory-merge-request": "factory-merge-request.gitlab-ci.yml",
	}
	for job, file := range jobs {
		def, ok := files[file][job].(map[string]any)
		if !ok {
			t.Errorf("%s has no job %s", file, job)
			continue
		}
		for _, key := range []string{"stage", "rules", "script"} {
			if _, ok := def[key]; !ok {
				t.Errorf("job %s has no %s", job, key)
			}
		}
		wantsTools := job == "factory-produce" || job == "factory-gates"
		if got := def["extends"]; wantsTools && got != ".factory-tools" {
			t.Errorf("job %s extends %v, want .factory-tools", job, got)
		}
	}

	includes, ok := files["factory.gitlab-ci.yml"]["include"].([]any)
	if !ok {
		t.Fatal("factory.gitlab-ci.yml has no include list")
	}
	var included []string
	for _, item := range includes {
		entry, ok := item.(map[string]any)
		if !ok {
			t.Errorf("include entry %v is not a mapping with local", item)
			continue
		}
		local, _ := entry["local"].(string)
		included = append(included, local)
	}
	var want []string
	for _, name := range parts {
		want = append(want, "ci/factory/"+name)
	}
	slices.Sort(included)
	slices.Sort(want)
	if !slices.Equal(included, want) {
		t.Errorf("factory.gitlab-ci.yml includes %v, want %v", included, want)
	}

	for name, doc := range files {
		for _, line := range scriptLines(doc) {
			if strings.Count(line, "$FACTORY_INTENT") != strings.Count(line, `"$FACTORY_INTENT"`) ||
				strings.Count(line, "${FACTORY_INTENT}") != strings.Count(line, `"${FACTORY_INTENT}"`) {
				t.Errorf("%s: FACTORY_INTENT is used without double quotes: %s", name, line)
			}
			if strings.Contains(line, "echo") &&
				(strings.Contains(line, "FACTORY_PUSH_TOKEN") || strings.Contains(line, "ANTHROPIC_API_KEY")) {
				t.Errorf("%s: a line echoes a secret: %s", name, line)
			}
		}
		for _, line := range unguardedPushToken(scriptLines(doc)) {
			t.Errorf("%s: FACTORY_PUSH_TOKEN is used outside a test that it is set, so the job fails without it: %s", name, line)
		}
	}
}

// pushTokenSet is the test that guards every use of the push token. Without
// the token a job uses the credentials that its environment gives it.
const pushTokenSet = `[ -n "${FACTORY_PUSH_TOKEN:-}" ]`

// unguardedPushToken returns the lines that use FACTORY_PUSH_TOKEN outside the
// then-branch of an if whose test is pushTokenSet.
func unguardedPushToken(lines []string) []string {
	var bad []string
	var guarded []bool // one entry for each open if: true in its guarded branch
	for _, line := range lines {
		fields := strings.Fields(line)
		first := ""
		if len(fields) > 0 {
			first = strings.TrimSuffix(fields[0], ";")
		}
		switch {
		case strings.HasPrefix(first, "#"):
			continue // a comment runs nothing
		case first == "if":
			guarded = append(guarded, strings.Contains(line, pushTokenSet))
			continue
		case first == "else" || first == "elif":
			if len(guarded) > 0 {
				guarded[len(guarded)-1] = false
			}
		case first == "fi":
			if len(guarded) > 0 {
				guarded = guarded[:len(guarded)-1]
			}
		}
		if strings.Contains(line, "FACTORY_PUSH_TOKEN") && !slices.Contains(guarded, true) {
			bad = append(bad, line)
		}
	}
	return bad
}

// scriptLines returns every line of every script, before_script and
// after_script in a pipeline file, at any depth.
func scriptLines(node any) []string {
	var lines []string
	switch n := node.(type) {
	case map[string]any:
		for key, value := range n {
			if key == "script" || key == "before_script" || key == "after_script" {
				lines = append(lines, commandLines(value)...)
				continue
			}
			lines = append(lines, scriptLines(value)...)
		}
	case []any:
		for _, item := range n {
			lines = append(lines, scriptLines(item)...)
		}
	}
	return lines
}

// commandLines splits a script, a string or a list of them, into lines.
func commandLines(script any) []string {
	switch s := script.(type) {
	case string:
		return strings.Split(s, "\n")
	case []any:
		var lines []string
		for _, item := range s {
			lines = append(lines, commandLines(item)...)
		}
		return lines
	}
	return nil
}
