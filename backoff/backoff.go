package backoff

import (
	"context"
	"math/rand"
	"time"
)

type Backoff struct {
	delay        time.Duration
	baseDelay    time.Duration
	maxDelay     time.Duration
	stableWindow time.Duration
	runningSince time.Time
}

func New(baseDelay, maxDelay, stableWindow time.Duration) *Backoff {
	return &Backoff{
		delay:        baseDelay,
		baseDelay:    baseDelay,
		maxDelay:     maxDelay,
		stableWindow: stableWindow,
	}
}

func (b *Backoff) RecordStart() {
	b.runningSince = time.Now()
}

func (b *Backoff) Wait(ctx context.Context) error {
	if time.Since(b.runningSince) > b.stableWindow {
		b.Reset()
	}

	jitter := time.Duration(rand.Int63n(int64(b.delay / 5)))

	select {
	case <-time.After(b.delay + jitter):
		b.escalate()
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *Backoff) Reset() {
	b.delay = b.baseDelay
}

func (b *Backoff) escalate() {
	b.delay *= 2
	if b.delay > b.maxDelay {
		b.delay = b.maxDelay
	}
}
