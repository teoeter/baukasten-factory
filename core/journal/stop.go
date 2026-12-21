package journal

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// StopFile is the file in the directory of a run that asks the run to stop
// (ADR-0039).
const StopFile = "stop.json"

// StopRequest asks a run that is at work to stop.
type StopRequest struct {
	// By is the name of the person who asked.
	By string    `json:"by,omitempty"`
	At time.Time `json:"at"`
	// Now asks to end the session or the gate that runs at once. Without it
	// the run stops when its current step has passed its gate (BR-0212).
	Now bool `json:"now,omitempty"`
}

// RequestStop writes the request to stop the run. A request that is there is
// replaced. It replaces the file in one step, so the runner never reads half
// a request.
func (r *Run) RequestStop(req StopRequest) error {
	raw, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(r.dir, StopFile+".tmp")
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(r.dir, StopFile))
}

// StopRequested reads the request to stop the run. It is nil when nobody
// asked.
func (r *Run) StopRequested() (*StopRequest, error) {
	raw, err := os.ReadFile(filepath.Join(r.dir, StopFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var req StopRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, err
	}
	return &req, nil
}

// ClearStop removes the request to stop the run, when there is one.
func (r *Run) ClearStop() error {
	err := os.Remove(filepath.Join(r.dir, StopFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
