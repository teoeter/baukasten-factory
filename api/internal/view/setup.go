package view

import (
	"github.com/teoeter/baukasten-factory/core/ops"
)

// The states of a workspace on its way to a factory (ADR-0070).
const (
	// SetupEmpty: apm.yml is not there, or it names no package.
	SetupEmpty = "empty"
	// SetupNotInstalled: apm.yml names packages, and they are not installed.
	SetupNotInstalled = "not_installed"
	// SetupNotValid: the packages are installed and the factory is not valid.
	SetupNotValid = "not_valid"
	// SetupReady: the factory is valid.
	SetupReady = "ready"
)

// Setup is what a workspace has of what a factory needs, as the question
// of the set up shows it (UC-0710).
type Setup struct {
	State string `json:"state"`
	// Repository says the workspace is under version control, and Manifest
	// that apm.yml is there.
	Repository bool `json:"repository"`
	Manifest   bool `json:"manifest"`
	// Packages are the packages that apm.yml names, as it writes them.
	Packages []string `json:"packages"`
	// Errors are the errors of the factory. Empty when it is valid.
	Errors []string `json:"errors"`
	// Like are the other served workspaces whose packages this one can
	// take. The server sets it.
	Like []SetupSource `json:"like"`
}

// SetupSource is a served workspace whose apm.yml names packages.
type SetupSource struct {
	// Workspace is the id of the workspace, which a set up names.
	Workspace string `json:"workspace"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	// Packages are the short names of the packages that would be taken.
	Packages []string `json:"packages"`
}

// Setup reads what the workspace has, and gives its state.
func (w Workspace) Setup() Setup {
	has := ops.SetupOf(w.Dir)
	out := Setup{
		Repository: has.Repository,
		Manifest:   has.Manifest,
		Packages:   append([]string{}, has.Named...),
		Errors:     []string{},
		Like:       []SetupSource{},
	}
	factory := w.Factory()
	switch {
	case factory.Valid:
		out.State = SetupReady
	case len(has.Named) == 0:
		out.State = SetupEmpty
	case !has.Installed:
		out.State = SetupNotInstalled
	default:
		out.State = SetupNotValid
	}
	if !factory.Valid {
		out.Errors = append(out.Errors, factory.Errors...)
	}
	return out
}
