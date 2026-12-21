// Package person gives the name of the person of a request. The web API has
// no sign-in: the environment of the operator names the person (ADR-0036).
package person

import (
	"net/http"
	"os/exec"
	"strings"
)

// Where a name came from.
const (
	SourceHeader         = "header"
	SourceVersionControl = "version-control"
	SourceNone           = "none"
)

// Person is who a request acts for.
type Person struct {
	// Name is empty when nobody is named.
	Name   string `json:"name"`
	Source string `json:"source"`
}

// Resolver finds the person of a request.
type Resolver struct {
	// Header is the header that the proxy of the operator sets. When it is
	// set, only this header names a person.
	Header string
	// Local is the name to use when no header is named: the user of version
	// control on the local machine.
	Local string
}

// Of gives the person of req.
func (r Resolver) Of(req *http.Request) Person {
	if r.Header != "" {
		if name := strings.TrimSpace(req.Header.Get(r.Header)); name != "" {
			return Person{Name: name, Source: SourceHeader}
		}
		return Person{Source: SourceNone}
	}
	if r.Local != "" {
		return Person{Name: r.Local, Source: SourceVersionControl}
	}
	return Person{Source: SourceNone}
}

// FromVersionControl reads the user name that git has for workspace. It is
// empty when git has none.
func FromVersionControl(workspace string) string {
	cmd := exec.Command("git", "config", "user.name")
	cmd.Dir = workspace
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
