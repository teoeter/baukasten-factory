package fixture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/teoeter/baukasten-factory/core/factorytest"
)

// Apm is a stand-in for the package manager, so that no test starts the
// program apm. It prints what apm 0.27.0 prints, and it changes the files of
// a workspace as apm does: apm.yml, apm.lock.yaml, the folder apm_modules
// and the files that a package puts into the workspace.
type Apm struct {
	mu sync.Mutex
	// Marketplaces are the marketplaces that the stand-in knows.
	Marketplaces []ApmMarketplace
	// Warning is printed as a warning after a package was removed.
	Warning string
	// Calls are the arguments of each call, in order.
	Calls [][]string
}

// ApmMarketplace is a marketplace of the stand-in.
type ApmMarketplace struct {
	Name, Source string
	Packages     []ApmPackage
}

// ApmPackage is a package that a marketplace of the stand-in offers.
type ApmPackage struct {
	Name, Description, Version string
	// Files are the files of the package. A package without files cannot
	// be fetched: its install fails.
	Files map[string]string
	// Deployed are the files that the install puts into the workspace.
	Deployed map[string]string
}

const securityContract = `apiVersion: fgc/v1alpha1
kind: Contract
package: go-security
components:
  secure-go:
    type: instruction
    description: Keep secrets and risky calls out of the code.
extends:
  - loop: inner
    step: implement
    with: [secure-go]
`

const needyContract = `apiVersion: fgc/v1alpha1
kind: Contract
package: docs-review
requires: [docs-style]
components:
  docs-rules:
    type: instruction
extends:
  - loop: outer
    step: review
    with: [docs-rules]
`

// NewApm gives a stand-in that knows one marketplace, teoeter/baukasten,
// with four packages: demo, which the workspaces of the fixture have
// installed, go-security, docs-review, which requires a package that is not
// installed, and license-check, which cannot be fetched.
func NewApm() *Apm {
	return &Apm{Marketplaces: []ApmMarketplace{{
		Name: "baukasten", Source: "teoeter/baukasten",
		Packages: []ApmPackage{
			{Name: "demo", Description: "Writes the specs and checks them.", Version: "0.1.0"},
			{Name: "go-security", Description: "Keeps secrets and risky calls out of the code.", Version: "0.1.0",
				Files: map[string]string{
					"apm.yml":       "name: go-security\nversion: 0.1.0\ndescription: Keeps secrets and risky calls out of the code.\n",
					"contract.yaml": securityContract,
					".apm/instructions/secure-go.instructions.md": "Keep secrets out of the code.\n",
				},
				Deployed: map[string]string{".claude/rules/secure-go.md": "Keep secrets out of the code.\n"},
			},
			{Name: "docs-review", Description: "A judge that scores whether the change explains itself to a reader.", Version: "0.2.0",
				Files: map[string]string{
					"apm.yml":       "name: docs-review\nversion: 0.2.0\n",
					"contract.yaml": needyContract,
					".apm/instructions/docs-rules.instructions.md": "Explain the change.\n",
				},
			},
			{Name: "license-check", Description: "Refuses dependencies with a licence you do not allow.", Version: "0.1.0"},
		},
	}}}
}

// Run is the stand-in as a tool of api/internal/packages.
func (a *Apm) Run(_ context.Context, dir string, args ...string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Calls = append(a.Calls, args)
	failed := errors.New("exit status 1")
	switch {
	case len(args) == 2 && args[0] == "marketplace" && args[1] == "list":
		return a.list(), nil
	case len(args) == 3 && args[0] == "marketplace" && args[1] == "browse":
		for _, m := range a.Marketplaces {
			if m.Name == args[2] {
				return browse(m), nil
			}
		}
		return fmt.Sprintf("[x] Failed to browse marketplace: Marketplace '%s' is not registered. Run 'apm\nmarketplace add https://github.com/OWNER/REPO' to register it.\n", args[2]), failed
	case len(args) == 4 && args[0] == "marketplace" && args[1] == "add" && args[2] == "--":
		name := path.Base(strings.TrimSuffix(args[3], ".git"))
		if strings.Contains(args[3], "nowhere") {
			return fmt.Sprintf("[*] Registering marketplace '%s'...\n[x] Failed to register marketplace: Failed to fetch marketplace '%s': the repository was not found.\n", name, name), failed
		}
		a.Marketplaces = append(a.Marketplaces, ApmMarketplace{Name: name, Source: args[3]})
		return fmt.Sprintf("[*] Registering marketplace '%s'...\n[+] Marketplace '%s' registered (0 plugins)\n", name, name), nil
	case len(args) == 1 && args[0] == "install":
		return installLocal(dir)
	case len(args) == 4 && args[0] == "init":
		return initManifest(dir)
	case len(args) > 1 && args[0] == "install" && byPath(args[1]):
		return installPaths(dir, args[1:])
	case len(args) > 1 && args[0] == "install":
		return a.install(dir, args[1:])
	case len(args) == 3 && args[0] == "uninstall" && args[1] == "--":
		return a.uninstall(dir, args[2])
	}
	return "Usage: apm [OPTIONS] COMMAND [ARGS]...\n", failed
}

// Called reports whether the stand-in was called with a first argument.
func (a *Apm) Called(first string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, call := range a.Calls {
		if len(call) > 0 && call[0] == first {
			return true
		}
	}
	return false
}

// box draws a table as apm does: the titles between heavy bars, each row
// between light bars.
func box(title string, titles []string, rows [][]string) string {
	width := make([]int, len(titles))
	for i, t := range titles {
		width[i] = len([]rune(t))
	}
	for _, row := range rows {
		for i, cell := range row {
			width[i] = max(width[i], len([]rune(cell)))
		}
	}
	line := func(bar string, cells []string) string {
		var b strings.Builder
		for i, cell := range cells {
			b.WriteString(bar + " " + cell + strings.Repeat(" ", width[i]-len([]rune(cell))) + " ")
		}
		return b.String() + bar + "\n"
	}
	rule := func(left, mid, right, dash string) string {
		var parts []string
		for _, w := range width {
			parts = append(parts, strings.Repeat(dash, w+2))
		}
		return left + strings.Join(parts, mid) + right + "\n"
	}
	out := "\n   " + title + "\n" + rule("┏", "┳", "┓", "━") + line("┃", titles) + rule("┡", "╇", "┩", "━")
	for _, row := range rows {
		out += line("│", row)
	}
	return out + rule("└", "┴", "┘", "─")
}

func (a *Apm) list() string {
	if len(a.Marketplaces) == 0 {
		return "[i] No marketplaces registered. Use 'apm marketplace add SOURCE' to register one\n(OWNER/REPO, HTTPS URL, SSH URL, or local path).\n"
	}
	var rows [][]string
	for _, m := range a.Marketplaces {
		rows = append(rows, []string{m.Name, m.Source, "main", ".claude-plugin/marketplace.json"})
	}
	return "[!] A new version of APM is available: 1.0.0 (current: 0.27.0)\nRun apm self-update to upgrade\n" +
		box("Registered Marketplaces", []string{"Name", "Source", "Ref", "Path"}, rows) +
		"[i] Use 'apm marketplace browse <name>' to see plugins\n"
}

func browse(m ApmMarketplace) string {
	var rows [][]string
	for _, p := range m.Packages {
		rows = append(rows, []string{p.Name, p.Description, p.Version, p.Name + "@" + m.Name})
	}
	return fmt.Sprintf("[>] Fetching plugins from '%s'...\n", m.Name) +
		box("Plugins in '"+m.Name+"'", []string{"Plugin", "Description", "Version", "Install"}, rows) +
		fmt.Sprintf("[i] Install a plugin: apm install <plugin-name>@%s\n", m.Name)
}

func put(dir, name, content string) error {
	file := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(content), 0o644)
}

// lockEntry is the entry of the lock file for a package below
// apm_modules/_local, with the files it put into the workspace.
func lockEntry(name string, deployed []string) string {
	entry := "- repo_url: _local/" + name + "\n  source: local\n"
	if len(deployed) > 0 {
		entry += "  deployed_files:\n"
		for _, file := range deployed {
			entry += "  - " + file + "\n"
		}
	}
	return entry
}

// edit changes one file of the workspace.
func edit(dir, name string, change func(string) string) error {
	file := filepath.Join(dir, name)
	src, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return os.WriteFile(file, []byte(change(string(src))), 0o644)
}

// install installs packages of marketplaces, each named as name@marketplace.
// Like apm, it installs nothing when one of them cannot be fetched.
func (a *Apm) install(dir string, refs []string) (string, error) {
	failed := errors.New("exit status 1")
	var found []ApmPackage
	var sources []string
	for _, ref := range refs {
		name, market, _ := strings.Cut(ref, "@")
		var hit *ApmPackage
		for _, m := range a.Marketplaces {
			for _, p := range m.Packages {
				if m.Name == market && p.Name == name {
					hit = &p
					sources = append(sources, m.Source+"/packages/"+p.Name)
				}
			}
		}
		switch {
		case hit == nil:
			return fmt.Sprintf("[*] Validating %d package...\n[x] %s -- Plugin '%s' not found in marketplace '%s'. Run 'apm marketplace browse %s' to see available plugins.\nAll packages failed validation. Nothing to install.\n", len(refs), ref, name, market, market), failed
		case len(hit.Files) == 0:
			return fmt.Sprintf("[*] Validating %d package...\n[x] %s -- Failed to download the package: the repository was not found.\nAll packages failed validation. Nothing to install.\n", len(refs), ref), failed
		}
		found = append(found, *hit)
	}
	out := fmt.Sprintf("[*] Validating %d package...\n", len(refs))
	for i, p := range found {
		for name, content := range p.Files {
			if err := put(dir, "apm_modules/_local/"+p.Name+"/"+name, content); err != nil {
				return "", err
			}
		}
		var deployed []string
		for name, content := range p.Deployed {
			if err := put(dir, name, content); err != nil {
				return "", err
			}
			deployed = append(deployed, name)
		}
		if err := edit(dir, "apm.lock.yaml", func(lock string) string { return lock + lockEntry(p.Name, deployed) }); err != nil {
			return "", err
		}
		err := edit(dir, "apm.yml", func(manifest string) string {
			return strings.Replace(manifest, "  mcp: []\n", "  - "+sources[i]+"\n  mcp: []\n", 1)
		})
		if err != nil {
			return "", err
		}
		out += "  [+] " + sources[i] + "\n"
	}
	return out + fmt.Sprintf("[*] Updated apm.yml with %d new package(s)\n[*] Installed %d APM dependency in 0.1s.\n", len(found), len(found)), nil
}

// installLocal installs the packages of the workspace that apm.yml names
// as local folders: it copies each below apm_modules and names it in the
// lock file, with the skills it put into the workspace.
func installLocal(dir string) (string, error) {
	manifest, err := os.ReadFile(filepath.Join(dir, "apm.yml"))
	if err != nil {
		return "[x] No apm.yml found.\n", errors.New("exit status 1")
	}
	count := 0
	for _, line := range strings.Split(string(manifest), "\n") {
		folder, ok := strings.CutPrefix(strings.TrimSpace(line), "- ./")
		if !ok {
			continue
		}
		name := path.Base(folder)
		target := filepath.Join(dir, "apm_modules", "_local", name)
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(folder))); err != nil {
			// The fixture keeps only the installed copy of its packages.
			continue
		}
		if err := os.RemoveAll(target); err != nil {
			return "", err
		}
		if err := os.CopyFS(target, os.DirFS(filepath.Join(dir, filepath.FromSlash(folder)))); err != nil {
			return "", err
		}
		var deployed []string
		skills, _ := os.ReadDir(filepath.Join(target, ".apm", "skills"))
		for _, skill := range skills {
			deployed = append(deployed, ".claude/skills/"+skill.Name(), ".claude/skills/"+skill.Name()+"/SKILL.md")
			if err := os.CopyFS(filepath.Join(dir, ".claude", "skills", skill.Name()), os.DirFS(filepath.Join(target, ".apm", "skills", skill.Name()))); err != nil && !errors.Is(err, os.ErrExist) {
				return "", err
			}
		}
		err := edit(dir, "apm.lock.yaml", func(lock string) string {
			return removeEntry(lock, "_local/"+name) + lockEntry(name, deployed)
		})
		if err != nil {
			return "", err
		}
		count++
	}
	return fmt.Sprintf("[*] Installed %d APM dependencies in 0.1s.\n", count), nil
}

// byPath reports whether a package is named by a path.
func byPath(ref string) bool {
	return strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../") || strings.HasPrefix(ref, "/")
}

// initManifest writes an apm.yml that names no package, as apm init does.
func initManifest(dir string) (string, error) {
	manifest := "name: " + filepath.Base(dir) + "\nversion: 1.0.0\ntargets:\n- claude\ndependencies:\n  apm:\n  mcp: []\n"
	if err := put(dir, "apm.yml", manifest); err != nil {
		return "", err
	}
	return "[+] APM project initialized\n", nil
}

// installPaths installs packages that are named by a path, as apm install
// does with a folder: it copies each below apm_modules, names it in apm.yml
// and in the lock file, puts its skills into the workspace, and has version
// control ignore apm_modules. Like apm, it installs nothing when one of the
// folders is not there.
func installPaths(dir string, refs []string) (string, error) {
	for _, ref := range refs {
		if _, err := os.Stat(pathOf(dir, ref)); err != nil {
			return fmt.Sprintf("[*] Validating %d package...\n[x] %s -- path does not exist\nAll packages failed validation. Nothing to install.\n", len(refs), ref), errors.New("exit status 1")
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "apm.lock.yaml")); err != nil {
		if err := put(dir, "apm.lock.yaml", "lockfile_version: '1'\ndependencies:\n"); err != nil {
			return "", err
		}
	}
	for _, ref := range refs {
		name := filepath.Base(pathOf(dir, ref))
		target := filepath.Join(dir, "apm_modules", "_local", name)
		if err := os.RemoveAll(target); err != nil {
			return "", err
		}
		if err := os.CopyFS(target, os.DirFS(pathOf(dir, ref))); err != nil {
			return "", err
		}
		var deployed []string
		skills, _ := os.ReadDir(filepath.Join(target, ".apm", "skills"))
		for _, skill := range skills {
			deployed = append(deployed, ".claude/skills/"+skill.Name(), ".claude/skills/"+skill.Name()+"/SKILL.md")
			if err := os.CopyFS(filepath.Join(dir, ".claude", "skills", skill.Name()), os.DirFS(filepath.Join(target, ".apm", "skills", skill.Name()))); err != nil && !errors.Is(err, os.ErrExist) {
				return "", err
			}
		}
		if err := edit(dir, "apm.lock.yaml", func(lock string) string { return lock + lockEntry(name, deployed) }); err != nil {
			return "", err
		}
		err := edit(dir, "apm.yml", func(manifest string) string {
			return strings.Replace(manifest, "  mcp: []\n", "  - "+ref+"\n  mcp: []\n", 1)
		})
		if err != nil {
			return "", err
		}
	}
	ignore, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(ignore), "apm_modules/") {
		if err := put(dir, ".gitignore", string(ignore)+"apm_modules/\n"); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("[i] Added apm_modules/ to .gitignore\n[*] Installed %d APM dependencies in 0.1s.\n", len(refs)), nil
}

// pathOf gives the folder that a path of a package names from a workspace.
func pathOf(dir, ref string) string {
	if filepath.IsAbs(ref) {
		return filepath.Clean(ref)
	}
	return filepath.Join(dir, filepath.FromSlash(ref))
}

// removeEntry takes the entry of one package out of a lock file.
func removeEntry(lock, key string) string {
	head, rest, _ := strings.Cut(lock, "dependencies:\n")
	out := head + "dependencies:\n"
	for _, entry := range strings.Split(rest, "- repo_url: ") {
		if entry == "" || strings.HasPrefix(entry, key+"\n") {
			continue
		}
		out += "- repo_url: " + entry
	}
	return out
}

func (a *Apm) uninstall(dir, key string) (string, error) {
	lock, err := os.ReadFile(filepath.Join(dir, "apm.lock.yaml"))
	if err != nil || !strings.Contains(string(lock), "- repo_url: "+key+"\n") {
		return fmt.Sprintf("[>] Uninstalling 1 package(s)...\n[x] Invalid package format: %s. Use 'owner/repo', 'plugin-name@marketplace', a local path, or a key copied from 'apm deps list'.\n", key), errors.New("exit status 1")
	}
	name := path.Base(key)
	// The files that the package put into the workspace go with it.
	_, entry, _ := strings.Cut(string(lock), "- repo_url: "+key+"\n")
	entry, _, _ = strings.Cut(entry, "- repo_url: ")
	for _, line := range strings.Split(entry, "\n") {
		if file, ok := strings.CutPrefix(line, "  - "); ok {
			_ = os.RemoveAll(filepath.Join(dir, filepath.FromSlash(file)))
		}
	}
	if err := os.RemoveAll(filepath.Join(dir, "apm_modules", filepath.FromSlash(key))); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "apm.lock.yaml"), []byte(removeEntry(string(lock), key)), 0o644); err != nil {
		return "", err
	}
	err = edit(dir, "apm.yml", func(manifest string) string {
		var kept []string
		for _, line := range strings.Split(manifest, "\n") {
			if dep, ok := strings.CutPrefix(strings.TrimSpace(line), "- "); ok && path.Base(dep) == name {
				continue
			}
			kept = append(kept, line)
		}
		return strings.Join(kept, "\n")
	})
	if err != nil {
		return "", err
	}
	out := fmt.Sprintf("[>] Uninstalling 1 package(s)...\n[+] %s - found in apm.yml\n[i] Removed %s from apm_modules/\n", key, key)
	if a.Warning != "" {
		out += "[!] " + a.Warning + "\n"
	}
	return out + "[*] Uninstall complete: Removed 1 package(s) from apm.yml, Removed 1 package(s) from apm_modules/\n", nil
}

const strictContract = `apiVersion: fgc/v1alpha1
kind: Contract
package: strict
requires: [demo]
components:
  strict-rules:
    type: instruction
    description: The strict rules of the house.
extends:
  - loop: outer
    step: review
    with: [strict-rules]
`

// HouseRules is the skill of the workspace of Design that no package ships.
const HouseRules = "---\nname: house-rules\ndescription: The rules of the house for a review.\n---\n# House rules\n\nSay what you found in short sentences.\n"

// Design is the workspace of Inbox as a person designs it: it has an
// apm.yml, a second package, strict, whose contract requires demo, and one
// skill that no package ships. Version control ignores the installed
// packages, and the files of the package manager are committed.
func Design(t testing.TB) string {
	t.Helper()
	ws := Inbox(t)
	design(t, ws)
	for _, args := range [][]string{
		{"rm", "-r", "--quiet", "--cached", "apm_modules"},
		{"add", ".gitignore", "apm.yml", "apm.lock.yaml", ".claude"},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "--message", "packages"},
		{"config", "user.name", "service"},
		{"config", "user.email", "service@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = ws
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return ws
}

// DesignPlain is the packages and the skill of Design in a workspace
// without runs and outside a repository: a change of its packages makes no
// commit, so its answer is the same each time.
func DesignPlain(t testing.TB) string {
	t.Helper()
	ws := Empty(t)
	design(t, ws)
	return ws
}

// design writes what Design adds to a workspace.
func design(t testing.TB, ws string) {
	t.Helper()
	for name, content := range map[string]string{
		"apm.yml": "name: shop\nversion: 0.1.0\ntargets:\n- claude\ndependencies:\n  apm:\n  # Writes the specs and checks them.\n  - ./packages/demo\n  - ./packages/strict\n  mcp: []\n",
		"apm.lock.yaml": "lockfile_version: '1'\ndependencies:\n" +
			lockEntry("demo", []string{".claude/skills/writer", ".claude/skills/writer/SKILL.md"}) +
			lockEntry("strict", []string{".claude/rules/strict-rules.md"}),
		"apm_modules/_local/demo/apm.yml":                                          "name: demo\nversion: 0.1.0\ndescription: Writes the specs and checks them.\n",
		"apm_modules/_local/strict/apm.yml":                                        "name: strict\nversion: 0.3.0\ndescription: The strict rules of the house for a review.\n",
		"apm_modules/_local/strict/contract.yaml":                                  strictContract,
		"apm_modules/_local/strict/.apm/instructions/strict-rules.instructions.md": "Be strict.\n",
		".claude/skills/writer/SKILL.md":                                           "---\nname: writer\n---\nWrite one use case per file.\n",
		".claude/rules/strict-rules.md":                                            "Be strict.\n",
		".claude/skills/house-rules/SKILL.md":                                      HouseRules,
		".gitignore":                                                               ".factory/\napm_modules/\n",
	} {
		factorytest.Write(t, ws, name, content)
	}
}

// Shelf writes a folder with two packages and a workspace that has them
// installed by path, and gives the folder: packages/line ships the factory
// definition, packages/demo the contract of the engine's test workspace,
// and base is the workspace, outside a repository. A test sets up a new
// workspace beside base with the packages of base (UC-0710).
func Shelf(t testing.TB) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	from := factorytest.Workspace(t, factorytest.Passing)
	if err := os.CopyFS(filepath.Join(root, "packages", "demo"), os.DirFS(filepath.Join(from, "apm_modules", "_local", "demo"))); err != nil {
		t.Fatal(err)
	}
	factorytest.Write(t, root, "packages/line/apm.yml", "name: line\nversion: 0.1.0\ndescription: The factory definition.\n")
	factorytest.Write(t, root, "packages/line/factory.yaml", factorytest.FactoryYAML)
	base := filepath.Join(root, "base")
	if err := os.Mkdir(base, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := initManifest(base); err != nil {
		t.Fatal(err)
	}
	if _, err := installPaths(base, []string{"../packages/line", "../packages/demo"}); err != nil {
		t.Fatal(err)
	}
	return root
}
