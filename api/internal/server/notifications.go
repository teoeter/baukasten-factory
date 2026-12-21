package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/teoeter/baukasten-factory/api/internal/notify"
)

// The routes of the notifications: what needs a person and what happened,
// and the rules that say who is told (UC-0703, UC-0704). A notification
// only tells: no route here records a decision (BR-0704).
func init() {
	routes = append(routes,
		route{"GET", "/notifications", (*Server).notifications},
		route{"POST", "/notifications/read", (*Server).readNotifications},
		route{"POST", "/notifications/{id}/aside", (*Server).asideNotification},
		route{"DELETE", "/notifications/{id}/aside", (*Server).asideNotification},
		route{"GET", "/notification-rules", (*Server).notificationRules},
		route{"PUT", "/notification-rules", (*Server).setNotificationRules},
		route{"POST", "/notification-rules/test", (*Server).testNotificationRules},
	)
}

// Notifications is the notifications of one person.
type Notifications struct {
	notify.Listing
	// Quiet is the quiet hours of the rules. Null when there are none.
	Quiet *notify.Quiet `json:"quiet"`
	// Chat says the operator gave the address of a chat channel.
	Chat bool `json:"chat"`
}

// listed answers with the notifications of a person.
func (s *Server) listed(w http.ResponseWriter, person string) {
	list, err := s.Notify.List(person)
	if err != nil {
		broken(w, err)
		return
	}
	rules := s.Notify.Rules()
	reply(w, http.StatusOK, Notifications{Listing: list, Quiet: rules.Quiet, Chat: rules.Chat})
}

func (s *Server) notifications(w http.ResponseWriter, req *http.Request) {
	// Nobody named is told what everyone is told.
	s.listed(w, s.Person.Of(req).Name)
}

func noNotification(w http.ResponseWriter, id string) {
	fail(w, http.StatusNotFound, KindNotFound, fmt.Sprintf("You have no notification %s. GET %s/notifications lists them.", id, Prefix))
}

func (s *Server) readNotifications(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	// The body is optional: without an id every notification is read.
	var body struct {
		ID string `json:"id"`
	}
	if req.ContentLength != 0 && !decode(w, req, &body) {
		return
	}
	switch err := s.Notify.Read(by, body.ID); {
	case errors.Is(err, notify.ErrNotFound):
		noNotification(w, body.ID)
	case err != nil:
		broken(w, err)
	default:
		s.listed(w, by)
	}
}

func (s *Server) asideNotification(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	id := req.PathValue("id")
	switch err := s.Notify.Aside(by, id, req.Method == http.MethodPost); {
	case errors.Is(err, notify.ErrNotFound):
		noNotification(w, id)
	case err != nil:
		broken(w, err)
	default:
		s.listed(w, by)
	}
}

func (s *Server) notificationRules(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, s.Notify.Rules())
}

// SavedRules is the answer to a request that saved the rules: the rules as
// they are now, and the commit that holds the rules file. Commit is empty
// when none was made.
type SavedRules struct {
	notify.RulesView
	Commit string `json:"commit"`
}

func (s *Server) setNotificationRules(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	var change notify.Change
	if !decode(w, req, &change) {
		return
	}
	commit, err := s.Notify.SetRules(by, change)
	var (
		notValid *notify.NotValidError
		conflict *notify.ConflictError
		tool     *notify.ToolError
	)
	switch {
	case errors.As(err, &notValid):
		reply(w, http.StatusUnprocessableEntity, Error{Kind: KindNotValid, Message: "The rules are not valid. Nothing was written.", Errors: notValid.Errors})
	case errors.As(err, &conflict):
		fail(w, http.StatusConflict, KindConflict, conflict.Message)
	case errors.As(err, &tool):
		fail(w, http.StatusBadGateway, KindToolFailed, tool.Message)
	case err != nil:
		refused(w, "", err)
	default:
		reply(w, http.StatusOK, SavedRules{RulesView: s.Notify.Rules(), Commit: commit})
	}
}

// Tested says whether the chat channel took a test message.
type Tested struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func (s *Server) testNotificationRules(w http.ResponseWriter, req *http.Request) {
	by, ok := s.by(w, req)
	if !ok {
		return
	}
	took, said := s.Notify.Test(req.Context(), by)
	reply(w, http.StatusOK, Tested{OK: took, Message: said})
}
