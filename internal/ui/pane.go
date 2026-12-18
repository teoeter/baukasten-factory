package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// The functions in this file give the parts of the view one by one, for a
// screen that lays them out itself: the workbench puts the tree beside the
// detail of the step a person selected.

// Head is the lines above the tree: the factory, the run and its request.
func (m *Model) Head(termWidth int, st Styles) []string {
	return m.header(room(termWidth), st)
}

// Steps is the tree in full: one line per step, with what the step that
// works is doing under it. The selected step has the cursor.
func (m *Model) Steps(termWidth int, now time.Time, st Styles) []string {
	return strings.Split(fit(m.tree(termWidth, 0, now, st), termWidth), "\n")
}

// Foot is the line under the tree while the run goes on: how far it is, what
// it cost and how long it takes.
func (m *Model) Foot(termWidth int, now time.Time, st Styles) string {
	return fit([]string{m.footer(termWidth, now, st)}, termWidth)
}

// Outcome says how the run ended and where its record is. It is nil while
// the run goes on. What to do next is left to the screen that shows it.
func (m *Model) Outcome(termWidth int, st Styles) []string {
	if m.Final == nil {
		return nil
	}
	return strings.Split(fit(m.outcome(room(termWidth), st), termWidth), "\n")
}

// Detail is everything the view knows about the step at addr: what it does
// now, its newest gate result with every finding, and the report of its
// agent. It is nil for a step the factory does not have.
func (m *Model) Detail(addr factory.Address, termWidth int, now time.Time, st Styles) []string {
	r := m.Row(addr)
	if r == nil {
		return nil
	}
	lw := room(termWidth)
	lines := []string{render(cell{"  " + cut(addr.String(), lw-2), st.Bold()})}

	parts := []string{}
	if state := m.state(r); state != "" {
		parts = append(parts, state)
	}
	if r.Turns > 0 {
		parts = append(parts, count(r.Turns, "turn"))
	}
	if r.CostUSD > 0 {
		parts = append(parts, money(r.CostUSD))
	}
	if t := r.Time(now); t >= 500*time.Millisecond {
		parts = append(parts, clock(t))
	}
	if len(parts) == 0 {
		parts = append(parts, "not started")
	}
	lines = append(lines, hang("  ", strings.Join(parts, " · "), lw, st.Dim())...)

	if !m.over() {
		switch r.Phase {
		case Agent:
			if r.Tool != "" {
				tool := cut(r.Tool, lw-4)
				lines = append(lines, "", render(cell{"  " + glyphAction + " ", st.Dim()}, cell{tool, nil}, cell{gap + cut(r.Detail, lw-4-width(tool)-2), st.Dim()}))
			}
		case Gate:
			lines = append(lines, "")
			lines = append(lines, checkLines(r.Checks, "  ", lw, now, st)...)
		}
	}

	if last := m.LastGate(addr); last != nil {
		lines = append(lines, "")
		lines = append(lines, gateLines(*last, lw, st)...)
	}

	if report := m.reports[addr]; report != "" {
		lines = append(lines, "", render(cell{"  report", st.Dim()}))
		for _, paragraph := range strings.Split(report, "\n") {
			if strings.TrimSpace(paragraph) == "" {
				continue
			}
			lines = append(lines, hang("  ", paragraph, lw, nil)...)
		}
	}
	return strings.Split(fit(lines, termWidth), "\n")
}

// gateLines is one gate result in full: its verdict, every finding, and the
// checks that passed without one.
func gateLines(g GateRun, lw int, st Styles) []string {
	glyph, p, verdict := glyphPass, st.boldIn(st.ok), "gate passed"
	switch g.Result.Status {
	case gate.StatusFail:
		glyph, p, verdict = glyphFail, st.boldIn(st.bad), "gate failed"
		if g.Attempt > 0 && g.MaxAttempts > 0 {
			verdict += fmt.Sprintf(" · attempt %d of %d", g.Attempt, g.MaxAttempts)
		}
	case gate.StatusPending:
		glyph, p, verdict = glyphWait, st.boldIn(st.warn), "gate waits for approval"
	}
	if len(g.Result.Checks) == 0 {
		verdict += " · no checks"
	}
	lines := hang("  "+glyph+" ", verdict, lw, p)

	listed, _, skipped := sorted(g.Result, true)
	if len(listed) > 0 {
		lines = append(lines, "")
		lines = append(lines, findings(g.Result, lw, st)...)
		lines = append(lines, "")
	}
	for _, c := range g.Result.Checks {
		if c.Status != check.StatusPass || len(c.Findings) > 0 {
			continue
		}
		name := cut(c.Package+"/"+c.Check, lw-4)
		lines = append(lines, render(cell{"  " + glyphPass + " ", st.OK()}, cell{name, nil}, cell{cut("   "+checkInfo(c, false), lw-4-width(name)), st.Dim()}))
	}
	if skipped > 0 {
		lines = append(lines, render(cell{"  " + glyphSkipped + " " + count(skipped, "check") + " skipped", st.Dim()}))
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// The text functions of the view, for a screen that writes lines of its own
// beside it.

// Width is how many cells of the terminal text takes.
func Width(text string) int { return width(text) }

// Cut shortens text to w cells and marks the cut with an ellipsis.
func Cut(text string, w int) string { return cut(text, w) }

// CutLeft shortens text to w cells from the left, as for a path.
func CutLeft(text string, w int) string { return cutLeft(text, w) }

// Pad fills text with blanks to w cells, or cuts it to w cells.
func Pad(text string, w int) string { return pad(text, w) }

// PadLeft puts blanks before text until it is w cells wide.
func PadLeft(text string, w int) string { return padLeft(text, w) }

// Wrap breaks text into lines of at most w cells, at blanks.
func Wrap(text string, w int) []string { return wrap(text, w) }

// Clock writes a duration as a person reads it: 31s, 1m 50s, 1h 02m.
func Clock(d time.Duration) string { return clock(d) }

// Money writes an amount of US dollars.
func Money(usd float64) string { return money(usd) }

// Count writes n with the singular or the plural of a noun.
func Count(n int, noun string) string { return count(n, noun) }

// Spinner is the frame of the spinner at the given time.
func Spinner(now time.Time) string { return frame(now) }

// RunMark is the glyph of a run in the given status of the journal, and the
// word a person reads for it.
func RunMark(status string, st Styles) (glyph, word string, p paint) {
	switch status {
	case journal.Completed:
		return glyphPass, "completed", st.OK()
	case journal.Failed:
		return glyphFail, "failed", st.Bad()
	case journal.Awaiting:
		return glyphWait, "waits for approval", st.Warn()
	case journal.Stopped:
		return glyphStopped, "stopped", st.Warn()
	}
	// The record says the run goes on, and nobody takes it through the
	// factory: the command that did was ended from outside.
	return glyphStopped, "interrupted", st.Warn()
}

// The glyphs a screen needs beside the view.
const (
	GlyphCursor = glyphCursor
	GlyphPass   = glyphPass
	GlyphFail   = glyphFail
	GlyphWarn   = glyphWarn
	GlyphWait   = glyphWait
	GlyphTodo   = glyphTodo
	GlyphLoop   = glyphLoop
	Ellipsis    = ellipsis
)

// GateReport is one gate result in full: its verdict, every finding, and
// the checks that passed without one.
func GateReport(result gate.Result, termWidth int, st Styles) []string {
	return strings.Split(fit(gateLines(GateRun{Result: result}, room(termWidth), st), termWidth), "\n")
}
