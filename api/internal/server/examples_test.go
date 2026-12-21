package server

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/notify"
	"github.com/teoeter/baukasten-factory/core/journal"
)

var update = flag.Bool("update", false, "write the examples under api/testdata/ again")

// example is one request whose answer is an example of api/openapi.yaml,
// for the workspace of the fixture. An empty method means GET. An empty by
// sends no header of a person.
type example struct {
	method, path, body string
	by                 string
	// ws names the workspace: empty for fixture.Workspace, "inbox" for
	// fixture.Inbox, "again" for fixture.InboxAgain, "empty" for
	// fixture.Empty, "design" for fixture.Design, "plain" for
	// fixture.DesignPlain and "prompted" for fixture.Prompted.
	ws string
}

// workspaceOf builds the workspace that an example is given for.
func workspaceOf(t *testing.T, ex example) string {
	t.Helper()
	switch ex.ws {
	case "inbox":
		return fixture.Inbox(t)
	case "again":
		return fixture.InboxAgain(t)
	case "empty":
		return fixture.Empty(t)
	case "design":
		return fixture.Design(t)
	case "plain":
		return fixture.DesignPlain(t)
	case "prompted":
		return fixture.Prompted(t)
	}
	return fixture.Workspace(t)
}

// examples names each example of api/openapi.yaml and the request that
// gives it.
var examples = map[string]example{
	"me.json":                       {path: "/me", by: "ana"},
	"factory.json":                  {path: "/factory", by: "ana"},
	"runs.json":                     {path: "/runs", by: "ana"},
	"run.json":                      {path: "/runs/" + fixture.RunID, by: "ana"},
	"workspace.json":                {path: "/workspace", by: "ana"},
	"attempt.json":                  {path: "/runs/" + fixture.RunID + "/attempts/5", by: "ana"},
	"attempt-live.json":             {path: "/runs/" + fixture.RunID + "/attempts/6", by: "ana"},
	"console.json":                  {path: "/runs/" + fixture.RunID + "/attempts/5/console", by: "ana"},
	"console-live.json":             {path: "/runs/" + fixture.RunID + "/attempts/6/console", by: "ana"},
	"console-none.json":             {path: "/runs/" + fixture.RunID + "/attempts/1/console", by: "ana"},
	"console-prompted.json":         {path: "/runs/" + fixture.RunID + "/attempts/6/console", by: "ana", ws: "prompted"},
	"prompt.json":                   {method: "POST", path: "/runs/" + fixture.RunID + "/attempts/6/prompts", body: `{"text":"Explain what you did so far"}`, by: "ana"},
	"stop.json":                     {method: "POST", path: "/runs/" + fixture.RunID + "/stop", body: `{"now":false}`, by: "ana"},
	"command.json":                  {method: "POST", path: "/runs/" + fixture.RunID + "/commands", body: `{"command":"gate","step":"inner/verify"}`, by: "ana"},
	"intent-check.json":             {method: "POST", path: "/intents/check", body: thinIntent, by: "ana"},
	"intent-review.json":            {method: "POST", path: "/intents/review", body: goodIntent, by: "ana"},
	"intent-draft.json":             {method: "POST", path: "/intents/draft", body: `{"source":"SHOP-42: let customers cancel orders"}`, by: "ana"},
	"intent-interview.json":         {method: "POST", path: "/intents/interview", body: `{"turns":[{"question":"What should change, and why?","answer":"Customers cannot cancel."}],"finish":false}`, by: "ana"},
	"waiting.json":                  {path: "/waiting", by: "ana", ws: "inbox"},
	"run-waiting.json":              {path: "/runs/" + fixture.ApprovalRunID, by: "ana", ws: "inbox"},
	"run-failed.json":               {path: "/runs/" + fixture.FailedRunID, by: "ana", ws: "inbox"},
	"run-limit.json":                {path: "/runs/" + fixture.LimitRunID, by: "ana", ws: "inbox"},
	"approvals.json":                {path: "/runs/" + fixture.ApprovalRunID + "/approvals", by: "ana", ws: "inbox"},
	"approvals-again.json":          {path: "/runs/" + fixture.ApprovalRunID + "/approvals", by: "ana", ws: "again"},
	"file.json":                     {path: "/runs/" + fixture.ApprovalRunID + "/files?path=app/orders.go", by: "ana", ws: "inbox"},
	"file-new.json":                 {path: "/runs/" + fixture.ApprovalRunID + "/files?path=specs/b.md", by: "ana", ws: "inbox"},
	"findings.json":                 {path: "/runs/" + fixture.FailedRunID + "/findings", by: "ana", ws: "inbox"},
	"decisions.json":                {path: "/decisions", by: "ana", ws: "again"},
	"decide.json":                   {method: "POST", path: "/runs/" + fixture.ApprovalRunID + "/approvals", body: `{"reject":false}`, by: "ana", ws: "inbox"},
	"leave.json":                    {method: "POST", path: "/runs/" + fixture.LimitRunID + "/leave", by: "ana", ws: "inbox"},
	"costs.json":                    {path: "/costs", by: "ana", ws: "inbox"},
	"limits.json":                   {path: "/limits", by: "ana", ws: "inbox"},
	"limits-saved.json":             {method: "PUT", path: "/limits", body: `{"run_usd":15,"task_usd":8,"session_usd":2}`, by: "ana", ws: "empty"},
	"packages.json":                 {path: "/packages", by: "ana", ws: "design"},
	"package.json":                  {path: "/packages/demo", by: "ana", ws: "design"},
	"packages-added.json":           {method: "POST", path: "/packages", body: `{"packages":[{"name":"go-security","marketplace":"baukasten"}]}`, by: "ana", ws: "plain"},
	"package-removed.json":          {method: "DELETE", path: "/packages/demo", by: "ana", ws: "plain"},
	"marketplaces.json":             {path: "/marketplaces", by: "ana", ws: "design"},
	"marketplace-added.json":        {method: "POST", path: "/marketplaces", body: `{"address":"acme/factory-packages"}`, by: "ana", ws: "design"},
	"marketplace-packages.json":     {path: "/marketplaces/baukasten/packages", by: "ana", ws: "design"},
	"skills.json":                   {path: "/skills", by: "ana", ws: "design"},
	"component-preview.json":        {method: "POST", path: "/components", body: `{"loop":"outer","step":"review","skill":"house-rules","preview":true}`, by: "ana", ws: "design"},
	"component-packed.json":         {method: "POST", path: "/components", body: `{"loop":"outer","step":"review","skill":"house-rules"}`, by: "ana", ws: "plain"},
	"notifications.json":            {path: "/notifications", by: "ana", ws: "inbox"},
	"notifications-read.json":       {method: "POST", path: "/notifications/read", body: `{}`, by: "ana", ws: "inbox"},
	"notification-aside.json":       {method: "POST", path: "/notifications/" + notify.WaitID(fixture.ApprovalRunID, "approval", fixture.Now.Add(-17*time.Minute)) + "/aside", by: "ana", ws: "inbox"},
	"notification-rules.json":       {path: "/notification-rules", by: "ana", ws: "inbox"},
	"notification-rules-saved.json": {method: "PUT", path: "/notification-rules", body: `{"quiet":{"from":"19:00","to":"07:00"},"chat":{"run-escalated":true}}`, by: "ana", ws: "empty"},
	"notification-test.json":        {method: "POST", path: "/notification-rules/test", by: "ana", ws: "inbox"},
	"search.json":                   {path: "/search", by: "ana", ws: "inbox"},
	"search-text.json":              {path: "/search?q=review", by: "ana", ws: "design"},
	"error-tool-failed.json":        {method: "POST", path: "/packages", body: `{"packages":[{"name":"license-check","marketplace":"baukasten"}]}`, by: "ana", ws: "plain"},
	"error-not-found.json":          {path: "/runs/20260101-000000-ffff", by: "ana"},
	"error-no-person.json":          {method: "POST", path: "/runs/" + fixture.RunID + "/stop", body: `{"now":false}`},
	"error-conflict.json":           {method: "POST", path: "/runs/" + fixture.OlderRunID + "/stop", body: `{"now":false}`, by: "ana"},
	"error-not-valid.json":          {method: "POST", path: "/intents", body: thinIntent, by: "ana"},
}

// TestTheServerGivesEachExample keeps the examples true: the web UI is
// tested against these files (ADR-0035). Each example gets a workspace of
// its own, so that a request that changes something does not show in
// another example.
func TestTheServerGivesEachExample(t *testing.T) {
	for name, ex := range examples {
		dir := workspaceOf(t, ex)
		ts := serve(t, dir)
		method := ex.method
		if method == "" {
			method = "GET"
		}
		if method == "GET" {
			// The run of the examples that says running is at work: a
			// program holds it, as the runner of a run does.
			if rec, err := journal.Load(dir, fixture.RunID); err == nil && rec.Status == journal.Running {
				if lock, err := journal.Acquire(dir, fixture.RunID); err == nil {
					t.Cleanup(lock.Release)
				}
			}
		}
		req, err := http.NewRequest(method, ts.URL+Prefix+ex.path, strings.NewReader(ex.body))
		if err != nil {
			t.Fatal(err)
		}
		if ex.by != "" {
			req.Header.Set("X-Forwarded-User", ex.by)
		}
		if ex.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		path := method + " " + ex.path
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		var got any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("%s: %v\n%s", path, err, raw)
		}

		file := filepath.Join("..", "..", "testdata", name)
		if *update {
			var pretty bytes.Buffer
			if err := json.Indent(&pretty, raw, "", "  "); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, pretty.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		kept, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("%v. Write the examples with: go test ./internal/server -update", err)
		}
		var want any
		if err := json.Unmarshal(kept, &want); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s does not give the example %s. Change api/openapi.yaml first, then write the examples with: go test ./internal/server -update\ngot: %s", path, name, raw)
		}
	}
}

var (
	pathLine    = regexp.MustCompile(`^  (/\S*):$`)
	methodLine  = regexp.MustCompile(`^    (get|post|put|delete|patch):$`)
	exampleFile = regexp.MustCompile(`externalValue: (\S+)`)
)

// TestTheOpenAPIFileNamesEveryRouteAndEveryExample reads the lines of the
// file: the standard library has no reader for YAML, and the file keeps the
// form that the two patterns expect.
func TestTheOpenAPIFileNamesEveryRouteAndEveryExample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var named []string
	files := map[string]bool{}
	path := ""
	for _, line := range strings.Split(string(raw), "\n") {
		if m := pathLine.FindStringSubmatch(line); m != nil {
			path = m[1]
		}
		if m := methodLine.FindStringSubmatch(line); m != nil && path != "" {
			named = append(named, strings.ToUpper(m[1])+" "+path)
		}
		if m := exampleFile.FindStringSubmatch(line); m != nil {
			files[strings.TrimPrefix(m[1], "testdata/")] = true
		}
		if strings.HasPrefix(line, "components:") {
			path = ""
		}
	}

	served := Routes()
	slices.Sort(named)
	slices.Sort(served)
	if !slices.Equal(named, served) {
		t.Errorf("api/openapi.yaml names %v, the server has %v", named, served)
	}
	for name := range examples {
		if !files[name] {
			t.Errorf("the example %s is not named in api/openapi.yaml", name)
		}
	}
	for name := range files {
		if _, ok := examples[name]; !ok {
			t.Errorf("api/openapi.yaml names the example %s, and no test gives it", name)
		}
	}
}
