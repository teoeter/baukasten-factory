package server

import (
	"net/http"

	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

// The routes of the costs: what the runs spent, and the three cost limits
// of the runner settings (UC-0504, UC-0308).
func init() {
	routes = append(routes,
		route{"GET", "/costs", (*Server).costs},
		route{"GET", "/limits", (*Server).limits},
		route{"PUT", "/limits", (*Server).setLimits},
	)
}

func (s *Server) costs(w http.ResponseWriter, _ *http.Request) {
	costs, err := s.Workspace.Costs()
	if err != nil {
		broken(w, err)
		return
	}
	reply(w, http.StatusOK, costs)
}

func (s *Server) limits(w http.ResponseWriter, _ *http.Request) {
	limits, err := s.Workspace.Limits()
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, KindNotValid, "The factory or the runner settings of the workspace are not valid: "+err.Error())
		return
	}
	reply(w, http.StatusOK, limits)
}

// SavedLimits is the answer to a request that saved the limits: the limits
// as they are now, and the commit that holds the runner settings. Commit is
// empty when none was made: outside a repository, for a file that version
// control ignores, and when the limits did not change.
type SavedLimits struct {
	view.Limits
	Commit string `json:"commit"`
}

func (s *Server) setLimits(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		RunUSD     float64 `json:"run_usd"`
		TaskUSD    float64 `json:"task_usd"`
		SessionUSD float64 `json:"session_usd"`
	}
	if !decode(w, req, &body) {
		return
	}
	commit, err := s.Runs.SetLimits(by, runs.Limits{RunUSD: body.RunUSD, TaskUSD: body.TaskUSD, SessionUSD: body.SessionUSD})
	if err != nil {
		refused(w, "", err)
		return
	}
	limits, err := s.Workspace.Limits()
	if err != nil {
		broken(w, err)
		return
	}
	reply(w, http.StatusOK, SavedLimits{Limits: limits, Commit: commit})
}
