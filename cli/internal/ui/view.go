package ui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/fgc/contract"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Layout of the view.
const (
	maxWidth   = 96 // lines are no wider, also in a wider terminal
	nameWidth  = 14 // column of the step names
	turnsWidth = 10
	costWidth  = 6
	timeWidth  = 7
	gap        = "  "

	// Below these widths of the terminal a column is left out.
	turnsFrom = 72
	costFrom  = 56
	stateFrom = 40

	maxChecks   = 6 // a running gate lists this many checks one by one
	maxFindings = 6 // a digest shows this many findings of one check
	maxRefused  = 3 // a notice names this many refused tool calls
	maxError    = 3 // lines of an error text in a notice
)

// room is how wide a line may be in a terminal of the given width: a margin
// of two cells is left free on the right, as on the left.
func room(width int) int { return max(min(width, maxWidth)-2, 1) }

// fit joins lines and cuts whatever is still wider than the terminal.
func fit(lines []string, width int) string {
	for i, line := range lines {
		if ansi.StringWidth(line) > width {
			lines[i] = ansi.Truncate(line, width, "")
		}
	}
	return strings.Join(lines, "\n")
}

// hang wraps text to the room of a line. The first line starts with lead,
// the others are indented as far as lead is wide.
func hang(lead, text string, lw int, p paint) []string {
	indent := strings.Repeat(" ", width(lead))
	var lines []string
	for i, part := range wrap(text, lw-width(lead)) {
		start := indent
		if i == 0 {
			start = lead
		}
		lines = append(lines, render(cell{start, p}, cell{part, p}))
	}
	return lines
}

// View is the view as text: the header, the tree and the footer while the
// run goes on, and the tree with the end of the run when it is over.
func (m *Model) View(width, height int, now time.Time, st Styles) string {
	lw := room(width)
	lines := m.header(lw, st)
	lines = append(lines, "")

	if m.over() {
		lines = append(lines, m.tree(width, 0, now, st)...)
		if m.Final != nil {
			lines = append(lines, "")
			lines = append(lines, m.end(width, st)...)
		}
		return fit(lines, width)
	}

	// The header, two blank lines, the footer and the line of the cursor
	// are taken; the tree gets the rest.
	rows := 0
	if height > 0 {
		rows = max(height-len(lines)-3, 3)
	}
	lines = append(lines, m.tree(width, rows, now, st)...)
	lines = append(lines, "", m.footer(width, now, st))
	return fit(lines, width)
}

func (m *Model) header(lw int, st Styles) []string {
	left := "factory · " + m.Factory
	right := "run " + m.RunID
	if m.Resumed {
		right += " · resumed"
	}
	var lines []string
	if space := lw - 2 - width(left) - width(right); space >= 2 {
		lines = append(lines, render(cell{"  factory", st.Bold()}, cell{" · " + m.Factory, nil}, cell{strings.Repeat(" ", space), nil}, cell{right, st.Dim()}))
	} else {
		lines = append(lines, render(cell{"  ", nil}, cell{cut(right, lw-2), st.Dim()}))
	}
	if m.Request != "" {
		lines = append(lines, render(cell{"  ", nil}, cell{cut(m.Request, lw-2), st.Dim()}))
	}
	return lines
}

// tree is one line per step, with the detail of the step that works under
// it. When rows is set and the tree needs more lines, the steps that passed
// and the steps to come are each folded into one line.
func (m *Model) tree(width, rows int, now time.Time, st Styles) []string {
	all := make([]int, len(m.Rows))
	for i := range all {
		all[i] = i
	}
	lines := m.rows(all, width, now, st)
	if rows == 0 || len(lines) <= rows {
		return lines
	}

	at := len(m.Rows)
	for i, r := range m.Rows {
		if r.Phase == Agent || r.Phase == Gate {
			at = i
			break
		}
	}
	passed, todo := 0, 0
	var kept []int
	for i, r := range m.Rows {
		switch {
		case i < at && (r.Phase == Passed || r.Phase == Skipped):
			passed++
		case i > at && r.Phase == Todo:
			todo++
		default:
			kept = append(kept, i)
		}
	}
	lines = nil
	if passed > 0 {
		lines = append(lines, render(cell{"  " + glyphPass, st.OK()}, cell{" " + count(passed, "step") + " passed", st.Dim()}))
	}
	lines = append(lines, m.rows(kept, width, now, st)...)
	if todo > 0 {
		lines = append(lines, render(cell{"  " + glyphTodo + " " + count(todo, "step") + " to go", st.Dim()}))
	}
	return lines
}

// rows is the lines of the steps at the given indexes of m.Rows. What a step
// is doing stands under its line. For a step that runs a loop it stands
// under the steps of the loop: its gate comes after them.
func (m *Model) rows(indexes []int, width int, now time.Time, st Styles) []string {
	var lines, held []string
	heldDepth := 0
	for _, i := range indexes {
		r := &m.Rows[i]
		if held != nil && r.Depth <= heldDepth {
			lines, held = append(lines, held...), nil
		}
		line, detail := m.row(r, width, now, st)
		lines = append(lines, line)
		if r.Runs != "" && len(detail) > 0 {
			held, heldDepth = detail, r.Depth
		} else {
			lines = append(lines, detail...)
		}
	}
	return append(lines, held...)
}

// row is the line of one step and, while the run goes on, the lines that
// say what its agent or its gate is doing.
func (m *Model) row(r *Row, termWidth int, now time.Time, st Styles) (string, []string) {
	lw := room(termWidth)
	indent := "  " + strings.Repeat("│ ", r.Depth)

	var right []cell
	metrics := st.Dim()
	if r.active() && r.Phase != Loop {
		metrics = nil
	}
	if termWidth >= turnsFrom {
		turns := ""
		if r.Turns > 0 {
			turns = count(r.Turns, "turn")
		}
		right = append(right, cell{padLeft(turns, turnsWidth), metrics})
	}
	if termWidth >= costFrom {
		cost := ""
		if r.CostUSD > 0 {
			cost = money(r.CostUSD)
		}
		right = append(right, cell{gap + padLeft(cost, costWidth), metrics})
	}
	took := ""
	if t := r.Time(now); t >= 500*time.Millisecond {
		took = clock(t)
	}
	right = append(right, cell{gap + padLeft(took, timeWidth), metrics})
	rightWidth := 0
	for _, c := range right {
		rightWidth += width(c.text)
	}

	lead := []cell{{indent, st.Dim()}}
	if m.Selected != nil && *m.Selected == r.Addr {
		lead = []cell{{glyphCursor + " ", st.boldIn(st.accent)}, {indent[2:], st.Dim()}}
	}
	glyph, glyphPaint, namePaint, statePaint := m.look(r, now, st)
	nameW := min(max(nameWidth-2*r.Depth, 6), max(lw-width(indent)-2-rightWidth-1, 1))
	stateW := 0
	if termWidth >= stateFrom {
		stateW = max(lw-width(indent)-2-nameW-1-rightWidth, 0)
	}
	cells := append(lead,
		cell{glyph + " ", glyphPaint},
		cell{pad(r.Addr.Step, nameW) + " ", namePaint},
		cell{pad(m.state(r), stateW), statePaint},
	)
	line := render(append(cells, right...)...)
	if m.over() {
		return line, nil
	}

	var lines []string
	under := indent + "  "
	switch r.Phase {
	case Agent:
		action := []cell{{under, st.Dim()}, {glyphAction + " ", st.Dim()}}
		if r.Tool == "" {
			action = append(action, cell{"starting", st.Dim()})
		} else {
			tool := cut(r.Tool, lw-width(under)-2)
			action = append(action, cell{tool, nil}, cell{gap + cut(r.Detail, lw-width(under)-2-width(tool)-2), st.Dim()})
		}
		lines = append(lines, render(action...))
	case Gate:
		lines = append(lines, checkLines(r.Checks, under, lw, now, st)...)
	}
	return line, lines
}

// checkLines lists the checks of a running gate. In a gate with many checks
// the ones that passed share a line.
func checkLines(checks []Check, under string, lw int, now time.Time, st Styles) []string {
	var lines []string
	fold := len(checks) > maxChecks
	if fold {
		passed := 0
		for _, c := range checks {
			if c.Status == check.StatusPass {
				passed++
			}
		}
		if passed > 0 {
			lines = append(lines, render(cell{under, st.Dim()}, cell{glyphPass, st.OK()}, cell{fmt.Sprintf(" %d passed", passed), st.Dim()}))
		}
	}
	for _, c := range checks {
		if fold && c.Status == check.StatusPass {
			continue
		}
		room := lw - width(under) - 2
		switch {
		case c.Running:
			name := cut(c.Name, room)
			lines = append(lines, render(cell{under, st.Dim()}, cell{frame(now) + " ", st.Accent()}, cell{name, nil}, cell{cut("   "+c.Type, room-width(name)), st.Dim()}))
		case c.Status == "":
			lines = append(lines, render(cell{under, st.Dim()}, cell{glyphTodo + " " + cut(c.Name, room), st.Dim()}))
		default:
			glyph, p := checkGlyph(c.Status, st)
			lines = append(lines, render(cell{under, st.Dim()}, cell{glyph + " ", p}, cell{cut(c.Name, room), st.Dim()}))
		}
	}
	return lines
}

// frame is the spinner at the given time.
func frame(now time.Time) string {
	return spinner[(now.UnixMilli()/100)%int64(len(spinner))]
}

// look is the glyph of a row and the colours of its glyph, name and state.
func (m *Model) look(r *Row, now time.Time, st Styles) (glyph string, glyphPaint, namePaint, statePaint paint) {
	switch r.Phase {
	case Agent, Gate:
		if m.over() {
			return glyphStopped, st.Warn(), nil, st.Dim()
		}
		return frame(now), st.Accent(), st.Bold(), nil
	case Loop:
		if m.over() {
			return glyphTodo, st.Dim(), st.Dim(), st.Dim()
		}
		return glyphLoop, st.Accent(), st.Bold(), st.Dim()
	case Passed:
		if r.nothingInstalled() {
			return glyphPass, st.Dim(), st.Dim(), st.Dim()
		}
		return glyphPass, st.OK(), nil, st.Dim()
	case Failed:
		return glyphFail, st.Bad(), st.Bold(), st.Bad()
	case Awaiting:
		return glyphWait, st.Warn(), st.Bold(), st.Warn()
	case Skipped:
		return glyphSkipped, st.Dim(), st.Dim(), st.Dim()
	case Interrupted:
		return glyphStopped, st.Warn(), nil, st.Warn()
	}
	return glyphTodo, st.Dim(), st.Dim(), st.Dim()
}

// nothingInstalled says no package gives the step work or checks.
func (r *Row) nothingInstalled() bool {
	return r.Runs == "" && r.Sessions == 0 && r.ChecksPassed == 0 && r.Warnings == 0
}

// state says what a step is doing, or how it ended.
func (m *Model) state(r *Row) string {
	switch r.Phase {
	case Agent:
		if r.Attempt > 1 {
			return fmt.Sprintf("agent · attempt %d of %d", r.Attempt, r.MaxAttempts)
		}
		return "agent"
	case Gate:
		if len(r.Checks) == 0 {
			return "gate"
		}
		ended := 0
		for _, c := range r.Checks {
			if c.Status != "" {
				ended++
			}
		}
		return fmt.Sprintf("gate · %d of %s", ended, count(len(r.Checks), "check"))
	case Loop:
		text := r.Runs + " loop"
		if r.Attempt > 1 {
			text = fmt.Sprintf("%s loop · pass %d of %d", r.Runs, r.Attempt, r.MaxAttempts)
		}
		if r.Task != "" {
			text += " · " + r.Task
		}
		return text
	case Passed:
		var parts []string
		switch {
		case r.ChecksPassed > 0:
			parts = append(parts, count(r.ChecksPassed, "check")+" "+glyphPass)
		case r.nothingInstalled():
			return "nothing installed"
		default:
			parts = append(parts, "no checks")
		}
		if r.Warnings > 0 {
			parts = append(parts, count(r.Warnings, "warning"))
		}
		switch {
		case r.Tries > 1 && r.Runs != "":
			parts = append(parts, fmt.Sprintf("%d passes", r.Tries))
		case r.Tries > 1:
			parts = append(parts, count(r.Tries, "attempt"))
		}
		return strings.Join(parts, " · ")
	case Failed:
		return r.Reason
	case Awaiting:
		return "waits for approval"
	case Skipped:
		return "skipped"
	case Interrupted:
		return "interrupted"
	}
	return ""
}

func (m *Model) footer(termWidth int, now time.Time, st Styles) string {
	lw := room(termWidth)
	done, total := m.Progress()

	barWidth := 0
	switch {
	case termWidth >= turnsFrom:
		barWidth = 24
	case termWidth >= costFrom:
		barWidth = 14
	}
	cells := []cell{{"  ", nil}}
	if barWidth > 0 && total > 0 {
		filled := barWidth * done / total
		rest := barWidth - filled
		head := ""
		if rest > 0 {
			head, rest = barHead, rest-1
		}
		cells = append(cells, cell{strings.Repeat(barDone, filled) + head, st.Accent()}, cell{strings.Repeat(barRest, rest) + gap, st.Dim()})
	}
	left := lw - 2 - barWidth - 2
	if barWidth == 0 {
		left = lw - 2
	}
	if m.Stopping {
		return render(append(cells, cell{cut("stopping"+ellipsis, left), st.Warn()})...)
	}

	steps := fmt.Sprintf("%d of %d", done, total)
	if termWidth >= turnsFrom {
		steps += " steps"
	}
	cost, costPaint := money(m.CostUSD), paint(nil)
	if m.BudgetUSD > 0 {
		cost += " of " + money(m.BudgetUSD)
		if m.CostUSD >= 0.8*m.BudgetUSD {
			costPaint = st.Warn()
		}
	}
	elapsed := clock(now.Sub(m.Started))
	if text := steps + " · " + cost + " · " + elapsed; width(text) > left {
		return render(append(cells, cell{cut(text, left), nil})...)
	}
	return render(append(cells, cell{steps + " · ", nil}, cell{cost, costPaint}, cell{" · " + elapsed, st.Dim()})...)
}

// Notice is what stays in the scrollback for one event of the run: a failed
// gate, an agent that failed, refused tool calls, a loop that was sent back.
// Most events have none, and the result is empty.
func (m *Model) Notice(event progress.Event, termWidth int, st Styles) string {
	lw := room(termWidth)
	var lines []string
	switch e := event.(type) {
	case progress.GateFinished:
		lines = m.digest(e, lw, st)

	case progress.AgentFinished:
		if e.Err != nil && !e.Stopped {
			title := fmt.Sprintf("agent of %s failed · attempt %d of %d", e.Addr, e.Attempt, e.MaxAttempts)
			if e.Attempt < e.MaxAttempts {
				title += " · the retry gets the error"
			}
			lines = append(lines, hang("  "+glyphFail+" ", title, lw, st.boldIn(st.bad))...)
			text := wrap(e.Err.Error(), lw-4)
			if len(text) > maxError {
				text = append(text[:maxError-1], cut(text[maxError-1]+" "+text[maxError], lw-4))
			}
			for _, line := range text {
				lines = append(lines, render(cell{"    " + line, st.Dim()}))
			}
		}
		if n := len(e.Refused); n > 0 {
			lines = append(lines, hang("  "+glyphWarn+" ", fmt.Sprintf("%s · %s refused", e.Addr, count(n, "tool call")), lw, st.Warn())...)
			for _, call := range e.Refused[:min(n, maxRefused)] {
				lines = append(lines, render(cell{"      " + cut(call, lw-6), st.Dim()}))
			}
			if n > maxRefused {
				lines = append(lines, render(cell{fmt.Sprintf("      %s %d more in run.json", ellipsis, n-maxRefused), st.Dim()}))
			}
		}

	case progress.ToolsDenied:
		text := fmt.Sprintf("%s · runner.yaml denies tools that its guidance needs: %s", e.Addr, strings.Join(e.Tools, ", "))
		lines = hang("  "+glyphWarn+" ", text, lw, st.Warn())

	case progress.LoopStarted:
		if e.Pass > 1 {
			text := fmt.Sprintf("%s loop · pass %d of %d · sent back by gate %s", e.Loop, e.Pass, e.MaxPasses, e.Addr)
			lines = hang("  "+glyphAgain+" ", text, lw, st.Warn())
		}
	}
	return fit(lines, termWidth)
}

// digest is the short form of a gate result that did not simply pass: the
// checks that failed first, one line per finding.
func (m *Model) digest(e progress.GateFinished, lw int, st Styles) []string {
	failed := e.Result.Status == gate.StatusFail
	warnings := 0
	for _, c := range e.Result.Checks {
		if c.Status == check.StatusWarn || (c.Status == check.StatusError && c.OnFail != contract.OnFailBlock) {
			warnings++
		}
	}
	if !failed && warnings == 0 {
		return nil
	}

	var lines []string
	if failed {
		title := fmt.Sprintf("gate %s failed", e.Addr)
		row := m.Row(e.Addr)
		loop := row != nil && row.Runs != ""
		if e.Attempt > 0 && e.MaxAttempts > 0 {
			word := "attempt"
			if loop {
				word = "pass"
			}
			title += fmt.Sprintf(" · %s %d of %d", word, e.Attempt, e.MaxAttempts)
		}
		switch e.Next {
		case progress.NextRetry:
			title += " · findings go back to the agent"
		case progress.NextLoop:
			title += fmt.Sprintf(" · the %s loop runs again", row.Runs)
		case progress.NextBack:
			title += fmt.Sprintf(" · the run goes back to step %s", e.Back)
		}
		lines = hang("  "+glyphFail+" ", title, lw, st.boldIn(st.bad))
	} else {
		lines = hang("  "+glyphWarn+" ", fmt.Sprintf("gate %s passed with %s", e.Addr, count(warnings, "warning")), lw, st.boldIn(st.warn))
	}
	lines = append(lines, "")

	listed, passed, skipped := sorted(e.Result, failed)
	// The names of the checks are a column, with what each check says
	// beside it. Where a line has no room for both, that goes under the name.
	nameW, infoW := 0, 0
	for _, c := range listed {
		nameW = max(nameW, width(c.Package+"/"+c.Check))
		infoW = max(infoW, width(checkInfo(c, true)))
	}
	beside := 6+nameW+2+infoW <= lw
	for _, c := range listed {
		glyph, p := checkGlyph(c.Status, st)
		name, info := c.Package+"/"+c.Check, checkInfo(c, true)
		if beside {
			lines = append(lines, render(cell{"    " + glyph + " ", p}, cell{pad(name, nameW), nil}, cell{gap + info, st.Dim()}))
		} else {
			lines = append(lines, render(cell{"    " + glyph + " ", p}, cell{cut(name, lw-6), nil}))
			lines = append(lines, render(cell{"      " + cut(info, lw-6), st.Dim()}))
		}
		if c.Status == check.StatusPass {
			continue
		}
		if c.Error != "" {
			text := wrap(c.Error, lw-8)
			for _, line := range text[:min(len(text), maxError)] {
				lines = append(lines, render(cell{"        " + line, st.Dim()}))
			}
		}
		shown, hidden := 0, map[string]bool{}
		for _, group := range byFile(c.Findings) {
			if shown < maxFindings && group.path != "" {
				lines = append(lines, render(cell{"        " + cutLeft(group.path, lw-8), nil}))
			}
			for _, f := range group.findings {
				if shown >= maxFindings {
					hidden[group.path] = true
					continue
				}
				shown++
				text := f.Message
				if f.Line > 0 {
					text = fmt.Sprintf("%d: %s", f.Line, text)
				}
				lines = append(lines, render(cell{"          " + cut(oneLine(text), lw-10), st.Dim()}))
			}
		}
		if more := len(c.Findings) - shown; more > 0 {
			lines = append(lines, render(cell{fmt.Sprintf("        %s %d more in %s", ellipsis, more, count(len(hidden), "file")), st.Dim()}))
		}
	}
	if passed > 0 || skipped > 0 {
		var parts []string
		if passed > 0 {
			word := "passed"
			if len(listed) > 0 {
				word = "more " + plural(passed, "check") + " passed"
				parts = append(parts, fmt.Sprintf("%d %s", passed, word))
			} else {
				parts = append(parts, count(passed, "check")+" passed")
			}
		}
		if skipped > 0 {
			parts = append(parts, fmt.Sprintf("%d skipped", skipped))
		}
		glyph, p := glyphPass, st.OK()
		if passed == 0 {
			glyph, p = glyphSkipped, st.Dim()
		}
		lines = append(lines, render(cell{"    " + glyph + " ", p}, cell{cut(strings.Join(parts, " · "), lw-6), st.Dim()}))
	}
	lines = append(lines, "")
	lines = append(lines, hang("    ", "all findings in full:  factory status --findings", lw, st.Dim())...)
	return lines
}

func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

// oneLine puts a text of several lines on one.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// sorted puts the checks of a result in the order a person reads them: the
// ones that could not run, that failed, that warn, that wait. With notes,
// the passed checks that have findings follow. The rest is counted.
func sorted(result gate.Result, notes bool) (listed []gate.CheckResult, passed, skipped int) {
	for _, status := range []check.Status{check.StatusError, check.StatusFail, check.StatusWarn, check.StatusPending} {
		for _, c := range result.Checks {
			if c.Status == status {
				listed = append(listed, c)
			}
		}
	}
	for _, c := range result.Checks {
		switch {
		case c.Status == check.StatusPass && notes && len(c.Findings) > 0:
			listed = append(listed, c)
		case c.Status == check.StatusPass:
			passed++
		case c.Status == check.StatusSkipped:
			skipped++
		}
	}
	return listed, passed, skipped
}

func checkGlyph(status check.Status, st Styles) (string, paint) {
	switch status {
	case check.StatusPass:
		return glyphPass, st.OK()
	case check.StatusFail, check.StatusError:
		return glyphFail, st.Bad()
	case check.StatusWarn:
		return glyphWarn, st.Warn()
	case check.StatusPending:
		return glyphWait, st.Warn()
	}
	return glyphSkipped, st.Dim()
}

// checkInfo says what kind of check it is and how it ended: its type, the
// score of a judge beside the score it needs and, with counted, how many
// findings it has.
func checkInfo(c gate.CheckResult, counted bool) string {
	parts := []string{c.Type}
	if c.Score != nil {
		score := fmt.Sprintf("%.2f", *c.Score)
		if c.Threshold != nil {
			score += fmt.Sprintf(", needs %.2f", *c.Threshold)
		}
		parts = append(parts, score)
	}
	switch {
	case c.Status == check.StatusError:
		parts = append(parts, "could not run")
	case c.Status == check.StatusPending:
		parts = append(parts, "waits for a person")
	case counted && len(c.Findings) > 0 && c.Status == check.StatusPass:
		parts = append(parts, count(len(c.Findings), "note"))
	case counted && len(c.Findings) > 0:
		parts = append(parts, count(len(c.Findings), "finding"))
	}
	return strings.Join(parts, " · ")
}

// fileGroup is the findings of one file, in the order of the report.
type fileGroup struct {
	path     string
	findings []check.Finding
}

// byFile groups findings by the file they are about, in the order the files
// first appear.
func byFile(findings []check.Finding) []fileGroup {
	var groups []fileGroup
	at := map[string]int{}
	for _, f := range findings {
		i, seen := at[f.Artifact]
		if !seen {
			i = len(groups)
			at[f.Artifact] = i
			groups = append(groups, fileGroup{path: f.Artifact})
		}
		groups[i].findings = append(groups[i].findings, f)
	}
	return groups
}

// Findings is a gate result in full: every finding of every check, wrapped
// to the width, grouped by file and by the criterion or rule it belongs to.
func Findings(result gate.Result, termWidth int, st Styles) string {
	return fit(findings(result, room(termWidth), st), termWidth)
}

func findings(result gate.Result, lw int, st Styles) []string {
	var lines []string
	listed, _, _ := sorted(result, true)
	for _, c := range listed {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		glyph, p := checkGlyph(c.Status, st)
		name := cut(c.Package+"/"+c.Check, lw-4)
		lines = append(lines, render(cell{"  " + glyph + " ", p}, cell{name, st.Bold()}, cell{cut("   "+checkInfo(c, false), lw-4-width(name)), st.Dim()}))
		for _, line := range wrap(c.Error, lw-4) {
			lines = append(lines, render(cell{"    " + line, nil}))
		}
		for _, group := range byFile(c.Findings) {
			lines = append(lines, "")
			if group.path != "" {
				lines = append(lines, render(cell{"    " + cutLeft(group.path, lw-4), st.Accent()}))
			}
			label := ""
			for _, f := range group.findings {
				if l := f.Criterion + f.Rule; l != "" && l != label {
					label = l
					lines = append(lines, render(cell{"    " + glyphBullet + " ", st.Dim()}, cell{cut(label, lw-6), st.Bold()}))
				}
				text := f.Message
				if f.Line > 0 {
					text = fmt.Sprintf("line %d: %s", f.Line, text)
				}
				for _, line := range wrap(text, lw-6) {
					lines = append(lines, render(cell{"      " + line, nil}))
				}
			}
		}
	}
	if len(lines) == 0 {
		lines = append(lines, render(cell{"  no findings", st.Dim()}))
	}
	return lines
}

// end is the block under the tree of a run that is over: how it ended and
// what to type next.
func (m *Model) end(termWidth int, st Styles) []string {
	lw := room(termWidth)
	run := m.Final
	resume := "factory produce --resume " + run.ID
	var lines []string
	next := func(label, text string) {
		lines = append(lines, hang("    "+pad(label, 8), text, lw, nil)...)
	}

	if addr, found := m.first(Failed); run.Status == journal.Failed && found && run.Reason == journal.ReasonGate {
		if result, _ := m.lastGate(addr); result != nil {
			lines = append(lines, findings(*result, lw, st)...)
			lines = append(lines, "")
		}
	}
	lines = append(lines, m.outcome(lw, st)...)

	switch run.Status {
	case journal.Awaiting:
		lines = append(lines, "")
		next("next", "factory approve")
		next("then", resume)
		next("reject", `factory approve --reject --reason "..."`)

	case journal.Failed:
		lines = append(lines, "")
		advice := "repair the findings"
		switch {
		case run.Reason == journal.ReasonIntegrity:
			advice = "restore the files, for example with `apm install`"
		case run.Reason == journal.ReasonBudget:
			advice = "raise budget_usd in runner.yaml"
		case strings.Contains(run.Message, "no installed package gives guidance"):
			advice = "repair the findings by hand, or install a package that extends the step"
		}
		next("next", advice+", then")
		next("", resume)

	case journal.Stopped:
		next("next", resume)
	}
	return lines
}

// outcome says how the run ended: the verdict, what it cost and where its
// record is.
func (m *Model) outcome(lw int, st Styles) []string {
	run := m.Final
	cost := money(run.CostUSD)
	var lines []string

	switch run.Status {
	case journal.Completed:
		done, _ := m.Progress()
		parts := []string{count(done, "step"), count(m.Sessions, "agent session"), cost}
		var took time.Duration
		for _, r := range m.Rows {
			took += r.Elapsed
		}
		if took > 0 {
			parts = append(parts, clock(took))
		}
		lines = append(lines, title(glyphPass+" completed", strings.Join(parts, " · "), lw, st.boldIn(st.ok))...)
		lines = append(lines, record(m.dir(""), lw, st))

	case journal.Awaiting:
		addr, _ := m.first(Awaiting)
		lines = append(lines, hang("  ", fmt.Sprintf("%s waits for approval at %s · %s so far", glyphWait, addr, cost), lw, st.boldIn(st.warn))...)
		if result, _ := m.lastGate(addr); result != nil {
			for _, c := range result.Checks {
				if c.Status != check.StatusPending {
					continue
				}
				text := c.Package + "/" + c.Check
				if len(c.Findings) > 0 {
					text += " · " + c.Findings[0].Message
				}
				lines = append(lines, hang("    ", text, lw, st.Dim())...)
			}
		}

	case journal.Failed:
		addr, found := m.first(Failed)
		_, dir := m.lastGate(addr)
		head := glyphFail + " failed"
		if found {
			head += " at " + addr.String()
		}
		lines = append(lines, hang("  ", head+" · "+cost, lw, st.boldIn(st.bad))...)
		lines = append(lines, hang("    ", run.Message, lw, nil)...)
		lines = append(lines, record(m.dir(dir), lw, st))

	case journal.Stopped:
		what := run.Message
		if what == "" {
			what = "stopped"
		}
		lines = append(lines, hang("  ", glyphStopped+" "+what+" · "+cost, lw, st.boldIn(st.warn))...)

	default:
		done, total := m.Progress()
		lines = append(lines, hang("  ", fmt.Sprintf("%s %s · %d of %s · %s", glyphLoop, run.Status, done, count(total, "step"), cost), lw, st.Accent())...)
	}
	return lines
}

// title is a verdict in bold with what belongs to it beside it, or under it
// when the line has no room.
func title(verdict, detail string, lw int, p paint) []string {
	if 2+width(verdict)+3+width(detail) <= lw {
		return []string{render(cell{"  " + verdict, p}, cell{"   " + detail, nil})}
	}
	return append([]string{render(cell{"  " + cut(verdict, lw-2), p})}, hang("    ", detail, lw, nil)...)
}

func record(dir string, lw int, st Styles) string {
	return render(cell{"    record  ", st.Dim()}, cell{cutLeft(dir, lw-12), nil})
}

// dir is the directory of the run's record, or of one attempt in it, as a
// person would type it from where they are.
func (m *Model) dir(attempt string) string {
	dir := filepath.Join(m.Final.Dir, attempt)
	if m.Base != "" {
		if rel, err := filepath.Rel(m.Base, dir); err == nil && filepath.IsLocal(rel) {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(dir)
}

// first finds the first step in the given phase.
func (m *Model) first(phase Phase) (factory.Address, bool) {
	for _, r := range m.Rows {
		if r.Phase == phase {
			return r.Addr, true
		}
	}
	return factory.Address{}, false
}

// lastGate is the newest gate result of the step at addr in the record, and
// the directory of its attempt.
func (m *Model) lastGate(addr factory.Address) (*gate.Result, string) {
	if m.Final == nil {
		return nil, ""
	}
	for _, a := range slices.Backward(m.Final.Attempts) {
		if a.Loop == addr.Loop && a.Step == addr.Step && a.Gate != nil {
			return a.Gate, a.Dir
		}
	}
	return nil, ""
}

// Heading is the line above the findings of a gate result: the gate and
// its verdict.
func Heading(result gate.Result, st Styles) string {
	glyph, p := glyphPass, st.boldIn(st.ok)
	verdict := "passed"
	switch result.Status {
	case gate.StatusFail:
		glyph, p, verdict = glyphFail, st.boldIn(st.bad), "failed"
	case gate.StatusPending:
		glyph, p, verdict = glyphWait, st.boldIn(st.warn), "waits for approval"
	}
	return render(cell{fmt.Sprintf("  %s gate %s/%s %s", glyph, result.Loop, result.Step, verdict), p})
}
