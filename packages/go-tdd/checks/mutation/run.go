package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// errSlowBuild says that the build of a mutant did not finish in time. The
// mutant was not tried: neither the code nor the tests said anything.
var errSlowBuild = errors.New("the build did not finish in time")

// Verdict is what the tests said about one mutant.
type Verdict int

const (
	Killed Verdict = iota
	Survived
	Invalid
)

func (v Verdict) String() string {
	return [...]string{"killed", "survived", "invalid"}[v]
}

// Choose keeps at most max mutants. It takes the ones with the smallest hash,
// so the same code always gives the same choice, and returns them in the
// order of file and line.
func Choose(mutants []Mutant, max int) []Mutant {
	if len(mutants) <= max {
		return mutants
	}
	type keyed struct {
		m   Mutant
		sum [32]byte
	}
	seen := map[string]int{}
	all := make([]keyed, len(mutants))
	for i, m := range mutants {
		id := fmt.Sprintf("%s\x00%d\x00%s", m.File, m.Line, m.Operator)
		all[i] = keyed{m, sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d", id, seen[id])))}
		seen[id]++
	}
	sort.SliceStable(all, func(i, j int) bool { return string(all[i].sum[:]) < string(all[j].sum[:]) })
	all = all[:max]
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].m.File != all[j].m.File {
			return all[i].m.File < all[j].m.File
		}
		return all[i].m.Line < all[j].m.Line
	})
	out := make([]Mutant, max)
	for i, k := range all {
		out[i] = k.m
	}
	return out
}

// Try puts the mutant into copyDir, a copy of the module, and runs the build
// and the tests there. The original file goes back in every case. An error
// means the tools could not run, not that a test failed.
func Try(ctx context.Context, copyDir string, m Mutant, original []byte, limit time.Duration) (v Verdict, err error) {
	// The artifact is app/x.go and copyDir is the module app.
	_, rel, _ := strings.Cut(filepath.ToSlash(m.File), "/")
	if !filepath.IsLocal(filepath.FromSlash(rel)) {
		return 0, fmt.Errorf("the file %q is not inside the module", m.File)
	}
	path := filepath.Join(copyDir, filepath.FromSlash(rel))
	defer func() {
		if werr := os.WriteFile(path, original, 0o644); werr != nil && err == nil {
			err = werr
		}
	}()
	if err := os.WriteFile(path, m.Source, 0o644); err != nil {
		return 0, err
	}
	tctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	failed, err := goRun(tctx, copyDir, "build", "./...")
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	if tctx.Err() != nil {
		return 0, fmt.Errorf("%w: %s", errSlowBuild, limit)
	}
	if err != nil {
		return 0, err
	}
	if failed {
		return Invalid, nil
	}
	failed, err = goRun(tctx, copyDir, "test", "./...")
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	if err != nil {
		return 0, err
	}
	if failed || tctx.Err() != nil {
		return Killed, nil
	}
	return Survived, nil
}

// goRun runs the go tool in dir. failed is true when the command ran and
// said no, or when ctx ended. err is set when the tool could not start or
// ctx is done. A deadline kills the whole process group, so a hanging test
// binary does not outlive the run.
func goRun(ctx context.Context, dir string, args ...string) (failed bool, err error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOTOOLCHAIN=local")
	cmd.WaitDelay = time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	_, runErr := cmd.CombinedOutput()
	if runErr == nil {
		return false, nil
	}
	if _, isExit := runErr.(*exec.ExitError); isExit || ctx.Err() != nil {
		return true, nil
	}
	return false, runErr
}

// copyModule copies the tree of the module at src to dst.
func copyModule(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules":
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		// The .git of a worktree is a file that points at its repository.
		if !d.Type().IsRegular() || d.Name() == ".git" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, info.Mode().Perm())
	})
}
