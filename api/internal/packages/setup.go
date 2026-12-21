package packages

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/teoeter/baukasten-factory/core/ops"
)

// SetUp makes a workspace without a factory one with a factory, as the
// guide to start a new factory does at a terminal (ADR-0070): the engine
// makes a repository when the workspace is in none, the package manager
// writes apm.yml when it is not there and installs the packages, and the
// change is validated and committed as every change of the packages
// (BR-0707). refs are the packages to install, as Like gives them. Without
// one the package manager installs what apm.yml names.
func (d Desk) SetUp(ctx context.Context, by string, refs []string) (Changed, error) {
	out := Changed{Errors: []string{}, Warnings: []string{}, Files: []string{}}
	for _, ref := range refs {
		if ref == "" || strings.HasPrefix(ref, "-") {
			return out, &NotValidError{Message: fmt.Sprintf("%q is not the name of a package that the package manager can take.", ref)}
		}
	}
	run := func() error {
		wrote, err := ops.Prepare(d.Workspace)
		if err != nil {
			return refusal(err)
		}
		if !ops.SetupOf(d.Workspace).Manifest {
			if _, err := d.apm(ctx, "init", "-y", "--target", "claude"); err != nil {
				return err
			}
		}
		printed, err := d.apm(ctx, append([]string{"install"}, refs...)...)
		if err != nil {
			return err
		}
		return d.settle(&out, printed, by, "Set up the factory", wrote)
	}
	return out, d.idle(run)
}

// local reports whether apm.yml names a package by a path, as the package
// manager reads it.
func local(ref string) bool {
	return strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../") || strings.HasPrefix(ref, "/") || ref == "." || ref == ".."
}

// Title gives the short name of a package that apm.yml names: the last
// part of a path, and a reference as it is.
func Title(ref string) string {
	if local(ref) {
		return filepath.Base(filepath.FromSlash(ref))
	}
	return ref
}

// Like gives the packages that the apm.yml of the workspace from names, as
// the workspace to names them (BR-0712). A package that is named by a path
// from the first workspace is named by the path from the second. A
// reference of the package manager stays as it is. A package inside the
// first workspace is left out: it is a package of that workspace. A name
// that the package manager would read as an option is left out too.
func Like(from, to string, named []string) []string {
	from, to = real(from), real(to)
	var out []string
	for _, ref := range named {
		switch {
		case ref == "" || strings.HasPrefix(ref, "-") || strings.HasPrefix(ref, "~"):
			continue
		case !local(ref):
			out = append(out, ref)
			continue
		}
		at := filepath.FromSlash(ref)
		if !filepath.IsAbs(at) {
			at = filepath.Join(from, at)
		}
		at = filepath.Clean(at)
		if inside, err := filepath.Rel(from, at); err == nil && filepath.IsLocal(inside) {
			continue
		}
		rel, err := filepath.Rel(to, at)
		if err != nil {
			out = append(out, filepath.ToSlash(at))
			continue
		}
		if !strings.HasPrefix(rel, "..") {
			rel = "." + string(filepath.Separator) + rel
		}
		out = append(out, filepath.ToSlash(rel))
	}
	return out
}

// real gives a folder with its links followed, so that a path from one
// folder to another holds for the file system.
func real(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	return abs
}
