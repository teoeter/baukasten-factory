package server

import (
	"fmt"
	"net/http"

	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// The routes of the set up of a workspace: what it has of what a factory
// needs, and the request that sets it up (UC-0710, ADR-0070).
func init() {
	routes = append(routes,
		route{"GET", "/setup", (*Server).setup},
		route{"POST", "/setup", (*Server).setUp},
	)
}

// taken gives the packages that the workspace of s would take from the
// workspace of home, as s names them (BR-0712).
func (s *Server) taken(home *Server) []string {
	return packages.Like(home.Workspace.Dir, s.Workspace.Dir, ops.SetupOf(home.Workspace.Dir).Named)
}

func (s *Server) setup(w http.ResponseWriter, _ *http.Request) {
	out := s.Workspace.Setup()
	if out.State == view.SetupEmpty {
		for _, home := range s.homes() {
			if home == s {
				continue
			}
			refs := s.taken(home)
			if len(refs) == 0 {
				continue
			}
			place := home.Workspace.Place()
			source := view.SetupSource{Workspace: place.ID, Name: place.Name, Path: place.Path, Packages: []string{}}
			for _, ref := range refs {
				source.Packages = append(source.Packages, packages.Title(ref))
			}
			out.Like = append(out.Like, source)
		}
	}
	reply(w, http.StatusOK, out)
}

func (s *Server) setUp(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		// Like is the id of the served workspace whose packages this one
		// takes. Empty means the packages that its own apm.yml names.
		Like string `json:"like"`
	}
	if !decode(w, req, &body) {
		return
	}
	has := s.Workspace.Setup()
	var refs []string
	switch {
	case has.State == view.SetupReady:
		fail(w, http.StatusConflict, KindConflict, "The factory of this workspace is valid, so the workspace is set up. Change its packages in the design view.")
		return
	case body.Like == "" && has.State == view.SetupEmpty:
		fail(w, http.StatusUnprocessableEntity, KindNotValid, fmt.Sprintf("This workspace names no package, so there is nothing to install. Name the workspace whose packages it takes with like. GET %s/setup lists them.", Prefix))
		return
	case body.Like != "" && has.State != view.SetupEmpty:
		fail(w, http.StatusConflict, KindConflict, "The apm.yml of this workspace names packages already. Set it up without like to install them, or change the packages in the design view.")
		return
	case body.Like != "":
		var from *Server
		for _, home := range s.homes() {
			if home != s && home.ID() == body.Like {
				from = home
			}
		}
		if from == nil {
			fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("The web API serves no other workspace %s. A workspace takes the packages of a workspace that is served: GET %s/setup lists them.", body.Like, Prefix))
			return
		}
		if refs = s.taken(from); len(refs) == 0 {
			fail(w, http.StatusUnprocessableEntity, KindNotValid, fmt.Sprintf("The apm.yml of the workspace %s names no package that another workspace can take.", from.Workspace.Dir))
			return
		}
	}
	done, err := s.Packages.SetUp(req.Context(), by, refs)
	if err != nil {
		changed(w, "", err)
		return
	}
	reply(w, http.StatusOK, done)
}
