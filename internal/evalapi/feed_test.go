package evalapi

import (
	"context"
	"errors"
	"net/http/httptest"
	"relay/internal/recovery"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestWake(t *testing.T) {
	key := strings.Repeat("a", 32)
	ch := make(chan struct{}, 1)
	h := wake(key, ch)
	for _, x := range []struct {
		key    string
		status int
	}{{"", 404}, {"invalid", 404}, {key, 202}, {key, 202}} {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("POST", "/api/eval/events?key="+x.key, strings.NewReader("untrusted")))
		if w.Code != x.status {
			t.Fatal(w.Code)
		}
	}
	if len(ch) != 1 {
		t.Fatal("burst")
	}
}

func TestFeedOutageAndRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var times []time.Duration
		start := time.Now()
		go runFeed(ctx, nil, func(ctx context.Context) error {
			times = append(times, time.Since(start))
			if len(times) <= 2 {
				return errors.New("outage")
			}
			return nil
		})
		time.Sleep(391 * time.Second)
		cancel()
		synctest.Wait()
		want := []time.Duration{0, 30 * time.Second, 90 * time.Second, 390 * time.Second}
		if len(times) != len(want) {
			t.Fatal(times)
		}
		for i, v := range want {
			if times[i] != v {
				t.Fatal(times)
			}
		}
	})
}
func TestStopIdleTenantWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := newServer(nil, "")
	s.lifetime = ctx
	done := make(chan struct{})
	s.recoverTenant = func(_ recovery.Runner, ctx context.Context, _ string) error {
		<-ctx.Done()
		close(done)
		return ctx.Err()
	}
	key := s.acquire("tenant")
	_, status := s.reserve(recovery.Case{Tenant: "tenant"}, key, "synthetic")
	if status != 0 {
		t.Fatal(status)
	}
	defer s.timer.Stop()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("tenant worker leaked")
	}
}

func TestShutdownBeforeStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	Configured(ctx, nil, true, "synthetic", "")
}
