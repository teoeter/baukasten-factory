package view

import (
	"errors"
	"slices"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// ErrNoPackage says no package of that name is installed.
var ErrNoPackage = errors.New("no such package")

// Packages is the installed packages of the workspace.
type Packages struct {
	// Valid is false when the factory or a contract is not valid. Errors
	// then says why. The packages are listed all the same, as far as the
	// lock file can be read, without the steps: a person repairs the
	// factory by its packages.
	Valid    bool               `json:"valid"`
	Errors   []string           `json:"errors"`
	Packages []InstalledPackage `json:"packages"`
}

// StepRef names one step of the factory.
type StepRef struct {
	Loop string `json:"loop"`
	Step string `json:"step"`
}

// InstalledPackage is one installed package: what it adds to which step,
// and what needs it.
type InstalledPackage struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	// Dir is where the package is installed, relative to the workspace.
	Dir string `json:"dir"`
	// Contract is false for a package that ships no contract: it adds
	// nothing to a step.
	Contract bool `json:"contract"`
	// Factory says the package ships the factory definition in use.
	Factory bool `json:"factory"`
	// Requires are the packages that this one requires. RequiredBy are the
	// installed packages that require this one, and RequiredAt the steps of
	// the factory that do. Without this package the factory is not valid.
	Requires   []string           `json:"requires"`
	RequiredBy []string           `json:"required_by"`
	RequiredAt []StepRef          `json:"required_at"`
	Components []PackageComponent `json:"components"`
	// Steps are the steps that the package extends, in the order the
	// factory reaches them.
	Steps []StepRef `json:"steps"`
}

// PackageComponent is one component of a package.
type PackageComponent struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Description string `json:"description"`
	// Threshold is the score at which a judge passes. Zero for every other
	// type.
	Threshold float64 `json:"threshold"`
	// Steps are the steps that the component sits on.
	Steps []StepRef `json:"steps"`
}

// OnePackage is one installed package with the numbers of its checks in
// the runs.
type OnePackage struct {
	InstalledPackage
	// Runs counts the recorded runs of the workspace. Zero means the runs
	// have no numbers for the package yet.
	Runs int `json:"runs"`
	// Checks are the checks of the package that gave a verdict, the one
	// that failed most often first.
	Checks []PackageCheck `json:"checks"`
	// Findings are the findings of those checks that came back most often.
	Findings []PackageFinding `json:"findings"`
}

// PackageCheck is how one check of a package decided over all runs.
type PackageCheck struct {
	Check  string `json:"check"`
	Type   string `json:"type"`
	Ran    int    `json:"ran"`
	Failed int    `json:"failed"`
	// MeanScore is the mean score of a judge. Null for every other type.
	MeanScore *float64 `json:"mean_score"`
	// Threshold is the score at which the judge passes. Zero for every
	// other type.
	Threshold float64 `json:"threshold"`
}

// PackageFinding is how often one finding of a check came back.
type PackageFinding struct {
	Check string `json:"check"`
	// Key is the rule of a finding of a validator or the criterion of a
	// finding of a judge. Empty for a finding that has neither.
	Key   string `json:"key"`
	Count int    `json:"count"`
}

func refs(addrs []factory.Address) []StepRef {
	out := []StepRef{}
	for _, a := range addrs {
		out = append(out, StepRef{Loop: a.Loop, Step: a.Step})
	}
	return out
}

func installed(p ops.PackageInfo) InstalledPackage {
	out := InstalledPackage{
		Name: p.Name, Version: p.Version, Description: p.Description, Dir: p.Dir, Contract: p.Contract, Factory: p.Factory,
		Requires: append([]string{}, p.Requires...), RequiredBy: append([]string{}, p.RequiredBy...), RequiredAt: refs(p.RequiredAt),
		Components: []PackageComponent{}, Steps: refs(p.Steps),
	}
	for _, c := range p.Components {
		out.Components = append(out.Components, PackageComponent{ID: c.ID, Type: c.Type, Description: c.Description, Threshold: c.Threshold, Steps: refs(c.Steps)})
	}
	return out
}

// Packages gives the installed packages, in the order of the lock file.
func (w Workspace) Packages() Packages {
	out := Packages{Errors: []string{}, Packages: []InstalledPackage{}}
	if _, err := ops.Open(w.Dir, ""); err != nil {
		out.Errors = lines(err)
	} else {
		out.Valid = true
	}
	list, err := ops.Packages(w.Dir)
	if err != nil {
		if out.Valid {
			out.Valid, out.Errors = false, lines(err)
		}
		return out
	}
	for _, p := range list {
		out.Packages = append(out.Packages, installed(p))
	}
	return out
}

// Package gives one installed package and how its checks did in the runs.
func (w Workspace) Package(name string) (OnePackage, error) {
	list, err := ops.Packages(w.Dir)
	if err != nil {
		return OnePackage{}, ErrNoPackage
	}
	at := slices.IndexFunc(list, func(p ops.PackageInfo) bool { return p.Name == name })
	if at < 0 {
		return OnePackage{}, ErrNoPackage
	}
	out := OnePackage{InstalledPackage: installed(list[at]), Checks: []PackageCheck{}, Findings: []PackageFinding{}}
	runs, err := journal.All(w.Dir)
	if err != nil {
		return out, err
	}
	numbers := ops.NumbersOf(runs, name)
	out.Runs = numbers.Runs
	for _, c := range numbers.Checks {
		check := PackageCheck{Check: c.Check[len(name)+1:], Type: c.Type, Ran: c.Ran, Failed: c.Failed, MeanScore: c.MeanScore}
		for _, component := range list[at].Components {
			if component.ID == check.Check {
				check.Threshold = component.Threshold
			}
		}
		out.Checks = append(out.Checks, check)
	}
	for _, f := range numbers.Findings {
		out.Findings = append(out.Findings, PackageFinding{Check: f.Check[len(name)+1:], Key: f.Key, Count: f.Count})
	}
	return out, nil
}

// Skills is the skills of the workspace that a person can pack onto a step.
type Skills struct {
	// Folder is where the skills of a workspace are looked for.
	Folder string  `json:"folder"`
	Skills []Skill `json:"skills"`
}

// Skill is a skill of the workspace that no installed package ships.
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Dir         string `json:"dir"`
}

// Skills gives the skills of the workspace that no installed package ships.
func (w Workspace) Skills() (Skills, error) {
	out := Skills{Folder: ops.SkillsFolder, Skills: []Skill{}}
	list, err := ops.Skills(w.Dir)
	if err != nil {
		return out, err
	}
	for _, s := range list {
		out.Skills = append(out.Skills, Skill(s))
	}
	return out, nil
}
