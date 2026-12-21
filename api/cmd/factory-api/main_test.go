package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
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

func TestTheDefaultsServeThisFolderOnThisMachine(t *testing.T) {
	var out, errs bytes.Buffer
	var got options

	code := run(nil, &out, &errs, func(o options) error { got = o; return nil })

	if code != 0 || got.listen != "127.0.0.1:8321" || got.workspace != "." || got.web != "" || got.userHeader != "" {
		t.Fatalf("exit code %d, options %+v", code, got)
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
