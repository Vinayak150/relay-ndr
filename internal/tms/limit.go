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
	Base     http.RoundTripper
	mu       sync.Mutex
	next     time.Time
	cooldown time.Time
	queues   [2][]chan struct{}
	burst    int
}

func (g *Gate) reserve(now time.Time) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.reserveLocked(now)
}
func (g *Gate) reserveLocked(now time.Time) time.Duration {
	if now.Before(g.next) {
		return g.next.Sub(now)
	}
	g.next = now.Add(2010 * time.Millisecond)
	return 0
}
func (g *Gate) deferUntil(t time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if t.After(g.cooldown) {
		g.cooldown = t
	}
	if t.After(g.next) {
		g.next = t
	}
}

// CooldownUntil excludes ordinary dispatch spacing.
func (c *Client) CooldownUntil() time.Time {
	if c.HTTP != nil {
		if g, ok := c.HTTP.Transport.(*Gate); ok {
			g.mu.Lock()
			defer g.mu.Unlock()
			return g.cooldown
		}
	}
	return time.Time{}
}

type feedRead struct{}

// Caller holds mu. A waiting feed gets at least every fifth dispatch.
// FIFO within each class prevents a retry from overtaking its peers.
func (g *Gate) head() chan struct{} {
	if len(g.queues[1]) > 0 && (len(g.queues[0]) == 0 || g.burst >= 4) {
		return g.queues[1][0]
	}
	if len(g.queues[0]) > 0 {
		return g.queues[0][0]
	}
	return nil
}
func (g *Gate) wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	class := 0
	if ctx.Value(feedRead{}) == true {
		class = 1
	}
	wake := make(chan struct{}, 1)
	g.mu.Lock()
	g.queues[class] = append(g.queues[class], wake)
	defer func() {
		q := g.queues[class]
		for i, ch := range q {
			if ch == wake {
				copy(q[i:], q[i+1:])
				q[len(q)-1] = nil
				g.queues[class] = q[:len(q)-1]
				break
			}
		}
		if len(g.queues[1]) == 0 {
			g.burst = 0
		}
		if h := g.head(); h != nil {
			select {
			case h <- struct{}{}:
			default:
			}
		}
		g.mu.Unlock()
	}()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		var tick <-chan time.Time
		var timer *time.Timer
		if g.head() == wake {
			now := time.Now()
			if g.reserveLocked(now) == 0 {
				if class == 1 {
					g.burst = 0
				} else if len(g.queues[1]) != 0 {
					g.burst++
				}
				return nil
			}
			timer = time.NewTimer(g.next.Sub(now))
			tick = timer.C
		}
		g.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-wake:
		case <-tick:
		}
		if timer != nil {
			timer.Stop()
		}
		g.mu.Lock()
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
