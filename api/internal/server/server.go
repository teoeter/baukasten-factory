// Package server is the HTTP face of the web API: the routes below /api/v1
// as api/openapi.yaml names them, JSON, errors, the events of a run, and the
// files of the built web UI. It holds no rule of the factory: each route is
// one call of another package (ADR-0034).
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/intents"
	"github.com/teoeter/baukasten-factory/api/internal/live"
	"github.com/teoeter/baukasten-factory/api/internal/notify"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

// Prefix is where every route of the interface starts.
const Prefix = "/api/v1"

// Kinds of an error, as the interface names them.
const (
	KindBadRequest = "bad-request"
	KindNoPerson   = "no-person"
	KindForbidden  = "forbidden"
	KindNotFound   = "not-found"
	KindConflict   = "conflict"
	KindNotValid   = "not-valid"
	KindToolFailed = "tool-failed"
)

// maxBody is how long the body of a request may be.
const maxBody = 1 << 20

// Server serves one workspace.
type Server struct {
	Workspace view.Workspace
	Person    person.Resolver
	// Runs starts, stops and continues the runs. Nil means the server only
	// reads.
	Runs *runs.Manager
	// Intents helps a person write an intent.
	Intents intents.Desk
	// Packages changes the packages of the workspace through the package
	// manager.
	Packages packages.Desk
	// Notify works out the notifications and keeps the rules.
	Notify *notify.Desk
	// Web is the folder of the built web UI. Empty means it is not served.
	Web string
	// Every is how often the record of a run is read while a browser
	// follows it. Zero means once a second.
	Every time.Duration

	// Named says the operator named the workspace when starting the web
	// API. A person does not close such a workspace (BR-0711).
	Named bool
	// Stop ends what the program runs for the workspace, when a person
	// closes it. Nil means nothing runs for it.
	Stop func()

	// site is every workspace of the address, when there is more than
	// this one.
	site *Site
}

// Error is the body of an answer that is not a success.
type Error struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
	// Errors lists every error when there is more than one to repair.
	Errors []string `json:"errors,omitempty"`
}

type route struct {
	method, path string
	handle       func(*Server, http.ResponseWriter, *http.Request)
}

// routes is every route of the interface. The test of api/openapi.yaml
// compares it with the file.
var routes = []route{
	{"GET", "/me", (*Server).me},
	{"GET", "/factory", (*Server).factory},
	{"GET", "/runs", (*Server).runs},
	{"GET", "/runs/{id}", (*Server).run},
	{"GET", "/runs/{id}/events", (*Server).events},
	{"GET", "/runs/{id}/attempts/{seq}", (*Server).attempt},
	{"GET", "/runs/{id}/attempts/{seq}/console", (*Server).console},
	{"GET", "/workspace", (*Server).workspace},
	{"POST", "/runs", (*Server).start},
	{"POST", "/runs/{id}/stop", (*Server).stop},
	{"POST", "/runs/{id}/attempts/{seq}/prompts", (*Server).prompt},
	{"POST", "/runs/{id}/continue", (*Server).resume},
	{"POST", "/runs/{id}/commands", (*Server).command},
	{"POST", "/intents/check", (*Server).intentCheck},
	{"POST", "/intents/review", (*Server).intentReview},
	{"POST", "/intents/draft", (*Server).intentDraft},
	{"POST", "/intents/interview", (*Server).intentInterview},
	{"POST", "/intents", (*Server).intentSave},
}

// Routes lists every route as "METHOD /path", without the prefix.
func Routes() []string {
	out := []string{}
	for _, r := range routes {
		out = append(out, r.method+" "+r.path)
	}
	return out
}

// Handler gives the handler of the server.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	// A server without a workspace answers for a site whose list is empty:
	// only the routes that need no workspace (ADR-0069).
	lobby := s.Workspace.Dir == ""
	for _, r := range routes {
		if lobby && !siteRoutes[r.method+" "+r.path] {
			continue
		}
		mux.HandleFunc(r.method+" "+Prefix+r.path, func(w http.ResponseWriter, req *http.Request) {
			r.handle(s, w, req)
		})
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, req *http.Request) {
		if noWorkspace(w, req.URL.Path) {
			return
		}
		if lobby {
			fail(w, http.StatusNotFound, KindNotFound, "The web API serves no workspace yet. Open a folder as a workspace in the web UI, at /workspaces, or name one with --workspace when starting factory-api.")
			return
		}
		fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("The web API has no route %s %s. The file api/openapi.yaml lists every route.", req.Method, req.URL.Path))
	})
	mux.HandleFunc("/", s.web)
	return s.guard(mux)
}

// guard lets through only what comes from the page that the web API serves
// (ADR-0047, BR-0708). A request that changes something is refused when the
// browser says that another site sent it. Without the header of a sign-in
// proxy, every request must name a host of the local machine.
func (s *Server) guard(next http.Handler) http.Handler {
	sameSite := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if s.Person.Header == "" && !localHost(req.Host) {
			fail(w, http.StatusForbidden, KindForbidden, fmt.Sprintf("The web API on the local machine answers only its own address, not %s. Open the web UI at the address that factory-api printed.", req.Host))
			return
		}
		if err := sameSite.Check(req); err != nil {
			fail(w, http.StatusForbidden, KindForbidden, "A page of another site sent this request. The web API changes something only for the web UI that it serves.")
			return
		}
		next.ServeHTTP(w, req)
	})
}

// localHost reports whether host, as a request names it, is the local
// machine.
func localHost(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.Trim(host, "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// by gives the name of the person a request that changes something acts
// for. It answers and reports false when the environment of the operator
// names nobody (BR-0702), or when the server only reads.
func (s *Server) by(w http.ResponseWriter, req *http.Request) (string, bool) {
	name, ok := s.named(w, req)
	if !ok {
		return "", false
	}
	if s.Runs == nil {
		fail(w, http.StatusConflict, KindConflict, "This web API only reads.")
		return "", false
	}
	return name, true
}

// named gives the name of the person of a request that changes the list of
// the workspaces. It answers and reports false when nobody is named
// (BR-0702).
func (s *Server) named(w http.ResponseWriter, req *http.Request) (string, bool) {
	who := s.Person.Of(req)
	if who.Name == "" {
		message := "Nobody is named for this request, so nothing was changed. Set user.name in git for this workspace."
		if s.Person.Header != "" {
			message = fmt.Sprintf("Nobody is named for this request, so nothing was changed. The sign-in proxy must set the header %s.", s.Person.Header)
		}
		fail(w, http.StatusUnauthorized, KindNoPerson, message)
		return "", false
	}
	return who.Name, true
}

// decode reads the JSON body of a request into out. It answers and reports
// false when the body does not have the form that the interface names.
func decode(w http.ResponseWriter, req *http.Request, out any) bool {
	body := json.NewDecoder(http.MaxBytesReader(w, req.Body, maxBody))
	body.DisallowUnknownFields()
	if err := body.Decode(out); err != nil {
		fail(w, http.StatusBadRequest, KindBadRequest, "The body of the request is not the JSON that api/openapi.yaml names for this route: "+err.Error())
		return false
	}
	return true
}

// refused answers for an action that a package of the web API did not do.
func refused(w http.ResponseWriter, id string, err error) {
	var conflict *runs.ConflictError
	var notValid *runs.NotValidError
	var tool *runs.ToolError
	var intent *intents.NotValidError
	switch {
	case errors.Is(err, runs.ErrNotFound):
		noRun(w, id, view.ErrNotFound)
	case errors.As(err, &conflict):
		fail(w, http.StatusConflict, KindConflict, conflict.Message)
	case errors.As(err, &notValid):
		reply(w, http.StatusUnprocessableEntity, Error{Kind: KindNotValid, Message: notValid.Message, Errors: notValid.Errors})
	case errors.As(err, &tool):
		fail(w, http.StatusBadGateway, KindToolFailed, tool.Message)
	case errors.As(err, &intent):
		list := []string{}
		for _, f := range intent.Findings {
			list = append(list, f.Message)
		}
		reply(w, http.StatusUnprocessableEntity, Error{Kind: KindNotValid, Message: "The intent does not meet the rules. Repair each finding and try again.", Errors: list})
	default:
		broken(w, err)
	}
}

// Started is the answer to a request that started, stopped or continued a
// run.
type Started struct {
	ID string `json:"id"`
}

func (s *Server) workspace(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, s.Workspace.Start())
}

func (s *Server) start(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Intent       string          `json:"intent"`
		RunWorkspace bool            `json:"run_workspace"`
		Request      string          `json:"request"`
		NewIntent    *intents.Intent `json:"new_intent"`
		From         string          `json:"from"`
		Until        string          `json:"until"`
	}
	if !decode(w, req, &body) {
		return
	}
	start := runs.Request{Intent: body.Intent, Request: body.Request, From: body.From, Until: body.Until, RunWorkspace: body.RunWorkspace}
	if body.NewIntent != nil {
		text, err := intents.Text(*body.NewIntent)
		if err != nil {
			refused(w, "", err)
			return
		}
		start.NewIntent = text
	}
	id, err := s.Runs.Start(start, by)
	if err != nil {
		refused(w, "", err)
		return
	}
	reply(w, http.StatusCreated, Started{ID: id})
}

func (s *Server) stop(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Now bool `json:"now"`
	}
	if !decode(w, req, &body) {
		return
	}
	id, err := s.Runs.Stop(req.PathValue("id"), by, body.Now)
	if err != nil {
		refused(w, req.PathValue("id"), err)
		return
	}
	reply(w, http.StatusAccepted, Started{ID: id})
}

func (s *Server) prompt(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	n, ok := seq(w, req)
	if !ok {
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if !decode(w, req, &body) {
		return
	}
	prompted, err := s.Runs.Prompt(req.PathValue("id"), n, by, body.Text)
	if err != nil {
		refused(w, req.PathValue("id"), err)
		return
	}
	reply(w, http.StatusAccepted, prompted)
}

func (s *Server) resume(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	// The body is optional: without one the run continues with its gate.
	var body struct {
		Work bool `json:"work"`
	}
	if req.ContentLength != 0 && !decode(w, req, &body) {
		return
	}
	id, err := s.Runs.Continue(req.PathValue("id"), by, body.Work)
	if err != nil {
		refused(w, req.PathValue("id"), err)
		return
	}
	reply(w, http.StatusAccepted, Started{ID: id})
}

func (s *Server) command(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Command string `json:"command"`
		Step    string `json:"step"`
	}
	if !decode(w, req, &body) {
		return
	}
	output, err := s.Runs.Command(req.PathValue("id"), by, body.Command, body.Step)
	if err != nil {
		refused(w, req.PathValue("id"), err)
		return
	}
	reply(w, http.StatusOK, struct {
		Command string `json:"command"`
		Output  string `json:"output"`
	}{body.Command, output})
}

// seq reads the number of an attempt from the path. It answers and reports
// false when it is no number.
func seq(w http.ResponseWriter, req *http.Request) (int, bool) {
	n, err := strconv.Atoi(req.PathValue("seq"))
	if err != nil || n <= 0 {
		fail(w, http.StatusBadRequest, KindBadRequest, fmt.Sprintf("%q is not the number of an attempt. GET %s/runs/{id} gives the newest attempt of each step.", req.PathValue("seq"), Prefix))
		return 0, false
	}
	return n, true
}

func noAttempt(w http.ResponseWriter, req *http.Request, err error) {
	if errors.Is(err, view.ErrNoAttempt) {
		fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("Run %s has no attempt %s.", req.PathValue("id"), req.PathValue("seq")))
		return
	}
	noRun(w, req.PathValue("id"), err)
}

func (s *Server) attempt(w http.ResponseWriter, req *http.Request) {
	n, ok := seq(w, req)
	if !ok {
		return
	}
	attempt, err := s.Workspace.Attempt(req.PathValue("id"), n)
	if err != nil {
		noAttempt(w, req, err)
		return
	}
	reply(w, http.StatusOK, attempt)
}

func (s *Server) console(w http.ResponseWriter, req *http.Request) {
	n, ok := seq(w, req)
	if !ok {
		return
	}
	after := 0
	if raw := req.URL.Query().Get("after"); raw != "" {
		var err error
		if after, err = strconv.Atoi(raw); err != nil || after < 0 {
			fail(w, http.StatusBadRequest, KindBadRequest, fmt.Sprintf("after=%q is not the number of a line.", raw))
			return
		}
	}
	console, err := s.Workspace.Console(req.PathValue("id"), n, after)
	if err != nil {
		noAttempt(w, req, err)
		return
	}
	reply(w, http.StatusOK, console)
}

func (s *Server) intentCheck(w http.ResponseWriter, req *http.Request) {
	var body intents.Intent
	if !decode(w, req, &body) {
		return
	}
	reply(w, http.StatusOK, intents.Lint(body))
}

// model answers for a call of the analyst model that failed.
func model(w http.ResponseWriter, err error) {
	var notValid *intents.NotValidError
	if errors.As(err, &notValid) {
		refused(w, "", err)
		return
	}
	fail(w, http.StatusBadGateway, KindToolFailed, "The model did not answer: "+err.Error())
}

func (s *Server) intentReview(w http.ResponseWriter, req *http.Request) {
	if _, ok := s.by(w, req); !ok {
		return
	}
	var body intents.Intent
	if !decode(w, req, &body) {
		return
	}
	review, err := s.Intents.Review(req.Context(), body)
	if err != nil {
		model(w, err)
		return
	}
	reply(w, http.StatusOK, review)
}

func (s *Server) intentDraft(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Source string `json:"source"`
	}
	if !decode(w, req, &body) {
		return
	}
	if strings.TrimSpace(body.Source) == "" {
		fail(w, http.StatusUnprocessableEntity, KindNotValid, "There is no text to write an intent from. Paste the text of the ticket.")
		return
	}
	draft, err := s.Intents.Draft(req.Context(), body.Source, by)
	if err != nil {
		model(w, err)
		return
	}
	reply(w, http.StatusOK, draft)
}

func (s *Server) intentInterview(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var body struct {
		Turns  []intents.Turn `json:"turns"`
		Finish bool           `json:"finish"`
	}
	if !decode(w, req, &body) {
		return
	}
	answer, err := s.Intents.Interview(req.Context(), body.Turns, body.Finish, by)
	if err != nil {
		model(w, err)
		return
	}
	reply(w, http.StatusOK, answer)
}

func (s *Server) intentSave(w http.ResponseWriter, req *http.Request) {
	if _, ok := s.by(w, req); !ok {
		return
	}
	var body intents.Intent
	if !decode(w, req, &body) {
		return
	}
	file, err := s.Intents.Save(body, time.Now())
	if err != nil {
		refused(w, "", err)
		return
	}
	reply(w, http.StatusCreated, struct {
		File string `json:"file"`
	}{file})
}

func (s *Server) me(w http.ResponseWriter, req *http.Request) {
	reply(w, http.StatusOK, s.Person.Of(req))
}

func (s *Server) factory(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, s.Workspace.Factory())
}

func (s *Server) runs(w http.ResponseWriter, _ *http.Request) {
	runs, err := s.Workspace.Runs()
	if err != nil {
		broken(w, err)
		return
	}
	reply(w, http.StatusOK, struct {
		Runs []view.RunSummary `json:"runs"`
	}{runs})
}

func (s *Server) run(w http.ResponseWriter, req *http.Request) {
	run, err := s.Workspace.Run(req.PathValue("id"))
	if err != nil {
		noRun(w, req.PathValue("id"), err)
		return
	}
	reply(w, http.StatusOK, run)
}

// events follows one run. The message run carries its state, at once and
// again each time the record changed. The message console says which attempt
// has a session at work and how many lines its console has. The newest run
// is followed by its name, so a run that starts later takes its place.
func (s *Server) events(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if _, err := s.Workspace.Run(id); err != nil {
		noRun(w, id, err)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		fail(w, http.StatusInternalServerError, "failed", "This connection cannot carry events.")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	// A proxy must hand each message on at once.
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	every := s.Every
	if every == 0 {
		every = time.Second
	}
	// The run is built again only when its record was written again.
	var stamp string
	var state []byte
	load := func() ([]byte, error) {
		now, err := s.Workspace.Stamp(id)
		if err != nil {
			return nil, err
		}
		if now == stamp {
			return state, nil
		}
		run, err := s.Workspace.Run(id)
		if err != nil {
			return nil, err
		}
		built, err := json.Marshal(run)
		if err != nil {
			return nil, err
		}
		stamp, state = now, built
		return state, nil
	}
	// The console of the session that runs: which attempt, and how many
	// lines it has. A browser asks for the new lines when the number grew.
	working := func() ([]byte, error) {
		at, lines, err := s.Workspace.Working(id)
		if err != nil {
			return nil, err
		}
		return json.Marshal(struct {
			Seq   int `json:"seq"`
			Lines int `json:"lines"`
		}{at, lines})
	}
	send := func(event string, data []byte) error {
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}
	_ = live.Follow(req.Context(), every, send, live.Source{Event: "run", Load: load}, live.Source{Event: "console", Load: working})
}

// web serves the files of the built web UI. A path that is no file gets the
// page: the web UI reads the address and shows its view.
func (s *Server) web(w http.ResponseWriter, req *http.Request) {
	if s.Web == "" {
		http.Error(w, "The web UI is not served here. Start factory-api with --web and the folder of the built web UI, or run `npm run dev` in web/.", http.StatusNotFound)
		return
	}
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		http.Error(w, "Only GET reads a file of the web UI.", http.StatusMethodNotAllowed)
		return
	}
	name := filepath.Join(s.Web, filepath.FromSlash(path.Clean("/"+req.URL.Path)))
	if info, err := os.Stat(name); err != nil || info.IsDir() {
		if strings.Contains(path.Base(req.URL.Path), ".") {
			// A file with an ending that is not there is missing. It is
			// not a view of the web UI.
			http.NotFound(w, req)
			return
		}
		name = filepath.Join(s.Web, "index.html")
	}
	http.ServeFile(w, req, name)
}

func noRun(w http.ResponseWriter, id string, err error) {
	if errors.Is(err, view.ErrNotFound) {
		if id == "latest" {
			fail(w, http.StatusNotFound, KindNotFound, "The workspace has no run yet. Start one with `factory produce`.")
			return
		}
		fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("The workspace has no run %s. GET %s/runs lists the runs.", id, Prefix))
		return
	}
	broken(w, err)
}

// broken answers when the workspace could not be read.
func broken(w http.ResponseWriter, err error) {
	fail(w, http.StatusInternalServerError, "failed", err.Error())
}

func fail(w http.ResponseWriter, status int, kind, message string) {
	reply(w, status, Error{Kind: kind, Message: message})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
