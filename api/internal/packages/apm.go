// Package packages changes the packages of the workspace for a person: it
// starts the package manager `apm` to list, add and browse marketplaces and
// to install and remove a package (ADR-0042), has the engine pack a skill
// (ADR-0043), opens the workspace again after each change and gives every
// error (BR-0707), and has the engine commit what the change wrote
// (ADR-0050). The engine starts no package manager.
package packages

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Tool starts the package manager in a folder and gives what it printed,
// its output and its errors as one text. A failure of the package manager
// is an error.
type Tool func(ctx context.Context, dir string, args ...string) (string, error)

// Apm starts the program `apm`. It asks for a wide terminal without
// colours, so that no cell of a table is cut and a table is plain text.
func Apm(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "apm", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "COLUMNS=4000", "NO_COLOR=1", "TERM=dumb")
	out, err := cmd.CombinedOutput()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("the program apm was not found on the machine of the web API: install the package manager, or change the packages at a terminal")
	}
	return string(out), err
}

// table is the rows of a table that apm printed, each a cell by the title
// of its column.
type table []map[string]string

// readTable reads the one table of what apm printed. apm draws a table with
// lines: the titles between heavy bars, each row between light bars. Text
// around the table is skipped. Without a table it gives nil.
func readTable(output string) table {
	var titles []string
	var rows table
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "┃"):
			titles = cells(line, "┃")
		case titles != nil && (strings.HasPrefix(line, "│") || strings.HasPrefix(line, "|")):
			values := cells(line, string([]rune(line)[0]))
			if len(values) != len(titles) {
				continue
			}
			// A cell that did not fit goes on in a row without a first cell.
			if values[0] == "" && len(rows) > 0 {
				last := rows[len(rows)-1]
				for i, title := range titles {
					last[title] = strings.TrimSpace(last[title] + " " + values[i])
				}
				continue
			}
			row := map[string]string{}
			for i, title := range titles {
				row[title] = values[i]
			}
			rows = append(rows, row)
		}
	}
	return rows
}

func cells(line, bar string) []string {
	parts := strings.Split(strings.Trim(line, bar), bar)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// column gives one column of a table. It is an error when a table has rows
// and no column of that title: apm changed what it prints.
func (t table) column(command, title string) ([]string, error) {
	out := make([]string, len(t))
	for i, row := range t {
		value, ok := row[title]
		if !ok {
			return nil, &ToolError{Message: fmt.Sprintf("The web API cannot read what `%s` printed: its table has no column %q. This version of apm prints another table than the web API knows.", command, title)}
		}
		out[i] = value
	}
	return out, nil
}

// said gives what a person needs of the output of a failed call: the lines
// that apm marks as errors, or everything when it marks none.
func said(output string) string {
	var marked []string
	for _, line := range strings.Split(output, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "[x]"); ok {
			marked = append(marked, strings.TrimSpace(rest))
		}
	}
	if len(marked) > 0 {
		return strings.Join(marked, " ")
	}
	return strings.Join(strings.Fields(output), " ")
}

// warnings gives the lines that apm marks as warnings after a change. The
// note that a new version of apm is out is none.
func warnings(output string) []string {
	out := []string{}
	for _, line := range strings.Split(output, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "[!]")
		if !ok || strings.Contains(rest, "new version of APM") {
			continue
		}
		out = append(out, strings.TrimSpace(rest))
	}
	return out
}
