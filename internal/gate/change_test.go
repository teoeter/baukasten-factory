package gate

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/factorytest"
)

// head reads the commit of the repository that holds dir.
func head(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// committed makes a workspace of two specifications and commits it.
func committed(t *testing.T) (ws, base string) {
	t.Helper()
	ws = t.TempDir()
	factorytest.Write(t, ws, "specs/a.md", "# A\nline\n")
	factorytest.Write(t, ws, "specs/b.md", "# B\n")
	factorytest.Commit(t, ws)
	return ws, head(t, ws)
}

func TestAChangeWithoutABaseTouchesEveryFile(t *testing.T) {
	c, err := LoadChange(t.TempDir(), "do it", "")
	if err != nil {
		t.Fatal(err)
	}
	files := []string{"specs/a.md", "specs/b.md"}
	if got := c.Touched(files); !reflect.DeepEqual(got, files) {
		t.Errorf("Touched = %v, want %v", got, files)
	}
	if d, err := c.Diff(files); d != "" || err != nil {
		t.Errorf("Diff = %q, %v, want nothing", d, err)
	}
}

func TestAChangeTouchesEditedAndNewFilesOnly(t *testing.T) {
	ws, base := committed(t)
	factorytest.Write(t, ws, "specs/a.md", "# A2\nline\n")
	factorytest.Write(t, ws, "specs/c.md", "# C\n")
	c, err := LoadChange(ws, "", base)
	if err != nil {
		t.Fatal(err)
	}
	got := c.Touched([]string{"specs/a.md", "specs/b.md", "specs/c.md"})
	if want := []string{"specs/a.md", "specs/c.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Touched = %v, want %v", got, want)
	}
}

func TestAChangeInASubdirectoryNamesPathsFromTheWorkspace(t *testing.T) {
	repo := t.TempDir()
	ws := filepath.Join(repo, "shop")
	factorytest.Write(t, ws, "specs/a.md", "# A\n")
	factorytest.Write(t, repo, "other.md", "x\n")
	factorytest.Commit(t, repo)
	base := head(t, repo)
	factorytest.Write(t, ws, "specs/a.md", "# A2\n")
	c, err := LoadChange(ws, "", base)
	if err != nil {
		t.Fatal(err)
	}
	got := c.Touched([]string{"specs/a.md"})
	if want := []string{"specs/a.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Touched = %v, want %v", got, want)
	}
}

func TestTheDiffHoldsEditedLinesAndWholeNewFiles(t *testing.T) {
	ws, base := committed(t)
	factorytest.Write(t, ws, "specs/a.md", "# A2\nline\n")
	factorytest.Write(t, ws, "specs/c.md", "one\ntwo\n")
	c, err := LoadChange(ws, "", base)
	if err != nil {
		t.Fatal(err)
	}
	d, err := c.Diff([]string{"specs/a.md", "specs/c.md"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"-# A\n", "+# A2\n", "+++ b/specs/c.md\n", "+one\n", "+two\n"} {
		if !strings.Contains(d, want) {
			t.Errorf("diff lacks %q:\n%s", want, d)
		}
	}
}

func TestTheDiffIsCutWhenItIsTooLong(t *testing.T) {
	ws, base := committed(t)
	factorytest.Write(t, ws, "big.txt", strings.Repeat("x", 300_000)+"\n")
	c, err := LoadChange(ws, "", base)
	if err != nil {
		t.Fatal(err)
	}
	d, err := c.Diff([]string{"big.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(d, "[diff cut here]\n") || len(d) >= 201_000 {
		t.Errorf("diff has %d bytes and ends %q", len(d), d[len(d)-30:])
	}
}

func TestANilChangeTouchesEveryFile(t *testing.T) {
	var c *Change
	files := []string{"a"}
	if got := c.Touched(files); !reflect.DeepEqual(got, files) {
		t.Errorf("Touched = %v", got)
	}
	if d, err := c.Diff(files); d != "" || err != nil {
		t.Errorf("Diff = %q, %v", d, err)
	}
}

func TestAnUnknownBaseIsAnError(t *testing.T) {
	ws, _ := committed(t)
	if _, err := LoadChange(ws, "", "0000000"); err == nil {
		t.Fatal("want an error")
	}
}

func TestTheStatNamesEditedAndNewFiles(t *testing.T) {
	ws, base := committed(t)
	factorytest.Write(t, ws, "specs/a.md", "# A2\nline\n")
	factorytest.Write(t, ws, "specs/c.md", "# C\n")
	c, err := LoadChange(ws, "", base)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "specs/a.md") || !strings.Contains(got, "new: specs/c.md") {
		t.Errorf("Stat = %q, want the edited file and the new one", got)
	}
	if empty, err := (*Change)(nil).Stat(); empty != "" || err != nil {
		t.Errorf("Stat of nil = %q, %v, want nothing", empty, err)
	}
}
