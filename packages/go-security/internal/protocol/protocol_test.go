package protocol

import (
	"bytes"
	"strings"
	"testing"
)

func TestActionMainPrintsOKWhenThereAreNoFindings(t *testing.T) {
	var out bytes.Buffer

	err := RunAction(strings.NewReader(`{}`), &out, func(Request) ([]Finding, error) { return nil, nil })

	if err != nil || strings.TrimSpace(out.String()) != `{"ok":true,"findings":[]}` {
		t.Errorf("reply = %q, err = %v; want {\"ok\":true,\"findings\":[]}", out.String(), err)
	}
}

func TestActionMainPrintsTheFindingsWhenThereAreSome(t *testing.T) {
	var out bytes.Buffer

	err := RunAction(strings.NewReader(`{"run":{"id":"r1","dir":"/x"}}`), &out, func(req Request) ([]Finding, error) {
		if req.Run == nil || req.Run.ID != "r1" || req.Run.Dir != "/x" {
			t.Errorf("run = %+v, want r1 /x", req.Run)
		}
		return []Finding{{Artifact: "app/a.go", Message: "broken"}}, nil
	})

	want := `{"ok":false,"findings":[{"artifact":"app/a.go","message":"broken"}]}`
	if err != nil || strings.TrimSpace(out.String()) != want {
		t.Errorf("reply = %q, err = %v; want %s", out.String(), err, want)
	}
}
