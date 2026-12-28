package main

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeDrive struct {
	mu   sync.Mutex
	what []string
}

func (f *fakeDrive) did(s string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.what = append(f.what, s)
	return nil
}
func (f *fakeDrive) Rest() error { return f.did("close") }
func (f *fakeDrive) Wake() error { return f.did("open") }
func (f *fakeDrive) is(t *testing.T, want ...string) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if !slices.Equal(f.what, want) {
		t.Errorf("%v, not %v", f.what, want)
	}
}

func TestCalm(t *testing.T) {
	const after = 200 * time.Millisecond
	var on atomic.Bool
	f := &fakeDrive{}
	ctx, cancel := context.WithCancel(context.Background())
	done := calm(ctx, f, on.Load, 5*time.Millisecond, after)
	time.Sleep(after / 2)
	f.is(t)
	time.Sleep(after)
	f.is(t, "open") // what a fall left closed
	on.Store(true)
	time.Sleep(after / 2)
	on.Store(false) // the program is started again at once
	time.Sleep(after / 2)
	on.Store(true)
	time.Sleep(2 * after)
	f.is(t, "open", "close", "close")
	on.Store(false)
	time.Sleep(2 * after)
	f.is(t, "open", "close", "close", "open")
	on.Store(true)
	time.Sleep(after / 2)
	cancel() // closed while on air
	<-done
	f.is(t, "open", "close", "close", "open", "close", "open")
}
