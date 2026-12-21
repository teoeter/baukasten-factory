package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAPersonKeepsWhatTheyReadAndPutAside(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "data")}
	none, err := s.Person("Ana")
	if err != nil || none.Read == nil || none.Aside == nil || len(none.Read) != 0 {
		t.Fatalf("a person without a file: %+v, %v", none, err)
	}

	until := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	none.Read["a1"], none.Aside["a1"] = 2, until
	if err := s.SavePerson("Ana", none); err != nil {
		t.Fatal(err)
	}
	// Upper and lower case do not count, and another person has nothing.
	got, _ := s.Person("ana")
	if got.Read["a1"] != 2 || !got.Aside["a1"].Equal(until) {
		t.Errorf("ana has %+v", got)
	}
	if ben, _ := s.Person("ben"); len(ben.Read) != 0 {
		t.Errorf("ben has %+v", ben)
	}
	// A name with a slash stays inside the folder.
	if err := s.SavePerson("../../evil", Person{}); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Join(s.Dir, "people"))
	if len(entries) != 2 {
		t.Errorf("the folder of the people holds %d files, want 2", len(entries))
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "..", "evil.json")); err == nil {
		t.Error("a file was written outside the data folder")
	}
}

func TestWhatWasSentIsKeptAndAFileThatCannotBeReadIsNothing(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	if err := s.SaveSent(map[string]Sent{"a1#1": {At: at, OK: true}, "b2#1": {At: at, Error: "no answer"}}); err != nil {
		t.Fatal(err)
	}
	sent, err := s.Sent()
	if err != nil || len(sent) != 2 || !sent["a1#1"].OK || sent["b2#1"].Error != "no answer" {
		t.Errorf("sent %+v, %v", sent, err)
	}

	if err := os.WriteFile(filepath.Join(s.Dir, "sent.json"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if sent, err := s.Sent(); err != nil || len(sent) != 0 {
		t.Errorf("a broken file gave %+v, %v: want nothing and no error", sent, err)
	}
}
