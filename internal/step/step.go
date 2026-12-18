// Package step resolves the skills and instructions installed contracts give
// to the work of a factory step: the step brief.
package step

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/teoeter/baukasten-factory/internal/apm"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factory"
)

// Entry is one skill or instruction a package gives to a step.
type Entry struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	// Path is relative to the workspace: the skill's directory, or the
	// instruction's file.
	Path string `json:"path"`
	// Content is the text to load: SKILL.md for a skill, the file for an
	// instruction.
	Content string `json:"content"`
}

// Action is deterministic work a package gives to a step. The host runs it
// after the step's agent and before the gate.
type Action struct {
	Package    string             `json:"package"`
	Name       string             `json:"name"`
	PackageDir string             `json:"-"`
	Component  contract.Component `json:"-"`
	Command    []string           `json:"command"`
}

// Brief is every skill and instruction the installed packages give to one
// step, in the order it should be loaded. The engine produces it; whatever
// launches the step's agent loads it.
type Brief struct {
	Loop         string  `json:"loop"`
	Step         string  `json:"step"`
	Instructions []Entry `json:"instructions"`
	Skills       []Entry `json:"skills"`
	// Tools are the permission rules the agent needs to follow the
	// instructions and skills, as their packages declare them. Whatever
	// launches the agent decides which of them it grants.
	Tools []string `json:"tools"`
	// Actions run after the agent, in this order.
	Actions []Action `json:"actions"`
}

// Resolve builds the brief for the step at addr.
//
// Order is deterministic: packages as given (lockfile order), entries of
// extends in file order, component ids in listed order. A component a
// package gives to the step more than once is kept at its first position.
// The brief is the union across packages: no package overrides or removes
// another's entry, and the tools are the union of what the loaded components
// need. Validators and judges are not part of the brief; package gate
// resolves them. A step that runs another loop does no work of its own,
// so its brief is empty.
func Resolve(f *factory.Factory, workspace string, pkgs []apm.Package, addr factory.Address) (*Brief, error) {
	brief := &Brief{Loop: addr.Loop, Step: addr.Step, Instructions: []Entry{}, Skills: []Entry{}, Tools: []string{}, Actions: []Action{}}
	if f.RunsLoop(addr) {
		return brief, nil
	}

	for _, pkg := range pkgs {
		seen := map[string]bool{}
		for _, ext := range pkg.Contract.Extends {
			if ext.Loop != addr.Loop || ext.Step != addr.Step {
				continue
			}
			for _, id := range ext.With {
				component := pkg.Contract.Components[id]
				kind := component.Type
				if component.IsAction() && !seen[id] && component.Run != nil {
					seen[id] = true
					brief.Actions = append(brief.Actions, Action{Package: pkg.Name, Name: id, PackageDir: pkg.Dir, Component: component, Command: component.Run.Exec})
					continue
				}
				if !isGuidance(kind) || seen[id] {
					continue
				}
				seen[id] = true
				for _, tool := range component.Tools {
					if !slices.Contains(brief.Tools, tool) {
						brief.Tools = append(brief.Tools, tool)
					}
				}

				// A skill is its directory, loaded through SKILL.md; an
				// instruction is one file.
				path := filepath.Join(pkg.Dir, apm.InstructionFile(id))
				file := path
				if kind == contract.TypeSkill {
					path = filepath.Join(pkg.Dir, apm.SkillDir(id))
					file = filepath.Join(path, apm.SkillFile)
				}
				entry, err := load(workspace, pkg.Name, id, path, file)
				if err != nil {
					return nil, fmt.Errorf("package %s gives %s %q to %s: %w", pkg.Name, kind, id, addr, err)
				}
				if kind == contract.TypeSkill {
					brief.Skills = append(brief.Skills, entry)
				} else {
					brief.Instructions = append(brief.Instructions, entry)
				}
			}
		}
	}
	return brief, nil
}

// isGuidance reports whether a component of this type is loaded for a step's
// work.
func isGuidance(kind string) bool {
	return kind == contract.TypeSkill || kind == contract.TypeInstruction
}

// load reads file and reports path relative to the workspace.
func load(workspace, pkg, name, path, file string) (Entry, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return Entry{}, err
	}
	if rel, err := filepath.Rel(workspace, path); err == nil {
		path = rel
	}
	return Entry{Package: pkg, Name: name, Path: filepath.ToSlash(path), Content: string(content)}, nil
}

// Warnings describes every entry of extends that gives a skill or an
// instruction to a step which runs another loop. Such an entry is legal, but
// the skill or instruction is never loaded and the user should know. Checks
// in the same entry still run at the step's gate.
func Warnings(f *factory.Factory, pkgs []apm.Package) []string {
	var warnings []string
	for _, pkg := range pkgs {
		for i, ext := range pkg.Contract.Extends {
			addr := factory.Address{Loop: ext.Loop, Step: ext.Step}
			if !f.RunsLoop(addr) {
				continue
			}
			for _, id := range ext.With {
				if c := pkg.Contract.Components[id]; isGuidance(c.Type) || c.IsAction() {
					warnings = append(warnings, fmt.Sprintf("package %s: extends %d gives skills, instructions or actions to %s, which runs another loop and does no work of its own; they are not loaded or run", pkg.Name, i+1, addr))
					break
				}
			}
		}
	}
	return warnings
}
