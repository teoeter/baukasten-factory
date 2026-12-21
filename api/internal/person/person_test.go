package person

import (
	"net/http/httptest"
	"os/exec"
	"testing"
)

func TestOfTakesTheNameFromTheHeaderOfTheOperator(t *testing.T) {
	r := Resolver{Header: "X-Forwarded-User", Local: "teo"}
	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	req.Header.Set("X-Forwarded-User", " ana ")

	got := r.Of(req)

	if got.Name != "ana" || got.Source != SourceHeader {
		t.Fatalf("got %+v, want ana from the header", got)
	}
}

func TestOfNamesNobodyWhenTheHeaderIsMissing(t *testing.T) {
	// A header is named, so the proxy of the operator signs the person in.
	// The name of version control must not stand in for it.
	r := Resolver{Header: "X-Forwarded-User", Local: "teo"}

	got := r.Of(httptest.NewRequest("GET", "/api/v1/me", nil))

	if got.Name != "" || got.Source != SourceNone {
		t.Fatalf("got %+v, want nobody", got)
	}
}

func TestOfTakesTheNameOfVersionControlWithoutAHeader(t *testing.T) {
	r := Resolver{Local: "teo"}

	got := r.Of(httptest.NewRequest("GET", "/api/v1/me", nil))

	if got.Name != "teo" || got.Source != SourceVersionControl {
		t.Fatalf("got %+v, want teo from version control", got)
	}
}

func TestOfNamesNobodyWithoutAHeaderAndWithoutAName(t *testing.T) {
	got := Resolver{}.Of(httptest.NewRequest("GET", "/api/v1/me", nil))

	if got.Name != "" || got.Source != SourceNone {
		t.Fatalf("got %+v, want nobody", got)
	}
}

func TestFromVersionControlReadsTheUserNameOfTheWorkspace(t *testing.T) {
	ws := t.TempDir()
	for _, args := range [][]string{{"init", "--quiet"}, {"config", "user.name", "Ana Example"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = ws
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	if got := FromVersionControl(ws); got != "Ana Example" {
		t.Fatalf("got %q, want Ana Example", got)
	}
}
