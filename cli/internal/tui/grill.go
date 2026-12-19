package tui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/cli/internal/ui"
	"github.com/teoeter/baukasten-factory/core/intent"
)

// grill is an interview: Claude asks what an analyst would ask, one
// question at a time, and writes the intent from the answers.
type grill struct {
	in *intake
	// turns are the questions that were answered.
	turns []intent.Turn
	// question is the one that is open, with the answer Claude would give.
	question   string
	suggestion string
	area       textarea.Model
	// agreed says the person said yes to asking Claude.
	agreed   bool
	spentUSD float64
	problem  string
	call
}

func newGrill(in *intake) *grill {
	return &grill{in: in, question: intent.Opening, area: newArea("")}
}

func (g *grill) crumb() string       { return "Grill me" }
func (g *grill) typing() bool        { return true }
func (g *grill) command(*App) string { return "" }
func (g *grill) enter(*App) tea.Cmd  { return g.area.Focus() }

func (g *grill) hints(*App) []hint {
	if g.busy() {
		return []hint{{keys: "esc", what: "cancel"}}
	}
	hints := []hint{{keys: "enter", what: "answer"}}
	if g.suggestion != "" {
		hints = append(hints, hint{keys: "ctrl+y", what: "take suggestion"})
	}
	if len(g.turns) > 0 {
		hints = append(hints, hint{keys: "ctrl+d", what: "write the intent now"})
	}
	return append(hints, hint{keys: "alt+enter", what: "new line", quiet: true}, hint{keys: "esc", what: "back"})
}

// send asks Claude for the next question, or for the intent when finish is
// set. The answer in the field, if there is one, goes with it.
func (g *grill) send(a *App, finish bool) tea.Cmd {
	answer := strings.TrimSpace(g.area.Value())
	if answer == "" && (!finish || len(g.turns) == 0) {
		g.problem = "Write an answer first. \"I do not know\" is one: it becomes an open question."
		return nil
	}
	ask := func() tea.Cmd {
		g.agreed = true
		turns := append([]intent.Turn(nil), g.turns...)
		if answer != "" {
			turns = append(turns, intent.Turn{Question: g.question, Answer: answer})
		}
		what := "Claude thinks about the next question"
		if finish || len(turns) >= intent.MaxQuestions {
			what = "Claude writes the intent"
		}
		return g.ask(a, what, func(ctx context.Context) (any, error) {
			reply, err := a.opts.Engine.Interview(ctx, turns, finish)
			return asked{turns: turns, reply: reply}, err
		})
	}
	if g.agreed {
		return ask()
	}
	a.confirm(fmt.Sprintf("Claude asks the questions on your Claude account: a cent or two each, at most %d. Start?", intent.MaxQuestions), ask)
	return nil
}

// asked is the reply of Claude to the interview as it stood.
type asked struct {
	turns []intent.Turn
	reply intent.Reply
}

func (g *grill) update(a *App, msg tea.Msg) tea.Cmd {
	if got, ok := g.answer(msg); ok {
		switch {
		case cancelled(got.err):
			return nil
		case got.err != nil:
			// The answer stays in the field, to send it again.
			a.fail(got.err)
			return nil
		}
		said := got.value.(asked)
		g.spentUSD += said.reply.CostUSD
		if doc := said.reply.Doc; doc != nil {
			doc.Author = a.opts.By
			return a.replace(g.in.review(a, doc.Markdown(), g.spentUSD))
		}
		g.turns, g.question, g.suggestion = said.turns, said.reply.Question, said.reply.Suggestion
		g.area.SetValue("")
		return nil
	}

	switch msg := msg.(type) {
	case tea.PasteMsg:
		if g.busy() {
			return nil
		}
		var cmd tea.Cmd
		g.area, cmd = g.area.Update(msg)
		return cmd

	case tea.KeyPressMsg:
		g.problem = ""
		name := msg.String()
		if g.busy() {
			if name == "esc" {
				g.halt()
				a.say("Cancelled. Your answer is still here.")
			}
			return nil
		}
		switch name {
		case "enter":
			return g.send(a, false)
		case "ctrl+d":
			return g.send(a, true)
		case "ctrl+y":
			if g.suggestion != "" {
				g.area.SetValue(g.suggestion)
			}
			return nil
		case "alt+enter", "shift+enter", "ctrl+j":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "esc":
			if len(g.turns) == 0 && strings.TrimSpace(g.area.Value()) == "" {
				return a.pop()
			}
			a.confirm("Leave the interview and drop what was said?", a.pop)
			return nil
		}
		var cmd tea.Cmd
		g.area, cmd = g.area.Update(msg)
		return cmd
	}
	return nil
}

func (g *grill) view(a *App, w, h int) []string {
	st := a.st
	room := min(w-4, 96)

	head := fmt.Sprintf("Question %d of at most %d", len(g.turns)+1, intent.MaxQuestions)
	if g.spentUSD > 0 {
		head += " · Claude cost " + ui.Money(g.spentUSD) + " so far"
	}
	// The open question, the field and the line below it.
	var open []string
	for i, line := range ui.Wrap(g.question, room-3) {
		lead := "     "
		if i == 0 {
			lead = "  " + st.Accent().On("Q") + "  "
		}
		open = append(open, lead+st.Bold().On(line))
	}
	if g.suggestion != "" {
		for i, line := range ui.Wrap("Claude suggests: "+g.suggestion, room-3) {
			if i == 0 {
				line += "   ctrl+y takes it"
			}
			open = append(open, st.Dim().On("     "+line))
		}
	}
	open = append(open, areaLines(&g.area, w, 4)...)
	switch {
	case g.busy():
		open = append(open, "", g.line(a))
	case g.problem != "":
		open = append(open, "", st.Bad().On("  "+ui.Cut(g.problem, w-2)))
	}

	// What was said before, as much of its end as fits above.
	var said []string
	for _, turn := range g.turns {
		for i, line := range ui.Wrap(turn.Question, room-3) {
			lead := "     "
			if i == 0 {
				lead = "  Q  "
			}
			said = append(said, st.Dim().On(lead+line))
		}
		for i, line := range ui.Wrap(oneLine(turn.Answer), room-3) {
			lead := "     "
			if i == 0 {
				lead = "  A  "
			}
			said = append(said, lead+line)
		}
		said = append(said, "")
	}
	lines := []string{st.Dim().On("  " + ui.Cut(head, w-2)), ""}
	if keep := h - len(lines) - len(open); len(said) > keep {
		said = said[len(said)-max(keep, 0):]
	}
	return append(append(lines, said...), open...)
}
