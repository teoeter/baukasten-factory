package cli

import (
	"strings"
	"testing"
)

func env(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestTheLiveViewIsForATerminalThatCanShowIt(t *testing.T) {
	good := map[string]string{"TERM": "xterm-256color", "LANG": "en_US.UTF-8"}
	with := func(key, value string) map[string]string {
		vars := map[string]string{key: value}
		for k, v := range good {
			if _, set := vars[k]; !set {
				vars[k] = v
			}
		}
		return vars
	}
	cases := []struct {
		name     string
		mode     string
		terminal bool
		json     bool
		env      map[string]string
		want     bool
	}{
		{"a terminal", "auto", true, false, good, true},
		{"a pipe", "auto", false, false, good, false},
		{"--json", "auto", true, true, good, false},
		{"a dumb terminal", "auto", true, false, with("TERM", "dumb"), false},
		{"no TERM", "auto", true, false, with("TERM", ""), false},
		{"a CI job", "auto", true, false, with("CI", "true"), false},
		{"a locale without UTF-8", "auto", true, false, with("LANG", "C"), false},
		{"LC_ALL decides before LANG", "auto", true, false, with("LC_ALL", "POSIX"), false},
		{"plain asked for", "plain", true, false, good, false},
		{"live asked for in a CI job", "live", true, false, with("CI", "true"), true},
	}
	for _, c := range cases {
		got, err := liveView(c.mode, c.terminal, c.json, env(c.env))
		if err != nil || got != c.want {
			t.Errorf("%s: live = %v, err = %v; want %v", c.name, got, err, c.want)
		}
	}

	for name, call := range map[string]func() (bool, error){
		"live without a terminal": func() (bool, error) { return liveView("live", false, false, env(good)) },
		"live with --json":        func() (bool, error) { return liveView("live", true, true, env(good)) },
		"an unknown mode":         func() (bool, error) { return liveView("fancy", true, false, env(good)) },
	} {
		if _, err := call(); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestProduceRefusesAProgressModeItCannotGive(t *testing.T) {
	ws := workspace(t, passing)

	code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--progress", "live")
	if code != 2 || !strings.Contains(stderr, "terminal") {
		t.Errorf("live into a buffer: code=%d stderr=%q, want a configuration error that names the terminal", code, stderr)
	}

	code, _, stderr = produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--progress", "fancy")
	if code != 2 || !strings.Contains(stderr, "auto, live or plain") {
		t.Errorf("unknown mode: code=%d stderr=%q, want a configuration error that names the modes", code, stderr)
	}
}

func TestProducePrintsTheLinesWhenPlainIsAskedFor(t *testing.T) {
	ws := workspace(t, passing)

	code, stdout, _ := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--progress", "plain")

	if code != 0 || !strings.Contains(stdout, "step outer/specify: agent started, attempt 1 of 3") || !strings.Contains(stdout, ": completed") {
		t.Errorf("code=%d, want the lines and the summary:\n%s", code, stdout)
	}
}

func TestStatusPrintsTheFindingsOfTheNewestGateThatHasAny(t *testing.T) {
	ws := workspace(t, failing)
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")

	code, stdout, stderr := produce(ws, nil, "status", "--findings")

	if code != 0 || !strings.Contains(stdout, "gate inner/verify: FAIL") || !strings.Contains(stdout, "specs/a.md:2 [missing-section] Section missing.") {
		t.Errorf("code=%d stderr=%q, want the report of the failed gate:\n%s", code, stderr, stdout)
	}
	if strings.Contains(stdout, "request:") {
		t.Errorf("the findings come with the summary of the run:\n%s", stdout)
	}
}

func TestStatusPrintsTheNewestResultOfTheGateThatIsNamed(t *testing.T) {
	ws := workspace(t, failing)
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")

	code, stdout, _ := produce(ws, nil, "status", "--gate", "outer/specify")
	if code != 0 || !strings.Contains(stdout, "gate outer/specify: PASS") {
		t.Errorf("code=%d, want the result of outer/specify:\n%s", code, stdout)
	}

	code, _, stderr := produce(ws, nil, "status", "--gate", "outer/review")
	if code != 2 || !strings.Contains(stderr, "outer/review") {
		t.Errorf("a gate that did not run: code=%d stderr=%q, want an error that names it", code, stderr)
	}
}

func TestStatusSaysSoWhenNoGateHasFindings(t *testing.T) {
	ws := workspace(t, passing)
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")

	code, stdout, _ := produce(ws, nil, "status", "--findings")

	if code != 0 || !strings.Contains(stdout, "has no findings") {
		t.Errorf("code=%d, want a line that says the run has no findings:\n%s", code, stdout)
	}
}

func TestStatusFindingsAsJSONIsTheGateResult(t *testing.T) {
	ws := workspace(t, failing)
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")

	code, stdout, _ := produce(ws, nil, "status", "--findings", "--json")

	if code != 0 || !strings.Contains(stdout, `"step": "verify"`) || !strings.Contains(stdout, `"status": "fail"`) {
		t.Errorf("code=%d, want the gate result as JSON:\n%s", code, stdout)
	}
}

func TestAGateThatOnlyWaitsForAPersonHasNoFindingsToPrint(t *testing.T) {
	ws := workspace(t, passing)
	install(t, ws, withSignOff)
	if code, _, _ := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 3 {
		t.Fatalf("code=%d, want a run that waits for approval", code)
	}

	code, stdout, _ := produce(ws, nil, "status", "--findings")

	if code != 0 || !strings.Contains(stdout, "has no findings") {
		t.Errorf("code=%d, want no findings: a missing approval is not one:\n%s", code, stdout)
	}
}
