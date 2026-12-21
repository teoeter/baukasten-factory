// Package runcfg loads runner.yaml: how the runner starts the agent of each
// step. The file is optional and is not part of the Federated Gate Contracts
// format.
package runcfg

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/teoeter/baukasten-factory/fgc/factory"
	"github.com/teoeter/baukasten-factory/fgc/schema"
)

// runnerSchema is the specification of runner.yaml. It is not part of the
// format fgc/v1alpha1: it has a version of its own (ADR-0012).
//
//go:embed runner.schema.yaml
var runnerSchema []byte

// Settings says how the work of one step is done.
type Settings struct {
	// Model is the agent's model. Empty means the backend's default.
	Model string
	// Tools are the permission rules the agent is allowed. Everything else is denied.
	Tools []string
	// MaxAttempts is how often the work is done before the run fails.
	MaxAttempts int
	// BudgetUSD limits one agent session. Zero means no limit.
	BudgetUSD float64
	// Timeout limits one agent session.
	Timeout time.Duration
	// Protect are the workspace paths the agent of the step must not change,
	// beside the paths of the factory itself. A trailing slash marks a
	// directory.
	Protect []string
	// BackTo names, for single checks of the gate of the step, the earlier
	// step of the same loop whose work repairs what the check finds
	// (ADR-0061). The key is <package>/<check>, the value the id of the step.
	BackTo map[string]string
}

// Config is a parsed runner.yaml.
type Config struct {
	// BudgetUSD limits all agent sessions of one run. Zero means no limit.
	BudgetUSD float64
	// BudgetUSDPerTask is what each task of a plan adds to BudgetUSD.
	BudgetUSDPerTask float64
	// DenyTools are the permission rules no agent gets, whoever asks.
	DenyTools []string
	// MaxReturns is how often one run of a loop may go back to an earlier
	// step (ADR-0061). Zero means a run never goes back.
	MaxReturns int
	// MaxRuns is how many runs may be at work at once in a home workspace
	// and its run workspaces (ADR-0065). It is 1 without the setting.
	MaxRuns int

	defaults Settings
	steps    map[factory.Address]override
}

type override struct {
	Model          string   `yaml:"model"`
	Tools          []string `yaml:"tools"`
	MaxAttempts    int      `yaml:"max_attempts"`
	BudgetUSD      float64  `yaml:"budget_usd"`
	TimeoutMinutes int      `yaml:"timeout_minutes"`
	Protect        []string `yaml:"protect"`
	// BackTo lists the checks for each earlier step, as the file has them.
	BackTo map[string][]string `yaml:"back_to"`
}

type file struct {
	BudgetUSD        float64             `yaml:"budget_usd"`
	BudgetUSDPerTask float64             `yaml:"budget_usd_per_task"`
	DenyTools        []string            `yaml:"deny_tools"`
	MaxReturns       int                 `yaml:"max_returns"`
	MaxRuns          *int                `yaml:"max_runs"`
	Defaults         override            `yaml:"defaults"`
	Steps            map[string]override `yaml:"steps"`
}

// Default is the configuration of a workspace without a runner.yaml: an
// agent may read and edit files and nothing else.
func Default() *Config {
	return &Config{
		MaxRuns: 1,
		defaults: Settings{
			Tools:       []string{"Read", "Glob", "Grep", "Edit", "Write"},
			MaxAttempts: 3,
			Timeout:     30 * time.Minute,
		},
		steps: map[factory.Address]override{},
	}
}

// Load reads the runner settings at path. A missing file gives Default.
func Load(path string, f *factory.Factory) (*Config, error) {
	src, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, err
	}
	cfg, err := Parse(src, f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// MaxRunsIn reads the limit of the runs at once from the runner settings at
// path, and nothing else of them, so that it needs no factory. found is
// false when there is no such file or it cannot be read as settings.
func MaxRunsIn(path string) (limit int, found bool) {
	src, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	var raw struct {
		MaxRuns *int `yaml:"max_runs"`
	}
	if err := yaml.Unmarshal(src, &raw); err != nil {
		return 0, false
	}
	if raw.MaxRuns == nil || *raw.MaxRuns < 1 {
		return 1, true
	}
	return *raw.MaxRuns, true
}

// Parse validates src against the runner specification and checks that every
// step it names is a step of f.
func Parse(src []byte, f *factory.Factory) (*Config, error) {
	if err := schema.Validate(runnerSchema, src); err != nil {
		return nil, err
	}
	var raw file
	if err := yaml.Unmarshal(src, &raw); err != nil {
		return nil, err
	}

	cfg := Default()
	cfg.BudgetUSD = raw.BudgetUSD
	cfg.BudgetUSDPerTask = raw.BudgetUSDPerTask
	cfg.DenyTools = raw.DenyTools
	cfg.MaxReturns = raw.MaxReturns
	if raw.MaxRuns != nil {
		cfg.MaxRuns = *raw.MaxRuns
	}
	if err := inWorkspace("defaults", raw.Defaults.Protect); err != nil {
		return nil, err
	}
	if len(raw.Defaults.BackTo) > 0 {
		return nil, errors.New("defaults has back_to, which belongs to the settings of one step")
	}
	cfg.defaults = raw.Defaults.apply(cfg.defaults)
	for _, key := range slices.Sorted(maps.Keys(raw.Steps)) {
		loop, step, _ := strings.Cut(key, "/")
		addr := factory.Address{Loop: loop, Step: step}
		if !f.Has(addr) {
			return nil, fmt.Errorf("steps names %s, which is not a step of factory %q", key, f.Name)
		}
		if err := inWorkspace("steps."+key, raw.Steps[key].Protect); err != nil {
			return nil, err
		}
		if err := earlier(f, addr, raw.Steps[key].BackTo); err != nil {
			return nil, err
		}
		cfg.steps[addr] = raw.Steps[key]
	}
	return cfg, nil
}

// inWorkspace checks that every protected path is a relative path that does
// not leave the workspace.
func inWorkspace(where string, paths []string) error {
	for _, path := range paths {
		if !filepath.IsLocal(filepath.FromSlash(strings.TrimSuffix(path, "/"))) {
			return fmt.Errorf("%s protects %q, which is not a path inside the workspace", where, path)
		}
	}
	return nil
}

// earlier checks that every step under back_to of the step at addr is a
// step of the same loop that comes before it, and that no check is named
// for two steps: the run can go back to one step only.
func earlier(f *factory.Factory, addr factory.Address, backTo map[string][]string) error {
	steps := f.Loops[addr.Loop].Steps
	at := slices.IndexFunc(steps, func(s factory.Step) bool { return s.ID == addr.Step })
	named := map[string]string{}
	for _, id := range slices.Sorted(maps.Keys(backTo)) {
		if to := slices.IndexFunc(steps, func(s factory.Step) bool { return s.ID == id }); to < 0 || to >= at {
			return fmt.Errorf("steps.%s sends a run back to %q, which is not a step of loop %q that comes before %s", addr, id, addr.Loop, addr.Step)
		}
		for _, check := range backTo[id] {
			if other, twice := named[check]; twice {
				return fmt.Errorf("steps.%s names two steps for the check %s under back_to: %s and %s", addr, check, other, id)
			}
			named[check] = id
		}
	}
	return nil
}

// RunBudget is the limit of a run whose step works through the given number
// of tasks: BudgetUSD, and BudgetUSDPerTask for each task. Zero means no
// limit.
func (c *Config) RunBudget(tasks int) float64 {
	if c.BudgetUSD == 0 {
		return 0
	}
	return c.BudgetUSD + c.BudgetUSDPerTask*float64(tasks)
}

// SessionBudget is the limit of one agent session of a step that sets none
// of its own. Zero means no limit.
func (c *Config) SessionBudget() float64 { return c.defaults.BudgetUSD }

// For returns the settings of the step at addr: the defaults with the step's
// own fields laid over them.
func (c *Config) For(addr factory.Address) Settings {
	return c.steps[addr].apply(c.defaults)
}

// SetModel gives the agent of the step at addr the model, for the run that
// uses this configuration, over what the settings say. Every other setting
// stays (BR-0228).
func (c *Config) SetModel(addr factory.Address, model string) {
	o := c.steps[addr]
	o.Model = model
	c.steps[addr] = o
}

// Grant returns the tools of one agent session: the tools of its step, then
// the tools the step's guidance needs, without the rules DenyTools names.
// refused lists the needed tools that were left out for that reason.
func (c *Config) Grant(stepTools, needs []string) (tools, refused []string) {
	for _, tool := range stepTools {
		if !slices.Contains(c.DenyTools, tool) && !slices.Contains(tools, tool) {
			tools = append(tools, tool)
		}
	}
	for _, tool := range needs {
		switch {
		case slices.Contains(c.DenyTools, tool):
			refused = append(refused, tool)
		case !slices.Contains(tools, tool):
			tools = append(tools, tool)
		}
	}
	return tools, refused
}

// apply lays every field o sets over base.
func (o override) apply(base Settings) Settings {
	if o.Model != "" {
		base.Model = o.Model
	}
	if o.Tools != nil {
		base.Tools = o.Tools
	}
	if o.MaxAttempts != 0 {
		base.MaxAttempts = o.MaxAttempts
	}
	if o.BudgetUSD != 0 {
		base.BudgetUSD = o.BudgetUSD
	}
	if o.TimeoutMinutes != 0 {
		base.Timeout = time.Duration(o.TimeoutMinutes) * time.Minute
	}
	if o.Protect != nil {
		base.Protect = o.Protect
	}
	if o.BackTo != nil {
		base.BackTo = map[string]string{}
		for id, checks := range o.BackTo {
			for _, check := range checks {
				base.BackTo[check] = id
			}
		}
	}
	base.Tools = slices.Clone(base.Tools)
	base.Protect = slices.Clone(base.Protect)
	return base
}
