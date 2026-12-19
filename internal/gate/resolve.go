// Package gate decides which checks run at a factory gate and computes the
// gate's verdict from their outcomes.
package gate

import (
	"fmt"
	"slices"

	"github.com/teoeter/baukasten-factory/internal/apm"
	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factory"
)

// PlannedCheck is a check scheduled at a gate with the failure policy of the
// entry of extends that put it there.
type PlannedCheck struct {
	check.Spec
	OnFail string
	// OnEmpty says what the gate does when no file matches the check's
	// patterns: contract.OnEmptySkip skips the check, anything else fails it.
	OnEmpty string
}

// Plan lists the checks installed contracts attach to one gate, in the order
// they run.
type Plan struct {
	Address factory.Address
	Checks  []PlannedCheck
	// Change is what the gate knows about the change it checks. Nil when it
	// knows nothing: every file then counts as changed and no check gets a
	// request.
	Change *Change
	// ValidatorsOnly leaves out every judge and every approval: they are
	// reported as skipped and never start. For a job that has no model.
	ValidatorsOnly bool
	// Run names the run the gate belongs to. Nil outside a run. A check
	// can tell from it that it checks one step of a run, and not a finished
	// change.
	Run *check.RunInfo
	// Task is the task of a plan that the gate checks a pass of the loop
	// for. Nil outside one: its checks then get no task.
	Task *Task
}

// Task is the task of a plan that a gate runs inside.
type Task struct {
	// Info is what every check is told. The gate fills Changed per check.
	Info check.TaskContext
	// Scope is what changed since the task started. Nil without git.
	Scope *Scope
}

// Resolve collects the validators and judges every installed contract
// attaches to addr. The skills and instructions an entry of extends gives to
// the step's work are resolved by package step.
//
// Order is deterministic: packages as given (lockfile order), entries of
// extends in file order, component ids in listed order; then validators
// before judges before approvals. A check reached more than once in one package runs once,
// block wins over warn, and fail wins over skip.
func Resolve(addr factory.Address, pkgs []apm.Package) Plan {
	var checks []PlannedCheck
	position := map[string]int{}

	for _, pkg := range pkgs {
		for _, ext := range pkg.Contract.Extends {
			if ext.Loop != addr.Loop || ext.Step != addr.Step {
				continue
			}
			for _, id := range ext.With {
				component := pkg.Contract.Components[id]
				if !component.IsCheck() {
					continue
				}
				key := pkg.Name + "\x00" + id
				if at, seen := position[key]; seen {
					if ext.OnFail == contract.OnFailBlock {
						checks[at].OnFail = contract.OnFailBlock
					}
					if ext.OnEmpty != contract.OnEmptySkip {
						checks[at].OnEmpty = ext.OnEmpty
					}
					continue
				}
				position[key] = len(checks)
				checks = append(checks, PlannedCheck{
					Spec:    check.Spec{Package: pkg.Name, PackageDir: pkg.Dir, ID: id, Check: component},
					OnFail:  ext.OnFail,
					OnEmpty: ext.OnEmpty,
				})
			}
		}
	}

	slices.SortStableFunc(checks, func(a, b PlannedCheck) int { return rank(a) - rank(b) })
	return Plan{Address: addr, Checks: checks}
}

// rank orders deterministic checks before model-scored ones, and both before
// the checks that need a person.
func rank(c PlannedCheck) int {
	switch c.Check.Type {
	case contract.TypeJudge:
		return 1
	case contract.TypeApproval:
		return 2
	}
	return 0
}

// UnknownAddresses describes every entry of extends that targets a step f
// does not have. Such entries are legal, so a package written for a richer
// factory still installs, but they never apply and the user should know.
func UnknownAddresses(f *factory.Factory, pkgs []apm.Package) []string {
	var warnings []string
	for _, pkg := range pkgs {
		for i, ext := range pkg.Contract.Extends {
			addr := factory.Address{Loop: ext.Loop, Step: ext.Step}
			if !f.Has(addr) {
				warnings = append(warnings, fmt.Sprintf("package %s: extends %d targets %s, which this factory does not have; it will never apply", pkg.Name, i+1, addr))
			}
		}
	}
	return warnings
}
