// Package view builds what the web UI shows from what the engine gives: the
// factory as a tree, a run with the state of each step, the list of runs. It
// reads only, and it holds no rule of the factory (ADR-0034).
package view

import (
	"strings"

	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Workspace is the workspace that the web API serves.
type Workspace struct {
	Dir string
}

// Factory is the factory of a workspace: its steps as they nest, and what
// the installed packages add to each.
type Factory struct {
	Name  string `json:"name"`
	Entry string `json:"entry"`
	// Valid is false when the workspace does not open. Errors then says why.
	Valid    bool          `json:"valid"`
	Errors   []string      `json:"errors"`
	Warnings []string      `json:"warnings"`
	Steps    []FactoryStep `json:"steps"`
}

// FactoryStep is one step of the factory.
type FactoryStep struct {
	Loop        string `json:"loop"`
	Step        string `json:"step"`
	Description string `json:"description"`
	// RunsLoop names the loop that the step runs. Empty when it runs none.
	RunsLoop string `json:"runs_loop"`
	// PerTask says the step runs its loop once for each task of a plan.
	PerTask bool `json:"per_task"`
	// Agent says a package gives guidance to the step, so an agent starts.
	Agent       bool `json:"agent"`
	MaxAttempts int  `json:"max_attempts"`
	// Session is what the runner settings give an agent session of the step.
	Session SessionLimits `json:"session"`
	// Packages are the packages that extend the step, each with the
	// components it puts there.
	Packages []Package      `json:"packages"`
	Checks   []PlannedCheck `json:"checks"`
	// Steps are the steps of the loop that the step runs.
	Steps []FactoryStep `json:"steps"`
}

// SessionLimits is what the runner settings give one agent session of a
// step.
type SessionLimits struct {
	// Model is empty when the settings name none.
	Model string `json:"model"`
	// BudgetUSD and TimeoutMS limit one session. Zero means no limit.
	BudgetUSD float64 `json:"budget_usd"`
	TimeoutMS int64   `json:"timeout_ms"`
	// Tools are the permission rules the agent is allowed. Protect are the
	// paths the agent must not change, beside the paths of the factory.
	Tools   []string `json:"tools"`
	Protect []string `json:"protect"`
}

// Package is an installed package at one step.
type Package struct {
	Name       string      `json:"name"`
	Components []Component `json:"components"`
}

// Component is one component that a package puts on a step.
type Component struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// PlannedCheck is a check at the gate of a step.
type PlannedCheck struct {
	Package string `json:"package"`
	Check   string `json:"check"`
	Type    string `json:"type"`
	OnFail  string `json:"on_fail"`
}

// Factory opens the workspace and gives its factory. A workspace that does
// not open gives a factory that is not valid, with every error.
func (w Workspace) Factory() Factory {
	f, _ := w.open()
	return f
}

// open gives the factory and what the view of a run needs beside it.
func (w Workspace) open() (Factory, limits) {
	out := Factory{Errors: []string{}, Warnings: []string{}, Steps: []FactoryStep{}}
	sess, err := ops.Open(w.Dir, "")
	if err != nil {
		out.Errors = lines(err)
		return out, limits{}
	}
	out.Name, out.Entry = sess.Factory.Name, sess.Factory.Entry
	out.Warnings = append(out.Warnings, sess.Warnings()...)

	plans, err := sess.Plan()
	if err != nil {
		out.Errors = lines(err)
		return out, limits{}
	}
	cfg, err := sess.Config("")
	if err != nil {
		out.Errors = lines(err)
		return out, limits{}
	}
	byAddr := map[factory.Address]ops.StepPlan{}
	for _, p := range plans {
		byAddr[p.Addr] = p
	}
	var build func(nodes []progress.Node) []FactoryStep
	build = func(nodes []progress.Node) []FactoryStep {
		steps := []FactoryStep{}
		for _, n := range nodes {
			p := byAddr[n.Addr]
			set := cfg.For(n.Addr)
			s := FactoryStep{
				Loop:        n.Addr.Loop,
				Step:        n.Addr.Step,
				Description: p.Def.Description,
				RunsLoop:    n.Loop,
				PerTask:     p.Def.Tasks != "",
				MaxAttempts: set.MaxAttempts,
				Session: SessionLimits{
					Model:     set.Model,
					BudgetUSD: set.BudgetUSD,
					TimeoutMS: set.Timeout.Milliseconds(),
					Tools:     append([]string{}, set.Tools...),
					Protect:   append([]string{}, set.Protect...),
				},
				Checks: []PlannedCheck{},
				Steps:  build(n.Children),
			}
			at := &packages{list: []Package{}}
			if p.Brief != nil {
				s.Agent = len(p.Brief.Instructions)+len(p.Brief.Skills) > 0
				for _, e := range p.Brief.Instructions {
					at.add(e.Package, e.Name, "instruction")
				}
				for _, e := range p.Brief.Skills {
					at.add(e.Package, e.Name, "skill")
				}
				for _, a := range p.Brief.Actions {
					at.add(a.Package, a.Name, a.Component.Type)
				}
			}
			for _, c := range p.Gate.Checks {
				at.add(c.Package, c.ID, c.Check.Type)
				s.Checks = append(s.Checks, PlannedCheck{Package: c.Package, Check: c.ID, Type: c.Check.Type, OnFail: c.OnFail})
			}
			s.Packages = at.list
			steps = append(steps, s)
		}
		return steps
	}
	out.Steps = build(progress.Tree(sess.Factory))
	out.Valid = true
	return out, limits{run: cfg.RunBudget, base: cfg.BudgetUSD, perTask: cfg.BudgetUSDPerTask}
}

// limits is what the runner settings say about the cost of a run.
type limits struct {
	// run gives the limit of a run with this many tasks. Nil when the
	// settings could not be read.
	run func(tasks int) float64
	// base is the limit of a run without tasks, and perTask what each task
	// of a plan adds.
	base, perTask float64
}

// packages collects the components of a step by package, in the order the
// engine loads them.
type packages struct {
	list []Package
}

func (p *packages) add(pkg, id, kind string) {
	for i := range p.list {
		if p.list[i].Name == pkg {
			p.list[i].Components = append(p.list[i].Components, Component{ID: id, Type: kind})
			return
		}
	}
	p.list = append(p.list, Package{Name: pkg, Components: []Component{{ID: id, Type: kind}}})
}

// lines splits an error of the engine into its messages, one per line.
func lines(err error) []string {
	out := []string{}
	for _, l := range strings.Split(err.Error(), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}
