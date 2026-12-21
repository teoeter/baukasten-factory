package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// PromptsFile is the file in the directory of an attempt that holds the
// prompts that a person gave its agent session, one request in a line
// (ADR-0045).
const PromptsFile = "prompts.jsonl"

// The kinds of a line of a console that is no tool call.
const (
	// LinePrompt is a prompt of a person, and LineAnswer what the agent
	// said first after one.
	LinePrompt = "prompt"
	LineAnswer = "answer"
)

// PromptRequest is one prompt of a person for a session that is at work.
type PromptRequest struct {
	// By is the name of the person who wrote the prompt.
	By   string    `json:"by,omitempty"`
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

// RequestPrompt adds a prompt to the requests of the attempt in dir. The
// program that runs the session reads it, whatever program that is. dir is
// relative to the directory of the run.
func (r *Run) RequestPrompt(dir string, req PromptRequest) error {
	rel := filepath.Join(dir, PromptsFile)
	if !filepath.IsLocal(rel) {
		return fmt.Errorf("%q is not a path inside the run", rel)
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return err
	}
	path := filepath.Join(r.dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// One write adds the whole line, so a reader never sees two requests
	// mixed.
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(append(raw, '\n'))
	return errors.Join(err, file.Close())
}

// PromptRequests reads the prompts that were asked of the attempt in dir,
// the oldest first. A last line that is not whole yet is left out.
func (r *Run) PromptRequests(dir string) ([]PromptRequest, error) {
	raw, err := r.ReadFile(filepath.Join(dir, PromptsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []PromptRequest
	for _, row := range bytes.Split(raw, []byte("\n")) {
		if len(bytes.TrimSpace(row)) == 0 {
			continue
		}
		var req PromptRequest
		if json.Unmarshal(row, &req) != nil {
			break
		}
		out = append(out, req)
	}
	return out, nil
}
