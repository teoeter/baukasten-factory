package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// cell is a piece of a line with its colour.
type cell struct {
	text  string
	paint paint
}

// render joins cells to one line and drops the blank space at its end.
func render(cells ...cell) string {
	for len(cells) > 0 {
		last := &cells[len(cells)-1]
		last.text = strings.TrimRight(last.text, " ")
		if last.text != "" {
			break
		}
		cells = cells[:len(cells)-1]
	}
	var b strings.Builder
	for _, c := range cells {
		if c.paint == nil || c.text == "" {
			b.WriteString(c.text)
			continue
		}
		b.WriteString(c.paint(c.text))
	}
	return b.String()
}

func width(text string) int { return ansi.StringWidth(text) }

// cut shortens text to w cells and marks the cut with an ellipsis.
func cut(text string, w int) string {
	if w <= 0 {
		return ""
	}
	if width(text) <= w {
		return text
	}
	return strings.TrimRight(ansi.Truncate(text, w-1, ""), " ") + ellipsis
}

// cutLeft shortens text to w cells from the left: the end of a path is what
// tells two files apart.
func cutLeft(text string, w int) string {
	if w <= 0 {
		return ""
	}
	if over := width(text) - w; over > 0 {
		return ellipsis + ansi.TruncateLeft(text, over+1, "")
	}
	return text
}

// pad fills text with blanks to w cells, or cuts it to w cells.
func pad(text string, w int) string {
	text = cut(text, w)
	return text + strings.Repeat(" ", max(0, w-width(text)))
}

// padLeft puts blanks before text until it is w cells wide.
func padLeft(text string, w int) string {
	text = cut(text, w)
	return strings.Repeat(" ", max(0, w-width(text))) + text
}

// wrap breaks text into lines of at most w cells, at blanks. A word longer
// than a line is broken where the line ends.
func wrap(text string, w int) []string {
	w = max(w, 1)
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		for width(word) > w {
			if line != "" {
				lines, line = append(lines, line), ""
			}
			head := ansi.Truncate(word, w, "")
			if head == "" {
				break
			}
			lines = append(lines, head)
			word = strings.TrimPrefix(word, head)
		}
		switch {
		case line == "":
			line = word
		case width(line)+1+width(word) <= w:
			line += " " + word
		default:
			lines, line = append(lines, line), word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// clock writes a duration as a person reads it: 31s, 1m 50s, 1h 02m.
func clock(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	default:
		return fmt.Sprintf("%dh %02dm", s/3600, s%3600/60)
	}
}

func money(usd float64) string { return fmt.Sprintf("$%.2f", usd) }

// count writes n with the singular or the plural of a noun: 1 check, 2 checks.
func count(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
