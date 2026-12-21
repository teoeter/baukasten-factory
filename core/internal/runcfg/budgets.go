package runcfg

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// blank is the runner settings of a workspace that has none.
const blank = "apiVersion: factory-runner/v1alpha1\nkind: Runner\n"

// SetBudgets gives the text of runner settings with the three cost limits
// set: of one run, what each task adds, and of one agent session of a step
// that sets no limit of its own. Zero takes a limit away. Every other line
// stays as it is, with its comments: only the lines of the three keys
// change. Without a source it writes new settings.
//
// It does not check the settings: Parse does.
func SetBudgets(src []byte, run, perTask, session float64) ([]byte, error) {
	if len(bytes.TrimSpace(src)) == 0 {
		src = []byte(blank)
	}
	out := src
	var err error
	for _, set := range []struct {
		path  []string
		value float64
	}{
		{[]string{"budget_usd"}, run},
		{[]string{"budget_usd_per_task"}, perTask},
		{[]string{"defaults", "budget_usd"}, session},
	} {
		if out, err = setKey(out, set.path, set.value); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// setKey sets one number in the text of a YAML mapping, at a key of the
// document or of a mapping one level below it.
func setKey(src []byte, path []string, value float64) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("the runner settings are not a mapping")
	}
	root := doc.Content[0]
	if root.Style&yaml.FlowStyle != 0 {
		return nil, errors.New("the runner settings are written in one line: set the limit there by hand")
	}
	lines := strings.SplitAfter(string(src), "\n")
	name := strings.Join(path, ".")
	number := strconv.FormatFloat(value, 'f', -1, 64)

	parent, indent := root, ""
	// after is the line that a new key goes below, counted from 1.
	after := lastOf(root, "kind", "apiVersion")
	if len(path) == 2 {
		key, section := find(root, path[0])
		switch {
		case section == nil && value == 0:
			return src, nil
		case section == nil:
			return append(endLine(src), fmt.Sprintf("%s:\n  %s: %s\n", path[0], path[1], number)...), nil
		case section.Kind != yaml.MappingNode || section.Style&yaml.FlowStyle != 0 || len(section.Content) == 0:
			if _, at := find(section, path[1]); at == nil && value == 0 {
				return src, nil
			}
			return nil, fmt.Errorf("%s is written in one line: set %s there by hand", path[0], path[1])
		}
		parent, after = section, key.Line
		indent = strings.Repeat(" ", section.Content[0].Column-1)
	} else if path[0] == "budget_usd_per_task" {
		if key, _ := find(root, "budget_usd"); key != nil {
			after = key.Line
		}
	}

	key, at := find(parent, path[len(path)-1])
	switch {
	case at == nil && value == 0:
		return src, nil
	case at == nil:
		line := indent + path[len(path)-1] + ": " + number + "\n"
		return []byte(strings.Join(lines[:after], "") + ending(lines, after) + line + strings.Join(lines[after:], "")), nil
	case at.Kind != yaml.ScalarNode || at.Style != 0 || at.Line != key.Line:
		return nil, fmt.Errorf("%s is not written as a plain number: set it by hand", name)
	case value == 0:
		// The comment above the key says what the key is for: it goes too.
		first := key.Line - 1
		if key.HeadComment != "" {
			first -= strings.Count(key.HeadComment, "\n") + 1
		}
		return []byte(strings.Join(lines[:first], "") + strings.Join(lines[key.Line:], "")), nil
	}
	line := lines[at.Line-1]
	start := at.Column - 1
	if start+len(at.Value) > len(line) || line[start:start+len(at.Value)] != at.Value {
		return nil, fmt.Errorf("%s is not written as a plain number: set it by hand", name)
	}
	lines[at.Line-1] = line[:start] + number + line[start+len(at.Value):]
	return []byte(strings.Join(lines, "")), nil
}

// find gives the node of a key of a mapping and the node of its value.
func find(mapping *yaml.Node, key string) (k, v *yaml.Node) {
	if mapping.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i], mapping.Content[i+1]
		}
	}
	return nil, nil
}

// lastOf is the line of the first of the keys that the mapping has, and 0
// when it has none: a new key then goes to the top.
func lastOf(mapping *yaml.Node, keys ...string) int {
	for _, key := range keys {
		if k, _ := find(mapping, key); k != nil {
			return k.Line
		}
	}
	return 0
}

// ending is a line break when the line before a new line has none.
func ending(lines []string, after int) string {
	if after > 0 && after <= len(lines) && !strings.HasSuffix(lines[after-1], "\n") {
		return "\n"
	}
	return ""
}

// endLine gives src with a line break at its end.
func endLine(src []byte) []byte {
	if len(src) > 0 && src[len(src)-1] != '\n' {
		return append(src[:len(src):len(src)], '\n')
	}
	return src[:len(src):len(src)]
}
