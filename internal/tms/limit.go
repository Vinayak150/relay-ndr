package tms

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Gate is shared by all reads and writes for a single TMS key in one process.
// Each new dispatch is spaced 2.01 seconds after the previous dispatch.
type Gate struct {
	Base http.RoundTripper
	mu   sync.Mutex
	next time.Time
}

func (g *Gate) reserve(now time.Time) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	if now.Before(g.next) {
		return g.next.Sub(now)
	}
	g.next = now.Add(2010 * time.Millisecond)
	return 0
}
func (g *Gate) deferUntil(t time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if t.After(g.next) {
		g.next = t
	}
}
func (g *Gate) wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		d := g.reserve(time.Now())
		if d == 0 {
			return nil
		}
		timer := time.NewTimer(d)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
func (g *Gate) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := g.wait(req.Context()); err != nil {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, err
	}
	base := g.Base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if err == nil && resp.StatusCode == 429 {
		now := time.Now()
		g.deferUntil(now.Add(retryAfter(resp.Header.Get("Retry-After"), now)))
	}
	return resp, err
}
