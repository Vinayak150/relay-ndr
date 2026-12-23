package tms

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentReservations(t *testing.T) {
	var g Gate
	var wg sync.WaitGroup
	var permitted atomic.Int32
	now := time.Now()
	for range 100 {
		wg.Go(func() {
			if g.reserve(now) == 0 {
				permitted.Add(1)
			}
		})
	}
	wg.Wait()
	if permitted.Load() != 1 {
		t.Fatal(permitted.Load())
	}
	for i := 1; i < 60000; i++ {
		if g.reserve(now.Add(time.Duration(i)*time.Millisecond)) == 0 {
			permitted.Add(1)
		}
	}
	if permitted.Load() != 30 {
		t.Fatal(permitted.Load())
	}
	g.deferUntil(now.Add(2 * time.Minute))
	if g.reserve(now.Add(time.Minute)) != time.Minute {
		t.Fatal("ignored rate limit")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.wait(ctx) != context.Canceled {
		t.Fatal("cancellation")
	}
}
