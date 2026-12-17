package assembly

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const factoryYAML = `apiVersion: fgc/v1alpha1
kind: Factory
name: NAME
entry: outer
loops:
  outer:
    steps:
      - id: specify
      - id: review
`

// contractYAML gives a skill to outer/specify and a validator to its gate.
const contractYAML = `apiVersion: fgc/v1alpha1
kind: Contract
package: NAME
components:
  writer:
    type: skill
  format:
    type: validator
    artifacts: ["specs/*.md"]
    run:
      exec: [sh, -c, "true"]
extends:
  - loop: outer
    step: specify
    with: [writer, format]
`

func write(t *testing.T, ws, name, content string) {
	t.Helper()
	path := filepath.Join(ws, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// workspace installs the named packages. A name that starts with "factory:"
// is a package that ships a factory definition and no contract; every other
// package ships contractYAML, changed by edit when the test gives one for it.
func workspace(t *testing.T, edit map[string]func(string) string, names ...string) string {
	t.Helper()
	ws := t.TempDir()
	lock := "lockfile_version: '1'\ndependencies:\n"
	for _, name := range names {
		shape, isFactory := strings.CutPrefix(name, "factory:")
		if isFactory {
			name = shape
		}
		dir := "apm_modules/_local/" + name + "/"
		lock += "- repo_url: _local/" + name + "\n  source: local\n"
		write(t, ws, dir+"apm.yml", "name: "+name+"\nversion: 0.1.0\n")
		if isFactory {
			write(t, ws, dir+"factory.yaml", strings.Replace(factoryYAML, "NAME", name, 1))
			continue
		}
		src := strings.Replace(contractYAML, "NAME", name, 1)
		if change := edit[name]; change != nil {
			src = change(src)
		}
		write(t, ws, dir+"contract.yaml", src)
		write(t, ws, dir+".apm/skills/writer/SKILL.md", "---\nname: writer\n---\n")
	}
	write(t, ws, "apm.lock.yaml", lock)
	return ws
}

func replace(old, new string) func(string) string {
	return func(src string) string { return strings.Replace(src, old, new, 1) }
}

func TestTheFactoryOfTheWorkspaceIsUsedWhenThereIsOne(t *testing.T) {
	ws := workspace(t, nil, "specs")
	write(t, ws, "factory.yaml", strings.Replace(factoryYAML, "NAME", "own", 1))

	a, err := Load(ws, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if a.Factory.Name != "own" || a.FactoryPackage != "" || a.FactoryFile != filepath.Join(ws, "factory.yaml") {
		t.Errorf("factory %q from package %q at %s, want the workspace's own", a.Factory.Name, a.FactoryPackage, a.FactoryFile)
	}
	if len(a.Packages) != 1 {
		t.Errorf("packages = %d, want the one with a contract", len(a.Packages))
	}
}

func TestAnInstalledPackageShipsTheFactory(t *testing.T) {
	ws := workspace(t, nil, "factory:frame", "specs")

	a, err := Load(ws, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if a.Factory.Name != "frame" || a.FactoryPackage != "frame" {
		t.Errorf("factory %q from package %q, want frame from the package frame", a.Factory.Name, a.FactoryPackage)
	}
	if want := filepath.Join(ws, "apm_modules", "_local", "frame"); a.FactoryDir != want {
		t.Errorf("factory dir = %s, want %s", a.FactoryDir, want)
	}
	if got := a.Origin(); got != "package frame" {
		t.Errorf("origin = %q, want it to name the package", got)
	}
}

func TestTheWorkspaceFactoryWinsOverAPackageAndSaysSo(t *testing.T) {
	ws := workspace(t, nil, "factory:frame", "specs")
	write(t, ws, "factory.yaml", strings.Replace(factoryYAML, "NAME", "own", 1))

	a, err := Load(ws, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if a.Factory.Name != "own" {
		t.Errorf("factory = %q, want the workspace's own", a.Factory.Name)
	}
	if len(a.Notes) != 1 || !strings.Contains(a.Notes[0], "frame") {
		t.Errorf("notes = %q, want one that names the package whose factory is not used", a.Notes)
	}
}

func TestLoadFailsWithoutAFactoryAndWithMoreThanOne(t *testing.T) {
	cases := []struct {
		name     string
		packages []string
		want     string
	}{
		{"none", []string{"specs"}, "no factory"},
		{"two packages ship one", []string{"factory:frame", "factory:other"}, "frame, other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(workspace(t, nil, tc.packages...), "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func TestANamedFactoryFileMustExist(t *testing.T) {
	ws := workspace(t, nil, "factory:frame")

	if _, err := Load(ws, "other.yaml"); err == nil {
		t.Error("a factory file that does not exist was replaced by the factory of a package")
	}
}

func TestAPackageThatRequiresAMissingPackageIsRejected(t *testing.T) {
	needsSpecs := map[string]func(string) string{"code": replace("package: code\n", "package: code\nrequires: [specs]\n")}

	_, err := Load(workspace(t, needsSpecs, "factory:frame", "code"), "")
	if err == nil || !strings.Contains(err.Error(), "package code requires package specs") {
		t.Errorf("err = %v, want the missing package named", err)
	}

	if _, err := Load(workspace(t, needsSpecs, "factory:frame", "code", "specs"), ""); err != nil {
		t.Errorf("Load with the required package installed: %v", err)
	}
}

func TestARequiredPackageNeedsNoContract(t *testing.T) {
	needsFrame := map[string]func(string) string{"code": replace("package: code\n", "package: code\nrequires: [frame]\n")}

	if _, err := Load(workspace(t, needsFrame, "factory:frame", "code"), ""); err != nil {
		t.Errorf("Load: %v; a package may require the factory it is written for", err)
	}
}

func TestAStepRequiresABlockingCheckOfEachPackageItNames(t *testing.T) {
	requiring := func(step, pkg string) func(*testing.T, string) {
		return func(t *testing.T, ws string) {
			src := strings.Replace(factoryYAML, "NAME", "own", 1)
			src = strings.Replace(src, "      - id: "+step+"\n", "      - id: "+step+"\n        requires: ["+pkg+"]\n", 1)
			write(t, ws, "factory.yaml", src)
		}
	}
	cases := []struct {
		name  string
		edit  map[string]func(string) string
		setup func(*testing.T, string)
		want  string // empty: the installation is valid
	}{
		{"the package adds a blocking check", nil, requiring("specify", "specs"), ""},
		{"the package is not installed", nil, requiring("specify", "security"), "security, which is not installed"},
		{"the package adds no check to this gate", nil, requiring("review", "specs"), "adds no blocking check"},
		{
			"the package's check only warns",
			map[string]func(string) string{"specs": replace("with: [writer, format]\n", "with: [writer, format]\n    on_fail: warn\n")},
			requiring("specify", "specs"), "adds no blocking check",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ws := workspace(t, tc.edit, "specs")
			tc.setup(t, ws)

			_, err := Load(ws, "")
			switch {
			case tc.want == "" && err != nil:
				t.Errorf("Load: %v", err)
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Errorf("err = %v, want one containing %q", err, tc.want)
			}
		})
	}
}
