// Package apm finds the Microsoft APM packages installed in a workspace and
// loads the Federated Gate Contracts they ship. It also finds the packages
// that ship a factory definition.
package apm

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/teoeter/baukasten-factory/fgc/contract"
)

const (
	lockfileName = "apm.lock.yaml"
	modulesDir   = "apm_modules"
	contractName = "contract.yaml"
	factoryName  = "factory.yaml"
	manifestName = "apm.yml"
)

// Package is an installed package that ships a contract.
type Package struct {
	// Name is the name in the package's apm.yml.
	Name string
	// Dir is the absolute or workspace-joined path of the installed package.
	Dir      string
	Contract *contract.Contract
}

type lockfile struct {
	Dependencies []struct {
		RepoURL       string   `yaml:"repo_url"`
		DeployedFiles []string `yaml:"deployed_files"`
	} `yaml:"dependencies"`
}

// Module is one installed package, with or without a contract.
type Module struct {
	// Name is the name in the apm.yml of the package.
	Name string
	// Key is how the lock file names the package: its folder below
	// apm_modules, with slashes. The package manager removes it by this key.
	Key string
	// Dir is the installed package.
	Dir         string
	Version     string
	Description string
	// Contract is nil when the package ships none.
	Contract *contract.Contract
	// Factory says the package ships a factory definition.
	Factory bool
}

// FactoryFile is a factory definition that an installed package ships.
type FactoryFile struct {
	// Package is the name of the package that ships the definition.
	Package string
	// Dir is the installed package.
	Dir string
	// Path is the definition itself.
	Path string
}

// Installation is what the installed packages of a workspace give to a
// factory, in the order apm.lock.yaml lists the packages. That order is what
// makes gate resolution deterministic.
type Installation struct {
	// Names lists every installed package, with or without a contract.
	Names []string
	// Modules are all installed packages, with what their apm.yml says.
	Modules []Module
	// Packages are the installed packages that ship a contract.
	Packages []Package
	// Factories are the factory definitions that installed packages ship.
	Factories []FactoryFile
}

// Discover returns the installed packages that ship a contract, in lockfile
// order.
func Discover(workspace string) ([]Package, error) {
	installed, err := Installed(workspace)
	if err != nil {
		return nil, err
	}
	return installed.Packages, nil
}

// Installed reads apm.lock.yaml and every package it lists.
func Installed(workspace string) (*Installation, error) {
	raw, err := os.ReadFile(filepath.Join(workspace, lockfileName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s not found in %s: run `apm install`", lockfileName, workspace)
	}
	if err != nil {
		return nil, err
	}
	var lock lockfile
	if err := yaml.Unmarshal(raw, &lock); err != nil {
		return nil, fmt.Errorf("%s: %w", lockfileName, err)
	}

	installed := &Installation{}
	for _, dep := range lock.Dependencies {
		if !filepath.IsLocal(filepath.FromSlash(dep.RepoURL)) {
			return nil, fmt.Errorf("%s: repo_url %q does not stay inside %s", lockfileName, dep.RepoURL, modulesDir)
		}
		dir := filepath.Join(workspace, modulesDir, filepath.FromSlash(dep.RepoURL))
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("package %s is locked but not installed at %s: run `apm install`", dep.RepoURL, dir)
		}

		module, err := readManifest(dir)
		if err != nil {
			return nil, err
		}
		module.Key, module.Dir = dep.RepoURL, dir
		name := module.Name
		installed.Names = append(installed.Names, name)
		if factoryPath := filepath.Join(dir, factoryName); shipped(dir, factoryName) {
			module.Factory = true
			installed.Factories = append(installed.Factories, FactoryFile{Package: name, Dir: dir, Path: factoryPath})
		}

		contractPath := filepath.Join(dir, contractName)
		if _, err := os.Stat(contractPath); errors.Is(err, fs.ErrNotExist) {
			installed.Modules = append(installed.Modules, module)
			continue
		}
		c, err := contract.Load(contractPath)
		if err != nil {
			return nil, err
		}
		if c.Package != name {
			return nil, fmt.Errorf("%s: contract is for package %q but %s names the package %q", contractPath, c.Package, manifestName, name)
		}
		if err := checkRubrics(dir, c); err != nil {
			return nil, fmt.Errorf("%s: %w", contractPath, err)
		}
		if err := checkGuidance(dir, c); err != nil {
			return nil, fmt.Errorf("%s: %w", contractPath, err)
		}
		module.Contract = c
		installed.Modules = append(installed.Modules, module)
		installed.Packages = append(installed.Packages, Package{Name: name, Dir: dir, Contract: c})
	}
	return installed, nil
}

// readManifest reads what the apm.yml of an installed package says about it.
func readManifest(dir string) (Module, error) {
	path := filepath.Join(dir, manifestName)
	raw, err := os.ReadFile(path)
	if err != nil {
		return Module{}, err
	}
	var manifest struct {
		Name        string `yaml:"name"`
		Version     string `yaml:"version"`
		Description string `yaml:"description"`
	}
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		return Module{}, fmt.Errorf("%s: %w", path, err)
	}
	return Module{Name: manifest.Name, Version: manifest.Version, Description: manifest.Description}, nil
}

// The files of the package manager at the root of a workspace.
const (
	ManifestFile = manifestName
	LockFile     = lockfileName
)

// Deployed lists the files that the lock file src says the package manager
// put into the workspace for the packages, as paths with slashes relative to
// the workspace. A lock file that cannot be read names none.
func Deployed(src []byte) []string {
	var lock lockfile
	if err := yaml.Unmarshal(src, &lock); err != nil {
		return nil
	}
	var files []string
	for _, dep := range lock.Dependencies {
		files = append(files, dep.DeployedFiles...)
	}
	return files
}

// checkRubrics verifies that every judge's rubric is a file inside the package.
func checkRubrics(dir string, c *contract.Contract) error {
	for _, id := range slices.Sorted(maps.Keys(c.Components)) {
		check := c.Components[id]
		if check.Type != contract.TypeJudge {
			continue
		}
		rubric := filepath.FromSlash(check.Judge.Rubric)
		if !filepath.IsLocal(rubric) {
			return fmt.Errorf("check %q: rubric %q must be a path inside the package", id, check.Judge.Rubric)
		}
		if info, err := os.Stat(filepath.Join(dir, rubric)); err != nil || info.IsDir() {
			return fmt.Errorf("check %q: rubric file %q not found", id, check.Judge.Rubric)
		}
	}
	return nil
}

// SkillFile is the file inside a skill's directory that holds the skill itself.
const SkillFile = "SKILL.md"

// SkillDir is the directory of the skill called name, relative to the root of
// the package that ships it.
func SkillDir(name string) string { return filepath.Join(".apm", "skills", name) }

// InstructionFile is the file of the instruction called name, relative to the
// root of the package that ships it.
func InstructionFile(name string) string {
	return filepath.Join(".apm", "instructions", name+".instructions.md")
}

// checkGuidance verifies that every skill and instruction the contract
// declares is one the package ships. A component id resolves inside the
// package, so a package cannot contribute another package's primitives.
func checkGuidance(dir string, c *contract.Contract) error {
	for _, id := range slices.Sorted(maps.Keys(c.Components)) {
		switch c.Components[id].Type {
		case contract.TypeSkill:
			if !shipped(dir, filepath.Join(SkillDir(id), SkillFile)) {
				return fmt.Errorf("component %q is a skill, which the package does not ship at .apm/skills/%s/SKILL.md", id, id)
			}
		case contract.TypeInstruction:
			if !shipped(dir, InstructionFile(id)) {
				return fmt.Errorf("component %q is an instruction, which the package does not ship at .apm/instructions/%s.instructions.md", id, id)
			}
		}
	}
	return nil
}

// shipped reports whether rel is a regular file inside the package at dir.
func shipped(dir, rel string) bool {
	if !filepath.IsLocal(rel) {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, rel))
	return err == nil && info.Mode().IsRegular()
}

// ModulesDir is the folder of the installed packages at the root of a
// workspace.
const ModulesDir = modulesDir

// Named reads the packages that the apm.yml of a workspace names, as it
// writes them: a path from the workspace, or a reference of the package
// manager. there is false when the workspace has no apm.yml. An entry that
// is not one word, or a file that cannot be read as YAML, names nothing.
func Named(workspace string) (names []string, there bool) {
	raw, err := os.ReadFile(filepath.Join(workspace, manifestName))
	if err != nil {
		return nil, false
	}
	var manifest struct {
		Dependencies struct {
			APM []yaml.Node `yaml:"apm"`
		} `yaml:"dependencies"`
	}
	if yaml.Unmarshal(raw, &manifest) != nil {
		return nil, true
	}
	for _, entry := range manifest.Dependencies.APM {
		if entry.Kind == yaml.ScalarNode && entry.Value != "" {
			names = append(names, entry.Value)
		}
	}
	return names, true
}
