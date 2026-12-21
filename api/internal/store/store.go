// Package store reads and writes the data folder of the web API: what each
// person read and put aside, and what was posted to the chat channel. The
// folder is outside the workspace, and losing it loses no run and no
// decision (ADR-0037).
package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Store is one data folder.
type Store struct {
	Dir string

	mu sync.Mutex
}

// Person is what one person did with their notifications.
type Person struct {
	// Read is, by the id of a notification, the round of telling that the
	// person read. A notification that is told again is new again.
	Read map[string]int `json:"read"`
	// Aside is, by the id of a notification, until when the person put it
	// aside.
	Aside map[string]time.Time `json:"aside"`
}

// Sent is what became of one message to the chat channel.
type Sent struct {
	At time.Time `json:"at"`
	// OK says the channel took the message. Held says it was not posted:
	// it came up in the quiet hours, or before the web API started.
	OK   bool `json:"ok"`
	Held bool `json:"held,omitempty"`
	// Error is what the channel said when it did not take the message.
	Error string `json:"error,omitempty"`
}

// file gives the file of a person. The name is made safe for a file system,
// and upper and lower case do not count.
func (s *Store) file(person string) string {
	return filepath.Join(s.Dir, "people", url.PathEscape(strings.ToLower(strings.TrimSpace(person)))+".json")
}

// Person reads what a person did. A person without a file did nothing yet.
func (s *Store) Person(name string) (Person, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := Person{}
	if err := read(s.file(name), &p); err != nil {
		return Person{}, err
	}
	if p.Read == nil {
		p.Read = map[string]int{}
	}
	if p.Aside == nil {
		p.Aside = map[string]time.Time{}
	}
	return p, nil
}

// SavePerson writes what a person did.
func (s *Store) SavePerson(name string, p Person) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return write(s.file(name), p)
}

// Sent reads what was posted to the chat channel, by the id of the
// notification and the round, as Key gives them.
func (s *Store) Sent() (map[string]Sent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sent := map[string]Sent{}
	if err := read(filepath.Join(s.Dir, "sent.json"), &sent); err != nil {
		return nil, err
	}
	return sent, nil
}

// SaveSent writes what was posted to the chat channel.
func (s *Store) SaveSent(sent map[string]Sent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return write(filepath.Join(s.Dir, "sent.json"), sent)
}

// read reads a file of the folder into out. A file that is not there, or
// that cannot be read as JSON, leaves out as it is: the state is small and
// can be lost.
func read(file string, out any) error {
	raw, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_ = json.Unmarshal(raw, out)
	return nil
}

// write writes a file of the folder whole: to a file beside it first, which
// then takes its place.
func write(file string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	next := file + ".new"
	if err := os.WriteFile(next, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(next, file)
}
