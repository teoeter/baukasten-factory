package ops

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/teoeter/baukasten-factory/core/internal/apm"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/stats"
	"github.com/teoeter/baukasten-factory/fgc/contract"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// The files of the package manager at the root of a workspace.
const (
	PackagesFile     = apm.ManifestFile
	PackagesLockFile = apm.LockFile
)

// PackageInfo is one installed package: what it adds to which step, and
// what needs it.
type PackageInfo struct {
	Name        string
	Version     string
	Description string
	// Dir is the installed package, relative to the workspace, with slashes.
	Dir string
	// Key is how the lock file names the package. The package manager
	// removes the package by this key.
	Key string
	// Contract says the package ships a contract. A package without one
	// adds nothing to a step.
	Contract bool
	// Factory says the package ships the factory definition in use.
	Factory bool
	// Requires are the packages that the contract of this one requires.
	Requires []string
	// RequiredBy are the installed packages whose contract requires this
	// one, and RequiredAt the steps of the factory that require it. Without
	// this package the factory is not valid (BR-0008).
	RequiredBy []string
	RequiredAt []factory.Address
	// Components are in the order of their ids.
	Components []ComponentInfo
	// Steps are the steps that the package extends, in the order the
	// factory reaches them.
	Steps []factory.Address
}

// ComponentInfo is one component of a package.
type ComponentInfo struct {
	ID          string
	Type        string
	Description string
	// Threshold is the score at which a judge passes. Zero for every other
	// type.
	Threshold float64
	// Steps are the steps of the factory that the component sits on, in the
	// order the factory reaches them.
	Steps []factory.Address
}

// PackageList gives every installed package in the order of the lock file.
func (s *Session) PackageList() ([]PackageInfo, error) {
	return packageList(s.Workspace, s.Factory, s.Assembly.FactoryPackage)
}

// Packages gives every installed package of a workspace in the order of the
// lock file. It also reads a workspace whose factory is not valid, as far as
// the lock file and the installed packages can be read: a person must see
// the packages to repair the factory. Without a factory no step is named.
func Packages(workspace string) ([]PackageInfo, error) {
	workspace, err := filepath.Abs(workspace)
	if err != nil {
		return nil, err
	}
	if s, err := Open(workspace, ""); err == nil {
		return s.PackageList()
	}
	return packageList(workspace, nil, "")
}

func packageList(workspace string, f *factory.Factory, factoryPackage string) ([]PackageInfo, error) {
	installed, err := apm.Installed(workspace)
	if err != nil {
		return nil, err
	}
	var walk []factory.Address
	if f != nil {
		walk = f.Walk()
	}
	var out []PackageInfo
	for _, m := range installed.Modules {
		info := PackageInfo{
			Name:        m.Name,
			Version:     m.Version,
			Description: m.Description,
			Dir:         m.Dir,
			Key:         m.Key,
			Contract:    m.Contract != nil,
			Factory:     m.Factory && factoryPackage == m.Name,
		}
		if rel, err := filepath.Rel(workspace, m.Dir); err == nil {
			info.Dir = filepath.ToSlash(rel)
		}
		for _, other := range installed.Packages {
			if slices.Contains(other.Contract.Requires, m.Name) {
				info.RequiredBy = append(info.RequiredBy, other.Name)
			}
		}
		for _, addr := range walk {
			if step, _ := f.StepAt(addr); slices.Contains(step.Requires, m.Name) {
				info.RequiredAt = append(info.RequiredAt, addr)
			}
		}
		if m.Contract != nil {
			info.Requires = slices.Clone(m.Contract.Requires)
			info.Components = components(m.Contract, walk)
		}
		for _, addr := range walk {
			on := slices.ContainsFunc(info.Components, func(c ComponentInfo) bool { return slices.Contains(c.Steps, addr) })
			if on {
				info.Steps = append(info.Steps, addr)
			}
		}
		out = append(out, info)
	}
	return out, nil
}

// components lists the components of a contract with the steps of the
// factory that each sits on.
func components(c *contract.Contract, walk []factory.Address) []ComponentInfo {
	var out []ComponentInfo
	for _, id := range sortedKeys(c.Components) {
		def := c.Components[id]
		info := ComponentInfo{ID: id, Type: def.Type, Description: def.Description}
		if def.Judge != nil {
			info.Threshold = def.Judge.PassScore()
		}
		for _, addr := range walk {
			on := slices.ContainsFunc(c.Extends, func(e contract.Extension) bool {
				return e.Loop == addr.Loop && e.Step == addr.Step && slices.Contains(e.With, id)
			})
			if on {
				info.Steps = append(info.Steps, addr)
			}
		}
		out = append(out, info)
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// PackageNumbers is how the checks of one package did in the runs.
type PackageNumbers struct {
	// Runs counts the recorded runs of the workspace.
	Runs int
	// Checks are the checks of the package that gave a verdict, the one
	// that failed most often first.
	Checks []stats.Check
	// Findings are the findings of those checks that came back most often.
	Findings []stats.FindingCount
}

// NumbersOf picks the numbers of one package out of what the runs add up to.
func NumbersOf(runs []*journal.Run, name string) PackageNumbers {
	sum := stats.Summarise(runs)
	out := PackageNumbers{Runs: sum.Runs}
	for _, c := range sum.Checks {
		if strings.HasPrefix(c.Check, name+"/") {
			out.Checks = append(out.Checks, c)
		}
	}
	for _, f := range sum.TopFindings {
		if strings.HasPrefix(f.Check, name+"/") {
			out.Findings = append(out.Findings, f)
		}
	}
	return out
}

// PackagesFree checks that a change of the packages can be made for a
// person and committed alone: no run of the workspace is at work, and the
// files of the package manager and the folders that the change writes have
// no changes that are not committed (ADR-0050).
func PackagesFree(workspace string, folders ...string) error {
	runs, err := journal.All(workspace)
	if err != nil {
		return err
	}
	for _, run := range runs {
		if run.Status == journal.Running {
			return &AtWorkError{Run: run.ID, Packages: true}
		}
	}
	if !inRepository(workspace) {
		return nil
	}
	for _, file := range append([]string{PackagesFile, PackagesLockFile}, folders...) {
		if status, err := git(workspace, "status", "--porcelain", "--", file); err == nil && strings.TrimSpace(status) != "" {
			return &UncommittedError{File: file, Packages: true}
		}
	}
	return nil
}

// CommitPackages commits a change of the packages for the person by, as one
// commit (ADR-0050). The commit holds the two files of the package manager,
// the files that the lock file names as put into the workspace, before and
// after the change, and the folders, each a package of the workspace. A file
// that did not change, or that version control ignores, is not in it.
//
// The commit is made also when the factory is not valid after the change:
// its message then says so. Saved.Commit is empty when nothing changed and
// outside a repository. When version control refuses the commit, the files
// stay as they are.
func CommitPackages(workspace, by, subject string, folders ...string) (Saved, error) {
	workspace, err := filepath.Abs(workspace)
	if err != nil {
		return Saved{}, err
	}
	saved := Saved{File: PackagesFile}
	if !inRepository(workspace) {
		return saved, nil
	}

	names := []string{PackagesFile, PackagesLockFile}
	// A file of a removed package is named only by the lock file of the
	// last commit.
	before, _ := git(workspace, "show", "HEAD:./"+PackagesLockFile)
	now, _ := os.ReadFile(filepath.Join(workspace, PackagesLockFile))
	names = append(names, apm.Deployed([]byte(before))...)
	names = append(names, apm.Deployed(now)...)
	for _, folder := range folders {
		names = append(names, filepath.ToSlash(folder))
	}

	var files []string
	for _, name := range names {
		name = strings.TrimSuffix(name, "/")
		if !filepath.IsLocal(filepath.FromSlash(name)) || slices.Contains(files, name) {
			continue
		}
		// Version control lists a file that changed or is new, and no file
		// that it ignores.
		if status, err := git(workspace, "status", "--porcelain", "--", name); err != nil || strings.TrimSpace(status) == "" {
			continue
		}
		files = append(files, name)
	}
	if len(files) == 0 {
		return saved, nil
	}
	saved.Files = files

	body := "The factory and its contracts are valid."
	if _, err := Open(workspace, ""); err != nil {
		first, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
		body = "The factory is not valid after this change: " + first
	}
	commit, err := commitFiles(workspace, files, by, subject, body)
	if err != nil {
		// The lock file and the installed packages belong together: the
		// files stay as the package manager left them.
		_, _ = git(workspace, append([]string{"reset", "--quiet", "--"}, files...)...)
		var refused *CommitError
		if errors.As(err, &refused) {
			refused.Packages = true
		}
		return saved, err
	}
	saved.Commit = commit
	return saved, nil
}

// inRepository reports whether the workspace is under version control.
func inRepository(workspace string) bool {
	inside, err := git(workspace, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(inside) == "true"
}
