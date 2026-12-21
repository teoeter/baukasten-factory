package ops

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/fgc/contract"
	"github.com/teoeter/baukasten-factory/fgc/factory"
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
	// Run is the id of the run that waits at the gate. The log of decisions
	// keeps it (ADR-0041). Empty when no run waits there.
	Run string
	// Expect is the digest of the files that the person had in view, by
	// check as package/check. A check that is named here is decided only
	// while its files still have that digest. Nil means the files as they
	// are now.
	Expect map[string]string
}

// StaleError says a decision was not recorded because the files of a check
// changed after the person read them.
type StaleError struct {
	// Check is the check as package/check.
	Check string
}

func (e *StaleError) Error() string {
	return fmt.Sprintf("the files of %s changed after they were read, so nothing was recorded for it: read them again, then decide", e.Check)
}

// Recorded is one approval check that a decision was recorded for.
type Recorded struct {
	// Check is the check as package/check.
	Check string
	// Files is how many files the decision covers.
	Files int
	// Digest is the digest of those files.
	Digest string
}

// Decisions reads the log of the decisions of the workspace, the oldest
// first: every approval and rejection that a person gave, also one that a
// later decision at the same check replaced (BR-0407).
// It reads the workspace and each of its run workspaces (UC-0312).
func Decisions(workspace string) ([]check.Decided, error) {
	decided, err := check.Decisions(workspace)
	if err != nil {
		return nil, err
	}
	places, _ := RunWorkspaces(workspace)
	for _, place := range places {
		if place.Missing {
			continue
		}
		more, err := check.Decisions(place.Dir)
		if err != nil {
			return nil, err
		}
		decided = append(decided, more...)
	}
	if len(places) > 0 {
		slices.SortStableFunc(decided, func(a, b check.Decided) int { return a.At.Compare(b.At) })
	}
	return decided, nil
}

// Decided gives the newest decision at an approval check of the gate at
// addr, named as package/check, or nil when there is none.
func Decided(workspace string, addr factory.Address, name string) (*check.Approval, error) {
	pkg, id, _ := strings.Cut(name, "/")
	return check.LoadApproval(workspace, addr.Loop, addr.Step, pkg, id)
}

// PendingApproval is an approval check of a gate with the files that a
// decision would cover, as they are now.
type PendingApproval struct {
	// Check is the check as package/check.
	Check       string
	Description string
	Files       []string
	// Digest is the digest of the files as they are now. Empty when the
	// check covers no file.
	Digest string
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
		p := PendingApproval{Check: pc.Package + "/" + pc.ID, Description: pc.Check.Description, Files: files}
		if len(files) > 0 {
			if p.Digest, err = check.ArtifactDigest(s.Workspace, files); err != nil {
				return nil, err
			}
		}
		pending = append(pending, p)
	}
	return pending, nil
}

// Approve records a person's decision for the approval checks of one gate,
// and adds each to the log of decisions (BR-0407). The decision covers the
// files as they are now: when they change, the gate asks again. A check
// whose files no longer have the digest that Decision.Expect names gives a
// StaleError. It returns what was recorded, also when an error stopped it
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
		if want, ok := d.Expect[name]; ok && want != digest {
			return recorded, &StaleError{Check: name}
		}
		files, err := check.FileDigests(s.Workspace, artifacts)
		if err != nil {
			return recorded, err
		}
		decided := check.Approval{Decision: decision, Digest: digest, By: d.By, At: d.At.UTC(), Reason: d.Reason, Files: files}
		if err := check.SaveApproval(s.Workspace, d.Addr.Loop, d.Addr.Step, pc.Package, pc.ID, decided); err != nil {
			return recorded, err
		}
		line := check.Decided{At: decided.At, By: d.By, Decision: decision, Run: d.Run, Loop: d.Addr.Loop, Step: d.Addr.Step, Check: name, Files: len(artifacts), Digest: digest, Reason: d.Reason}
		if err := check.LogDecision(s.Workspace, line); err != nil {
			return recorded, err
		}
		recorded = append(recorded, Recorded{Check: name, Files: len(artifacts), Digest: digest})
	}
	if len(recorded) == 0 {
		if d.Only != "" {
			return nil, fmt.Errorf("gate %s has no approval check %s", d.Addr, d.Only)
		}
		return nil, fmt.Errorf("gate %s has no approval check", d.Addr)
	}
	return recorded, nil
}
