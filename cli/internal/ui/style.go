package ui

import (
	"charm.land/lipgloss/v2"
)

// The glyphs of the view. A glyph and a word carry every status; colour
// only repeats it.
const (
	glyphTodo    = "○"
	glyphLoop    = "◐"
	glyphPass    = "✓"
	glyphFail    = "✗"
	glyphWait    = "⏸"
	glyphWarn    = "⚠"
	glyphAgain   = "↻"
	glyphStopped = "■"
	glyphSkipped = "–"
	glyphAction  = "⎿"
	glyphBullet  = "●"
	glyphCursor  = "❯"
	barDone      = "━"
	barHead      = "╸"
	barRest      = "─"
	ellipsis     = "…"
)

// spinner is shown where an agent or a check works. It moves ten times a
// second.
var spinner = [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Styles colours the text of the view. Only the sixteen named colours of the
// terminal are used, so its theme decides the shades.
type Styles struct {
	plain                                  bool
	dim, accent, ok, bad, warn, bold, head lipgloss.Style
}

// Plain is the view without colour: for NO_COLOR, and for tests that compare
// text.
func Plain() Styles { return Styles{plain: true} }

// Colours is the view in colour.
func Colours() Styles {
	return Styles{
		dim:    lipgloss.NewStyle().Faint(true),
		accent: lipgloss.NewStyle().Foreground(lipgloss.Cyan),
		ok:     lipgloss.NewStyle().Foreground(lipgloss.Green),
		bad:    lipgloss.NewStyle().Foreground(lipgloss.Red),
		warn:   lipgloss.NewStyle().Foreground(lipgloss.Yellow),
		bold:   lipgloss.NewStyle().Bold(true),
		head:   lipgloss.NewStyle().Bold(true),
	}
}

// paint is a function that colours a piece of text. Nil leaves it as it is.
type paint func(string) string

// On colours text with the paint.
func (p paint) On(text string) string {
	if p == nil {
		return text
	}
	return p(text)
}

func (s Styles) with(style lipgloss.Style) paint {
	if s.plain {
		return nil
	}
	return func(text string) string { return style.Render(text) }
}

func (s Styles) Dim() paint    { return s.with(s.dim) }
func (s Styles) Accent() paint { return s.with(s.accent) }
func (s Styles) OK() paint     { return s.with(s.ok) }
func (s Styles) Bad() paint    { return s.with(s.bad) }
func (s Styles) Warn() paint   { return s.with(s.warn) }
func (s Styles) Bold() paint   { return s.with(s.bold) }

// BoldIn is bold text in the colour of p's style.
func (s Styles) boldIn(style lipgloss.Style) paint { return s.with(style.Bold(true)) }
