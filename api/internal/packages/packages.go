package packages

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// ConflictError says the state of the workspace does not allow the change.
type ConflictError struct{ Message string }

func (e *ConflictError) Error() string { return e.Message }

// NotValidError says the request is not valid. Nothing was changed.
type NotValidError struct{ Message string }

func (e *NotValidError) Error() string { return e.Message }

// ToolError says the package manager or version control failed.
type ToolError struct{ Message string }

func (e *ToolError) Error() string { return e.Message }

// ErrNotFound says no package or marketplace has that name.
var ErrNotFound = errors.New("no such package or marketplace")

// Desk changes the packages of one workspace.
type Desk struct {
	Workspace string
	// Tool starts the package manager. Nil means the program apm.
	Tool Tool
	// Idle runs a change while no run of this program is at work, and lets
	// none start until the change is done. Nil runs the change at once.
	Idle func(do func() error) error
	// Folder is the package of the workspace that packing writes into.
	// Empty means the default of the engine, team-skills.
	Folder string
	// Timeout limits one call of the package manager. Zero means five
	// minutes.
	Timeout time.Duration
}

// apm starts the package manager with a limit of time.
func (d Desk) apm(ctx context.Context, args ...string) (string, error) {
	tool := d.Tool
	if tool == nil {
		tool = Apm
	}
	limit := d.Timeout
	if limit == 0 {
		limit = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	out, err := tool(ctx, d.Workspace, args...)
	if err == nil {
		return out, nil
	}
	told := said(out)
	if told == "" {
		told = err.Error()
	}
	return out, &ToolError{Message: fmt.Sprintf("The package manager failed at `apm %s`. It said: %s", strings.Join(args, " "), told)}
}

// Marketplace is a marketplace that the package manager knows.
type Marketplace struct {
	Name string `json:"name"`
	// Source is the address that the marketplace was added with.
	Source string `json:"source"`
}

// Marketplaces lists the marketplaces that the package manager knows. It
// keeps them for the user of the machine, not for the workspace.
func (d Desk) Marketplaces(ctx context.Context) ([]Marketplace, error) {
	const command = "apm marketplace list"
	out, err := d.apm(ctx, "marketplace", "list")
	if err != nil {
		return nil, err
	}
	rows := readTable(out)
	names, err := rows.column(command, "Name")
	if err != nil {
		return nil, err
	}
	sources, err := rows.column(command, "Source")
	if err != nil {
		return nil, err
	}
	list := []Marketplace{}
	for i := range rows {
		list = append(list, Marketplace{Name: names[i], Source: sources[i]})
	}
	return list, nil
}

// word is what a name that goes to the package manager must look like, so
// that it is never read as an option.
var word = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// same reports whether two addresses name the same marketplace: as they
// are, or without what a forge puts around owner/repo.
func same(a, b string) bool {
	plain := func(s string) string {
		s = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(s), "/"), ".git")
		for _, prefix := range []string{"https://", "http://", "github.com/"} {
			s = strings.TrimPrefix(s, prefix)
		}
		return strings.ToLower(s)
	}
	return plain(a) == plain(b)
}

// Connect has the package manager register a marketplace by its address,
// and gives the marketplaces as they are then. An address of a marketplace
// that is connected already changes nothing.
func (d Desk) Connect(ctx context.Context, address string) ([]Marketplace, error) {
	address = strings.TrimSpace(address)
	switch {
	case address == "":
		return nil, &NotValidError{Message: "Give the address of a marketplace: owner/repo, host/owner/repo, or an HTTPS address of a repository."}
	case strings.HasPrefix(address, "-") || strings.ContainsAny(address, " \t\n"):
		return nil, &NotValidError{Message: fmt.Sprintf("%q is not the address of a marketplace. Write it as owner/repo, host/owner/repo, or an HTTPS address of a repository.", address)}
	}
	before, err := d.Marketplaces(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range before {
		if same(m.Source, address) || m.Name == address {
			return nil, &ConflictError{Message: fmt.Sprintf("The marketplace %s is connected already. Nothing changed.", m.Name)}
		}
	}
	if _, err := d.apm(ctx, "marketplace", "add", "--", address); err != nil {
		return nil, err
	}
	return d.Marketplaces(ctx)
}

// Offer is a package that a marketplace offers.
type Offer struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	// Installed says a package of that name is in the factory.
	Installed bool `json:"installed"`
}

// Browse lists the packages of one marketplace. A marketplace gives the
// name, the description and the version of a package, and nothing of its
// contract (ADR-0042).
func (d Desk) Browse(ctx context.Context, name string) ([]Offer, error) {
	if !word.MatchString(name) {
		return nil, ErrNotFound
	}
	known, err := d.Marketplaces(ctx)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(known, func(m Marketplace) bool { return m.Name == name }) {
		return nil, ErrNotFound
	}
	command := "apm marketplace browse " + name
	out, err := d.apm(ctx, "marketplace", "browse", name)
	if err != nil {
		return nil, err
	}
	rows := readTable(out)
	names, err := rows.column(command, "Plugin")
	if err != nil {
		return nil, err
	}
	descriptions, err := rows.column(command, "Description")
	if err != nil {
		return nil, err
	}
	versions, err := rows.column(command, "Version")
	if err != nil {
		return nil, err
	}
	// A workspace that does not open has no package that counts as
	// installed: the list still shows what the marketplace offers.
	installed, _ := ops.Packages(d.Workspace)
	offers := []Offer{}
	for i := range rows {
		offers = append(offers, Offer{
			Name: names[i], Description: descriptions[i], Version: versions[i],
			Installed: slices.ContainsFunc(installed, func(p ops.PackageInfo) bool { return p.Name == names[i] }),
		})
	}
	return offers, nil
}

// Changed says how a change of the packages ended.
type Changed struct {
	// Valid says the factory and its contracts are valid after the change.
	// Errors lists every error when they are not (BR-0707).
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors"`
	// Warnings are what the package manager warned of.
	Warnings []string `json:"warnings"`
	// Commit is the commit of the change, and Files the files it holds.
	// Both are empty when no commit was made: outside a repository, and for
	// files that version control ignores.
	Commit string   `json:"commit"`
	Files  []string `json:"files"`
}

// change makes one change of the packages for the person by: it checks
// that the change can be committed alone, runs do, which starts the package
// manager and gives what it printed, opens the workspace again, and has the
// engine commit what was written, also when the factory is not valid
// (ADR-0050).
func (d Desk) change(by, subject string, folders []string, do func() (string, error)) (Changed, error) {
	out := Changed{Errors: []string{}, Warnings: []string{}, Files: []string{}}
	run := func() error {
		if err := ops.PackagesFree(d.Workspace, folders...); err != nil {
			return refusal(err)
		}
		printed, err := do()
		if err != nil {
			return refusal(err)
		}
		return d.settle(&out, printed, by, subject, folders)
	}
	return out, d.idle(run)
}

// settle ends a change after the package manager ran: it puts what the
// package manager warned of into out, opens the workspace again and puts
// every error there (BR-0707), and has the engine commit what was written,
// also when the factory is not valid (ADR-0050).
func (d Desk) settle(out *Changed, printed, by, subject string, folders []string) error {
	out.Warnings = warnings(printed)
	if _, err := ops.Open(d.Workspace, ""); err != nil {
		out.Errors = lines(err)
	} else {
		out.Valid = true
	}
	saved, err := ops.CommitPackages(d.Workspace, by, subject, folders...)
	if err != nil {
		return refusal(err)
	}
	out.Commit = saved.Commit
	out.Files = append(out.Files, saved.Files...)
	return nil
}

// idle runs a change while no run of this program is at work.
func (d Desk) idle(run func() error) error {
	if d.Idle == nil {
		return run()
	}
	return d.Idle(run)
}

// refusal turns an error of the engine into the error that a route answers
// with. An error of this package stays as it is.
func refusal(err error) error {
	var (
		uncommitted *ops.UncommittedError
		working     *ops.AtWorkError
		commit      *ops.CommitError
		pack        *ops.PackError
	)
	switch {
	case errors.As(err, &uncommitted):
		return &ConflictError{Message: fmt.Sprintf("%s has changes that are not committed. Commit or discard them, then change the packages again. Nothing was changed.", uncommitted.File)}
	case errors.As(err, &working):
		return &ConflictError{Message: fmt.Sprintf("Run %s is at work. The installed packages are a protected path: a session ends its run when they change under it. Change the packages when the run has stopped or ended.", working.Run)}
	case errors.As(err, &commit):
		return &ToolError{Message: fmt.Sprintf("The change of the packages is made, and version control did not take its commit. The files stay as they are: commit or discard them at a terminal. Version control said: %s", strings.TrimSpace(commit.Output))}
	case errors.As(err, &pack):
		return &NotValidError{Message: pack.Message}
	}
	return err
}

// lines splits an error of the engine into its messages, one per line.
func lines(err error) []string {
	out := []string{}
	for _, l := range strings.Split(err.Error(), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Ref names a package of a marketplace.
type Ref struct {
	Name        string `json:"name"`
	Marketplace string `json:"marketplace"`
}

// Install has the package manager install packages of marketplaces, then
// validates the factory and has the engine commit the change.
func (d Desk) Install(ctx context.Context, by string, refs []Ref) (Changed, error) {
	if len(refs) == 0 {
		return Changed{}, &NotValidError{Message: "Name at least one package to add, each with its marketplace."}
	}
	args := []string{"install"}
	var names []string
	for _, ref := range refs {
		if !word.MatchString(ref.Name) || !word.MatchString(ref.Marketplace) {
			return Changed{}, &NotValidError{Message: fmt.Sprintf("%q of the marketplace %q is not the name of a package. Take the names that the marketplace lists.", ref.Name, ref.Marketplace)}
		}
		args = append(args, ref.Name+"@"+ref.Marketplace)
		names = append(names, ref.Name)
	}
	subject := "Add the package " + names[0] + " to the factory"
	if len(names) > 1 {
		subject = "Add the packages " + strings.Join(names, ", ") + " to the factory"
	}
	return d.change(by, subject, nil, func() (string, error) { return d.apm(ctx, args...) })
}

// Remove has the package manager remove an installed package, then
// validates the factory and has the engine commit the change. A factory
// that is not valid without the package is reported, not refused: the
// person may remove the package that requires it next.
func (d Desk) Remove(ctx context.Context, by, name string) (Changed, error) {
	installed, err := ops.Packages(d.Workspace)
	if err != nil {
		return Changed{}, &NotValidError{Message: err.Error()}
	}
	at := slices.IndexFunc(installed, func(p ops.PackageInfo) bool { return p.Name == name })
	if at < 0 {
		return Changed{}, ErrNotFound
	}
	key := installed[at].Key
	if strings.HasPrefix(key, "-") {
		return Changed{}, &NotValidError{Message: fmt.Sprintf("The lock file names the package %s as %q, which the package manager cannot take.", name, key)}
	}
	return d.change(by, "Remove the package "+name+" from the factory", nil, func() (string, error) {
		return d.apm(ctx, "uninstall", "--", key)
	})
}

// Packed says what packing wrote, or with a preview what it would write.
type Packed struct {
	Package string `json:"package"`
	Folder  string `json:"folder"`
	Skill   string `json:"skill"`
	Loop    string `json:"loop"`
	Step    string `json:"step"`
	// Entry is the entry of the contract, as YAML.
	Entry string `json:"entry"`
	// Writes are the files of the workspace that packing writes, relative
	// to it.
	Writes []string `json:"writes"`
	// Written is false for a preview: nothing changed, and the factory is
	// valid as it was.
	Written bool `json:"written"`
	Changed
}

// Pack puts a skill of the workspace onto a step: the engine writes it
// into the package of the workspace, the package manager installs that
// package, the factory is validated and the engine commits what was
// written. With preview it only gives the entry of the contract.
func (d Desk) Pack(ctx context.Context, by, skill, loop, step string, preview bool) (Packed, error) {
	out := Packed{Skill: skill, Loop: loop, Step: step, Writes: []string{}, Changed: Changed{Errors: []string{}, Warnings: []string{}, Files: []string{}}}
	sess, err := ops.Open(d.Workspace, "")
	if err != nil {
		return out, &NotValidError{Message: "The factory is not valid, so no skill can be packed onto a step: " + err.Error()}
	}
	req := ops.PackRequest{Skill: skill, Step: factory.Address{Loop: loop, Step: step}, Folder: d.Folder, Preview: true}
	// The preview also finds what refuses the packing before a file is
	// written.
	seen, err := sess.Pack(req)
	if err != nil {
		return out, refusal(err)
	}
	out.Package, out.Folder, out.Entry = seen.Package, seen.Folder, seen.Entry
	out.Writes = append(out.Writes, seen.Files...)
	if preview {
		out.Valid = true
		return out, nil
	}

	req.Preview = false
	subject := fmt.Sprintf("Pack the skill %s onto the step %s", skill, req.Step)
	changed, err := d.change(by, subject, []string{seen.Folder}, func() (string, error) {
		if _, err := sess.Pack(req); err != nil {
			return "", err
		}
		out.Written = true
		return d.apm(ctx, "install")
	})
	out.Changed = changed
	return out, err
}
