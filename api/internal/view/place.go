package view

import (
	"crypto/sha1"
	"encoding/hex"
	"path/filepath"

	"github.com/teoeter/baukasten-factory/core/ops"
)

// Place is one workspace that the web API serves, as the choice of a
// workspace shows it (UC-0707).
type Place struct {
	// ID names the workspace in a path: the name of its folder and a short
	// hash of its path, so that two folders of one name differ.
	ID   string `json:"id"`
	Name string `json:"name"`
	// Path is the folder of the workspace.
	Path string `json:"path"`
	// Named says the operator named the workspace when starting the web
	// API. The server sets it.
	Named bool `json:"named"`
	// Current says this is the workspace that the path of the request
	// means.
	Current bool `json:"current"`
	// AtWork is how many runs are at work in the workspace and its run
	// workspaces, and Waiting how many wait for a person there.
	AtWork  int `json:"at_work"`
	Waiting int `json:"waiting"`
	// MaxRuns is the limit of the runs at once.
	MaxRuns int `json:"max_runs"`
}

// ID gives the id of the workspace.
func (w Workspace) ID() string {
	sum := sha1.Sum([]byte(w.Dir))
	return filepath.Base(w.Dir) + "-" + hex.EncodeToString(sum[:4])
}

// Place counts what the choice of a workspace shows. A workspace whose
// records or settings cannot be read still shows, with what could be read.
func (w Workspace) Place() Place {
	out := Place{ID: w.ID(), Name: filepath.Base(w.Dir), Path: w.Dir, MaxRuns: 1}
	if runs, _, err := ops.Runs(w.Dir); err == nil {
		for _, run := range runs {
			if run.AtWork {
				out.AtWork++
			}
		}
	}
	if waits, err := ops.Waits(w.Dir); err == nil {
		out.Waiting = len(waits)
	}
	if sess, err := ops.Open(w.Dir, ""); err == nil {
		if cfg, err := sess.Config(""); err == nil {
			out.MaxRuns = cfg.MaxRuns
		}
	}
	return out
}
