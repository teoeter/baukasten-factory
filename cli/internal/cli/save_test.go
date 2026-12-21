package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const rulesFile = "apiVersion: factory-notifications/v1alpha1\nkind: Notifications\ngroups:\n  approvers: [ana]\n"

func TestSaveCommitsASettingsFileAloneAsThePersonEditedIt(t *testing.T) {
	ws := workspace(t, passing)
	write(t, ws, ".gitignore", ".factory/\n")
	repository(t, ws)
	write(t, ws, "notifications.json", rulesFile)
	write(t, ws, "specs/a.md", "# A, edited by a person\n")

	code, stdout, stderr := command(ws, "save", "notifications.json", "--by", "ana", "--message", "Set who is told by the factory")
	if code != 0 || !strings.Contains(stdout, "committed notifications.json alone as ") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if got := git(t, ws, "log", "-1", "--format=%an: %s"); got != "ana: Set who is told by the factory" {
		t.Errorf("the commit is %q", got)
	}
	if files := git(t, ws, "show", "--name-only", "--format=", "HEAD"); files != "notifications.json" {
		t.Errorf("the commit holds %q, want the one file", files)
	}
	if status := git(t, ws, "status", "--porcelain"); status != "M specs/a.md" {
		t.Errorf("the status is %q, want the edit of the person alone", status)
	}
	if _, stdout, _ := command(ws, "save", "notifications.json"); !strings.Contains(stdout, "has nothing to commit") {
		t.Errorf("a second save says %q", stdout)
	}
}

func TestSaveWritesTheContentOfAnotherFileAndRefusesWhatIsNoSettingsFile(t *testing.T) {
	ws := workspace(t, passing)
	write(t, ws, ".gitignore", ".factory/\n")
	repository(t, ws)
	source := filepath.Join(t.TempDir(), "new.yaml")
	if err := os.WriteFile(source, []byte(rulesFile), 0o644); err != nil {
		t.Fatal(err)
	}

	if code, _, stderr := command(ws, "save", "notifications.json", "--from", source); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if got, _ := os.ReadFile(filepath.Join(ws, "notifications.json")); string(got) != rulesFile {
		t.Errorf("the file holds %q", got)
	}

	// With content, a file that a person edited is not written over.
	write(t, ws, "notifications.json", rulesFile+"# edited by hand\n")
	if code, _, stderr := command(ws, "save", "notifications.json", "--from", source); code == 0 || !strings.Contains(stderr, "has changes that are not committed") {
		t.Errorf("code=%d stderr=%q, want a refusal", code, stderr)
	}
	for _, name := range []string{"runner.yaml", "apm.yml", "../outside.yaml"} {
		if code, _, stderr := command(ws, "save", name); code == 0 || !(strings.Contains(stderr, "is not saved this way") || strings.Contains(stderr, "is not a settings file")) {
			t.Errorf("%s: code=%d stderr=%q, want a refusal", name, code, stderr)
		}
	}
}
