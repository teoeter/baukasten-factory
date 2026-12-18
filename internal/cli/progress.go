package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// The values of --progress.
const (
	progressAuto  = "auto"
	progressLive  = "live"
	progressPlain = "plain"
)

// liveView decides whether a run is shown as the live view or as lines.
// Left to itself, the view is for a person at a terminal that can show it:
// not for a pipe, a CI job, a dumb terminal, a locale without UTF-8, or
// --json, whose output a program reads.
func liveView(mode string, isTerminal, json bool, getenv func(string) string) (bool, error) {
	switch mode {
	case progressPlain:
		return false, nil
	case progressLive:
		if json {
			return false, errors.New("--progress live cannot go with --json: the output would not be JSON")
		}
		if !isTerminal {
			return false, errors.New("--progress live needs a terminal on stdout")
		}
		return true, nil
	case progressAuto:
		locale := cmp.Or(getenv("LC_ALL"), getenv("LC_CTYPE"), getenv("LANG"))
		utf8 := strings.Contains(strings.ToLower(strings.ReplaceAll(locale, "-", "")), "utf8")
		kind := getenv("TERM")
		return isTerminal && !json && kind != "" && kind != "dumb" && getenv("CI") == "" && utf8, nil
	}
	return false, fmt.Errorf("--progress %q is not a mode: use auto, live or plain", mode)
}

// interactive decides whether the factory command without a subcommand
// opens the workbench. It does so only for a person: with a terminal on
// both ends that can show it, and not in a CI job or with --json. A
// pipeline never gets a program that waits for keys.
func interactive(stdin, stdout, json bool, getenv func(string) string) bool {
	live, _ := liveView(progressAuto, stdout, json, getenv)
	return live && stdin
}

// terminal returns the file behind w when w is a terminal.
func terminal(w io.Writer) (*os.File, bool) {
	file, ok := w.(*os.File)
	return file, ok && isTerminalFile(file)
}

func isTerminalFile(file *os.File) bool {
	return term.IsTerminal(int(file.Fd()))
}

// columns is the width of the terminal, or 80 when it does not say.
func columns(tty *os.File) int {
	if width, _, err := term.GetSize(int(tty.Fd())); err == nil && width > 0 {
		return width
	}
	return 80
}

// workingDir is the directory paths are shown relative to, or empty.
func workingDir() string {
	dir, _ := os.Getwd()
	return dir
}
