package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

// The routes of the design: the installed packages, the marketplaces of
// the package manager, and packing a skill onto a step (UC-0605, UC-0606,
// UC-0607).
func init() {
	routes = append(routes,
		route{"GET", "/packages", (*Server).packages},
		route{"GET", "/packages/{name}", (*Server).onePackage},
		route{"POST", "/packages", (*Server).addPackages},
		route{"DELETE", "/packages/{name}", (*Server).removePackage},
		route{"GET", "/marketplaces", (*Server).marketplaces},
		route{"POST", "/marketplaces", (*Server).connectMarketplace},
		route{"GET", "/marketplaces/{name}/packages", (*Server).marketplacePackages},
		route{"GET", "/skills", (*Server).skills},
		route{"POST", "/components", (*Server).pack},
	)
}

// changed answers for a change of the packages that was not made, or that
// the package manager or version control failed at.
func changed(w http.ResponseWriter, what string, err error) {
	var conflict *packages.ConflictError
	var notValid *packages.NotValidError
	var tool *packages.ToolError
	switch {
	case errors.Is(err, packages.ErrNotFound):
		fail(w, http.StatusNotFound, KindNotFound, what)
	case errors.As(err, &conflict):
		fail(w, http.StatusConflict, KindConflict, conflict.Message)
	case errors.As(err, &notValid):
		fail(w, http.StatusUnprocessableEntity, KindNotValid, notValid.Message)
	case errors.As(err, &tool):
		fail(w, http.StatusBadGateway, KindToolFailed, tool.Message)
	default:
		refused(w, "", err)
	}
}

func (s *Server) packages(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, s.Workspace.Packages())
}

func noPackage(name string) string {
	return fmt.Sprintf("No package %s is installed. GET %s/packages lists the packages.", name, Prefix)
}

func (s *Server) onePackage(w http.ResponseWriter, req *http.Request) {
	name := req.PathValue("name")
	one, err := s.Workspace.Package(name)
	switch {
	case errors.Is(err, view.ErrNoPackage):
		fail(w, http.StatusNotFound, KindNotFound, noPackage(name))
	case err != nil:
		broken(w, err)
	default:
		reply(w, http.StatusOK, one)
	}
}

func (s *Server) addPackages(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Packages []packages.Ref `json:"packages"`
	}
	if !decode(w, req, &body) {
		return
	}
	done, err := s.Packages.Install(req.Context(), by, body.Packages)
	if err != nil {
		changed(w, "", err)
		return
	}
	reply(w, http.StatusOK, done)
}

func (s *Server) removePackage(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	name := req.PathValue("name")
	done, err := s.Packages.Remove(req.Context(), by, name)
	if err != nil {
		changed(w, noPackage(name), err)
		return
	}
	reply(w, http.StatusOK, done)
}

// Marketplaces is the marketplaces that the package manager knows.
type Marketplaces struct {
	Marketplaces []packages.Marketplace `json:"marketplaces"`
}

func (s *Server) marketplaces(w http.ResponseWriter, req *http.Request) {
	list, err := s.Packages.Marketplaces(req.Context())
	if err != nil {
		changed(w, "", err)
		return
	}
	reply(w, http.StatusOK, Marketplaces{Marketplaces: list})
}

func (s *Server) connectMarketplace(w http.ResponseWriter, req *http.Request) {
	if _, ok := s.by(w, req); !ok {
		return
	}
	var body struct {
		Address string `json:"address"`
	}
	if !decode(w, req, &body) {
		return
	}
	list, err := s.Packages.Connect(req.Context(), body.Address)
	if err != nil {
		changed(w, "", err)
		return
	}
	reply(w, http.StatusCreated, Marketplaces{Marketplaces: list})
}

// Offers is the packages that one marketplace offers.
type Offers struct {
	Marketplace string           `json:"marketplace"`
	Packages    []packages.Offer `json:"packages"`
}

func (s *Server) marketplacePackages(w http.ResponseWriter, req *http.Request) {
	name := req.PathValue("name")
	offers, err := s.Packages.Browse(req.Context(), name)
	if err != nil {
		changed(w, fmt.Sprintf("The package manager knows no marketplace %s. GET %s/marketplaces lists the marketplaces.", name, Prefix), err)
		return
	}
	reply(w, http.StatusOK, Offers{Marketplace: name, Packages: offers})
}

func (s *Server) skills(w http.ResponseWriter, _ *http.Request) {
	skills, err := s.Workspace.Skills()
	if err != nil {
		broken(w, err)
		return
	}
	reply(w, http.StatusOK, skills)
}

func (s *Server) pack(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Loop    string `json:"loop"`
		Step    string `json:"step"`
		Skill   string `json:"skill"`
		Preview bool   `json:"preview"`
	}
	if !decode(w, req, &body) {
		return
	}
	packed, err := s.Packages.Pack(req.Context(), by, body.Skill, body.Loop, body.Step, body.Preview)
	if err != nil {
		changed(w, "", err)
		return
	}
	reply(w, http.StatusOK, packed)
}
