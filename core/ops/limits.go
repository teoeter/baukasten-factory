package ops

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/teoeter/baukasten-factory/core/internal/runcfg"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// Limits are the three cost limits of the runner settings, in US dollars.
// Zero means no limit.
type Limits struct {
	// RunUSD limits all agent sessions of one run.
	RunUSD float64
	// TaskUSD is what each task of a plan adds to RunUSD.
	TaskUSD float64
	// SessionUSD limits one agent session of a step that sets no limit of
	// its own.
	SessionUSD float64
}

// Where the runner settings in force are read from.
const (
	LimitsFromWorkspace = "workspace"
	LimitsFromPackage   = "package"
	LimitsFromNone      = "none"
)

// LimitError says one limit is not valid. Field is run, task or session.
type LimitError struct {
	Field   string
	Message string
}

// LimitsError says which limits are not valid. Nothing was written.
type LimitsError struct {
	Errors []LimitError
}

func (e *LimitsError) Error() string {
	messages := make([]string, len(e.Errors))
	for i, one := range e.Errors {
		messages[i] = one.Message
	}
	return strings.Join(messages, " ")
}

// UncommittedError says a file that the factory would write for a person
// has changes that are not committed. Nothing was written (BR-0217,
// BR-0218).
type UncommittedError struct {
	File string
	// Packages says the file belongs to a change of the packages, and
	// Settings that it is a settings file that a face saves. Neither means
	// the runner settings.
	Packages bool
	Settings bool
}

func (e *UncommittedError) Error() string {
	if e.Packages {
		return fmt.Sprintf("%s has changes that are not committed: commit or discard them, then change the packages again", e.File)
	}
	if e.Settings {
		return fmt.Sprintf("%s has changes that are not committed: commit or discard them, then save it again", e.File)
	}
	return fmt.Sprintf("%s has changes that are not committed: commit or discard them, then set the limits again", e.File)
}

// AtWorkError says a run of the workspace is at work. The runner settings
// and the installed packages are protected paths: a session ends its run
// when they change under it.
type AtWorkError struct {
	Run string
	// Packages says the packages were to change, not the runner settings.
	Packages bool
	// File names a settings file that a face was to save.
	File string
	// Start says a run was to start or to continue in the workspace.
	Start bool
	// Remove says the run workspace of the run was to be removed.
	Remove bool
}

func (e *AtWorkError) Error() string {
	if e.Remove {
		return fmt.Sprintf("run %s is at work in its run workspace: remove it when the run has stopped or ended", e.Run)
	}
	if e.Start {
		if e.Run == "" {
			return "a run is at work in this workspace: a second run needs a run workspace. Start it with a run workspace, or wait until the run has ended"
		}
		return fmt.Sprintf("run %s is at work in this workspace: a second run needs a run workspace. Start it with a run workspace, or wait until the run has ended", e.Run)
	}
	if e.File != "" {
		return fmt.Sprintf("run %s is at work: %s is not written under a session, because a step may protect it. Save it when the run has stopped or ended", e.Run, e.File)
	}
	if e.Packages {
		return fmt.Sprintf("run %s is at work: the packages cannot change under a session. Change them when the run has stopped or ended", e.Run)
	}
	return fmt.Sprintf("run %s is at work: the runner settings cannot change under a session. Set the limits when the run has stopped or ended", e.Run)
}

// CommitError says version control refused a commit of the factory.
type CommitError struct {
	// File is the file of the commit, or its files with commas between.
	File string
	// Output is what version control said.
	Output string
	// Packages says the commit was of a change of the packages. Its files
	// stay as they are. A settings file is put back as it was before.
	Packages bool
}

func (e *CommitError) Error() string {
	if e.Packages {
		return fmt.Sprintf("the change of the packages is made and not committed, and its files stay as they are. Commit or discard them: %s. Version control said: %s", e.File, strings.TrimSpace(e.Output))
	}
	return fmt.Sprintf("%s was not committed, so it is as it was before: %s", e.File, strings.TrimSpace(e.Output))
}

// Saved says what an operation wrote for a person.
type Saved struct {
	// Files are the files of the commit of a change of the packages,
	// relative to the workspace.
	Files []string
	// File is the file, relative to the workspace.
	File string
	// Commit is the commit that holds the file. It is empty when no commit
	// was made: outside a repository, for a file that version control
	// ignores, and when the file did not change.
	Commit string
}

// Limits gives the three cost limits of the runner settings in force, and
// where those settings are read from.
func (s *Session) Limits() (Limits, string, error) {
	file := s.RunnerFile("")
	from := LimitsFromNone
	if _, err := os.Stat(file); err == nil {
		from = LimitsFromWorkspace
		if file != filepath.Join(s.Workspace, DefaultRunnerFile) {
			from = LimitsFromPackage
		}
	}
	cfg, err := runcfg.Load(file, s.Factory)
	if err != nil {
		return Limits{}, from, err
	}
	return Limits{RunUSD: cfg.BudgetUSD, TaskUSD: cfg.BudgetUSDPerTask, SessionUSD: cfg.SessionBudget()}, from, nil
}

// SetLimits writes the three cost limits to the runner settings of the
// workspace for the person by, and keeps every other setting. A workspace
// without runner settings starts from the settings in force, so that no
// setting of the package of the factory is lost.
//
// In a repository it commits that file alone, with the person as author
// (ADR-0048). It writes nothing when a limit is not valid, when the file has
// changes that are not committed, or while a run of the workspace is at
// work. When the commit fails, the file is put back.
func (s *Session) SetLimits(l Limits, by string) (Saved, error) {
	saved := Saved{File: DefaultRunnerFile}
	if err := l.check(); err != nil {
		return saved, err
	}
	runs, err := journal.All(s.Workspace)
	if err != nil {
		return saved, err
	}
	for _, run := range runs {
		if run.Status == journal.Running {
			return saved, &AtWorkError{Run: run.ID}
		}
	}

	target := filepath.Join(s.Workspace, DefaultRunnerFile)
	before, err := os.ReadFile(target)
	existed := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return saved, err
	}
	source := before
	if !existed {
		// The settings of the package of the factory, when it ships some.
		if source, err = os.ReadFile(s.RunnerFile("")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return saved, err
		}
	}

	tracked := s.tracks(DefaultRunnerFile)
	if tracked {
		if status, err := git(s.Workspace, "status", "--porcelain", "--", DefaultRunnerFile); err == nil && strings.TrimSpace(status) != "" {
			return saved, &UncommittedError{File: DefaultRunnerFile}
		}
	}

	out, err := runcfg.SetBudgets(source, l.RunUSD, l.TaskUSD, l.SessionUSD)
	if err != nil {
		return saved, fmt.Errorf("%s: %w", DefaultRunnerFile, err)
	}
	if _, err := runcfg.Parse(out, s.Factory); err != nil {
		return saved, fmt.Errorf("%s: %w", DefaultRunnerFile, err)
	}
	if existed && bytes.Equal(out, before) {
		return saved, nil
	}
	if err := os.WriteFile(target, out, 0o644); err != nil {
		return saved, err
	}
	if !tracked {
		return saved, nil
	}

	commit, err := commitFiles(s.Workspace, []string{DefaultRunnerFile}, by, "Set the cost limits of the factory", l.sentence())
	if err != nil {
		// Nothing is saved by half: the file and the index are as before.
		_, _ = git(s.Workspace, "reset", "--quiet", "--", DefaultRunnerFile)
		if existed {
			_ = os.WriteFile(target, before, 0o644)
		} else {
			_ = os.Remove(target)
		}
		return saved, err
	}
	saved.Commit = commit
	return saved, nil
}

// LimitOf is the cost limit of a run under the runner settings in force:
// the limit of one run, and what each task of its plan adds. Zero means no
// limit.
func (s *Session) LimitOf(run *journal.Run) (float64, error) {
	cfg, err := s.Config("")
	if err != nil {
		return 0, err
	}
	tasks := 0
	if run.Ledger != nil {
		tasks = len(run.Ledger.Tasks)
	}
	return cfg.RunBudget(tasks), nil
}

// check names each limit that is not valid.
func (l Limits) check() error {
	var found []LimitError
	for _, one := range []struct {
		field, name string
		value       float64
	}{
		{"run", "The limit of one run", l.RunUSD},
		{"task", "What each task adds", l.TaskUSD},
		{"session", "The limit of one agent session", l.SessionUSD},
	} {
		switch {
		case math.IsNaN(one.value) || math.IsInf(one.value, 0):
			found = append(found, LimitError{Field: one.field, Message: one.name + " is not a number."})
		case one.value < 0:
			found = append(found, LimitError{Field: one.field, Message: one.name + " must not be below zero. Zero means no limit."})
		case one.field == "task" && one.value > 0 && l.RunUSD == 0:
			found = append(found, LimitError{Field: one.field, Message: "What each task adds needs a limit of one run: without it a run has no limit."})
		}
	}
	if len(found) > 0 {
		return &LimitsError{Errors: found}
	}
	return nil
}

// sentence says the limits in the message of a commit.
func (l Limits) sentence() string {
	say := func(usd float64) string {
		if usd == 0 {
			return "no limit"
		}
		return "$" + strconv.FormatFloat(usd, 'f', -1, 64)
	}
	more := "nothing"
	if l.TaskUSD != 0 {
		more = say(l.TaskUSD)
	}
	return fmt.Sprintf("One run: %s. More for each task: %s. One agent session: %s.", say(l.RunUSD), more, say(l.SessionUSD))
}

// tracks reports whether a commit keeps a file of the workspace: the
// workspace is in a repository, and version control does not ignore the
// file.
func (s *Session) tracks(file string) bool {
	if inside, err := git(s.Workspace, "rev-parse", "--is-inside-work-tree"); err != nil || strings.TrimSpace(inside) != "true" {
		return false
	}
	// check-ignore ends with 0 when the file is ignored.
	_, err := git(s.Workspace, "check-ignore", "--quiet", "--", file)
	return err != nil
}

// commitFiles makes one commit that holds only files, which are files of
// the workspace that were written for the person by. Other changes of the
// workspace, staged or not, stay as they are. It gives the commit.
func commitFiles(workspace string, files []string, by, subject, body string) (string, error) {
	args := []string{"commit", "--quiet", "--only"}
	name, _ := git(workspace, "config", "user.name")
	name = strings.TrimSpace(name)
	// The person is the author. When version control knows the person under
	// that name, or no person is named, the commit keeps its identity.
	who := cmp.Or(by, name, "a person")
	if by != "" && by != name {
		args = append(args, "--author", by+" <>")
	}
	message := fmt.Sprintf("%s\n\n%s\nSaved by %s with the factory.\n", subject, body, who)
	args = append(append(args, "--message", message, "--"), files...)

	// --all also takes a file that is gone into the commit.
	for _, step := range [][]string{append([]string{"add", "--all", "--"}, files...), args} {
		cmd := exec.Command("git", step...)
		cmd.Dir = workspace
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", &CommitError{File: strings.Join(files, ", "), Output: string(out)}
		}
	}
	head, err := git(workspace, "rev-parse", "HEAD")
	if err != nil {
		return "", &CommitError{File: strings.Join(files, ", "), Output: err.Error()}
	}
	return strings.TrimSpace(head), nil
}
