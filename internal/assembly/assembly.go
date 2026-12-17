// Package assembly puts the factory of a workspace together from what is
// installed there: it finds the factory definition, in the workspace or in
// the package that ships it, loads the contracts of the installed packages
// and checks that every package a contract or a step relies on is there.
package assembly

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/teoeter/baukasten-factory/internal/apm"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
)

// DefaultFactoryFile is the name of a factory definition at the root of a
// workspace or of a package.
const DefaultFactoryFile = "factory.yaml"

// Assembly is a factory with the packages installed into it.
type Assembly struct {
	Workspace string
	Factory   *factory.Factory
	// FactoryFile is the definition in use.
	FactoryFile string
	// FactoryPackage names the package that ships the definition. It is
	// empty when the definition is the workspace's own.
	FactoryPackage string
	// FactoryDir is the installed package that ships the definition, or the
	// workspace.
	FactoryDir string
	// Packages are the installed packages that ship a contract, in lockfile
	// order.
	Packages []apm.Package
	// Notes say what the user should know and is not an error.
	Notes []string
}

// Origin says where the factory definition comes from, for a report.
func (a *Assembly) Origin() string {
	if a.FactoryPackage != "" {
		return "package " + a.FactoryPackage
	}
	if rel, err := filepath.Rel(a.Workspace, a.FactoryFile); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return a.FactoryFile
}

// Load assembles the factory of workspace.
//
// factoryFile names the definition, relative to the workspace. When it is
// empty, the definition is factory.yaml in the workspace, and else the
// factory.yaml of the one installed package that ships one.
func Load(workspace, factoryFile string) (*Assembly, error) {
	installed, err := apm.Installed(workspace)
	if err != nil {
		return nil, err
	}
	a := &Assembly{Workspace: workspace, Packages: installed.Packages}
	if err := a.locate(factoryFile, installed.Factories); err != nil {
		return nil, err
	}
	if a.Factory, err = factory.Load(a.FactoryFile); err != nil {
		return nil, err
	}
	if err := requiredPackages(installed); err != nil {
		return nil, err
	}
	if err := requiredAtSteps(a.Factory, installed); err != nil {
		return nil, err
	}
	return a, nil
}

// locate decides which factory definition is used.
func (a *Assembly) locate(factoryFile string, shipped []apm.FactoryFile) error {
	a.FactoryDir = a.Workspace
	if factoryFile != "" {
		a.FactoryFile = factoryFile
		if !filepath.IsAbs(factoryFile) {
			a.FactoryFile = filepath.Join(a.Workspace, factoryFile)
		}
		return nil
	}

	own := filepath.Join(a.Workspace, DefaultFactoryFile)
	_, err := os.Stat(own)
	switch {
	case err == nil:
		a.FactoryFile = own
		for _, f := range shipped {
			a.Notes = append(a.Notes, fmt.Sprintf("package %s ships a factory, which is not used: %s of the workspace comes first", f.Package, DefaultFactoryFile))
		}
		return nil
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}

	switch len(shipped) {
	case 0:
		return fmt.Errorf("no factory: the workspace has no %s and no installed package ships one", DefaultFactoryFile)
	case 1:
		a.FactoryFile, a.FactoryPackage, a.FactoryDir = shipped[0].Path, shipped[0].Package, shipped[0].Dir
		return nil
	}
	names := make([]string, len(shipped))
	for i, f := range shipped {
		names[i] = f.Package
	}
	return fmt.Errorf("%d installed packages ship a factory (%s): install one of them, or name the one to use with --factory", len(shipped), strings.Join(names, ", "))
}

// requiredPackages checks that every package a contract requires is
// installed.
func requiredPackages(installed *apm.Installation) error {
	for _, pkg := range installed.Packages {
		for _, name := range pkg.Contract.Requires {
			if !slices.Contains(installed.Names, name) {
				return fmt.Errorf("package %s requires package %s, which is not installed: add it to apm.yml and run `apm install`", pkg.Name, name)
			}
		}
	}
	return nil
}

// requiredAtSteps checks that every package a step relies on is installed
// and adds a blocking check to the gate of that step. A gate without checks
// passes, so without this a removed package would leave its step unchecked.
func requiredAtSteps(f *factory.Factory, installed *apm.Installation) error {
	for _, addr := range f.Walk() {
		step, _ := f.StepAt(addr)
		for _, name := range step.Requires {
			if !slices.Contains(installed.Names, name) {
				return fmt.Errorf("step %s requires package %s, which is not installed: add it to apm.yml and run `apm install`", addr, name)
			}
			blocks := slices.ContainsFunc(gate.Resolve(addr, installed.Packages).Checks, func(c gate.PlannedCheck) bool {
				return c.Package == name && c.OnFail == contract.OnFailBlock
			})
			if !blocks {
				return fmt.Errorf("step %s requires package %s, which adds no blocking check to the gate of that step", addr, name)
			}
		}
	}
	return nil
}
