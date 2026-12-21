package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ConsoleFile is the file in the directory of an attempt that holds the
// console of its agent session (ADR-0038).
const ConsoleFile = "console.jsonl"

// ConsoleLine is one line of the console of an agent session: a tool call
// with what came back, a prompt of a person, or what the agent said first
// after a prompt (ADR-0045).
type ConsoleLine struct {
	// N counts the lines of a console from 1.
	N  int       `json:"n"`
	At time.Time `json:"at"`
	// Kind is empty for a tool call. LinePrompt and LineAnswer are the
	// other kinds.
	Kind string `json:"kind,omitempty"`
	// By is the name of the person who wrote a prompt.
	By string `json:"by,omitempty"`
	// Tool is the tool the agent called, and Detail a short form of what it
	// asked the tool to do: a path, a command or a pattern. For a prompt and
	// an answer, Detail is the text in one line, cut at a fixed length.
	Tool   string `json:"tool"`
	Detail string `json:"detail,omitempty"`
	// Output is what the tool gave back. For a prompt and an answer it is
	// the whole text, when Detail does not hold all of it. Cut says that it
	// was longer.
	Output string `json:"output,omitempty"`
	Cut    bool   `json:"cut,omitempty"`
	// Failed says the tool gave an error, or that the session ended before
	// it took the prompt. Refused says the permission rules of the step
	// refused the call.
	Failed     bool  `json:"failed,omitempty"`
	Refused    bool  `json:"refused,omitempty"`
	DurationMS int64 `json:"duration_ms,omitempty"`
}

// WriteConsole replaces the console of the attempt in dir with lines. No
// lines leave an empty console, which says that the session made no tool
// call. dir is relative to the directory of the run.
func (r *Run) WriteConsole(dir string, lines []ConsoleLine) error {
	var b strings.Builder
	for _, line := range lines {
		raw, err := json.Marshal(line)
		if err != nil {
			return err
		}
		b.Write(raw)
		b.WriteByte('\n')
	}
	return r.WriteFile(filepath.Join(dir, ConsoleFile), b.String())
}

// AppendConsole adds one line to the console of the attempt in dir.
func (r *Run) AppendConsole(dir string, line ConsoleLine) error {
	rel := filepath.Join(dir, ConsoleFile)
	if !filepath.IsLocal(rel) {
		return fmt.Errorf("%q is not a path inside the run", rel)
	}
	raw, err := json.Marshal(line)
	if err != nil {
		return err
	}
	path := filepath.Join(r.dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(append(raw, '\n'))
	return errors.Join(err, file.Close())
}

// Console reads the console of the attempt in dir. kept is false when the
// record has none: the session ran before the factory kept it, or no session
// ran. A last line that is not whole yet, because the runner writes it now,
// is left out.
func (r *Run) Console(dir string) (lines []ConsoleLine, kept bool, err error) {
	raw, err := r.ReadFile(filepath.Join(dir, ConsoleFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	lines = []ConsoleLine{}
	for _, row := range bytes.Split(raw, []byte("\n")) {
		if len(bytes.TrimSpace(row)) == 0 {
			continue
		}
		var line ConsoleLine
		if json.Unmarshal(row, &line) != nil {
			break
		}
		lines = append(lines, line)
	}
	return lines, true, nil
}
