package recovery

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeVoice struct{ calls atomic.Int32 }

func (f *fakeVoice) PlaceTest(context.Context, string) (string, error) {
	f.calls.Add(1)
	return "", errors.New("lost response")
}
func TestVoiceAtMostOnce(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	f := &fakeVoice{}
	if r.CallTest(ctx, c, f) == nil || f.calls.Load() != 0 {
		t.Fatal("not yet eligible")
	}
	now := time.Now().Add(time.Hour)
	for _, at := range []time.Time{now, now.Add(time.Hour)} {
		if ok, e := r.SilenceOne(ctx, c.Tenant, at); e != nil || !ok {
			t.Fatal(e)
		}
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() { _ = r.CallTest(ctx, c, f) })
	}
	wg.Wait()
	if f.calls.Load() != 1 {
		t.Fatal(f.calls.Load())
	}
	if r.CallTest(ctx, c, f) == nil || f.calls.Load() != 1 {
		t.Fatal("retry")
	}
}
