package ops

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// Waiting names the gate that run waits at for a person.
func Waiting(run *journal.Run) (factory.Address, bool) {
	at := slices.IndexFunc(run.Steps, func(st *journal.Step) bool { return st.Status == journal.StepAwaiting })
	if at < 0 {
		return factory.Address{}, false
	}
	return run.Steps[at].Address(), true
}

// Decision is what a person decides at the approval checks of one gate.
type Decision struct {
	Addr factory.Address
	// Only limits the decision to one check, as package/check. Empty means
	// every approval check of the gate.
	Only string
	// Reject records a rejection. It needs a Reason, which goes back to the
	// agent of the step as a finding.
	Reject bool
	Reason string
	By     string
	At     time.Time
}

// Recorded is one approval check that a decision was recorded for.
type Recorded struct {
	// Check is the check as package/check.
	Check string
	// Files is how many files the decision covers.
	Files int
}

// PendingApproval is an approval check of a gate with the files that a
// decision would cover, as they are now.
type PendingApproval struct {
	// Check is the check as package/check.
	Check       string
	Description string
	Files       []string
}

// approvals are the approval checks of the gate at addr.
func (s *Session) approvals(addr factory.Address) []gate.PlannedCheck {
	var checks []gate.PlannedCheck
	for _, pc := range gate.Resolve(addr, s.Packages).Checks {
		if pc.Check.Type == contract.TypeApproval {
			checks = append(checks, pc)
		}
	}
	return checks
}

// Pending lists the approval checks of the gate at addr and the files each
// one covers.
func (s *Session) Pending(addr factory.Address) ([]PendingApproval, error) {
	var pending []PendingApproval
	for _, pc := range s.approvals(addr) {
		files, err := gate.Artifacts(s.Workspace, pc.Check.Artifacts)
		if err != nil {
			return nil, err
		}
		pending = append(pending, PendingApproval{Check: pc.Package + "/" + pc.ID, Description: pc.Check.Description, Files: files})
	}
	return pending, nil
}

// Approve records a person's decision for the approval checks of one gate.
// The decision covers the files as they are now: when they change, the gate
// asks again. It returns what was recorded, also when an error stopped it
// before the last check.
func (s *Session) Approve(d Decision) ([]Recorded, error) {
	if d.Reject && strings.TrimSpace(d.Reason) == "" {
		return nil, errors.New("a rejection needs a reason: it is what the step's agent is told to repair")
	}
	if !s.Factory.Has(d.Addr) {
		return nil, fmt.Errorf("this factory has no gate %s", d.Addr)
	}
	decision := check.Approved
	if d.Reject {
		decision = check.Rejected
	}

	var recorded []Recorded
	for _, pc := range s.approvals(d.Addr) {
		name := pc.Package + "/" + pc.ID
		if d.Only != "" && d.Only != name {
			continue
		}
		artifacts, err := gate.Artifacts(s.Workspace, pc.Check.Artifacts)
		if err != nil {
			return recorded, err
		}
		if len(artifacts) == 0 {
			return recorded, fmt.Errorf("%s has nothing to decide on: no file matches %s", name, strings.Join(pc.Check.Artifacts, ", "))
		}
		digest, err := check.ArtifactDigest(s.Workspace, artifacts)
		if err != nil {
			return recorded, err
		}
		decided := check.Approval{Decision: decision, Digest: digest, By: d.By, At: d.At.UTC(), Reason: d.Reason}
		if err := check.SaveApproval(s.Workspace, d.Addr.Loop, d.Addr.Step, pc.Package, pc.ID, decided); err != nil {
			return recorded, err
		}
		recorded = append(recorded, Recorded{Check: name, Files: len(artifacts)})
	}
	if len(recorded) == 0 {
		if d.Only != "" {
			return nil, fmt.Errorf("gate %s has no approval check %s", d.Addr, d.Only)
		}
		return nil, fmt.Errorf("gate %s has no approval check", d.Addr)
	}
	return recorded, nil
}
