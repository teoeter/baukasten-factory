package app

import (
	"errors"
	"strings"
	"time"
)

// ErrEmptyNote is returned when a note has no character that is not a space (BR-004).
var ErrEmptyNote = errors.New("a note needs content")

// Note is a note with the time it was written.
type Note struct {
	Content   string
	CreatedAt time.Time
}

// Notes keeps notes in memory.
type Notes struct {
	now   func() time.Time
	notes []Note
}

// NewNotes returns an empty store that reads the time from now.
func NewNotes(now func() time.Time) *Notes {
	return &Notes{now: now}
}

// Add keeps a note. It refuses content that has only spaces.
func (n *Notes) Add(content string) (Note, error) {
	if strings.TrimSpace(content) == "" {
		return Note{}, ErrEmptyNote
	}
	note := Note{Content: content, CreatedAt: n.now()}
	n.notes = append(n.notes, note)
	return note, nil
}

// List returns the notes, newest first.
func (n *Notes) List() []Note {
	out := make([]Note, len(n.notes))
	for i, note := range n.notes {
		out[len(n.notes)-1-i] = note
	}
	return out
}
