package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

// The routes of the inbox: what waits for a person, what a person decides
// on, and the record of decisions (UC-0406, UC-0307, UC-0407).
func init() {
	routes = append(routes,
		route{"GET", "/waiting", (*Server).waiting},
		route{"GET", "/runs/{id}/approvals", (*Server).approvals},
		route{"POST", "/runs/{id}/approvals", (*Server).decide},
		route{"GET", "/runs/{id}/files", (*Server).file},
		route{"GET", "/runs/{id}/findings", (*Server).findings},
		route{"POST", "/runs/{id}/leave", (*Server).leave},
		route{"GET", "/decisions", (*Server).decisions},
	)
}

func (s *Server) waiting(w http.ResponseWriter, _ *http.Request) {
	waits, err := s.Workspace.Waiting()
	if err != nil {
		broken(w, err)
		return
	}
	reply(w, http.StatusOK, struct {
		Waiting []view.Wait `json:"waiting"`
	}{waits})
}

// notWaiting answers when a run does not wait in the way that a route is
// about. what names the wait, such as "for an approval".
func notWaiting(w http.ResponseWriter, id string, err error, what string) {
	if errors.Is(err, view.ErrNotWaiting) {
		fail(w, http.StatusConflict, KindConflict, fmt.Sprintf("Run %s does not wait %s. GET %s/waiting lists the runs that wait for a person.", id, what, Prefix))
		return
	}
	noRun(w, id, err)
}

func (s *Server) approvals(w http.ResponseWriter, req *http.Request) {
	approvals, err := s.Workspace.Approvals(req.PathValue("id"))
	if err != nil {
		notWaiting(w, req.PathValue("id"), err, "for an approval")
		return
	}
	reply(w, http.StatusOK, approvals)
}

func (s *Server) file(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Query().Get("path")
	if path == "" {
		fail(w, http.StatusBadRequest, KindBadRequest, "Name the file with path=, relative to the workspace.")
		return
	}
	file, err := s.Workspace.File(req.PathValue("id"), path)
	if errors.Is(err, view.ErrNoFile) {
		fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("The approval that run %s waits for does not cover the file %s. GET %s/runs/{id}/approvals lists its files.", req.PathValue("id"), path, Prefix))
		return
	}
	if err != nil {
		notWaiting(w, req.PathValue("id"), err, "for an approval")
		return
	}
	reply(w, http.StatusOK, file)
}

func (s *Server) findings(w http.ResponseWriter, req *http.Request) {
	findings, err := s.Workspace.Findings(req.PathValue("id"))
	if err != nil {
		notWaiting(w, req.PathValue("id"), err, "after a gate that failed")
		return
	}
	reply(w, http.StatusOK, findings)
}

func (s *Server) decisions(w http.ResponseWriter, _ *http.Request) {
	log, err := s.Workspace.Decisions()
	if err != nil {
		broken(w, err)
		return
	}
	reply(w, http.StatusOK, log)
}

func (s *Server) decide(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Reject  bool              `json:"reject"`
		Reason  string            `json:"reason"`
		Digests map[string]string `json:"digests"`
	}
	if !decode(w, req, &body) {
		return
	}
	decided, err := s.Runs.Decide(req.PathValue("id"), by, runs.Decision{Reject: body.Reject, Reason: body.Reason, Digests: body.Digests})
	if err != nil {
		refused(w, req.PathValue("id"), err)
		return
	}
	reply(w, http.StatusCreated, decided)
}

func (s *Server) leave(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	id, err := s.Runs.Leave(req.PathValue("id"), by)
	if err != nil {
		refused(w, req.PathValue("id"), err)
		return
	}
	reply(w, http.StatusOK, Started{ID: id})
}
