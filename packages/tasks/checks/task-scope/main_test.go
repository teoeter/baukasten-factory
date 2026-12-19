package main

import (
	"slices"
	"testing"

	"tasks/internal/fixture"
	"tasks/internal/protocol"
)

func TestInsideATaskTheFilesOfTheTaskAndTestsPass(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/list.go": "package app\n", "app/http_test.go": "package app\n"})
	req.Task = &protocol.Task{ID: "T1", Files: []string{"app/list.go"}, Changed: []string{"app/list.go", "app/http_test.go"}}

	findings, err := check(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestInsideATaskAChangedFileTheTaskDoesNotNameIsReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/list.go": "package app\n", "app/http.go": "package app\n"})
	req.Task = &protocol.Task{ID: "T1", Files: []string{"app/list.go"}, Changed: []string{"app/list.go", "app/http.go"}}

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"outside-task"}) || findings[0].Artifact != "app/http.go" {
		t.Errorf("findings = %+v, err = %v; want app/http.go reported", findings, err)
	}
}

func TestOutsideATaskEveryChangePasses(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/http.go": "package app\n"})
	req.Base, req.Changed = "abc", []string{"app/http.go"}

	findings, err := check(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}
