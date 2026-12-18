package ops

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/teoeter/baukasten-factory/internal/check"
	judgecli "github.com/teoeter/baukasten-factory/internal/check/claudecli"
	"github.com/teoeter/baukasten-factory/internal/intent"
	analystcli "github.com/teoeter/baukasten-factory/internal/intent/claudecli"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// SaveIntent writes an intent into the workspace and returns where,
// relative to the workspace. An empty file means the intent was not saved
// before: it gets a folder named after the day and its title, beside the
// intents that are there. The guidance of the template that was left in the
// text is not saved.
func (s *Session) SaveIntent(text, file string, now time.Time) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", errors.New("the intent has no text")
	}
	return s.saveIntent(intent.Clean(text), intent.Title(text), file, now)
}

// SaveTemplate writes an intent that a person has yet to fill in, with the
// guidance of every section, into a new folder of the workspace.
func (s *Session) SaveTemplate(doc intent.Doc, now time.Time) (string, error) {
	text := doc.Markdown()
	return s.saveIntent(text, intent.Title(text), "", now)
}

func (s *Session) saveIntent(content, title, file string, now time.Time) (string, error) {
	if file == "" {
		first := intent.File(now, title)
		file = first
		for n := 2; exists(filepath.Join(s.Workspace, filepath.FromSlash(file))); n++ {
			file = fmt.Sprintf("%s-%d/intent.md", filepath.ToSlash(filepath.Dir(first)), n)
		}
	}
	file = filepath.ToSlash(filepath.Clean(filepath.FromSlash(file)))
	if !filepath.IsLocal(filepath.FromSlash(file)) || !strings.HasPrefix(file, intent.Dir+"/") {
		return "", fmt.Errorf("an intent is saved below %s/ of the workspace, not as %s", intent.Dir, file)
	}
	path := filepath.Join(s.Workspace, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return file, os.WriteFile(path, []byte(content), 0o644)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

// StartFrom records a new run whose change request is the text of a file,
// such as an intent. A file of the workspace is recorded with the run, and
// it is not a change that keeps the run from starting: it belongs to it.
func (s *Session) StartFrom(file string, allowDirty bool, now time.Time) (*journal.Run, error) {
	path, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(s.Workspace, path)
	if err != nil || !filepath.IsLocal(rel) {
		rel = "" // outside the workspace
	}
	return s.start(string(raw), filepath.ToSlash(rel), allowDirty, now)
}

// StartIntent records a new run from one value that is the path of a file
// or the request as text. A file that exists, taken from the workspace or as
// an absolute path, is the request. A value that looks like a path, with no
// white space and either a slash or the end .md or .txt, and has no file is
// refused: a mistyped path must not become the request. Anything else is the
// request itself.
func (s *Session) StartIntent(value string, allowDirty bool, now time.Time) (*journal.Run, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return s.Start(value, allowDirty, now)
	}
	path := value
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.Workspace, filepath.FromSlash(path))
	}
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		return s.StartFrom(path, allowDirty, now)
	}
	if looksLikePath(value) {
		return nil, fmt.Errorf("no file %s: give the path of an intent, or the request as text", value)
	}
	return s.Start(value, allowDirty, now)
}

func looksLikePath(value string) bool {
	if strings.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	return strings.Contains(value, "/") || strings.HasSuffix(value, ".md") || strings.HasSuffix(value, ".txt")
}

// Review asks the judge how good an intent is to build from: what the rules
// of intent.Lint cannot see. It costs a call of the model.
func (e Engine) Review(ctx context.Context, text string) (check.JudgeVerdict, error) {
	judge := e.Judge
	if judge == nil {
		judge = judgecli.Judge{Timeout: e.JudgeTimeout}
	}
	return judge.Evaluate(ctx, check.JudgeRequest{
		Rubric:    intent.Rubric,
		Artifacts: []check.Artifact{{Path: "intent.md", Content: intent.Clean(text)}},
	})
}

func (e Engine) analyst() intent.Analyst {
	if e.Analyst != nil {
		return e.Analyst
	}
	return analystcli.Analyst{}
}

// Draft asks the analyst to sort a ticket, or another text that asks for a
// change, into the sections of an intent.
func (e Engine) Draft(ctx context.Context, source string) (intent.Draft, error) {
	if strings.TrimSpace(source) == "" {
		return intent.Draft{}, errors.New("there is no text to write an intent from")
	}
	return e.analyst().Draft(ctx, source)
}

// Interview asks the analyst for the next question of an interview, or for
// the intent when finish is set or nothing is left to ask.
func (e Engine) Interview(ctx context.Context, turns []intent.Turn, finish bool) (intent.Reply, error) {
	return e.analyst().Interview(ctx, turns, finish)
}
