package taskfile

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// form uses every part of YAML that the reader takes.
const form = `# The tasks of PLAN-002.
apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T1            # the first task
    title: "Add a task: the list"
    covers: [UC-001]
    files: [app/list.go, 'app/list_test.go']
    needs: []
  - id: T2
    title: Don't lose a task
    covers:
      - UC-002
    files:
    - app/list.go
    needs: [T1]
`

func TestTheFormOfTheInstructionIsRead(t *testing.T) {
	f, err := Parse([]byte(form))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if f.APIVersion != "fgc/v1alpha1" || f.Kind != "Tasks" || len(f.Tasks) != 2 {
		t.Fatalf("file = %+v", f)
	}
	t1, t2 := f.Tasks[0], f.Tasks[1]
	if t1.ID != "T1" || t1.Title != "Add a task: the list" || t1.Line != 5 || !slices.Equal(t1.Covers, []string{"UC-001"}) ||
		!slices.Equal(t1.Files, []string{"app/list.go", "app/list_test.go"}) || len(t1.Needs) != 0 {
		t.Errorf("T1 = %+v", t1)
	}
	if t2.ID != "T2" || t2.Title != "Don't lose a task" || t2.Line != 10 || !slices.Equal(t2.Covers, []string{"UC-002"}) ||
		!slices.Equal(t2.Files, []string{"app/list.go"}) || !slices.Equal(t2.Needs, []string{"T1"}) {
		t.Errorf("T2 = %+v", t2)
	}
}

func TestAFormTheReaderDoesNotTakeIsAnErrorAtItsLine(t *testing.T) {
	head := "apiVersion: fgc/v1alpha1\nkind: Tasks\ntasks:\n  - id: T1\n"
	cases := map[string]struct {
		src  string
		line int
	}{
		"a tab":                   {head + "\ttitle: Add\n", 5},
		"a colon in a plain text": {head + "    title: Add: a task\n", 5},
		"a number":                {head + "    title: 2024\n", 5},
		"a boolean":               {head + "    title: true\n", 5},
		"an unknown key":          {head + "    title: Add\n    owner: ana\n", 6},
		"an unknown top key":      {"name: x\n" + head, 1},
		"a list without brackets": {head + "    title: Add\n    covers: UC-001\n", 6},
		"a quote that is open":    {head + "    title: \"Add\n", 5},
		"a key given twice":       {head + "    title: Add\n    title: Again\n", 6},
		"a value on more lines":   {head + "    title: Add\n      a task\n", 6},
		// YAML reads these otherwise, or not at all.
		"a list key without a value":     {head + "    title: Add\n    covers:\n", 6},
		"list entries at two indents":    {head + "    title: Add\n    covers:\n      - UC-001\n        - UC-002\n", 8},
		"a bracket inside a list":        {head + "    title: Add\n    files: [a]b]\n", 6},
		"a brace inside a list":          {head + "    title: Add\n    files: [a{b]\n", 6},
		"a quote that hides a comment":   {head + "    title: x - 'y #z\n", 5},
		"a hex escape":                   {head + "    title: \"\\xff\"\n", 5},
		"an octal escape":                {head + "    title: \"\\101\"\n", 5},
		"a control character":            {head + "    title: A\x01dd\n", 5},
		"bytes that are not UTF-8":       {head + "    title: A\xffdd\n", 5},
		"a line break of Unicode":        {head + "    title: Add\u2028x\n", 5},
		"a carriage return inside lines": {head + "    title: Add\rx\n", 5},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(tc.src))

			var e *Error
			if !errors.As(err, &e) || e.Line != tc.line {
				t.Errorf("err = %v, want an error at line %d", err, tc.line)
			}
		})
	}
}

func TestACommentAfterATabIsCutOffAsYAMLDoes(t *testing.T) {
	f, err := Parse([]byte("apiVersion: fgc/v1alpha1\nkind: Tasks\ntasks:\n  - id: T1\n    title: Add\t# a note\n"))

	if err != nil || len(f.Tasks) != 1 || f.Tasks[0].Title != "Add" {
		t.Errorf("file = %+v, err = %v, want the title Add", f, err)
	}
}

func TestOnlySpacesAndTabsAreTrimmedAsYAMLDoes(t *testing.T) {
	f, err := Parse([]byte("apiVersion: fgc/v1alpha1\nkind: Tasks\ntasks:\n  - id: T1\n    title:  Add\n    files: [ 'a', b]\n"))

	if err != nil || len(f.Tasks) != 1 || f.Tasks[0].Title != " Add" || !slices.Equal(f.Tasks[0].Files, []string{" 'a'", "b"}) {
		t.Errorf("file = %+v, err = %v, want the no-break spaces kept", f, err)
	}
}

const valid = `apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T1
    title: Add a task
    needs: []
  - id: T2
    title: Mark a task as done
    needs: [T1]
`

func rules(problems []Problem) []string {
	var out []string
	for _, p := range problems {
		out = append(out, p.Rule)
	}
	return out
}

func TestAValidFileBreaksNoRule(t *testing.T) {
	f, err := Parse([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}

	if problems := Check(f); len(problems) != 0 {
		t.Errorf("problems = %+v, want none", problems)
	}
}

func TestCheckFindsTheRulesThatTheEngineChecks(t *testing.T) {
	cases := map[string]struct{ src, rule string }{
		"another apiVersion":           {strings.Replace(valid, "fgc/v1alpha1", "fgc/v2", 1), "api-version"},
		"another kind":                 {strings.Replace(valid, "kind: Tasks", "kind: Plan", 1), "kind"},
		"no tasks":                     {"apiVersion: fgc/v1alpha1\nkind: Tasks\ntasks: []\n", "no-tasks"},
		"a bad id":                     {strings.Replace(valid, "id: T2", "id: T_2", 1), "task-id"},
		"an id used twice":             {strings.Replace(valid, "id: T2", "id: T1", 1), "duplicate-id"},
		"ids that differ only in case": {strings.Replace(strings.Replace(valid, "id: T2", "id: t1", 1), "needs: [T1]", "needs: []", 1), "duplicate-id"},
		"no title":                     {strings.Replace(valid, "    title: Add a task\n", "", 1), "no-title"},
		"an empty value":               {strings.Replace(valid, "needs: []", "needs: [\"\"]", 1), "empty-value"},
		"an unknown need":              {strings.Replace(valid, "needs: [T1]", "needs: [T9]", 1), "unknown-need"},
		"a cycle":                      {strings.Replace(valid, "needs: []", "needs: [T2]", 1), "cycle"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f, err := Parse([]byte(tc.src))
			if err != nil {
				t.Fatal(err)
			}

			if got := rules(Check(f)); !slices.Contains(got, tc.rule) {
				t.Errorf("rules = %v, want %s", got, tc.rule)
			}
		})
	}
}
