package main

import (
	"slices"
	"testing"

	"go-security/internal/fixture"
	"go-security/internal/protocol"
)

func run(t *testing.T, files map[string]string) ([]protocol.Finding, error) {
	t.Helper()
	return check(fixture.Request(t, files))
}

func wantRules(t *testing.T, findings []protocol.Finding, err error, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if err != nil || !slices.Equal(fixture.Rules(findings), want) {
		t.Fatalf("findings = %+v, err = %v; want rules %v", findings, err, want)
	}
}

func wantLine(t *testing.T, f protocol.Finding, artifact string, line int) {
	t.Helper()
	if f.Artifact != artifact || f.Line != line {
		t.Errorf("finding at %s:%d, want %s:%d", f.Artifact, f.Line, artifact, line)
	}
}

func TestACommandFromAVariableIsReported(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport \"os/exec\"\n\nfunc a(name string) {\n\texec.Command(name, \"-v\")\n}\n",
		"app/b.go": "package app\n\nimport \"os/exec\"\n\nfunc b(name string) {\n\texec.Command(\"git\", name)\n}\n",
	})

	wantRules(t, findings, err, "exec-variable-command")
	wantLine(t, findings[0], "app/a.go", 6)
}

func TestTheProgramOfCommandContextIsItsSecondArgument(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport (\n\t\"context\"\n\t\"os/exec\"\n)\n\nfunc a(ctx context.Context, n string) {\n\texec.CommandContext(ctx, n)\n\texec.CommandContext(ctx, \"git\", n)\n}\n",
	})

	wantRules(t, findings, err, "exec-variable-command")
	wantLine(t, findings[0], "app/a.go", 9)
}

func TestAShellCommandIsReported(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport \"os/exec\"\n\nfunc a(script string) {\n\texec.Command(\"sh\", \"-c\", script)\n}\n",
		"app/b.go": "package app\n\nimport \"os/exec\"\n\nfunc b() {\n\texec.Command(\"git\", \"status\")\n}\n",
	})

	wantRules(t, findings, err, "exec-shell")
	wantLine(t, findings[0], "app/a.go", 6)
}

func TestEveryShellNameIsReported(t *testing.T) {
	for _, shell := range []string{"sh", "bash", "zsh", "/bin/sh", "/bin/bash", "cmd"} {
		findings, err := run(t, map[string]string{
			"app/a.go": "package app\n\nimport \"os/exec\"\n\nfunc a() {\n\texec.Command(\"" + shell + "\")\n}\n",
		})
		if err != nil || !slices.Equal(fixture.Rules(findings), []string{"exec-shell"}) {
			t.Errorf("%s: findings = %+v, err = %v", shell, findings, err)
		}
	}
}

func TestAnExecCallIsFoundUnderAnotherImportName(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport run \"os/exec\"\n\nfunc a(name string) {\n\trun.Command(name)\n}\n",
		"app/b.go": "package app\n\ntype runner struct{}\n\nfunc (runner) Command(name string) {}\n\nfunc b(name string) {\n\texec := runner{}\n\texec.Command(name)\n}\n",
	})

	wantRules(t, findings, err, "exec-variable-command")
	wantLine(t, findings[0], "app/a.go", 6)
}

func TestALocalVariableNamedExecIsNotThePackage(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport \"os/exec\"\n\ntype runner struct{}\n\nfunc (runner) Command(name string) {}\n\nfunc a(name string) {\n\texec := runner{}\n\texec.Command(name)\n}\n\nvar _ = exec.ErrNotFound\n",
	})

	wantRules(t, findings, err)
}

func TestMathRandNearASecretIsReported(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport \"math/rand\"\n\nfunc newSessionToken() int { return rand.Int() }\n",
		"app/b.go": "package app\n\nimport \"math/rand/v2\"\n\nfunc shuffleTasks() int { return rand.Int() }\n",
	})

	wantRules(t, findings, err, "weak-random")
	wantLine(t, findings[0], "app/a.go", 3)
}

func TestSkippingTLSVerificationIsReported(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport \"crypto/tls\"\n\nvar c = &tls.Config{InsecureSkipVerify: true}\n",
		"app/b.go": "package app\n\nimport \"crypto/tls\"\n\nvar c = &tls.Config{MinVersion: tls.VersionTLS12}\n",
		"app/c.go": "package app\n\nimport \"crypto/tls\"\n\nvar c = &tls.Config{InsecureSkipVerify: false}\n",
	})

	wantRules(t, findings, err, "tls-skip-verify")
	wantLine(t, findings[0], "app/a.go", 5)
}

func TestTextTemplateInAnHTTPFileIsReported(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport (\n\t\"net/http\"\n\t\"text/template\"\n)\n\nvar _ = template.New\nvar _ = http.Get\n",
		"app/b.go": "package app\n\nimport (\n\t\"html/template\"\n\t\"net/http\"\n)\n\nvar _ = template.New\nvar _ = http.Get\n",
		"app/c.go": "package app\n\nimport \"text/template\"\n\nvar _ = template.New\n",
	})

	wantRules(t, findings, err, "text-template-http")
	wantLine(t, findings[0], "app/a.go", 5)
}

func TestSQLBuiltFromValuesIsReported(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport \"database/sql\"\n\nfunc a(db *sql.DB, id string) {\n\tdb.Query(\"select * from t where id = \" + id)\n}\n",
		"app/b.go": "package app\n\nimport (\n\t\"context\"\n\t\"database/sql\"\n\t\"fmt\"\n)\n\nfunc b(ctx context.Context, db *sql.DB, id string) {\n\tdb.ExecContext(ctx, fmt.Sprintf(\"delete from t where id = %s\", id))\n}\n",
		"app/c.go": "package app\n\nimport \"database/sql\"\n\nfunc c(db *sql.DB, id string) {\n\tdb.Query(\"select * from t where id = ?\", id)\n\tdb.Query(\"select * \" + \"from t\")\n}\n",
	})

	wantRules(t, findings, err, "sql-concat", "sql-concat")
	wantLine(t, findings[0], "app/a.go", 6)
	wantLine(t, findings[1], "app/b.go", 10)
}

func TestImportingUnsafeIsReported(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/a.go": "package app\n\nimport \"unsafe\"\n\nvar _ = unsafe.Sizeof(0)\n",
	})

	wantRules(t, findings, err, "unsafe-import")
	wantLine(t, findings[0], "app/a.go", 3)
}

func TestTestFilesAreNotChecked(t *testing.T) {
	findings, err := run(t, map[string]string{
		"app/x_test.go": "package app\n\nimport \"os/exec\"\n\nfunc x(name string) {\n\texec.Command(name)\n}\n",
	})

	wantRules(t, findings, err)
}

func TestAFileThatDoesNotParseGivesNoFinding(t *testing.T) {
	findings, err := run(t, map[string]string{"app/a.go": "package app\nfunc ("})

	wantRules(t, findings, err)
}

func TestAMissingFileIsAnError(t *testing.T) {
	req := fixture.Request(t, map[string]string{})
	req.Artifacts = []string{"app/gone.go"}

	if _, err := check(req); err == nil {
		t.Error("err = nil, want the read error")
	}
}
