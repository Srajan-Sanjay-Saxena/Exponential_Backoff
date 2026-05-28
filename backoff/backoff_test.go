package backoff

import (
	"context"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	b := New(1*time.Second, 60*time.Second, 5*time.Minute)

	if b.delay != 1*time.Second {
		t.Errorf("expected delay 1s, got %v", b.delay)
	}
	if b.maxDelay != 60*time.Second {
		t.Errorf("expected maxDelay 60s, got %v", b.maxDelay)
	}
	if b.stableWindow != 5*time.Minute {
		t.Errorf("expected stableWindow 5m, got %v", b.stableWindow)
	}
}

func TestEscalation(t *testing.T) {
	ctx := context.Background()
	b := New(100*time.Millisecond, 1*time.Second, 5*time.Minute)
	b.RecordStart()

	b.Wait(ctx)
	if b.delay != 200*time.Millisecond {
		t.Errorf("expected 200ms after first wait, got %v", b.delay)
	}

	b.Wait(ctx)
	if b.delay != 400*time.Millisecond {
		t.Errorf("expected 400ms after second wait, got %v", b.delay)
	}
}

func TestMaxCap(t *testing.T) {
	ctx := context.Background()
	b := New(500*time.Millisecond, 1*time.Second, 5*time.Minute)
	b.RecordStart()

	b.Wait(ctx)
	b.Wait(ctx)

	if b.delay != 1*time.Second {
		t.Errorf("expected delay capped at 1s, got %v", b.delay)
	}
}

func TestResetAfterStableWindow(t *testing.T) {
	ctx := context.Background()
	b := New(100*time.Millisecond, 1*time.Second, 50*time.Millisecond)

	b.runningSince = time.Now().Add(-100 * time.Millisecond)
	b.delay = 800 * time.Millisecond

	b.Wait(ctx)

	if b.delay != 200*time.Millisecond {
		t.Errorf("expected 200ms after reset+escalate, got %v", b.delay)
	}
}

func TestManualReset(t *testing.T) {
	b := New(100*time.Millisecond, 1*time.Second, 5*time.Minute)
	b.delay = 800 * time.Millisecond

	b.Reset()

	if b.delay != 100*time.Millisecond {
		t.Errorf("expected delay reset to 100ms, got %v", b.delay)
	}
}

func TestContextCancellation(t *testing.T) {
	b := New(10*time.Second, 60*time.Second, 5*time.Minute)
	b.RecordStart()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	err := b.Wait(ctx)
	if err == nil {
		t.Error("expected error on cancelled context, got nil")
	}
}
