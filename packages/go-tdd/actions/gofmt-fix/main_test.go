package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go-tdd/internal/fixture"
)

const (
	messy = "package app\n\nfunc   A( ) int {return 1}\n"
	tidy  = "package app\n\nfunc A() int { return 1 }\n"
)

func read(t *testing.T, ws, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ws, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAnUnformattedFileIsFormatted(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/a.go": messy})

	findings, err := act(req)

	if err != nil || len(findings) != 0 {
		t.Fatalf("findings = %+v, err = %v; want none", findings, err)
	}
	if got := read(t, req.Workspace, "app/a.go"); got != tidy {
		t.Errorf("a.go = %q, want %q", got, tidy)
	}
}

func TestAFormattedFileIsNotWritten(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/a.go": tidy})
	path := filepath.Join(req.Workspace, "app/a.go")
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}

	if _, err := act(req); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil || !info.ModTime().Equal(old) {
		t.Errorf("mtime = %v, err = %v; want %v", info.ModTime(), err, old)
	}
}

func TestOnlyChangedFilesAreFormattedWhenTheBaseIsKnown(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/a.go": messy, "app/b.go": messy})
	req.Base = "abc123"
	req.Changed = []string{"app/a.go"}

	if _, err := act(req); err != nil {
		t.Fatal(err)
	}

	if got := read(t, req.Workspace, "app/a.go"); got != tidy {
		t.Errorf("a.go = %q, want formatted", got)
	}
	if got := read(t, req.Workspace, "app/b.go"); got != messy {
		t.Errorf("b.go = %q, want untouched", got)
	}
}

func TestAFileThatDoesNotParseIsLeftAlone(t *testing.T) {
	const broken = "package app\n\nfunc {\n"
	req := fixture.Request(t, map[string]string{"app/a.go": broken})

	findings, err := act(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
	if got := read(t, req.Workspace, "app/a.go"); got != broken {
		t.Errorf("a.go = %q, want unchanged", got)
	}
}
