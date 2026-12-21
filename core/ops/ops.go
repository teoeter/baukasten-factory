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

	"github.com/teoeter/baukasten-factory/core/agent"
	agentcli "github.com/teoeter/baukasten-factory/core/agent/claudecli"
	"github.com/teoeter/baukasten-factory/core/check"
	judgecli "github.com/teoeter/baukasten-factory/core/check/claudecli"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/intent"
	"github.com/teoeter/baukasten-factory/core/internal/action"
	"github.com/teoeter/baukasten-factory/core/internal/apm"
	"github.com/teoeter/baukasten-factory/core/internal/assembly"
	"github.com/teoeter/baukasten-factory/core/internal/guard"
	"github.com/teoeter/baukasten-factory/core/internal/runcfg"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/core/report"
	"github.com/teoeter/baukasten-factory/core/runner"
	"github.com/teoeter/baukasten-factory/core/step"
	"github.com/teoeter/baukasten-factory/fgc/factory"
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

	// factoryFile is what Open was given, so that a run workspace opens the
	// same definition.
	factoryFile string
	// runID is the id that the next run of this session starts under. A run
	// workspace sets it: its folder has the id of its run.
	runID string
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
	return &Session{Workspace: workspace, Factory: a.Factory, Packages: a.Packages, Assembly: a, factoryFile: factoryFile}, nil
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
	// Changed are the files, named from the workspace.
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
	if err := s.Free(); err != nil {
		return nil, err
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
	var run *journal.Run
	var err error
	if s.runID != "" {
		run, err = journal.CreateAs(s.Workspace, s.runID, request, s.Factory.Walk(), now)
	} else {
		run, err = journal.Create(s.Workspace, request, s.Factory.Walk(), now)
	}
	if err != nil {
		return nil, err
	}
	s.runID = ""
	run.Origin = &start
	run.RequestFile = file
	return run, run.Save()
}

// LoadRun reads the record of the run with this id, or of the newest run
// when id is Latest. It looks in the workspace and in each of its run
// workspaces, so a run is found by its id from its home workspace
// (UC-0312). WorkspaceOf names the workspace it was found in.
func LoadRun(workspace, id string) (*journal.Run, error) {
	if id != Latest {
		// The workspace itself first: asking version control for the run
		// workspaces costs a call of a program.
		run, err := journal.Load(workspace, id)
		if err == nil {
			return run, nil
		}
		places, _ := RunWorkspaces(workspace)
		for _, place := range places {
			if place.Missing {
				continue
			}
			if found, perr := journal.Load(place.Dir, id); perr == nil {
				return found, nil
			}
		}
		return nil, err
	}
	newest, err := journal.Latest(workspace)
	places, _ := RunWorkspaces(workspace)
	for _, place := range places {
		if place.Missing {
			continue
		}
		if run, perr := journal.Latest(place.Dir); perr == nil && (newest == nil || newer(run, newest) > 0) {
			newest, err = run, nil
		}
	}
	return newest, err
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
		Admit:     s.admit(cfg),
	}, nil
}

// Models gives the runner r the model of each step that a run is started
// with, each as <loop>/<step>=<model> (BR-0228). A value that names no step
// of the factory, or no model, is an error, and r is not changed.
func (s *Session) Models(r *runner.Runner, values []string) error {
	models := map[factory.Address]string{}
	for _, value := range values {
		step, model, ok := strings.Cut(value, "=")
		model = strings.TrimSpace(model)
		if !ok || model == "" {
			return fmt.Errorf("--model %q names no step: write it as loop/step=model, such as inner/implement=haiku", value)
		}
		addr, err := s.Address("model", strings.TrimSpace(step))
		if err != nil {
			return err
		}
		if addr == nil {
			return fmt.Errorf("--model %q names no step: write it as loop/step=model, such as inner/implement=haiku", value)
		}
		models[*addr] = model
	}
	for addr, model := range models {
		r.Config.SetModel(addr, model)
	}
	return nil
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
