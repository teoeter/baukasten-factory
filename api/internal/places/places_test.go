package places

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tree makes folders and files below a new root, and gives the root with
// its links followed, as the desk names it.
func tree(t *testing.T, names ...string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		at := filepath.Join(root, filepath.FromSlash(name))
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(at, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestTheFileViewListsFoldersAndNoFile(t *testing.T) {
	root := tree(t, "work/orders/apm.yml", "work/orders/.git/HEAD", "work/shop/.git/HEAD", "work/notes/", "work/.cache/", "work/todo.txt")
	desk := New(root, "", "")

	got, err := desk.List(filepath.Join(root, "work"))
	if err != nil {
		t.Fatal(err)
	}

	if got.Path != filepath.Join(root, "work") || got.Parent != root || got.Root != root {
		t.Errorf("the listing is of %q with the parent %q and the root %q", got.Path, got.Parent, got.Root)
	}
	var names []string
	for _, f := range got.Folders {
		names = append(names, f.Name)
	}
	if strings.Join(names, " ") != "notes orders shop" {
		t.Fatalf("the folders are %v, want notes, orders and shop: no file and no folder that starts with a dot", names)
	}
	notes, orders, shop := got.Folders[0], got.Folders[1], got.Folders[2]
	if !orders.Repository || !orders.Packages || orders.Path != filepath.Join(root, "work", "orders") {
		t.Errorf("orders is %+v, want a repository with packages", orders)
	}
	if !shop.Repository || shop.Packages || notes.Repository || notes.Packages {
		t.Errorf("shop is %+v and notes is %+v", shop, notes)
	}

	// The root has no parent: the file view does not go above it.
	top, err := desk.List(root)
	if err != nil || top.Parent != "" {
		t.Errorf("the root has the parent %q, %v", top.Parent, err)
	}
	// The folder itself says what it holds.
	in, err := desk.List(filepath.Join(root, "work", "orders"))
	if err != nil || !in.Repository || !in.Packages {
		t.Errorf("inside orders: %+v, %v", in, err)
	}
}

func TestAFolderOutsideTheRootIsNotListedAndNotOpened(t *testing.T) {
	all := tree(t, "home/work/", "secret/keys/")
	root := filepath.Join(all, "home")
	if err := os.Symlink(filepath.Join(all, "secret"), filepath.Join(root, "work", "way-out")); err != nil {
		t.Skip("this file system has no links")
	}
	desk := New(root, "", "")

	for _, path := range []string{
		filepath.Join(all, "secret"),
		root + "/work/../../secret",
		filepath.Join(root, "work", "way-out"),
		filepath.Join(root, "work", "way-out", "keys"),
		all,
		root + "-other",
	} {
		var outside *OutsideError
		if _, err := desk.List(path); !errors.As(err, &outside) {
			t.Errorf("List(%q) = %v, want it refused as outside the root", path, err)
		} else if !strings.Contains(err.Error(), root) || !strings.Contains(err.Error(), "--browse") {
			t.Errorf("the message must name the root and the flag: %q", err)
		}
		if dir, err := desk.Folder(path); !errors.As(err, &outside) {
			t.Errorf("Folder(%q) = %q, %v, want it refused as outside the root", path, dir, err)
		}
	}
	// A link is not listed as a folder.
	got, err := desk.List(filepath.Join(root, "work"))
	if err != nil || len(got.Folders) != 0 {
		t.Errorf("the folders of work are %+v, %v; want none: a link is no folder of the file view", got, err)
	}
	// A folder below the root is given with its links followed.
	if dir, err := desk.Folder(root + "/work/../work"); err != nil || dir != filepath.Join(root, "work") {
		t.Errorf("Folder = %q, %v", dir, err)
	}
	// A path that is no folder is not found.
	var missing *NoFolderError
	if _, err := desk.Folder(filepath.Join(root, "nothing")); !errors.As(err, &missing) {
		t.Errorf("a folder that is not there: %v", err)
	}
	if _, err := desk.Folder("work"); !errors.As(err, &missing) {
		t.Errorf("a path that does not start at the root of the file system: %v", err)
	}
}

func TestWithoutARootTheFileViewIsOff(t *testing.T) {
	dir := tree(t, "work/")
	desk := New("", dir, "")

	if _, err := desk.List(dir); !errors.Is(err, ErrOff) || !strings.Contains(err.Error(), "--browse") {
		t.Errorf("List = %v, want the file view off, with the flag that sets the root", err)
	}
	if _, err := desk.Folder(filepath.Join(dir, "work")); !errors.Is(err, ErrOff) {
		t.Errorf("Folder = %v, want the file view off", err)
	}
}

func TestTheFileViewStartsAtTheFolderOfTheProgram(t *testing.T) {
	root := tree(t, "work/orders/")
	inside := New(root, filepath.Join(root, "work"), "")
	if got, err := inside.List(""); err != nil || got.Path != filepath.Join(root, "work") {
		t.Errorf("started below the root: the file view starts at %+v, %v", got, err)
	}
	// A program that started outside the root starts the file view at the root.
	outside := New(filepath.Join(root, "work"), root, "")
	if got, err := outside.List(""); err != nil || got.Path != filepath.Join(root, "work") {
		t.Errorf("started outside the root: the file view starts at %+v, %v", got, err)
	}
}

func TestTheListIsKeptInOneFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "data", "workspaces.json")
	desk := New("", "", file)

	if got := desk.Kept(); len(got) != 0 {
		t.Fatalf("before anything is kept: %v", got)
	}
	if err := desk.Keep([]string{"/work/orders", "/work/shop"}); err != nil {
		t.Fatal(err)
	}
	if got := desk.Kept(); len(got) != 2 || got[0] != "/work/orders" || got[1] != "/work/shop" {
		t.Errorf("kept %v, want both folders in their order", got)
	}
	if err := desk.Keep(nil); err != nil {
		t.Fatal(err)
	}
	if got := desk.Kept(); len(got) != 0 {
		t.Errorf("after the last workspace is closed: %v", got)
	}
	// A desk without a file keeps nothing and fails nothing.
	if err := New("", "", "").Keep([]string{"/work/orders"}); err != nil {
		t.Errorf("a desk without a file: %v", err)
	}
}

func TestTheFileViewMakesAFolderBelowTheRoot(t *testing.T) {
	all := tree(t, "home/work/", "secret/")
	root := filepath.Join(all, "home")
	desk := New(root, "", "")

	made, err := desk.Make(filepath.Join(root, "work"), " todo ")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "work", "todo")
	if made.Name != "todo" || made.Path != want || made.Repository || made.Packages {
		t.Errorf("the new folder is %+v, want %s without marks", made, want)
	}
	if info, err := os.Stat(want); err != nil || !info.IsDir() {
		t.Fatalf("the folder %s is not there: %v", want, err)
	}
	listing, err := desk.List(filepath.Join(root, "work"))
	if err != nil || len(listing.Folders) != 1 || listing.Folders[0].Name != "todo" {
		t.Errorf("the file view lists %+v, %v; want the new folder", listing, err)
	}

	var outside *OutsideError
	if _, err := desk.Make(filepath.Join(all, "secret"), "todo"); !errors.As(err, &outside) {
		t.Errorf("a folder outside the root gives %v, want it refused", err)
	}
	if _, err := os.Stat(filepath.Join(all, "secret", "todo")); err == nil {
		t.Error("a folder was made outside the root")
	}
	if _, err := New("", "", "").Make(root, "todo"); !errors.Is(err, ErrOff) {
		t.Errorf("without a root the error is %v, want that the file view is off", err)
	}
	var missing *NoFolderError
	if _, err := desk.Make(filepath.Join(root, "nothing"), "todo"); !errors.As(err, &missing) {
		t.Errorf("a folder that is not there gives %v, want it named as no folder", err)
	}
}

func TestAFolderWithANameThatIsNoNameIsNotMade(t *testing.T) {
	root := tree(t, "work/orders/", "work/notes.txt")
	desk := New(root, "", "")
	in := filepath.Join(root, "work")

	for _, name := range []string{"", "   ", ".", "..", ".hidden", "a/b", "../out", `a\b`, "a\x00b", "a\nb", strings.Repeat("n", 256)} {
		var bad *NameError
		if _, err := desk.Make(in, name); !errors.As(err, &bad) {
			t.Errorf("Make(%q) = %v, want the name refused", name, err)
		}
	}
	for _, name := range []string{"orders", "notes.txt"} {
		var not *NotMadeError
		if _, err := desk.Make(in, name); !errors.As(err, &not) || !not.Taken || !strings.Contains(err.Error(), "is there already") {
			t.Errorf("Make(%q) = %v, want that the name is taken", name, err)
		}
	}
	entries, err := os.ReadDir(in)
	if err != nil || len(entries) != 2 {
		t.Errorf("the folder holds %d entries after the refusals, want the two of before", len(entries))
	}
	if _, err := os.Stat(filepath.Join(root, "out")); err == nil {
		t.Error("a folder was made above the folder that was named")
	}
}
