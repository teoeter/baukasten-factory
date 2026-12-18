package main

import (
	"slices"
	"strings"
	"testing"

	"go-security/internal/fixture"
)

var (
	awsKey      = "AKIA" + strings.Repeat("A", 16)
	githubToken = "ghp_" + strings.Repeat("a1", 18)
	apiKey      = "sk-" + strings.Repeat("ab", 12)
	slackToken  = "xoxb-" + strings.Repeat("1", 12)
	mixed       = strings.Repeat("aB3", 7)
)

func TestCleanFilesPass(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/list.go":                 "package app\n\nfunc Sum(a, b int) int { return a + b }\n",
		"specs/use-cases/UC-001-a.md": "# UC-001\n\nA user lists items.\n",
	})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{}) {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestAPrivateKeyIsReportedAtItsLine(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/key.pem": "header\n-----" + "BEGIN RSA " + "PRIVATE " + "KEY-----\nabc\n",
	})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"private-key"}) {
		t.Fatalf("findings = %+v, err = %v; want private-key", findings, err)
	}
	if findings[0].Line != 2 || findings[0].Artifact != "app/key.pem" {
		t.Errorf("finding at %s:%d, want app/key.pem:2", findings[0].Artifact, findings[0].Line)
	}
}

func TestEachTokenFormatIsReported(t *testing.T) {
	cases := map[string]string{
		"aws-access-key": awsKey,
		"github-token":   githubToken,
		"api-key":        apiKey,
		"slack-token":    slackToken,
	}
	for rule, secret := range cases {
		req := fixture.Request(t, map[string]string{"plans/PLAN-001-a.md": "text\nkey " + secret + " end\n"})

		findings, err := check(req)

		if err != nil || !slices.Equal(fixture.Rules(findings), []string{rule}) {
			t.Errorf("%s: findings = %+v, err = %v; want the rule", rule, findings, err)
		}
	}
}

func TestASecretAssignedInGoCodeIsReported(t *testing.T) {
	cases := []string{
		"package app\n\nconst apiToken = \"" + mixed + "\"\n",
		"package app\n\nfunc F() {\n\tpassword := \"" + mixed + "\"\n\t_ = password\n}\n",
		"package app\n\ntype Config struct{ Secret string }\n\nvar c = Config{Secret: \"" + mixed + "\"}\n",
	}
	for _, src := range cases {
		req := fixture.Request(t, map[string]string{"app/client.go": src})

		findings, err := check(req)

		if err != nil || !slices.Equal(fixture.Rules(findings), []string{"hard-coded-secret"}) {
			t.Errorf("%q: findings = %+v, err = %v; want hard-coded-secret", src, findings, err)
		}
	}
}

func TestAShortOrPlainValueIsNotASecret(t *testing.T) {
	src := "package app\n\nfunc F() {\n\tpassword := \"changeme\"\n\ttoken := \"the token of the user\"\n\t_, _ = password, token\n}\n"
	req := fixture.Request(t, map[string]string{"app/client.go": src})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{}) {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestATestFileMayHoldAFakeSecret(t *testing.T) {
	src := "package app\n\nconst apiToken = \"" + mixed + "\"\n"
	req := fixture.Request(t, map[string]string{"app/client_test.go": src})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{}) {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestTheMessageDoesNotRepeatTheSecret(t *testing.T) {
	files := map[string]string{
		"app/client.go": "package app\n\nconst apiToken = \"" + mixed + "\"\n",
		"plans/a.md":    awsKey + "\n" + githubToken + "\n" + apiKey + "\n" + slackToken + "\n",
	}
	findings, err := check(fixture.Request(t, files))
	if err != nil || len(findings) != 5 {
		t.Fatalf("findings = %+v, err = %v; want 5", findings, err)
	}
	for _, f := range findings {
		for _, secret := range []string{mixed, awsKey, githubToken, apiKey, slackToken} {
			if strings.Contains(f.Message, secret) {
				t.Errorf("message %q repeats a secret", f.Message)
			}
		}
	}
}

func TestABinaryFileIsSkipped(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/logo.png": "\x00 " + githubToken + "\n"})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{}) {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestALineOverOneMegabyteDoesNotEndTheScan(t *testing.T) {
	long := strings.Repeat("x", 1<<20+10)
	req := fixture.Request(t, map[string]string{"plans/a.md": long + "\n" + awsKey + "\n"})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"aws-access-key"}) {
		t.Fatalf("findings = %+v, err = %v; want the key on the later line", findings, err)
	}
	if findings[0].Line != 2 {
		t.Errorf("line = %d, want 2", findings[0].Line)
	}
}

func TestAMultiValueDeclarationGivesNoFinding(t *testing.T) {
	src := "package app\n\nfunc f() (string, string) { return \"\", \"\" }\n\nvar password, token = f()\n"
	req := fixture.Request(t, map[string]string{"app/client.go": src})

	findings, err := check(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestAGoFileThatDoesNotParseGivesNoCodeFinding(t *testing.T) {
	src := "package app\n\nconst apiToken = \"" + mixed + "\" +\n"
	req := fixture.Request(t, map[string]string{"app/client.go": src})

	findings, err := check(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}
