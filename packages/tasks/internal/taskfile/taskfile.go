// Package taskfile reads a task file with the standard library only, and
// checks the rules that the engine checks when it loads one. It reads the
// part of YAML that the instruction task-split shows: keys and values on
// one line, lists in brackets or as lines that start with "- ", values in
// double or single quotes, and comments. Anything else is an error with
// its line, so that the agent writes the file in the form the instruction
// shows.
package taskfile

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// File is a parsed task file.
type File struct {
	APIVersion string
	Kind       string
	Tasks      []Task
}

// Task is one task. Line is the line where it starts.
type Task struct {
	ID     string
	Title  string
	Covers []string
	Files  []string
	Needs  []string
	Line   int
}

// Error says what is wrong at a line of a task file.
type Error struct {
	Line    int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Message) }

// Problem is one rule of the engine that a task file breaks.
type Problem struct {
	Line    int
	Rule    string
	Message string
}

// blank holds the characters that YAML trims around a value.
const blank = " \t"

// line is one line that holds something: its number, its indent, and its
// text without the indent and without a comment.
type line struct {
	n      int
	indent int
	text   string
}

// Parse reads src.
func Parse(src []byte) (File, error) {
	ls, err := significant(src)
	if err != nil {
		return File{}, err
	}
	var f File
	seen := map[string]bool{}
	for i := 0; i < len(ls); {
		l := ls[i]
		if l.indent != 0 {
			return File{}, &Error{l.n, "expected a key at the start of the line: apiVersion, kind or tasks"}
		}
		key, value, ok := keyValue(l.text)
		if !ok {
			return File{}, &Error{l.n, "expected `key: value`"}
		}
		if seen[key] {
			return File{}, &Error{l.n, key + " is given twice"}
		}
		seen[key] = true
		i++
		switch key {
		case "apiVersion", "kind":
			s, err := scalar(value, l.n)
			if err != nil {
				return File{}, err
			}
			if key == "kind" {
				f.Kind = s
			} else {
				f.APIVersion = s
			}
		case "tasks":
			if value == "[]" {
				continue
			}
			if value != "" {
				return File{}, &Error{l.n, "tasks takes the list of tasks on the lines below it"}
			}
			tasks, next, err := parseTasks(ls, i)
			if err != nil {
				return File{}, err
			}
			f.Tasks, i = tasks, next
		default:
			return File{}, &Error{l.n, fmt.Sprintf("unknown key %q: a task file has apiVersion, kind and tasks", key)}
		}
	}
	return f, nil
}

// significant splits src into the lines that hold something.
func significant(src []byte) ([]line, error) {
	var out []line
	for i, raw := range strings.Split(string(src), "\n") {
		raw = strings.TrimRight(raw, "\r")
		if !plain(raw) {
			return nil, &Error{i + 1, "this line holds a character that YAML does not take, or reads as a line break: write it with letters, digits, spaces and punctuation"}
		}
		text := strings.TrimLeft(raw, " ")
		if strings.HasPrefix(text, "\t") {
			return nil, &Error{i + 1, "a tab indents this line: indent with spaces"}
		}
		indent := len(raw) - len(text)
		text = strings.TrimRight(stripComment(text), " \t")
		if text == "" || (len(out) == 0 && text == "---") {
			continue
		}
		out = append(out, line{n: i + 1, indent: indent, text: text})
	}
	return out, nil
}

// plain reports whether a line holds only characters that YAML reads as
// text: valid UTF-8, no control character but the tab, and none of the
// characters that YAML reads as a line break or a byte order mark.
func plain(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		switch {
		case r == '\t':
		case r < 0x20, r >= 0x7f && r < 0xa0, r == 0x2028, r == 0x2029, r == 0xfeff, r == 0xfffe, r == 0xffff:
			return false
		}
	}
	return true
}

// stripComment cuts a comment off text: a # at the start or after a space
// or a tab, outside quotes.
func stripComment(s string) string {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '"' && c == '\\':
			i++
		case quote == '\'' && c == '\'' && i+1 < len(s) && s[i+1] == '\'':
			i++
		case quote != 0 && c == quote:
			quote = 0
		case quote == 0 && (c == '"' || c == '\'') && opens(s[:i]):
			quote = c
		case quote == 0 && c == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return s[:i]
		}
	}
	return s
}

// opens reports whether a quote after before starts a quoted value.
func opens(before string) bool {
	trimmed := strings.TrimRight(before, " ")
	return before == "" || strings.HasSuffix(before, ": ") || strings.HasSuffix(before, "- ") ||
		strings.HasSuffix(trimmed, "[") || strings.HasSuffix(trimmed, ",")
}

// isItem reports whether text starts an entry of a list.
func isItem(text string) bool { return text == "-" || strings.HasPrefix(text, "- ") }

// parseTasks reads the list of tasks that starts at ls[i]. It returns the
// tasks and the index of the first line after them.
func parseTasks(ls []line, i int) ([]Task, int, error) {
	if i >= len(ls) || !isItem(ls[i].text) {
		return nil, i, nil
	}
	indent := ls[i].indent
	var tasks []Task
	for i < len(ls) && ls[i].indent == indent && isItem(ls[i].text) {
		start := ls[i]
		rest := strings.TrimLeft(strings.TrimPrefix(start.text, "-"), " ")
		if rest == "" {
			return nil, i, &Error{start.n, "a task starts with `- id: <id>` on one line"}
		}
		body := []line{{n: start.n, indent: indent + len(start.text) - len(rest), text: rest}}
		i++
		for i < len(ls) && ls[i].indent > indent {
			body = append(body, ls[i])
			i++
		}
		t, err := parseTask(body)
		if err != nil {
			return nil, i, err
		}
		tasks = append(tasks, t)
	}
	if i < len(ls) && ls[i].indent != 0 {
		return nil, i, &Error{ls[i].n, "expected the next task, `- id: <id>`, or a key at the start of the line"}
	}
	return tasks, i, nil
}

// parseTask reads the keys of one task. body[0] is the line of its first
// key, with the indent of the keys.
func parseTask(body []line) (Task, error) {
	t := Task{Line: body[0].n}
	col := body[0].indent
	seen := map[string]bool{}
	for j := 0; j < len(body); {
		l := body[j]
		if l.indent != col || isItem(l.text) {
			return Task{}, &Error{l.n, fmt.Sprintf("expected a key of the task in column %d: id, title, covers, files or needs", col+1)}
		}
		key, value, ok := keyValue(l.text)
		if !ok {
			return Task{}, &Error{l.n, "expected `key: value`"}
		}
		if seen[key] {
			return Task{}, &Error{l.n, key + " is given twice in this task"}
		}
		seen[key] = true
		j++
		switch key {
		case "id", "title":
			s, err := scalar(value, l.n)
			if err != nil {
				return Task{}, err
			}
			if key == "id" {
				t.ID = s
			} else {
				t.Title = s
			}
		case "covers", "files", "needs":
			list := []string{}
			if value != "" {
				var err error
				if list, err = flowList(value, l.n); err != nil {
					return Task{}, err
				}
			} else {
				if j == len(body) || body[j].indent < col || !isItem(body[j].text) {
					return Task{}, &Error{l.n, key + " has no value: write [] for an empty list, or put the entries on the lines below it, each after `- `"}
				}
				// YAML reads an entry that is indented more as a part of
				// the entry above it, so all entries share the indent of
				// the first.
				at := body[j].indent
				for j < len(body) && body[j].indent == at && isItem(body[j].text) {
					s, err := scalar(strings.TrimLeft(strings.TrimPrefix(body[j].text, "-"), " "), body[j].n)
					if err != nil {
						return Task{}, err
					}
					list = append(list, s)
					j++
				}
			}
			switch key {
			case "covers":
				t.Covers = list
			case "files":
				t.Files = list
			default:
				t.Needs = list
			}
		default:
			return Task{}, &Error{l.n, fmt.Sprintf("unknown key %q: a task has id, title, covers, files and needs", key)}
		}
	}
	return t, nil
}

// keyValue splits `key: value` and `key:`. A key is one word.
func keyValue(text string) (key, value string, ok bool) {
	key, value, found := strings.Cut(text, ":")
	if !found || key == "" || strings.ContainsAny(key, " \"'") || (value != "" && value[0] != ' ') {
		return "", "", false
	}
	return key, strings.Trim(value, blank), true
}

// flowList reads a list in brackets: [a, b, "c"].
func flowList(v string, n int) ([]string, error) {
	if !strings.HasPrefix(v, "[") || !strings.HasSuffix(v, "]") {
		return nil, &Error{n, "write the list in brackets, as [a, b], or as lines that start with `- ` below the key"}
	}
	inner := strings.Trim(v[1:len(v)-1], blank)
	out := []string{}
	if inner == "" {
		return out, nil
	}
	for _, part := range splitFlow(inner) {
		part = strings.Trim(part, blank)
		if part != "" && part[0] != '"' && part[0] != '\'' && strings.ContainsAny(part, "[]{}") {
			return nil, &Error{n, part + ": put this value in double quotes"}
		}
		s, err := scalar(part, n)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// splitFlow splits the inside of a list in brackets at the commas outside
// quotes.
func splitFlow(s string) []string {
	var parts []string
	quote := byte(0)
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '"' && c == '\\':
			i++
		case quote == '\'' && c == '\'' && i+1 < len(s) && s[i+1] == '\'':
			i++
		case quote != 0 && c == quote:
			quote = 0
		case quote == 0 && (c == '"' || c == '\'') && strings.Trim(s[start:i], blank) == "":
			quote = c
		case quote == 0 && c == ',':
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

// scalar reads one value: plain, in double quotes or in single quotes.
func scalar(v string, n int) (string, error) {
	switch {
	case v == "":
		return "", &Error{n, "a value is missing"}
	case v[0] == '"':
		s, err := strconv.Unquote(v)
		if err != nil || !sameEscapes(v) {
			return "", &Error{n, "this value in double quotes does not end with a quote, or has an escape that is not known: " + v}
		}
		return s, nil
	case v[0] == '\'':
		inner := strings.TrimSuffix(v[1:], "'")
		if len(v) < 2 || !strings.HasSuffix(v, "'") || strings.Contains(strings.ReplaceAll(inner, "''", ""), "'") {
			return "", &Error{n, "this value in single quotes does not end with a quote: " + v}
		}
		return strings.ReplaceAll(inner, "''", "'"), nil
	case strings.ContainsRune("[]{}&*!|>%@`,#?:", rune(v[0])) || isItem(v):
		return "", &Error{n, v + ": put this value in double quotes"}
	case strings.Contains(v, " #") || strings.Contains(v, "\t#"):
		// A quote inside the text kept a comment from being cut off.
		return "", &Error{n, v + ": put this value in double quotes"}
	case strings.Contains(v, ": ") || strings.HasSuffix(v, ":"):
		return "", &Error{n, v + ": a value with a colon and a space needs double quotes"}
	case looksTyped(v):
		return "", &Error{n, v + ": YAML could read this as a number, a boolean or null; put it in double quotes"}
	}
	return v, nil
}

// sameEscapes reports whether every escape of a value in double quotes
// means the same in YAML as in Go. A \x escape and an octal one do not.
func sameEscapes(v string) bool {
	for i := 0; i+1 < len(v); i++ {
		if v[i] == '\\' {
			i++
			if v[i] == 'x' || (v[i] >= '0' && v[i] <= '7') {
				return false
			}
		}
	}
	return true
}

// looksTyped reports whether YAML could read a plain value as something
// else than text.
func looksTyped(v string) bool {
	switch strings.ToLower(v) {
	case "true", "false", "null", "~", ".inf", "-.inf", "+.inf", ".nan":
		return true
	}
	rest := strings.TrimLeft(v, "+-.")
	return rest != "" && rest[0] >= '0' && rest[0] <= '9'
}

var idPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)

// Check applies the rules that the engine checks when it loads the file:
// the apiVersion and the kind, at least one task, ids that start with a
// letter and are unique, also when case is ignored, a title for every task,
// no empty value in a list, needs that name tasks of the file, and needs
// without a cycle.
func Check(f File) []Problem {
	var ps []Problem
	if f.APIVersion != "fgc/v1alpha1" {
		ps = append(ps, Problem{1, "api-version", "apiVersion must be fgc/v1alpha1."})
	}
	if f.Kind != "Tasks" {
		ps = append(ps, Problem{1, "kind", "kind must be Tasks."})
	}
	if len(f.Tasks) == 0 {
		return append(ps, Problem{1, "no-tasks", "The file has no task. List the tasks of the plan under tasks."})
	}

	broken := false
	ids := map[string]bool{}
	// Ids that differ only in case are the same id: a task's id names a git
	// ref and a directory, and some file systems do not tell them apart.
	folded := map[string]string{}
	for _, t := range f.Tasks {
		other, clash := folded[strings.ToLower(t.ID)]
		switch {
		case !idPattern.MatchString(t.ID):
			ps = append(ps, Problem{t.Line, "task-id", fmt.Sprintf("The task id %q must start with a letter and hold letters, digits and hyphens only, such as T1.", t.ID)})
			broken = true
		case ids[t.ID]:
			ps = append(ps, Problem{t.Line, "duplicate-id", fmt.Sprintf("The task id %s is used more than once. Give every task its own id.", t.ID)})
			broken = true
		case clash:
			ps = append(ps, Problem{t.Line, "duplicate-id", fmt.Sprintf("The task id %s is used more than once, as %s. Ids that differ only in case are the same id. Give every task its own id.", t.ID, other)})
			broken = true
		}
		ids[t.ID] = true
		if !clash {
			folded[strings.ToLower(t.ID)] = t.ID
		}
		if strings.TrimSpace(t.Title) == "" {
			ps = append(ps, Problem{t.Line, "no-title", fmt.Sprintf("Task %s has no title. Say in a few words what it adds.", t.ID)})
		}
		if slices.Contains(t.Covers, "") || slices.Contains(t.Files, "") || slices.Contains(t.Needs, "") {
			ps = append(ps, Problem{t.Line, "empty-value", fmt.Sprintf("A list of task %s has an empty value.", t.ID)})
		}
	}
	for _, t := range f.Tasks {
		for _, need := range t.Needs {
			if need != "" && !ids[need] {
				ps = append(ps, Problem{t.Line, "unknown-need", fmt.Sprintf("Task %s needs %s, which is not a task of this file.", t.ID, need)})
				broken = true
			}
		}
	}
	if !broken {
		if left := waiting(f.Tasks); len(left) > 0 {
			var names []string
			for _, t := range left {
				names = append(names, t.ID)
			}
			ps = append(ps, Problem{left[0].Line, "cycle", fmt.Sprintf("The needs of these tasks form a cycle, or wait on one: %s. A task can only need tasks that can pass before it.", strings.Join(names, ", "))})
		}
	}
	return ps
}

// waiting returns the tasks that can never start, because their needs form
// a cycle or wait on one, in the order of the file.
func waiting(tasks []Task) []Task {
	done := map[string]bool{}
	for progress := true; progress; {
		progress = false
		for _, t := range tasks {
			if done[t.ID] || slices.ContainsFunc(t.Needs, func(need string) bool { return !done[need] }) {
				continue
			}
			done[t.ID], progress = true, true
		}
	}
	var left []Task
	for _, t := range tasks {
		if !done[t.ID] {
			left = append(left, t)
		}
	}
	return left
}
