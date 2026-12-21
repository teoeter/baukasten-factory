package live

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestWatchSendsTheFirstValueAndThenEachChange(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	value := "a"
	set := func(v string) { mu.Lock(); value = v; mu.Unlock() }
	load := func() ([]byte, error) { mu.Lock(); defer mu.Unlock(); return []byte(value), nil }
	sent := make(chan string, 8)

	done := make(chan error, 1)
	go func() {
		done <- Watch(ctx, time.Millisecond, load, func(b []byte) error { sent <- string(b); return nil })
	}()

	if got := <-sent; got != "a" {
		t.Fatalf("first value %q", got)
	}
	// The value stays the same for many rounds: nothing is sent.
	select {
	case got := <-sent:
		t.Fatalf("sent %q though nothing changed", got)
	case <-time.After(30 * time.Millisecond):
	}
	set("b")
	if got := <-sent; got != "b" {
		t.Fatalf("after the change: %q", got)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("a watch that its context ends returns %v", err)
	}
}

func TestWatchSkipsARoundThatCannotLoad(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	round := 0
	load := func() ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		round++
		if round == 2 {
			return nil, errors.New("the record is being written")
		}
		if round < 2 {
			return []byte("a"), nil
		}
		return []byte("b"), nil
	}
	sent := make(chan string, 8)
	go Watch(ctx, time.Millisecond, load, func(b []byte) error { sent <- string(b); return nil })

	if a, b := <-sent, <-sent; a != "a" || b != "b" {
		t.Fatalf("sent %q then %q", a, b)
	}
}

func TestWatchEndsWhenTheReaderIsGone(t *testing.T) {
	gone := errors.New("the browser closed the connection")
	err := Watch(context.Background(), time.Millisecond,
		func() ([]byte, error) { return []byte("a"), nil },
		func([]byte) error { return gone })

	if !errors.Is(err, gone) {
		t.Fatalf("got %v, want the error of the send", err)
	}
}

func TestFollowSendsEachSourceUnderItsEventWhenItChanged(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	run, lines := "one", 0
	var got []string
	send := func(event string, data []byte) error {
		got = append(got, event+" "+string(data))
		switch len(got) {
		case 2:
			lines = 1 // only the console changes
		case 3:
			run = "two"
		case 4:
			cancel()
		}
		return nil
	}

	err := Follow(ctx, time.Millisecond, send,
		Source{Event: "run", Load: func() ([]byte, error) { return []byte(run), nil }},
		Source{Event: "console", Load: func() ([]byte, error) { return []byte{byte('0' + lines)}, nil }},
	)

	want := []string{"run one", "console 0", "console 1", "run two"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %v, %v\nwant %v", got, err, want)
	}
}
