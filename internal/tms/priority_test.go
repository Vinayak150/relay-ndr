package tms

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

type limited161 struct{}

func (limited161) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": []string{"9"}}}, nil
}
func TestPriorityWithCooldownAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := Gate{Base: limited161{}}
		start := time.Now()
		req, _ := http.NewRequestWithContext(t.Context(), "GET", "https://carrier.invalid", nil)
		if _, err := g.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
		bg := context.WithValue(t.Context(), feedRead{}, true)
		order := make(chan int, 7)
		enqueue := func(ctx context.Context, id int) {
			go func() {
				if err := g.wait(ctx); err == nil {
					order <- id
				} else if !errors.Is(err, context.Canceled) {
					t.Error(err)
				}
			}()
			synctest.Wait()
		}
		enqueue(bg, 9)
		cancelCtx, cancel := context.WithCancel(t.Context())
		enqueue(cancelCtx, 8)
		for i := range 6 {
			enqueue(t.Context(), i)
		}
		cancel()
		synctest.Wait()
		for i, want := range []int{0, 1, 2, 3, 9, 4, 5} {
			if got := <-order; got != want {
				t.Fatalf("got %d want %d", got, want)
			}
			if time.Since(start) != 9*time.Second+time.Duration(i)*2010*time.Millisecond {
				t.Fatal("cooldown or spacing changed", time.Since(start))
			}
		}
		synctest.Wait()
		if g.head() != nil {
			t.Error("waiter leaked")
		}
	})
}
