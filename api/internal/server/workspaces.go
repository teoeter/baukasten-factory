package server

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/places"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

func init() {
	routes = append(routes,
		route{"GET", "/workspaces", (*Server).workspaces},
		route{"POST", "/workspaces", (*Server).openWorkspace},
		route{"DELETE", "/workspaces/{workspace}", (*Server).closeWorkspace},
		route{"GET", "/folders", (*Server).folders},
		route{"POST", "/folders", (*Server).makeFolder},
		route{"DELETE", "/runs/{id}/workspace", (*Server).removeWorkspace},
	)
}

// siteRoutes are the routes that need no workspace: the person, the list
// of the workspaces and the file view. A site whose list is empty answers
// only these (ADR-0069).
var siteRoutes = map[string]bool{
	"GET /me":                        true,
	"GET /workspaces":                true,
	"POST /workspaces":               true,
	"DELETE /workspaces/{workspace}": true,
	"GET /folders":                   true,
	"POST /folders":                  true,
}

// Site is the list of the workspaces that the web API serves, at one
// address: first the ones that the operator named, then the ones that a
// person opened (ADR-0066, ADR-0069). Each workspace has a server of its
// own. Every route of a server is served below the id of its workspace,
// and a path without an id means the first workspace of the list.
type Site struct {
	// Homes are the servers of the workspaces at the start, in their
	// order. Read the list of a site that serves with List.
	Homes []*Server
	// Places is the file view and where the opened workspaces are kept.
	// Nil means a person opens no workspace.
	Places *places.Desk
	// Open builds the server of a folder that a person opened. Nil means a
	// person opens no workspace.
	Open func(dir string) (*Server, error)
	// Person names the person of a request while the list is empty, and
	// Web is the folder of the built web UI that is served then.
	Person person.Resolver
	Web    string

	mu       sync.RWMutex
	handlers map[*Server]http.Handler
	lobby    http.Handler
}

// Handler gives the handler of the site. The list can change while it
// serves, so it looks up the workspace of each request.
func (site *Site) Handler() http.Handler {
	site.mu.Lock()
	defer site.mu.Unlock()
	site.handlers = map[*Server]http.Handler{}
	for _, home := range site.Homes {
		site.adopt(home)
	}
	site.lobby = (&Server{Person: site.Person, Web: site.Web, site: site}).Handler()
	return http.HandlerFunc(site.serve)
}

// adopt makes a server one of the site. The caller holds the lock.
func (site *Site) adopt(home *Server) {
	home.site = site
	site.handlers[home] = home.Handler()
}

func (site *Site) serve(w http.ResponseWriter, req *http.Request) {
	site.mu.RLock()
	// Everything that names no served workspace is the first workspace:
	// its routes, the web UI, and the answer for a workspace that is not
	// served. With an empty list the lobby answers.
	inner, below := site.lobby, ""
	if len(site.Homes) > 0 {
		inner = site.handlers[site.Homes[0]]
	}
	if rest, ok := strings.CutPrefix(req.URL.Path, Prefix+"/workspaces/"); ok {
		// A path that ends with the id is a route of the list itself.
		if id, _, deeper := strings.Cut(rest, "/"); deeper {
			for _, home := range site.Homes {
				if home.ID() == id {
					inner, below = site.handlers[home], Prefix+"/workspaces/"+id
				}
			}
		}
	}
	site.mu.RUnlock()
	if below == "" {
		inner.ServeHTTP(w, req)
		return
	}
	// The server of the workspace gets the path as it names it.
	at := req.Clone(req.Context())
	at.URL.Path = Prefix + strings.TrimPrefix(req.URL.Path, below)
	at.URL.RawPath = ""
	inner.ServeHTTP(w, at)
}

// List gives the servers of the site now, in the order of the list.
func (site *Site) List() []*Server {
	site.mu.RLock()
	defer site.mu.RUnlock()
	return slices.Clone(site.Homes)
}

// open adds the folder dir, which the file view checked, to the list, and
// keeps the list. A folder that is served already gives its server, and
// opened is false then.
func (site *Site) open(dir string) (home *Server, opened bool, err error) {
	site.mu.Lock()
	defer site.mu.Unlock()
	for _, home := range site.Homes {
		if folderOf(home) == dir {
			return home, false, nil
		}
	}
	home, err = site.Open(dir)
	if err != nil {
		return nil, false, err
	}
	site.Homes = append(site.Homes, home)
	site.adopt(home)
	if err := site.keep(); err != nil {
		site.drop(home)
		return nil, false, fmt.Errorf("the list of the workspaces could not be kept, so the folder was not opened: %w", err)
	}
	return home, true, nil
}

// close takes a server out of the list, keeps the list and ends what runs
// for the workspace. It removes no file of the workspace (BR-0711).
func (site *Site) close(home *Server) error {
	site.mu.Lock()
	at := slices.Index(site.Homes, home)
	if at < 0 {
		site.mu.Unlock()
		return nil
	}
	site.Homes = slices.Delete(slices.Clone(site.Homes), at, at+1)
	delete(site.handlers, home)
	err := site.keep()
	site.mu.Unlock()
	if home.Stop != nil {
		home.Stop()
	}
	return err
}

// drop takes back a server that was just added, and ends what runs for
// it. The caller holds the lock.
func (site *Site) drop(home *Server) {
	if at := slices.Index(site.Homes, home); at >= 0 {
		site.Homes = slices.Delete(slices.Clone(site.Homes), at, at+1)
	}
	delete(site.handlers, home)
	if home.Stop != nil {
		home.Stop()
	}
}

// keep writes the folders of the workspaces that people opened. The caller
// holds the lock.
func (site *Site) keep() error {
	if site.Places == nil {
		return nil
	}
	dirs := []string{}
	for _, home := range site.Homes {
		if !home.Named {
			dirs = append(dirs, home.Workspace.Dir)
		}
	}
	return site.Places.Keep(dirs)
}

// folderOf gives the folder of a server with its links followed, as the
// file view names a folder.
func folderOf(home *Server) string {
	if dir, err := places.Resolve(home.Workspace.Dir); err == nil {
		return dir
	}
	return home.Workspace.Dir
}

// ID gives the id of the workspace of the server, as a path names it.
func (s *Server) ID() string { return s.Workspace.ID() }

// homes lists the servers of the site, or the server alone.
func (s *Server) homes() []*Server {
	if s.site == nil {
		return []*Server{s}
	}
	return s.site.List()
}

// place gives a server as the list of the workspaces shows it to a request
// that s answers.
func (s *Server) place(home *Server) view.Place {
	place := home.Workspace.Place()
	place.Named = home.Named
	place.Current = home == s
	return place
}

func (s *Server) workspaces(w http.ResponseWriter, _ *http.Request) {
	out := struct {
		Workspaces []view.Place `json:"workspaces"`
	}{Workspaces: []view.Place{}}
	for _, home := range s.homes() {
		out.Workspaces = append(out.Workspaces, s.place(home))
	}
	reply(w, http.StatusOK, out)
}

func (s *Server) openWorkspace(w http.ResponseWriter, req *http.Request) {
	if _, ok := s.named(w, req); !ok {
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	if !decode(w, req, &body) {
		return
	}
	if s.site == nil || s.site.Places == nil || s.site.Open == nil {
		noFolder(w, places.ErrOff)
		return
	}
	dir, err := s.site.Places.Folder(body.Path)
	if err != nil {
		noFolder(w, err)
		return
	}
	home, opened, err := s.site.open(dir)
	if err != nil {
		broken(w, err)
		return
	}
	status := http.StatusOK
	if opened {
		status = http.StatusCreated
	}
	reply(w, status, s.place(home))
}

func (s *Server) closeWorkspace(w http.ResponseWriter, req *http.Request) {
	if _, ok := s.named(w, req); !ok {
		return
	}
	id := req.PathValue("workspace")
	var home *Server
	for _, one := range s.homes() {
		if one.ID() == id {
			home = one
		}
	}
	switch {
	case home == nil:
		fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("The web API serves no workspace %s. GET %s/workspaces lists the workspaces that it serves.", id, Prefix))
		return
	case home.Named || s.site == nil:
		fail(w, http.StatusConflict, KindConflict, fmt.Sprintf("The operator named the workspace %s when starting the web API, so it is served while the program runs. Start factory-api without it to leave it out.", home.Workspace.Dir))
		return
	}
	if n := home.Workspace.Place().AtWork; n > 0 {
		runs, is := "runs are", "them"
		if n == 1 {
			runs, is = "run is", "it"
		}
		fail(w, http.StatusConflict, KindConflict, fmt.Sprintf("%d %s at work in the workspace %s. Closing the workspace would interrupt %s: stop %s first, or wait until the work is done.", n, runs, home.Workspace.Dir, is, is))
		return
	}
	if err := s.site.close(home); err != nil {
		broken(w, fmt.Errorf("the workspace is closed, and the list of the workspaces could not be kept: %w", err))
		return
	}
	reply(w, http.StatusOK, struct {
		ID string `json:"id"`
	}{ID: id})
}

func (s *Server) folders(w http.ResponseWriter, req *http.Request) {
	if s.site == nil || s.site.Places == nil {
		noFolder(w, places.ErrOff)
		return
	}
	listing, err := s.site.Places.List(req.URL.Query().Get("path"))
	if err != nil {
		noFolder(w, err)
		return
	}
	served := map[string]string{}
	for _, home := range s.homes() {
		served[folderOf(home)] = home.ID()
	}
	listing.Workspace = served[listing.Path]
	for i := range listing.Folders {
		listing.Folders[i].Workspace = served[listing.Folders[i].Path]
	}
	reply(w, http.StatusOK, listing)
}

func (s *Server) makeFolder(w http.ResponseWriter, req *http.Request) {
	if _, ok := s.named(w, req); !ok {
		return
	}
	var body struct {
		// Path is the folder that the new folder is made in, and Name the
		// name of the new folder.
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if !decode(w, req, &body) {
		return
	}
	if s.site == nil || s.site.Places == nil {
		noFolder(w, places.ErrOff)
		return
	}
	made, err := s.site.Places.Make(body.Path, body.Name)
	if err != nil {
		noFolder(w, err)
		return
	}
	reply(w, http.StatusCreated, made)
}

// noFolder answers for a folder that the file view does not list, make or
// open.
func noFolder(w http.ResponseWriter, err error) {
	var outside *places.OutsideError
	var missing *places.NoFolderError
	var name *places.NameError
	var notMade *places.NotMadeError
	switch {
	case errors.Is(err, places.ErrOff):
		fail(w, http.StatusConflict, KindConflict, err.Error())
	case errors.As(err, &outside):
		fail(w, http.StatusForbidden, KindForbidden, err.Error())
	case errors.As(err, &missing):
		fail(w, http.StatusNotFound, KindNotFound, err.Error())
	case errors.As(err, &name):
		fail(w, http.StatusUnprocessableEntity, KindNotValid, err.Error())
	case errors.As(err, &notMade):
		fail(w, http.StatusConflict, KindConflict, err.Error())
	default:
		broken(w, err)
	}
}

func (s *Server) removeWorkspace(w http.ResponseWriter, req *http.Request) {
	if _, ok := s.by(w, req); !ok {
		return
	}
	id := req.PathValue("id")
	discard := req.URL.Query().Get("discard") == "true"
	branch, err := s.Runs.RemoveWorkspace(id, discard)
	if err != nil {
		refused(w, id, err)
		return
	}
	reply(w, http.StatusOK, runs.Removed{ID: id, Branch: branch})
}

// noWorkspace answers a path that names a workspace which is not served
// (BR-0709). It reads no folder.
func noWorkspace(w http.ResponseWriter, path string) bool {
	rest, ok := strings.CutPrefix(path, Prefix+"/workspaces/")
	if !ok {
		return false
	}
	id, _, _ := strings.Cut(rest, "/")
	fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("The web API serves no workspace %s. GET %s/workspaces lists the workspaces that it serves.", id, Prefix))
	return true
}
