package recovery

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDurableSilence(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	now := time.Now().Add(time.Hour)
	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			ok, e := r.SilenceOne(ctx, c.Tenant, now)
			if e != nil {
				t.Error(e)
			}
			if ok {
				wins.Add(1)
			}
		})
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatal(wins.Load())
	}
	v, s, e := r.load(ctx, c)
	if e != nil || !s.Reminded || s.Taken || v != 1 {
		t.Fatal(v, e)
	}
	if ok, e := r.SilenceOne(ctx, c.Tenant, now.Add(30*time.Minute)); e != nil || ok {
		t.Fatal(ok, e)
	}
	restarted := Runner{DB: r.DB}
	if ok, e := restarted.SilenceOne(ctx, c.Tenant, now.Add(time.Hour)); e != nil || !ok {
		t.Fatal(ok, e)
	}
	v, s, e = r.load(ctx, c)
	if e != nil || !s.Taken || v != 2 {
		t.Fatal(v, e)
	}
	if ok, e := restarted.SilenceOne(ctx, c.Tenant, now.Add(3*time.Hour)); e != nil || ok {
		t.Fatal(ok, e)
	}
}
func TestSilenceStopAndResponse(t *testing.T) {
	for _, msg := range []string{"STOP", "tomorrow morning"} {
		r, c, _ := setupCase(t)
		if _, e := r.Apply(t.Context(), c, "a", 0, msg, time.Now(), nil); e != nil {
			t.Fatal(e)
		}
		if ok, e := r.SilenceOne(t.Context(), c.Tenant, time.Now().Add(2*time.Hour)); e != nil || ok {
			t.Fatal(ok, e)
		}
	}
}

func TestReminderDoesNotDiscardFirstReply(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	now := time.Now().Add(time.Hour)
	if ok, e := r.SilenceOne(ctx, c.Tenant, now); e != nil || !ok {
		t.Fatal(e)
	}
	turn, e := r.Apply(ctx, c, "first", 0, "pay online", now, nil)
	if e != nil || turn.Reply.Kind != "confirm" {
		t.Fatal(e)
	}
	if _, e = r.Apply(ctx, c, "late", 0, "yes", now, nil); e != ErrStale {
		t.Fatal("old yes accepted", e)
	}
}
