package acceptance_test

import (
	"errors"
	"testing"
	"time"

	"app"
)

// uc003Clock returns a clock that the test can move on.
func uc003Clock(start time.Time) (func() time.Time, func(d time.Duration)) {
	current := start
	return func() time.Time { return current }, func(d time.Duration) { current = current.Add(d) }
}

// Main flow: the professional writes a note, it is kept with the time it was written and shown newest first.
func TestUC003_Main(t *testing.T) {
	start := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	now, advance := uc003Clock(start)
	notes := app.NewNotes(now)

	first, err := notes.Add("buy milk")
	if err != nil {
		t.Fatalf("Add returned an error: %v", err)
	}
	if first.Content != "buy milk" {
		t.Errorf("content = %q, want %q", first.Content, "buy milk")
	}
	if !first.CreatedAt.Equal(start) {
		t.Errorf("CreatedAt = %v, want %v", first.CreatedAt, start)
	}

	advance(time.Hour)
	if _, err := notes.Add("call the client"); err != nil {
		t.Fatalf("second Add returned an error: %v", err)
	}

	list := notes.List()
	if len(list) != 2 {
		t.Fatalf("list has %d notes, want 2", len(list))
	}
	if list[0].Content != "call the client" || list[1].Content != "buy milk" {
		t.Errorf("list order = %q, %q; want newest first", list[0].Content, list[1].Content)
	}

	// Postcondition: the notes are still there on a later day.
	advance(24 * time.Hour)
	if got := len(notes.List()); got != 2 {
		t.Errorf("list on the next day has %d notes, want 2", got)
	}
}

// Alternative flow 3a: the note has no content, so it is refused and nothing is kept.
func TestUC003_Alt3a(t *testing.T) {
	now, _ := uc003Clock(time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC))
	notes := app.NewNotes(now)

	for _, content := range []string{"", " ", "     "} {
		if _, err := notes.Add(content); !errors.Is(err, app.ErrEmptyNote) {
			t.Errorf("Add(%q) error = %v, want ErrEmptyNote", content, err)
		}
	}
	if got := len(notes.List()); got != 0 {
		t.Errorf("list has %d notes after refused notes, want 0", got)
	}

	// BR-004 at its limit: one character that is not a space is enough.
	if _, err := notes.Add("  a "); err != nil {
		t.Fatalf("Add with one non-space character returned an error: %v", err)
	}
	if got := len(notes.List()); got != 1 {
		t.Errorf("list has %d notes, want 1", got)
	}
}
