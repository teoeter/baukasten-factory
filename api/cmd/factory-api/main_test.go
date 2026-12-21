package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/places"
	"github.com/teoeter/baukasten-factory/api/internal/server"
)

func TestLocalKnowsTheAddressesOfThisMachine(t *testing.T) {
	for addr, want := range map[string]bool{
		"127.0.0.1:8321": true,
		"localhost:8321": true,
		"[::1]:8321":     true,
		"127.0.0.2:80":   true,
		// No host means every address of the machine.
		":8321":            false,
		"0.0.0.0:8321":     false,
		"[::]:8321":        false,
		"10.0.0.5:80":      false,
		"factory.corp:443": false,
		"not an address":   false,
	} {
		if got := local(addr); got != want {
			t.Errorf("local(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestAnAddressThatOthersReachIsRefusedWithoutTheHeaderOfThePerson(t *testing.T) {
	var out, errs bytes.Buffer

	code := run([]string{"--listen", "0.0.0.0:8321", "--workspace", t.TempDir()}, &out, &errs, nil)

	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if msg := errs.String(); !strings.Contains(msg, "--user-header") || !strings.Contains(msg, "0.0.0.0:8321") {
		t.Fatalf("the message must name the address and the flag: %q", msg)
	}
}

func TestAnAddressThatOthersReachIsTakenWithTheHeaderOfThePerson(t *testing.T) {
	var out, errs bytes.Buffer
	var got options

	code := run([]string{"--listen", "0.0.0.0:8321", "--user-header", "X-Forwarded-User", "--workspace", t.TempDir()}, &out, &errs,
		func(o options) error { got = o; return nil })

	if code != 0 || got.listen != "0.0.0.0:8321" || got.userHeader != "X-Forwarded-User" {
		t.Fatalf("exit code %d, options %+v, errors %q", code, got, errs.String())
	}
}

func TestWithoutAWorkspaceTheProgramNamesNone(t *testing.T) {
	var out, errs bytes.Buffer
	var got options

	code := run(nil, &out, &errs, func(o options) error { got = o; return nil })

	if code != 0 || got.listen != "127.0.0.1:8321" || len(got.workspaces) != 0 || got.web != "" || got.userHeader != "" || got.browse != "" {
		t.Fatalf("exit code %d, options %+v; want the local machine and no workspace", code, got)
	}
	// On the local machine a person opens a workspace below the home folder.
	if home, err := os.UserHomeDir(); err == nil && rootOf(got) != home {
		t.Errorf("the root of the file view is %q, want the home folder %q", rootOf(got), home)
	}
}

func TestBeyondTheLocalMachineTheFileViewIsOffUnlessTheOperatorNamesARoot(t *testing.T) {
	beyond := options{listen: "0.0.0.0:8321", userHeader: "X-Forwarded-User"}
	if root := rootOf(beyond); root != "" {
		t.Errorf("beyond the local machine the root is %q, want none", root)
	}
	dir := t.TempDir()
	var got options
	var errs bytes.Buffer
	code := run([]string{"--listen", "0.0.0.0:8321", "--user-header", "X-Forwarded-User", "--browse", dir}, io.Discard, &errs,
		func(o options) error { got = o; return nil })
	if code != 0 || rootOf(got) != dir {
		t.Errorf("code=%d, the root is %q, want the folder that the operator named; stderr=%q", code, rootOf(got), errs.String())
	}
	// A root that is no folder cannot be used.
	code = run([]string{"--browse", "/no/such/folder"}, io.Discard, &errs, func(options) error { return nil })
	if code != 2 || !strings.Contains(errs.String(), "/no/such/folder") {
		t.Errorf("code=%d stderr=%q; want a configuration that cannot be used", code, errs.String())
	}
}

func TestTheWorkspacesThatAPersonOpenedAreServedAgainAfterAStart(t *testing.T) {
	root, err := places.Resolve(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"orders", "gone", "named", "narrow"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	o := options{listen: "127.0.0.1:8321", userHeader: "X-Forwarded-User", browse: root, data: t.TempDir()}
	// start builds the list as a start of the program does.
	start := func(o options) (*server.Site, string) {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		var said bytes.Buffer
		site, err := build(ctx, o, &said)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cancel()
			for _, home := range site.List() {
				home.Stop()
			}
		})
		return site, said.String()
	}

	site, _ := start(o)
	if n := len(site.List()); n != 0 {
		t.Fatalf("%d workspaces at the first start, want none", n)
	}
	ts := httptest.NewServer(site.Handler())
	defer ts.Close()
	for _, name := range []string{"orders", "gone"} {
		body, _ := json.Marshal(map[string]string{"path": filepath.Join(root, name)})
		req, _ := http.NewRequest("POST", ts.URL+"/api/v1/workspaces", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-User", "ana")
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("opening %s: status %d", name, res.StatusCode)
		}
	}
	if err := os.Remove(filepath.Join(root, "gone")); err != nil {
		t.Fatal(err)
	}

	// A new start serves what was opened, and leaves out what is gone.
	again, said := start(o)
	homes := again.List()
	if len(homes) != 1 || homes[0].Workspace.Dir != filepath.Join(root, "orders") || homes[0].Named {
		t.Fatalf("after a new start the program serves %d workspaces, want the opened one, not named by the operator", len(homes))
	}
	if !strings.Contains(said, filepath.Join(root, "gone")) {
		t.Errorf("the program must say which folder it left out: %q", said)
	}

	// A workspace that the operator names comes first, and is not served twice.
	withNamed := o
	withNamed.workspaces = []string{filepath.Join(root, "named"), filepath.Join(root, "orders")}
	named, _ := start(withNamed)
	homes = named.List()
	if len(homes) != 2 || homes[0].Workspace.Dir != filepath.Join(root, "named") || !homes[0].Named || !homes[1].Named {
		t.Errorf("with two named workspaces the program serves %d, want the two that the operator named, once each", len(homes))
	}

	// A kept workspace that is no longer below the root is left out (BR-0710).
	narrow := o
	narrow.browse = filepath.Join(root, "narrow")
	narrowed, said := start(narrow)
	if n := len(narrowed.List()); n != 0 || !strings.Contains(said, "--browse") {
		t.Errorf("with a root that does not hold the kept workspace the program serves %d, and says %q", n, said)
	}
}

func TestAWorkspaceThatIsNoFolderIsRefused(t *testing.T) {
	var out, errs bytes.Buffer

	code := run([]string{"--workspace", "/no/such/folder"}, &out, &errs, func(options) error { return nil })

	if code != 2 || !strings.Contains(errs.String(), "/no/such/folder") {
		t.Fatalf("exit code %d, errors %q", code, errs.String())
	}
}

func TestAFolderOfTheWebUIWithoutAPageIsRefused(t *testing.T) {
	var out, errs bytes.Buffer

	code := run([]string{"--workspace", t.TempDir(), "--web", t.TempDir()}, &out, &errs, func(options) error { return nil })

	if code != 2 || !strings.Contains(errs.String(), "index.html") {
		t.Fatalf("exit code %d, errors %q", code, errs.String())
	}
}

func TestAnAddressOfTheChatChannelThatIsNoneIsRefusedAndNotPrinted(t *testing.T) {
	var stderr strings.Builder
	code := run([]string{"--workspace", t.TempDir(), "--chat-webhook", "hooks.example/secret-token"}, io.Discard, &stderr, func(options) error { return nil })
	if code != 2 || !strings.Contains(stderr.String(), "is not an http or https address") || strings.Contains(stderr.String(), "secret-token") {
		t.Errorf("code=%d stderr=%q, want exit 2 without the address", code, stderr.String())
	}

	var got options
	code = run([]string{"--workspace", t.TempDir(), "--chat-webhook", "https://hooks.example/secret-token", "--data", "/var/lib/factory", "--url", "https://factory.example"}, io.Discard, &stderr, func(o options) error {
		got = o
		return nil
	})
	if code != 0 || got.chat != "https://hooks.example/secret-token" || got.data != "/var/lib/factory" || got.url != "https://factory.example" {
		t.Errorf("code=%d options=%+v", code, got)
	}
}

func TestEachWorkspaceHasADataFolderOfItsOwnOutsideIt(t *testing.T) {
	one, err := dataFolder("/work/shop")
	if err != nil {
		t.Skip("this machine has no configuration folder of a user")
	}
	other, _ := dataFolder("/elsewhere/shop")
	if one == other || !strings.Contains(one, "factory-api") || strings.HasPrefix(one, "/work/shop") {
		t.Errorf("the data folders are %q and %q", one, other)
	}
}

func TestTheProgramServesEachWorkspaceThatIsNamed(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	var out, errs bytes.Buffer
	var got options

	code := run([]string{"--workspace", first, "--workspace", second, "--data", "/var/lib/factory", "--runs-folder", "/var/lib/runs"}, &out, &errs,
		func(o options) error { got = o; return nil })

	if code != 0 || len(got.workspaces) != 2 || got.workspaces[0] != first || got.workspaces[1] != second || got.runsFolder != "/var/lib/runs" {
		t.Fatalf("code=%d options=%+v stderr=%q; want both workspaces, the first as the one a path without a workspace means", code, got, errs.String())
	}
	// Each workspace has a data folder of its own below the one that is named.
	one, err := dataOf(got, first, true)
	if err != nil {
		t.Fatal(err)
	}
	two, err := dataOf(got, second, true)
	if err != nil {
		t.Fatal(err)
	}
	if one == two || filepath.Dir(one) != "/var/lib/factory" || filepath.Dir(two) != "/var/lib/factory" {
		t.Errorf("data folders %q and %q, want two folders below /var/lib/factory", one, two)
	}
	// One workspace keeps the folder that the operator named.
	alone := options{workspaces: []string{first}, data: "/var/lib/factory"}
	if dir, _ := dataOf(alone, first, true); dir != "/var/lib/factory" {
		t.Errorf("the data folder of one workspace is %q, want the folder that is named", dir)
	}
	// A workspace that a person opened has a folder of its own below it.
	if dir, _ := dataOf(alone, second, false); filepath.Dir(dir) != "/var/lib/factory" || dir == "/var/lib/factory" {
		t.Errorf("the data folder of an opened workspace is %q, want a folder below the one that is named", dir)
	}
}

func TestAWorkspaceThatIsNamedTwiceIsRefused(t *testing.T) {
	ws := t.TempDir()
	var out, errs bytes.Buffer

	code := run([]string{"--workspace", ws, "--workspace", ws}, &out, &errs, func(options) error { return nil })

	if code != 2 || !strings.Contains(errs.String(), "named twice") {
		t.Errorf("code=%d stderr=%q; want a configuration that cannot be used", code, errs.String())
	}
}
