package server

import "net/http"

// The route of the search: what a person can do now, and the runs, the
// steps and the packages that match a text (UC-0705).
func init() {
	routes = append(routes, route{"GET", "/search", (*Server).search})
}

func (s *Server) search(w http.ResponseWriter, req *http.Request) {
	found, err := s.Workspace.Search(req.URL.Query().Get("q"))
	if err != nil {
		broken(w, err)
		return
	}
	reply(w, http.StatusOK, found)
}
