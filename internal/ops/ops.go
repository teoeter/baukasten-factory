// Package ops is what a person or a pipeline can ask the factory to do:
// open a workspace, start a run, continue it, decide an approval, look at
// the plan. It prints nothing and reads no flags. The command line and the
// workbench both call it, so that the two can do the same things.
package ops

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/internal/action"
	"github.com/teoeter/baukasten-factory/internal/agent"
	agentcli "github.com/teoeter/baukasten-factory/internal/agent/claudecli"
	"github.com/teoeter/baukasten-factory/internal/apm"
	"github.com/teoeter/baukasten-factory/internal/assembly"
	"github.com/teoeter/baukasten-factory/internal/check"
	judgecli "github.com/teoeter/baukasten-factory/internal/check/claudecli"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/guard"
	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/progress"
	"github.com/teoeter/baukasten-factory/internal/report"
	"github.com/teoeter/baukasten-factory/internal/runcfg"
	"github.com/teoeter/baukasten-factory/internal/runner"
	"github.com/teoeter/baukasten-factory/internal/step"
)

// Latest is what LoadRun takes in place of a run id to mean the newest run.
const Latest = "latest"

// DefaultRunnerFile is the name of the runner settings at the root of a
// workspace or of the package that ships the factory.
const DefaultRunnerFile = "runner.yaml"

// Session is a validated workspace: its factory, from the workspace or from
// the package that ships it, and its installed contracts.
type Session struct {
	Workspace string
	Factory   *factory.Factory
	Packages  []apm.Package
	Assembly  *assembly.Assembly
}

// Open assembles the factory of workspace. factoryFile names the definition
// relative to the workspace; empty means the default.
func Open(workspace, factoryFile string) (*Session, error) {
	workspace, err := filepath.Abs(workspace)
	if err != nil {
		return nil, err
	}
	a, err := assembly.Load(workspace, factoryFile)
	if err != nil {
		return nil, err
	}
	return &Session{Workspace: workspace, Factory: a.Factory, Packages: a.Packages, Assembly: a}, nil
}

// Warnings say what the installed contracts ask for that this factory will
// not do. None of it is an error.
func (s *Session) Warnings() []string {
	warnings := append(slices.Clone(s.Assembly.Notes), gate.UnknownAddresses(s.Factory, s.Packages)...)
	return append(warnings, step.Warnings(s.Factory, s.Packages)...)
}

// Engine is the backends that do the work: of a run, and of writing its
// intent. A nil Judge and a nil Agent mean the Claude CLI.
type Engine struct {
	Judge check.Judge
	Agent agent.Agent
	// Actions runs the actions of a step. Nil means the action's program.
	Actions action.Runner
	// Analyst helps a person write an intent. Nil means the Claude CLI.
	Analyst intent.Analyst
	// JudgeTimeout limits one call of the default judge.
	JudgeTimeout time.Duration
}

// Runners are the runners of the three kinds of check.
func (e Engine) Runners() gate.Runners {
	judge := e.Judge
	if judge == nil {
		judge = judgecli.Judge{Timeout: e.JudgeTimeout}
	}
	return gate.Runners{Validator: check.ValidatorRunner{}, Judge: check.JudgeRunner{Judge: judge}, Approval: check.ApprovalRunner{}}
}

// StepPlan is what one step would load and which checks would run at its
// gate.
type StepPlan struct {
	Addr  factory.Address
	Def   factory.Step
	Brief *step.Brief
	Gate  gate.Plan
}

// Plan resolves every step of the factory, in the order the factory reaches
// its gates, without running anything.
func (s *Session) Plan() ([]StepPlan, error) {
	var plan []StepPlan
	for _, addr := range s.Factory.Walk() {
		brief, err := step.Resolve(s.Factory, s.Workspace, s.Packages, addr)
		if err != nil {
			return nil, err
		}
		def, _ := s.Factory.StepAt(addr)
		plan = append(plan, StepPlan{Addr: addr, Def: def, Brief: brief, Gate: gate.Resolve(addr, s.Packages)})
	}
	return plan, nil
}

// Change loads what a run changed: the files that differ from base and the
// request that asked for it. An empty base means the commit of the
// workspace, as Origin reads it; without git it stays empty and every file
// counts as changed.
func (s *Session) Change(request, base string) (*gate.Change, error) {
	if base == "" {
		start, _ := Origin(s.Workspace)
		base = start.Commit
	}
	return gate.LoadChange(s.Workspace, strings.TrimSpace(request), base)
}

// Summary loads the change of run and fills what report.Summary needs.
func (s *Session) Summary(run *journal.Run) (report.SummaryInput, error) {
	in := report.SummaryInput{Run: run}
	base := ""
	if run.Origin != nil {
		base = run.Origin.Commit
	}
	if base == "" {
		return in, nil
	}
	change, err := s.Change(run.Request, base)
	if err != nil {
		return in, err
	}
	in.Stat, err = change.Stat()
	return in, err
}

// Summarise is the text of the summary of run, for the runner to keep on
// disk. A change that cannot be read leaves the stat out, and the summary
// says why.
func (s *Session) Summarise(run *journal.Run) string {
	in, err := s.Summary(run)
	in.StatErr = err
	var b strings.Builder
	report.Summary(&b, in)
	return b.String()
}

// Address parses a step written as loop/step, as the flag of that name
// takes it. An empty value means the flag is not set.
func (s *Session) Address(flag, value string) (*factory.Address, error) {
	if value == "" {
		return nil, nil
	}
	loop, id, ok := strings.Cut(value, "/")
	addr := factory.Address{Loop: loop, Step: id}
	if !ok || !s.Factory.Has(addr) {
		return nil, fmt.Errorf("--%s %q is not a step of this factory; write it as loop/step", flag, value)
	}
	return &addr, nil
}

// DirtyError says a run was not started because files of the workspace have
// changes that are not committed: the run could not tell its own changes
// from these.
type DirtyError struct {
	// Changed are the files, as git names them.
	Changed []string
}

func (e *DirtyError) Error() string {
	return fmt.Sprintf("the workspace has %d file(s) with changes that are not committed, for example %s. "+
		"The run could not tell its own changes from these. Commit them, or start the run with --allow-dirty", len(e.Changed), e.Changed[0])
}

// Start records a new run for a change request. A workspace with changes
// that are not committed gives a DirtyError, unless allowDirty is set.
func (s *Session) Start(request string, allowDirty bool, now time.Time) (*journal.Run, error) {
	return s.start(request, "", allowDirty, now)
}

// start records a new run. file names the file of the workspace that the
// request was read from, or is empty.
func (s *Session) start(request, file string, allowDirty bool, now time.Time) (*journal.Run, error) {
	request = strings.TrimSpace(request)
	if request == "" {
		return nil, errors.New("a run needs a change request: say what to build")
	}
	start, changed := Origin(s.Workspace)
	if file != "" {
		// The file of the request belongs to the run. Git names a folder
		// that is all new by the folder alone.
		changed = slices.DeleteFunc(changed, func(name string) bool {
			return name == file || (strings.HasSuffix(name, "/") && strings.HasPrefix(file, name))
		})
		start.Dirty = len(changed) > 0
	}
	if len(changed) > 0 && !allowDirty {
		return nil, &DirtyError{Changed: changed}
	}
	run, err := journal.Create(s.Workspace, request, s.Factory.Walk(), now)
	if err != nil {
		return nil, err
	}
	run.Origin = &start
	run.RequestFile = file
	return run, run.Save()
}

// LoadRun reads the record of the run with this id, or of the newest run
// when id is Latest.
func LoadRun(workspace, id string) (*journal.Run, error) {
	if id == Latest {
		return journal.Latest(workspace)
	}
	return journal.Load(workspace, id)
}

// Resumable reports whether a run can be continued: every run that is not
// completed.
func Resumable(run *journal.Run) bool { return run.Status != journal.Completed }

// RunnerFile is the file the runner settings are read from: the one that
// override names, else runner.yaml of the workspace, else runner.yaml of the
// package that ships the factory. The file need not exist.
func (s *Session) RunnerFile(override string) string {
	if override != "" {
		if filepath.IsAbs(override) {
			return override
		}
		return filepath.Join(s.Workspace, override)
	}
	own := filepath.Join(s.Workspace, DefaultRunnerFile)
	if _, err := os.Stat(own); err == nil || s.Assembly.FactoryPackage == "" {
		return own
	}
	return filepath.Join(s.Assembly.FactoryDir, DefaultRunnerFile)
}

// Config reads the runner settings, from the file that RunnerFile names.
func (s *Session) Config(runnerFile string) (*runcfg.Config, error) {
	return runcfg.Load(s.RunnerFile(runnerFile), s.Factory)
}

// Runner builds what takes a run through the factory. runnerFile overrides
// where the settings are read from, and events hears what happens.
func (s *Session) Runner(e Engine, runnerFile string, events progress.Sink) (*runner.Runner, error) {
	file := s.RunnerFile(runnerFile)
	cfg, err := runcfg.Load(file, s.Factory)
	if err != nil {
		return nil, err
	}
	worker := e.Agent
	if worker == nil {
		worker = agentcli.Agent{}
	}
	actions := e.Actions
	if actions == nil {
		actions = action.Exec{}
	}
	return &runner.Runner{
		Workspace: s.Workspace,
		Factory:   s.Factory,
		Packages:  s.Packages,
		Config:    cfg,
		Agent:     worker,
		Runners:   e.Runners(),
		Actions:   actions,
		Protected: protected(s.Workspace, s.Assembly.FactoryFile, file),
		Events:    events,
		Summarise: s.Summarise,
	}, nil
}

// protected is the list of paths no agent may change: the fixed list, plus
// the factory definition and the runner settings when they are files of the
// workspace that the fixed list does not cover.
func protected(workspace string, files ...string) []string {
	paths := slices.Clone(guard.Protected)
	for _, file := range files {
		rel, err := filepath.Rel(workspace, file)
		if err != nil || !filepath.IsLocal(rel) {
			continue // outside the workspace, where the agent does not work
		}
		rel = filepath.ToSlash(rel)
		covered := slices.ContainsFunc(paths, func(path string) bool {
			return path == rel || (strings.HasSuffix(path, "/") && strings.HasPrefix(rel, path))
		})
		if !covered {
			paths = append(paths, rel)
		}
	}
	return paths
}
