// Package live keeps a browser in step with a run. It follows what the
// engine writes, whatever program runs the run: it loads each value again
// and again and sends it when it changed (ADR-0035).
package live

import (
	"bytes"
	"context"
	"time"
)

// Source is one value that a browser follows. Event names it in the stream.
// Load reads it now.
type Source struct {
	Event string
	Load  func() ([]byte, error)
}

// Follow loads every source at once and then once every interval, in their
// order. It hands each value that differs from the one before to send, with
// the event of its source. A load that fails is skipped for that round.
// Follow returns nil when ctx ends, and the error of send when send fails:
// the reader is gone then.
func Follow(ctx context.Context, every time.Duration, send func(event string, data []byte) error, sources ...Source) error {
	last := make([][]byte, len(sources))
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		for i, source := range sources {
			if now, err := source.Load(); err == nil && !bytes.Equal(now, last[i]) {
				if err := send(source.Event, now); err != nil {
					return err
				}
				last[i] = now
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

// Watch follows one value.
func Watch(ctx context.Context, every time.Duration, load func() ([]byte, error), send func([]byte) error) error {
	return Follow(ctx, every, func(_ string, data []byte) error { return send(data) }, Source{Load: load})
}
