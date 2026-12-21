package ops

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/teoeter/baukasten-factory/core/internal/apm"
	"github.com/teoeter/baukasten-factory/fgc/contract"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// DefaultSkillsPackage is the folder of the package of the workspace that
// packing writes into when the operator names no other (ADR-0043).
const DefaultSkillsPackage = "team-skills"

// SkillsFolder is where the skills of a workspace are, relative to it.
const SkillsFolder = ".claude/skills"

// Skill is a skill of the workspace that no installed package ships.
type Skill struct {
	Name        string
	Description string
	// Dir is the folder of the skill, relative to the workspace, with
	// slashes.
	Dir string
}

// Skills lists the skills of the workspace that no installed package
// ships, by name: each folder below .claude/skills that holds a SKILL.md
// and that the lock file does not name as put there by a package.
func Skills(workspace string) ([]Skill, error) {
	entries, err := os.ReadDir(filepath.Join(workspace, filepath.FromSlash(SkillsFolder)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lock, _ := os.ReadFile(filepath.Join(workspace, PackagesLockFile))
	deployed := apm.Deployed(lock)

	var out []Skill
	for _, entry := range entries {
		dir := SkillsFolder + "/" + entry.Name()
		src, err := os.ReadFile(filepath.Join(workspace, filepath.FromSlash(dir), apm.SkillFile))
		if !entry.IsDir() || err != nil {
			continue
		}
		shipped := slices.ContainsFunc(deployed, func(file string) bool {
			return file == dir || strings.HasPrefix(file, dir+"/")
		})
		if shipped {
			continue
		}
		out = append(out, Skill{Name: entry.Name(), Description: frontMatter(src).Description, Dir: dir})
	}
	return out, nil
}

// frontMatter reads the name and the description that a SKILL.md starts
// with. A file without them gives neither.
func frontMatter(src []byte) (head struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}) {
	text, ok := strings.CutPrefix(string(src), "---\n")
	if !ok {
		return head
	}
	block, _, ok := strings.Cut(text, "\n---")
	if !ok {
		return head
	}
	_ = yaml.Unmarshal([]byte(block), &head)
	head.Description = strings.Join(strings.Fields(head.Description), " ")
	return head
}

// PackRequest names a skill of the workspace and the step whose agent is to
// load it.
type PackRequest struct {
	Skill string
	Step  factory.Address
	// Folder is the package of the workspace to write into, relative to
	// the workspace. Empty means DefaultSkillsPackage.
	Folder string
	// Preview writes nothing and gives what would be written.
	Preview bool
}

// Packed says what packing wrote, or with a preview what it would write.
type Packed struct {
	// Package is the name of the package of the workspace, and Folder
	// where it is.
	Package string
	Folder  string
	Skill   string
	Step    factory.Address
	// Entry is the entry of the contract: the component and the step it
	// extends, as YAML.
	Entry string
	// Files are the files of the workspace that packing writes, relative
	// to it, with slashes.
	Files []string
	// Written is false for a preview.
	Written bool
}

// PackError says why a skill cannot be packed. Nothing was written.
type PackError struct {
	Message string
}

func (e *PackError) Error() string { return e.Message }

func refuse(format string, args ...any) error {
	return &PackError{Message: fmt.Sprintf(format, args...)}
}

var (
	componentName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
	packageName   = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

// Pack puts a skill of the workspace onto a step as guidance: it copies the
// skill into a package of the workspace, adds it to the contract of that
// package as a component of the type skill that extends the step, and adds
// the package to apm.yml of the workspace (ADR-0043). It writes no judge.
//
// It starts no package manager: the step loads the skill after `apm
// install`. It writes nothing when the skill is on the step already, when a
// file it would write has changes that are not committed, or while a run of
// the workspace is at work.
func (s *Session) Pack(r PackRequest) (Packed, error) {
	folder := filepath.ToSlash(filepath.Clean(cmp.Or(r.Folder, DefaultSkillsPackage)))
	out := Packed{Folder: folder, Skill: r.Skill, Step: r.Step}
	if !filepath.IsLocal(filepath.FromSlash(folder)) || folder == "." || strings.HasPrefix(folder+"/", "apm_modules/") || strings.HasPrefix(folder, ".") {
		return out, refuse("%q cannot hold the package of the workspace: name a folder of the workspace, such as %s", r.Folder, DefaultSkillsPackage)
	}
	if !s.Factory.Has(r.Step) {
		return out, refuse("this factory has no step %s", r.Step)
	}
	if !componentName.MatchString(r.Skill) {
		return out, refuse("%q cannot be the id of a component: a skill is packed under the name of its folder, in lower case letters, digits, dots, underscores and hyphens", r.Skill)
	}
	root := filepath.Join(s.Workspace, filepath.FromSlash(folder))

	// The name of the package: what its apm.yml says, or the folder.
	out.Package = filepath.Base(root)
	manifest := filepath.Join(root, PackagesFile)
	newPackage := true
	if src, err := os.ReadFile(manifest); err == nil {
		var has struct {
			Name string `yaml:"name"`
		}
		if err := yaml.Unmarshal(src, &has); err != nil || has.Name == "" {
			return out, refuse("%s/%s names no package", folder, PackagesFile)
		}
		out.Package, newPackage = has.Name, false
	}
	if !packageName.MatchString(out.Package) {
		return out, refuse("%q cannot be the name of a package: name a folder in lower case letters, digits and hyphens", out.Package)
	}

	// The skill comes from the workspace, or the package has it already
	// from an earlier packing onto another step.
	source := filepath.Join(s.Workspace, filepath.FromSlash(SkillsFolder), r.Skill)
	target := filepath.Join(root, apm.SkillDir(r.Skill))
	inPackage := isFile(filepath.Join(target, apm.SkillFile))
	if !inPackage && !isFile(filepath.Join(source, apm.SkillFile)) {
		return out, refuse("the workspace has no skill %q: a skill is a folder with a %s below %s", r.Skill, apm.SkillFile, SkillsFolder)
	}

	contractFile := filepath.Join(root, "contract.yaml")
	before, err := os.ReadFile(contractFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return out, err
	}
	after, err := withSkill(before, out.Package, r.Skill, r.Step)
	if err != nil {
		return out, err
	}
	if _, err := contract.Parse(after); err != nil {
		return out, refuse("%s/contract.yaml would not be valid: %v", folder, err)
	}

	workspaceManifest := filepath.Join(s.Workspace, PackagesFile)
	deps, err := os.ReadFile(workspaceManifest)
	if errors.Is(err, fs.ErrNotExist) {
		return out, refuse("the workspace has no %s: the package manager installs a package only from it", PackagesFile)
	}
	if err != nil {
		return out, err
	}
	withDep, added, err := withDependency(deps, folder)
	if err != nil {
		return out, refuse("%s: %v", PackagesFile, err)
	}

	out.Entry = fmt.Sprintf("package: %s\ncomponents:\n  %s:\n    type: skill\n\nextends:\n  - loop: %s\n    step: %s\n    with: [%s]\n", out.Package, r.Skill, r.Step.Loop, r.Step.Step, r.Skill)
	if newPackage {
		out.Files = append(out.Files, folder+"/"+PackagesFile)
	}
	out.Files = append(out.Files, folder+"/contract.yaml")
	if !inPackage {
		out.Files = append(out.Files, folder+"/"+filepath.ToSlash(apm.SkillDir(r.Skill)))
	}
	if added {
		out.Files = append(out.Files, PackagesFile)
	}
	if r.Preview {
		return out, nil
	}

	if err := PackagesFree(s.Workspace, folder); err != nil {
		return out, err
	}
	if newPackage {
		text := fmt.Sprintf("name: %s\nversion: 0.1.0\ndescription: The skills of this workspace that the steps of the factory load.\n", out.Package)
		if err := writeFile(manifest, []byte(text)); err != nil {
			return out, err
		}
	}
	if !inPackage {
		if err := os.CopyFS(target, os.DirFS(source)); err != nil {
			return out, err
		}
	}
	if err := writeFile(contractFile, after); err != nil {
		return out, err
	}
	if added {
		if err := os.WriteFile(workspaceManifest, withDep, 0o644); err != nil {
			return out, err
		}
	}
	out.Written = true
	return out, nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func writeFile(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

// withSkill gives the contract src with one more component of the type
// skill that extends the step. An empty src gives a new contract. Every
// other key, value and comment stays.
func withSkill(src []byte, pkg, skill string, step factory.Address) ([]byte, error) {
	if len(bytes.TrimSpace(src)) == 0 {
		src = []byte(fmt.Sprintf("apiVersion: fgc/v1alpha1\nkind: Contract\npackage: %s\ncomponents: {}\nextends: []\n", pkg))
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, refuse("the contract of the package %s cannot be read: repair it by hand first", pkg)
	}
	root := doc.Content[0]
	if name := child(root, "package"); name == nil || name.Value != pkg {
		return nil, refuse("the contract of the package %s is for another package: repair it by hand first", pkg)
	}

	components := mapping(root, "components")
	if has := child(components, skill); has != nil {
		if kind := child(has, "type"); kind == nil || kind.Value != contract.TypeSkill {
			return nil, refuse("the package %s already has a component %q that is not a skill", pkg, skill)
		}
	} else {
		entry := &yaml.Node{Kind: yaml.MappingNode}
		entry.Content = append(entry.Content, scalar("type"), scalar(contract.TypeSkill))
		components.Content = append(components.Content, scalar(skill), entry)
	}

	extends := sequence(root, "extends")
	for _, e := range extends.Content {
		loop, id := child(e, "loop"), child(e, "step")
		if loop == nil || id == nil || loop.Value != step.Loop || id.Value != step.Step {
			continue
		}
		with := sequence(e, "with")
		if slices.ContainsFunc(with.Content, func(n *yaml.Node) bool { return n.Value == skill }) {
			return nil, refuse("the skill %s is already on the step %s, through the package %s", skill, step, pkg)
		}
		with.Content = append(with.Content, scalar(skill))
		return encode(&doc)
	}
	with := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{scalar(skill)}}
	entry := &yaml.Node{Kind: yaml.MappingNode}
	entry.Content = append(entry.Content, scalar("loop"), scalar(step.Loop), scalar("step"), scalar(step.Step), scalar("with"), with)
	extends.Content = append(extends.Content, entry)
	return encode(&doc)
}

// withDependency gives the apm.yml src of a workspace with the package in
// folder as a local dependency, and whether it had to be added.
func withDependency(src []byte, folder string) ([]byte, bool, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, false, errors.New("the file cannot be read: repair it by hand first")
	}
	list := sequence(mapping(doc.Content[0], "dependencies"), "apm")
	for _, dep := range list.Content {
		if dep.Kind == yaml.ScalarNode && filepath.ToSlash(filepath.Clean(dep.Value)) == folder {
			return src, false, nil
		}
	}
	list.Content = append(list.Content, scalar("./"+folder))
	out, err := encode(&doc)
	return out, true, err
}

// child gives the value of key in a mapping, or nil.
func child(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// mapping gives the mapping at key, and adds an empty one when the key is
// not there or holds nothing.
func mapping(m *yaml.Node, key string) *yaml.Node { return container(m, key, yaml.MappingNode) }

// sequence does the same for a list.
func sequence(m *yaml.Node, key string) *yaml.Node { return container(m, key, yaml.SequenceNode) }

func container(m *yaml.Node, key string, kind yaml.Kind) *yaml.Node {
	at := child(m, key)
	if at == nil {
		at = &yaml.Node{}
		m.Content = append(m.Content, scalar(key), at)
	}
	if at.Kind != kind {
		// An empty value, such as `extends: []` or a key without a value.
		*at = yaml.Node{Kind: kind}
	}
	if len(at.Content) == 0 {
		at.Style = 0
	}
	return at
}

func scalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func encode(doc *yaml.Node) ([]byte, error) {
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
