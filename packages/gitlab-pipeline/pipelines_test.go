package pipeline_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// pipelineDir holds the GitLab CI files of the gitlab-pipeline package.
const pipelineDir = "ci"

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
	files, inputs := readPipeline(t, append([]string{"factory.gitlab-ci.yml"}, parts...))

	tools, ok := files["factory-tools.gitlab-ci.yml"][".factory-tools"].(map[string]any)
	if !ok {
		t.Fatal("factory-tools.gitlab-ci.yml has no hidden job .factory-tools")
	}
	if _, ok := tools["before_script"]; !ok {
		t.Error(".factory-tools has no before_script")
	}
	checkPackagesClone(t, files["factory-tools.gitlab-ci.yml"], inputs["factory-tools.gitlab-ci.yml"], tools)
	checkChangeLookup(t, files)
	checkRunner(t, files)
	checkIntent(t, files["factory-produce.gitlab-ci.yml"], inputs["factory-produce.gitlab-ci.yml"])
	checkModels(t, files["factory-produce.gitlab-ci.yml"], inputs["factory-produce.gitlab-ci.yml"])
	checkWorkspace(t, files, inputs)
	checkClaudeKey(t, files["factory-produce.gitlab-ci.yml"], inputs["factory-produce.gitlab-ci.yml"])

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
		want := ".factory-runner"
		if job == "factory-produce" || job == "factory-gates" {
			want = ".factory-tools"
		}
		if got := def["extends"]; got != want {
			t.Errorf("job %s extends %v, want %s", job, got, want)
		}
	}

	checkIncludes(t, parts, files["factory.gitlab-ci.yml"], inputs)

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

// checkPackagesClone checks that the tools clone the factory beside the
// repository before apm install, when the path is not there. A repository
// that installed the packages from such a clone records the path in
// apm.yml, and apm install fails without it. The engine is built from the
// same clone.
func checkPackagesClone(t *testing.T, doc, inputs map[string]any, tools map[string]any) {
	t.Helper()
	variables, _ := doc["variables"].(map[string]any)
	if got := variables["FACTORY_PACKAGES_PATH"]; got != "$[[ inputs.packages-path ]]" {
		t.Errorf("FACTORY_PACKAGES_PATH = %v, want the input packages-path", got)
	}
	if got := inputDefault(inputs, "packages-path"); got != "../baukasten-factory" {
		t.Errorf("the input packages-path defaults to %v, want ../baukasten-factory", got)
	}
	lines := commandLines(tools["before_script"])
	clone, checkout, build, install, guard := -1, -1, -1, -1, -1
	for i, line := range lines {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "if ") && strings.Contains(line, `[ ! -e "${FACTORY_PACKAGES_PATH}" ]`):
			guard = i
		case strings.Contains(line, "git clone") && strings.Contains(line, `"${repository}"`) && strings.Contains(line, `"${FACTORY_PACKAGES_PATH}"`):
			clone = i
		case strings.Contains(line, "checkout") && strings.Contains(line, `"${FACTORY_VERSION}"`) && strings.Contains(line, `"${FACTORY_PACKAGES_PATH}"`):
			checkout = i
		case strings.Contains(line, "go build") && strings.Contains(line, `"${FACTORY_PACKAGES_PATH}/cli"`):
			build = i
		case line == "apm install":
			install = i
		}
	}
	if guard < 0 || clone < 0 || checkout < 0 || build < 0 || install < 0 {
		t.Fatalf(".factory-tools must clone the factory into FACTORY_PACKAGES_PATH at FACTORY_VERSION when the path is not there, build the engine from it, and then run apm install: guard %d, clone %d, checkout %d, build %d, install %d", guard, clone, checkout, build, install)
	}
	if !(guard < clone && clone < checkout && checkout < build && build < install) {
		t.Errorf("want the test of the path, the clone, the checkout, the build and apm install in this order: %d, %d, %d, %d, %d", guard, clone, checkout, build, install)
	}
	for _, tool := range []string{"apm", "factory"} {
		if !slices.Contains(lines, "if ! command -v "+tool+" >/dev/null 2>&1; then") {
			t.Errorf(".factory-tools installs %s also when the image has it", tool)
		}
	}
}

// readPipeline reads the pipeline files. A file that takes inputs has two
// YAML documents: the header with spec:inputs, and the configuration. It
// returns the configuration and the inputs of each file.
func readPipeline(t *testing.T, names []string) (map[string]map[string]any, map[string]map[string]any) {
	t.Helper()
	files := map[string]map[string]any{}
	inputs := map[string]map[string]any{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(pipelineDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var docs []map[string]any
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		for {
			var doc map[string]any
			err := decoder.Decode(&doc)
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatalf("%s is not YAML with a mapping at its top: %v", name, err)
			}
			docs = append(docs, doc)
		}
		switch {
		case len(docs) == 1 && docs[0] != nil:
			files[name] = docs[0]
		case len(docs) == 2 && docs[0]["spec"] != nil && docs[1] != nil:
			spec, _ := docs[0]["spec"].(map[string]any)
			declared, _ := spec["inputs"].(map[string]any)
			if len(docs[0]) != 1 || declared == nil {
				t.Fatalf("%s: the header holds spec:inputs and nothing else", name)
			}
			inputs[name] = declared
			files[name] = docs[1]
		default:
			t.Fatalf("%s: want the configuration, or a header with spec:inputs and then the configuration", name)
		}
	}
	return files, inputs
}

func inputDefault(inputs map[string]any, name string) any {
	input, _ := inputs[name].(map[string]any)
	return input["default"]
}

// checkIncludes checks that factory.gitlab-ci.yml includes every part by its
// path in the repository of the factory, declares every input of every part
// with the same default, and passes each on under its own name.
func checkIncludes(t *testing.T, parts []string, umbrella map[string]any, inputs map[string]map[string]any) {
	t.Helper()
	includes, ok := umbrella["include"].([]any)
	if !ok {
		t.Fatal("factory.gitlab-ci.yml has no include list")
	}
	passed := map[string]map[string]any{}
	for _, item := range includes {
		entry, ok := item.(map[string]any)
		if !ok {
			t.Errorf("include entry %v is not a mapping with local", item)
			continue
		}
		local, _ := entry["local"].(string)
		with, _ := entry["inputs"].(map[string]any)
		passed[strings.TrimPrefix(local, "packages/gitlab-pipeline/ci/")] = with
		if !strings.HasPrefix(local, "packages/gitlab-pipeline/ci/") {
			t.Errorf("factory.gitlab-ci.yml includes %s: a local include resolves in the repository of the factory, so give the path from its root", local)
		}
	}
	for _, part := range parts {
		with, ok := passed[part]
		if !ok {
			t.Errorf("factory.gitlab-ci.yml does not include %s", part)
			continue
		}
		for name := range inputs[part] {
			if got := with[name]; got != "$[[ inputs."+name+" ]]" {
				t.Errorf("factory.gitlab-ci.yml passes %v to the input %s of %s, want its own input %s", got, name, part, name)
			}
			if !reflect.DeepEqual(inputDefault(inputs["factory.gitlab-ci.yml"], name), inputDefault(inputs[part], name)) {
				t.Errorf("the input %s defaults to %v in factory.gitlab-ci.yml and to %v in %s", name, inputDefault(inputs["factory.gitlab-ci.yml"], name), inputDefault(inputs[part], name), part)
			}
		}
		for name := range with {
			if _, ok := inputs[part][name]; !ok {
				t.Errorf("factory.gitlab-ci.yml passes the input %s to %s, which does not declare it", name, part)
			}
		}
	}
}

// checkRunner checks that every job runs on the image and the runner tags
// that the inputs name.
func checkRunner(t *testing.T, files map[string]map[string]any) {
	t.Helper()
	tools := files["factory-tools.gitlab-ci.yml"]
	runner, ok := tools[".factory-runner"].(map[string]any)
	if !ok {
		t.Fatal("factory-tools.gitlab-ci.yml has no hidden job .factory-runner")
	}
	if runner["image"] != "$FACTORY_IMAGE" || runner["tags"] != "$[[ inputs.runner-tags ]]" {
		t.Errorf(".factory-runner has image %v and tags %v, want $FACTORY_IMAGE and the input runner-tags", runner["image"], runner["tags"])
	}
	if def, _ := tools[".factory-tools"].(map[string]any); def["extends"] != ".factory-runner" {
		t.Errorf(".factory-tools extends %v, want .factory-runner", def["extends"])
	}
}

// checkIntent checks that the input intent becomes FACTORY_INTENT without
// expansion, so that a $ in the request stays a $, and that the job runs
// only when there is an intent.
func checkIntent(t *testing.T, produce, inputs map[string]any) {
	t.Helper()
	if got := inputDefault(inputs, "intent"); got != "" {
		t.Errorf("the input intent defaults to %v, want empty: no intent, no run", got)
	}
	variables, _ := produce["variables"].(map[string]any)
	intent, _ := variables["FACTORY_INTENT"].(map[string]any)
	if intent["value"] != "$[[ inputs.intent ]]" || intent["expand"] != false {
		t.Errorf("FACTORY_INTENT = %v, want the input intent with expand: false", variables["FACTORY_INTENT"])
	}
	job, _ := produce["factory-produce"].(map[string]any)
	rules, _ := job["rules"].([]any)
	// FACTORY_INTENT is always set, empty by default, and an empty variable
	// beside && counts as true: the rule must ask for a character.
	if len(rules) == 0 || !strings.HasPrefix(rules[0].(map[string]any)["if"].(string), "$FACTORY_INTENT =~ /./ &&") {
		t.Errorf("factory-produce does not run only when FACTORY_INTENT is not empty: %v", rules)
	}
}

// checkModels checks that the input models becomes FACTORY_MODELS, that it
// is empty by default, so that the runner settings keep their models, and
// that the job passes it to --model only when it is set (ADR-0072).
func checkModels(t *testing.T, produce, inputs map[string]any) {
	t.Helper()
	if got := inputDefault(inputs, "models"); got != "" {
		t.Errorf("the input models defaults to %v, want empty: the runner settings keep their models", got)
	}
	variables, _ := produce["variables"].(map[string]any)
	if got := variables["FACTORY_MODELS"]; got != "$[[ inputs.models ]]" {
		t.Errorf("FACTORY_MODELS = %v, want the input models", got)
	}
	job, _ := produce["factory-produce"].(map[string]any)
	for _, line := range scriptLines(map[string]any{"factory-produce": job}) {
		if strings.HasPrefix(strings.TrimSpace(line), "factory produce ") {
			if !strings.Contains(line, `${FACTORY_MODELS:+--model "$FACTORY_MODELS"}`) {
				t.Errorf("factory-produce runs %q, want --model \"$FACTORY_MODELS\" only when FACTORY_MODELS is set", line)
			}
			return
		}
	}
	t.Error("factory-produce runs no factory produce")
}

// checkWorkspace checks that the factory may be in a folder of the project
// (ADR-0073): the setup goes into the folder after it built the engine and
// before it installs the packages, factory-produce reads the summary there,
// and keeps the records of that folder and the bundle of the branch.
func checkWorkspace(t *testing.T, files map[string]map[string]any, inputs map[string]map[string]any) {
	t.Helper()
	for _, part := range []string{"factory-tools.gitlab-ci.yml", "factory-produce.gitlab-ci.yml"} {
		if got := inputDefault(inputs[part], "workspace"); got != "." {
			t.Errorf("the input workspace of %s defaults to %v, want the root of the project", part, got)
		}
	}
	tools := files["factory-tools.gitlab-ci.yml"]
	if variables, _ := tools["variables"].(map[string]any); variables["FACTORY_WORKSPACE"] != "$[[ inputs.workspace ]]" {
		t.Errorf("FACTORY_WORKSPACE = %v, want the input workspace", variables["FACTORY_WORKSPACE"])
	}
	setup, _ := tools[".factory-tools"].(map[string]any)
	into, build, install := -1, -1, -1
	for i, line := range commandLines(setup["before_script"]) {
		switch line = strings.TrimSpace(line); {
		case line == `cd "${FACTORY_WORKSPACE}"`:
			into = i
		case strings.Contains(line, "go build"):
			build = i
		case line == "apm install":
			install = i
		}
	}
	if into < 0 || into < build || into > install {
		t.Errorf("the setup goes into the folder of the factory at line %d, want after the build of the engine (%d) and before apm install (%d)", into, build, install)
	}
	job, _ := files["factory-produce.gitlab-ci.yml"]["factory-produce"].(map[string]any)
	if !slices.Contains(commandLines(job["after_script"]), `cd "${FACTORY_WORKSPACE}"`) {
		t.Error("the after_script of factory-produce does not go into the folder of the factory before the summary")
	}
	artifacts, _ := job["artifacts"].(map[string]any)
	paths, _ := artifacts["paths"].([]any)
	for _, want := range []string{"$[[ inputs.workspace ]]/.factory/runs/", "factory-run.bundle"} {
		if !slices.Contains(paths, any(want)) {
			t.Errorf("factory-produce keeps %v, want %s among its artifacts", paths, want)
		}
	}
}

// checkClaudeKey checks that factory-produce takes the key of the CLI from
// the variable that the input claude-token-variable names, before the run,
// and only when the input is set (ADR-0073).
func checkClaudeKey(t *testing.T, produce, inputs map[string]any) {
	t.Helper()
	if got := inputDefault(inputs, "claude-token-variable"); got != "" {
		t.Errorf("the input claude-token-variable defaults to %v, want empty: the environment gives the key", got)
	}
	variables, _ := produce["variables"].(map[string]any)
	if got := variables["FACTORY_CLAUDE_TOKEN_VARIABLE"]; got != "$[[ inputs.claude-token-variable ]]" {
		t.Errorf("FACTORY_CLAUDE_TOKEN_VARIABLE = %v, want the input claude-token-variable", got)
	}
	job, _ := produce["factory-produce"].(map[string]any)
	key, run := -1, -1
	for i, line := range commandLines(job["script"]) {
		switch line = strings.TrimSpace(line); {
		case strings.Contains(line, `export ANTHROPIC_API_KEY="${claude_token}"`):
			key = i
		case strings.HasPrefix(line, "factory produce "):
			run = i
		}
	}
	if key < 0 || run < 0 || key > run {
		t.Errorf("factory-produce sets the key at line %d and runs the factory at line %d, want the key first", key, run)
	}
}

// host is a literal address in a script: a URL with a host, or a name that
// ends in a common top level domain.
var host = regexp.MustCompile(`https?://[\w.-]|\b[\w-]+(\.[\w-]+)*\.(com|org|net|io|ms|dev|sh|cloud|ai)\b`)

// TestNoScriptNamesAHost holds BR-0406: every source of a job is an input,
// so that an instance without internet access points it at a mirror.
func TestNoScriptNamesAHost(t *testing.T) {
	entries, err := os.ReadDir(pipelineDir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	files, _ := readPipeline(t, names)
	for name, doc := range files {
		for _, line := range scriptLines(doc) {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			if found := host.FindString(line); found != "" {
				t.Errorf("%s: a script names %q. Make the source an input: %s", name, found, strings.TrimSpace(line))
			}
		}
	}
}

// changeRef is how a job runs the shared lookup of the commit of a run:
// !reference [.factory-change, script], as YAML decodes it.
var changeRef = []any{".factory-change", "script"}

// checkChangeLookup checks that the jobs that check and hand over a branch
// find the commit of the run in one shared place, so that the two cannot
// drift: the newest commit since the base with a trailer Factory-Run, else
// HEAD.
func checkChangeLookup(t *testing.T, files map[string]map[string]any) {
	t.Helper()
	lookup, ok := files["factory-tools.gitlab-ci.yml"][".factory-change"].(map[string]any)
	if !ok {
		t.Fatal("factory-tools.gitlab-ci.yml has no hidden job .factory-change")
	}
	text := strings.Join(commandLines(lookup["script"]), "\n")
	for _, want := range []string{`base="$(git merge-base HEAD FETCH_HEAD)"`, "trailers:key=Factory-Run", `"${base}..HEAD"`, `commit="${commit:-HEAD}"`} {
		if !strings.Contains(text, want) {
			t.Errorf(".factory-change does not have %s", want)
		}
	}

	for job, file := range map[string]string{"factory-gates": "factory-gates.gitlab-ci.yml", "factory-merge-request": "factory-merge-request.gitlab-ci.yml"} {
		def, _ := files[file][job].(map[string]any)
		script, _ := def["script"].([]any)
		if len(script) == 0 || !reflect.DeepEqual(script[0], changeRef) {
			t.Errorf("job %s does not start with !reference [.factory-change, script]", job)
		}
		var depth any
		if variables, ok := def["variables"].(map[string]any); ok {
			depth = variables["GIT_DEPTH"]
		}
		if depth == nil && def["extends"] == ".factory-tools" {
			tools, _ := files["factory-tools.gitlab-ci.yml"][".factory-tools"].(map[string]any)
			variables, _ := tools["variables"].(map[string]any)
			depth = variables["GIT_DEPTH"]
		}
		if depth != "0" {
			t.Errorf("job %s has GIT_DEPTH %v, want \"0\": the lookup needs the whole history", job, depth)
		}
		for _, line := range commandLines(script[1:]) {
			if strings.Contains(line, "git log") && !strings.Contains(line, `"$commit"`) && !strings.Contains(line, `"${base}..HEAD"`) {
				t.Errorf("job %s reads a commit other than the one of the run: %s", job, strings.TrimSpace(line))
			}
		}
	}
}

// A job has one checkout and pushes the branch of the run from it. A run
// with a run workspace would work in another folder, so the job asks for
// none: it runs one run in its checkout (BR-0224).
func TestTheJobThatProducesAsksForNoRunWorkspace(t *testing.T) {
	entries, err := os.ReadDir("ci")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join("ci", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range []string{"--run-workspace", "--runs-folder", "max_runs"} {
			if strings.Contains(string(raw), word) {
				t.Errorf("%s names %s: a job runs one run in its checkout", entry.Name(), word)
			}
		}
	}
	produce, err := os.ReadFile(filepath.Join("ci", "factory-produce.gitlab-ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(produce), "factory produce ") {
		t.Error("the job factory-produce does not call `factory produce`")
	}
}
