package ops

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
)

func TestSetupOfSaysWhatAWorkspaceHas(t *testing.T) {
	empty := t.TempDir()
	if got := SetupOf(empty); got.Repository || got.Manifest || got.Installed || len(got.Named) != 0 {
		t.Errorf("an empty folder has %+v, want nothing", got)
	}

	named := t.TempDir()
	factorytest.Write(t, named, "apm.yml", "name: shop\ndependencies:\n  apm:\n  # The factory.\n  - ../packages/go-factory\n  - owner/repo#v1\n  - git: https://example.com/x.git\n  mcp: []\n")
	got := SetupOf(named)
	if !got.Manifest || got.Installed || !slices.Equal(got.Named, []string{"../packages/go-factory", "owner/repo#v1"}) {
		t.Errorf("a folder with apm.yml has %+v, want the two packages that are one word, not installed", got)
	}

	none := t.TempDir()
	factorytest.Write(t, none, "apm.yml", "name: shop\ndependencies:\n  apm: []\n  mcp: []\n")
	if got := SetupOf(none); !got.Manifest || len(got.Named) != 0 {
		t.Errorf("an apm.yml without packages gives %+v", got)
	}

	ws := factorytest.Workspace(t, factorytest.Passing)
	repository(t, ws)
	if got := SetupOf(ws); !got.Repository || !got.Installed {
		t.Errorf("a workspace with installed packages in a repository has %+v", got)
	}
}

func TestPrepareMakesARepositoryAndIgnoresTheRunStore(t *testing.T) {
	ws := t.TempDir()
	wrote, err := Prepare(ws)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(wrote, []string{IgnoreFile}) {
		t.Errorf("Prepare wrote %v, want the ignore file", wrote)
	}
	if !inRepository(ws) {
		t.Error("the folder is in no repository after Prepare")
	}
	if _, err := git(ws, "check-ignore", "--quiet", ".factory/runs"); err != nil {
		t.Error("version control does not ignore the run store")
	}

	// A second time it writes nothing.
	if wrote, err := Prepare(ws); err != nil || len(wrote) != 0 {
		t.Errorf("Prepare of a prepared folder wrote %v, %v", wrote, err)
	}

	// A folder in a repository gets no second repository, and its ignore
	// file keeps what it holds.
	inner := filepath.Join(ws, "inner")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepare(inner); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(inner, ".git")); err == nil {
		t.Error("a folder inside a repository got a repository of its own")
	}

	kept := t.TempDir()
	factorytest.Write(t, kept, ".gitignore", "apm_modules/")
	if _, err := Prepare(kept); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(kept, ".gitignore"))
	if !strings.HasPrefix(string(raw), "apm_modules/\n") || !strings.HasSuffix(string(raw), ".factory/\n") {
		t.Errorf("the ignore file is %q, want its line kept and the run store added", raw)
	}
}

func TestPrepareRefusesWhileARunIsAtWork(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := journal.Create(ws, "Cancel an order", s.Factory.Walk(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var working *AtWorkError
	if _, err := Prepare(ws); !errors.As(err, &working) || working.Run != rec.ID {
		t.Fatalf("Prepare with a run at work gives %v, want the run named", err)
	}
	if _, err := os.Stat(filepath.Join(ws, ".git")); err == nil {
		t.Error("Prepare made a repository although it refused")
	}
	if _, err := os.Stat(filepath.Join(ws, ".gitignore")); err == nil {
		t.Error("Prepare wrote the ignore file although it refused")
	}
}
