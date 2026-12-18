package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/progress"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// plan is the factory as it is assembled: its steps as a tree, and for the
// step under the cursor what each installed package adds to it. The gate of
// a step can be run from here.
type plan struct {
	session *ops.Session

	loaded bool
	err    error
	steps  map[factory.Address]ops.StepPlan
	rows   []planRow
	cursor int

	// cancel stops the gate that runs, and running names its step.
	cancel  context.CancelFunc
	running *factory.Address
}

// planRow is one step in the tree.
type planRow struct {
	addr  factory.Address
	depth int
	// runs is the loop the step runs, when it runs one.
	runs string
}

type planLoaded struct {
	steps []ops.StepPlan
	err   error
}

type gateDone struct {
	addr   factory.Address
	result gate.Result
}

func (p *plan) crumb() string       { return "Factory" }
func (p *plan) typing() bool        { return false }
func (p *plan) command(*App) string { return "factory plan" }
func (p *plan) busy() bool          { return p.running != nil }

func (p *plan) halt() {
	if p.cancel != nil {
		p.cancel()
	}
}

func (p *plan) enter(*App) tea.Cmd {
	if p.loaded {
		return nil
	}
	session := p.session
	return func() tea.Msg {
		steps, err := session.Plan()
		return planLoaded{steps: steps, err: err}
	}
}

func (p *plan) layout(nodes []progress.Node, depth int) {
	for _, n := range nodes {
		p.rows = append(p.rows, planRow{addr: n.Addr, depth: depth, runs: n.Loop})
		p.layout(n.Children, depth+1)
	}
}

func (p *plan) update(a *App, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case planLoaded:
		p.loaded, p.err = true, msg.err
		p.steps = map[factory.Address]ops.StepPlan{}
		for _, s := range msg.steps {
			p.steps[s.Addr] = s
		}
		p.rows = nil
		p.layout(progress.Tree(p.session.Factory), 0)

	case gateDone:
		if p.running == nil || *p.running != msg.addr {
			return nil
		}
		p.running, p.cancel = nil, nil
		if a.top() != screen(p) {
			return nil
		}
		result := msg.result
		return a.push(&pager{
			title:    "gate " + msg.addr.String(),
			pipeline: fmt.Sprintf("factory gate --loop %s --step %s", msg.addr.Loop, msg.addr.Step),
			lines:    func(a *App, w int) []string { return ui.GateReport(result, w, a.st) },
		})

	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			p.cursor = max(p.cursor-1, 0)
		case "down", "j":
			p.cursor = max(min(p.cursor+1, len(p.rows)-1), 0)
		case "home":
			p.cursor = 0
		case "end", "G":
			p.cursor = max(len(p.rows)-1, 0)
		case "g", "enter":
			return p.runGate(a)
		case "esc", "left", "h", "backspace":
			if p.running != nil {
				p.halt()
				p.running, p.cancel = nil, nil
			}
			return a.pop()
		}
	}
	return nil
}

// runGate runs the gate of the step under the cursor. A gate with a judge
// asks first: a judge is a model, and it costs money.
func (p *plan) runGate(a *App) tea.Cmd {
	if p.running != nil || p.cursor >= len(p.rows) {
		return nil
	}
	addr := p.rows[p.cursor].addr
	checks := p.steps[addr].Gate
	run := func() tea.Cmd {
		ctx, cancel := context.WithCancel(context.Background())
		p.running, p.cancel = &addr, cancel
		workspace, runners := p.session.Workspace, a.opts.Engine.Runners()
		return func() tea.Msg {
			defer cancel()
			return gateDone{addr: addr, result: gate.Run(ctx, workspace, checks, runners)}
		}
	}
	judges := 0
	for _, c := range checks.Checks {
		if c.Check.Type == contract.TypeJudge {
			judges++
		}
	}
	if judges == 0 {
		return run()
	}
	which := "which uses"
	if judges > 1 {
		which = "which use"
	}
	a.confirm(fmt.Sprintf("The gate of %s has %s, %s your Claude account. Run it?", addr, ui.Count(judges, "judge"), which), run)
	return nil
}

func (p *plan) hints(*App) []hint {
	return []hint{
		{keys: "↑↓", long: "↑↓ or j k", what: "step"},
		{keys: "g", long: "g or enter", what: "run the gate"},
		{keys: "esc", what: "back"},
	}
}

func (p *plan) view(a *App, w, h int) []string {
	st := a.st
	switch {
	case !p.loaded:
		return []string{st.Dim().On("  reading the factory" + ui.Ellipsis)}
	case p.err != nil:
		lines := []string{st.Bad().On("  " + ui.GlyphFail + " the plan of the factory cannot be resolved")}
		for _, line := range ui.Wrap(p.err.Error(), w-6) {
			lines = append(lines, "    "+line)
		}
		return lines
	case len(p.rows) == 0:
		return []string{"  This factory has no steps."}
	}

	var tree []string
	for i, row := range p.rows {
		lead := "  "
		if i == p.cursor {
			lead = st.Accent().On(ui.GlyphCursor) + " "
		}
		name := row.addr.Step
		if i == p.cursor {
			name = st.Bold().On(name)
		}
		line := "  " + lead + st.Dim().On(strings.Repeat("│ ", row.depth)) + name
		switch {
		case p.running != nil && *p.running == row.addr:
			line += "  " + st.Accent().On(ui.Spinner(a.now())+" the gate runs")
		case row.runs != "":
			line += st.Dim().On("  " + row.runs + " loop")
		}
		tree = append(tree, line)
	}

	addr := p.rows[p.cursor].addr
	if w < sideFrom {
		// Under each other: the steps around the cursor get half of the
		// screen at most, so that the detail stays in sight.
		detail := p.detail(a, addr, w)
		from, to := window(len(tree), p.cursor, max(min(h-len(detail)-1, len(tree)), h/2))
		lines := append(tree[from:to:to], "")
		return append(lines, detail...)
	}
	left := 34
	from, to := window(len(tree), p.cursor, h)
	tree = tree[from:to]
	detail := p.detail(a, addr, w-left-3)
	var lines []string
	for i := 0; i < min(max(len(tree), len(detail)), h); i++ {
		l, r := "", ""
		if i < len(tree) {
			l = tree[i]
		}
		if i < len(detail) {
			r = detail[i]
		}
		lines = append(lines, ui.Pad(l, left)+st.Dim().On(" │ ")+r)
	}
	return lines
}

// detail says what the step at addr is, what the installed packages give
// to its agent, and which checks run at its gate.
func (p *plan) detail(a *App, addr factory.Address, w int) []string {
	st := a.st
	s := p.steps[addr]
	lines := []string{st.Bold().On("  " + ui.Cut(addr.String(), w-2))}
	for _, line := range ui.Wrap(s.Def.Description, w-2) {
		lines = append(lines, "  "+line)
	}
	if len(s.Def.Requires) > 0 {
		lines = append(lines, st.Dim().On("  requires  ")+ui.Cut(strings.Join(s.Def.Requires, ", "), w-12))
	}
	if s.Def.Loop != "" {
		lines = append(lines, st.Dim().On("  "+ui.Cut("runs the "+s.Def.Loop+" loop before its own gate", w-2)))
	}

	entry := func(kind, name, note string) string {
		line := "    " + st.Dim().On(ui.Pad(kind, 13)) + ui.Cut(name, max(w-17-ui.Width(note)-2, 8))
		if note != "" {
			line += st.Dim().On("  " + note)
		}
		return line
	}

	nothing := s.Brief == nil || len(s.Brief.Skills)+len(s.Brief.Instructions) == 0
	if nothing && len(s.Gate.Checks) == 0 {
		return append(lines, "", st.Dim().On("  "+ui.Cut("no package extends this step", w-2)))
	}

	lines = append(lines, "", st.Dim().On("  guidance"))
	if nothing {
		lines = append(lines, st.Dim().On("    "+ui.Cut("none: no agent starts", w-4)))
	} else {
		for _, e := range s.Brief.Skills {
			lines = append(lines, entry("skill", e.Package+"/"+e.Name, ""))
		}
		for _, e := range s.Brief.Instructions {
			lines = append(lines, entry("instruction", e.Package+"/"+e.Name, ""))
		}
		if len(s.Brief.Tools) > 0 {
			for i, line := range ui.Wrap(strings.Join(s.Brief.Tools, ", "), max(w-17, 8)) {
				kind := ""
				if i == 0 {
					kind = "tools"
				}
				lines = append(lines, "    "+st.Dim().On(ui.Pad(kind, 13)+line))
			}
		}
	}

	lines = append(lines, "", st.Dim().On("  gate"))
	if len(s.Gate.Checks) == 0 {
		return append(lines, st.Dim().On("    "+ui.Cut("no checks: the gate passes", w-4)))
	}
	for _, c := range s.Gate.Checks {
		lines = append(lines, entry(c.Check.Type, c.Package+"/"+c.ID, c.OnFail))
	}
	return lines
}
