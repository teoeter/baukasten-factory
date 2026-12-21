// Package places is the file view of the web API and the list of the
// workspaces that people opened (ADR-0069). The file view names the folders
// below one folder, the root, which the operator decides. It names no file
// and gives no content (BR-0710).
package places

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The files that say what a folder holds.
const (
	repositoryMark = ".git"
	// packagesMark is the file of the package manager.
	packagesMark = "apm.yml"
)

// ErrOff says the web API has no root, so the file view lists nothing and
// opens nothing.
var ErrOff = errors.New("The file view is off: this web API serves only the workspaces that the operator named. Start factory-api with --browse and the folder below which a person may open a workspace.")

// OutsideError says a folder is not below the root.
type OutsideError struct {
	Path, Root string
}

func (e *OutsideError) Error() string {
	return fmt.Sprintf("The folder %s is not below %s, the folder that this web API may browse. The operator names that folder with --browse.", e.Path, e.Root)
}

// NoFolderError says a path names no folder that can be read.
type NoFolderError struct {
	Path string
}

func (e *NoFolderError) Error() string {
	return fmt.Sprintf("%s is no folder that the web API can read. Name a folder by its whole path.", e.Path)
}

// Desk lists folders and keeps the list.
type Desk struct {
	// Root is the folder that the file view may browse, with its links
	// followed. Empty means the file view is off.
	Root string
	// Start is where the file view starts when a request names no folder.
	Start string
	// File is where the list of the opened workspaces is kept. Empty means
	// it is not kept.
	File string
}

// New gives a desk. It follows the links of root, and starts the file view
// at start when that folder is below the root, else at the root.
func New(root, start, file string) *Desk {
	d := &Desk{File: file}
	if root == "" {
		return d
	}
	if resolved, err := resolve(root); err == nil {
		d.Root = resolved
	} else {
		// A root that is not there lists nothing: every folder is outside.
		d.Root = filepath.Clean(root)
	}
	d.Start = d.Root
	if at, err := resolve(start); err == nil && start != "" && d.within(at) {
		d.Start = at
	}
	return d
}

// Folder is one folder of a listing.
type Folder struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Repository says the folder is the root of a repository, and Packages
	// that it holds the file of the package manager.
	Repository bool `json:"repository"`
	Packages   bool `json:"packages"`
	// Workspace is the id of the workspace that the web API serves from
	// this folder. Empty means it serves none. The server sets it.
	Workspace string `json:"workspace"`
}

// Listing is the folders of one folder.
type Listing struct {
	Folder
	// Parent is the folder above. Empty at the root: the file view does
	// not go above it.
	Parent string `json:"parent"`
	Root   string `json:"root"`
	// Folders are the folders in it, by name. Files, links and folders
	// whose name starts with a dot are left out.
	Folders []Folder `json:"folders"`
}

// List gives the folders of path. An empty path means the start.
func (d *Desk) List(path string) (*Listing, error) {
	if d.Root == "" {
		return nil, ErrOff
	}
	if path == "" {
		path = d.Start
	}
	dir, err := d.Folder(path)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, &NoFolderError{Path: dir}
	}
	out := &Listing{Folder: folderOf(dir), Root: d.Root, Folders: []Folder{}}
	if dir != d.Root {
		out.Parent = filepath.Dir(dir)
	}
	for _, entry := range entries {
		// IsDir is false for a link, so a link leads nowhere from here.
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		out.Folders = append(out.Folders, folderOf(filepath.Join(dir, entry.Name())))
	}
	return out, nil
}

// Folder checks a folder that a request names, and gives it with every
// link followed: it must be a folder, and the root or below it (BR-0710).
func (d *Desk) Folder(path string) (string, error) {
	if d.Root == "" {
		return "", ErrOff
	}
	if !filepath.IsAbs(path) {
		return "", &NoFolderError{Path: path}
	}
	// The path as it is written is checked first, so that a folder outside
	// the root is refused without a look at the file system.
	if !d.within(filepath.Clean(path)) {
		return "", &OutsideError{Path: filepath.Clean(path), Root: d.Root}
	}
	dir, err := resolve(path)
	if err != nil {
		return "", &NoFolderError{Path: filepath.Clean(path)}
	}
	if !d.within(dir) {
		return "", &OutsideError{Path: filepath.Clean(path), Root: d.Root}
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "", &NoFolderError{Path: dir}
	}
	return dir, nil
}

// NameError says a name is not the name of one folder.
type NameError struct {
	Name string
}

func (e *NameError) Error() string {
	return fmt.Sprintf("%q is not the name of a folder. Give one name, without a slash and without a dot at its start.", e.Name)
}

// NotMadeError says a folder was not made: one of that name is there, or
// the file system refused.
type NotMadeError struct {
	Path string
	// Taken says something of that name is there.
	Taken bool
	Why   string
}

func (e *NotMadeError) Error() string {
	if e.Taken {
		return fmt.Sprintf("%s is there already. Give another name, or move into that folder.", e.Path)
	}
	return fmt.Sprintf("The folder %s was not made: %s.", e.Path, e.Why)
}

// Make makes one folder with the name name in the folder in, and gives it
// as a listing names it. The folder in is checked as Folder checks it, so
// the new folder is below the root (BR-0710). The name is one name of a
// folder: no path, and no dot at its start, because the file view lists no
// such folder.
func (d *Desk) Make(in, name string) (Folder, error) {
	dir, err := d.Folder(in)
	if err != nil {
		return Folder{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 255 || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\\x00") || name != filepath.Base(name) {
		return Folder{}, &NameError{Name: name}
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return Folder{}, &NameError{Name: name}
		}
	}
	path := filepath.Join(dir, name)
	if err := os.Mkdir(path, 0o755); err != nil {
		if os.IsExist(err) {
			return Folder{}, &NotMadeError{Path: path, Taken: true}
		}
		why := err.Error()
		var failed *os.PathError
		if errors.As(err, &failed) {
			why = failed.Err.Error()
		}
		return Folder{}, &NotMadeError{Path: path, Why: why}
	}
	return folderOf(path), nil
}

// Below reports whether dir, with its links followed, is the root or below
// it. Without a root nothing is.
func (d *Desk) Below(dir string) bool {
	return d.Root != "" && d.within(dir)
}

// within reports whether dir is the root or below it. Both are clean.
func (d *Desk) within(dir string) bool {
	rel, err := filepath.Rel(d.Root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Kept reads the folders of the workspaces that people opened, in their
// order. A file that is not there, or that cannot be read, keeps none.
func (d *Desk) Kept() []string {
	if d.File == "" {
		return nil
	}
	raw, err := os.ReadFile(d.File)
	if err != nil {
		return nil
	}
	var kept struct {
		Workspaces []string `json:"workspaces"`
	}
	if json.Unmarshal(raw, &kept) != nil {
		return nil
	}
	return kept.Workspaces
}

// Keep writes the folders of the workspaces that people opened.
func (d *Desk) Keep(dirs []string) error {
	if d.File == "" {
		return nil
	}
	if dirs == nil {
		dirs = []string{}
	}
	raw, err := json.MarshalIndent(struct {
		Workspaces []string `json:"workspaces"`
	}{dirs}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(d.File), 0o755); err != nil {
		return err
	}
	// The file is written beside itself and then moved, so that a reader
	// never sees half of it.
	next := d.File + ".next"
	if err := os.WriteFile(next, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(next, d.File)
}

// Resolve gives a folder with every link followed, as the desk names a
// folder.
func Resolve(dir string) (string, error) { return resolve(dir) }

func resolve(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

func folderOf(dir string) Folder {
	return Folder{
		Name:       filepath.Base(dir),
		Path:       dir,
		Repository: exists(filepath.Join(dir, repositoryMark)),
		Packages:   exists(filepath.Join(dir, packagesMark)),
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
