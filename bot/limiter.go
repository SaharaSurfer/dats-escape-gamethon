package main

import (
	"context"
	"sync"
	"time"
)

// limiter spaces requests at least gap apart.
type limiter struct {
	gap  time.Duration
	mu   sync.Mutex
	next time.Time
}

// wait blocks until the next request may go out and claims that slot.
//
//nolint:unused // Kickoff: client.do calls it.
func (l *limiter) wait(ctx context.Context) error {
	l.mu.Lock()
	at := l.next
	if now := time.Now(); now.After(at) {
		at = now
	}
	l.next = at.Add(l.gap)
	l.mu.Unlock()

	t := time.NewTimer(time.Until(at))
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// free is how long until the next request slot opens.
func (l *limiter) free() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return time.Until(l.next)
}
