package app

import (
	"errors"
	"testing"
	"time"
)

// UC-003: the notes application keeps a note with its time and lists notes newest first.
func TestNotesAddAndList(t *testing.T) {
	cur := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	notes := NewNotes(func() time.Time { return cur })
	first, err := notes.Add("buy milk")
	if err != nil {
		t.Fatal(err)
	}
	if first.Content != "buy milk" || !first.CreatedAt.Equal(cur) {
		t.Errorf("unexpected note %+v", first)
	}
	cur = cur.Add(time.Hour)
	if _, err := notes.Add("call the client"); err != nil {
		t.Fatal(err)
	}
	list := notes.List()
	if len(list) != 2 || list[0].Content != "call the client" || list[1].Content != "buy milk" {
		t.Errorf("list = %+v, want newest first", list)
	}
}

// UC-003: BR-004, a note without content is refused and nothing is kept.
func TestNotesRefuseEmpty(t *testing.T) {
	notes := NewNotes(time.Now)
	for _, c := range []string{"", " ", "   "} {
		if _, err := notes.Add(c); !errors.Is(err, ErrEmptyNote) {
			t.Errorf("Add(%q) = %v, want ErrEmptyNote", c, err)
		}
	}
	if len(notes.List()) != 0 {
		t.Error("a refused note was kept")
	}
	if _, err := notes.Add(" a "); err != nil {
		t.Errorf("one character should be enough: %v", err)
	}
}
