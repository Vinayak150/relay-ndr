package recovery

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"relay/internal/tms"
	"sync"
	"testing"
)

func TestLostAcknowledgement(t *testing.T) {
	url := os.Getenv("RELAY_DB")
	if url == "" {
		t.Skip("run scripts/local go test -count=1 ./...")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(ctx, Schema); e != nil {
		t.Fatal(e)
	}
	var tenant string
	if e = db.QueryRow(ctx, "select gen_random_uuid()::text").Scan(&tenant); e != nil {
		t.Fatal(e)
	}
	var mu sync.Mutex
	effects := map[string]bool{}
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		k := r.Header.Get("Idempotency-Key")
		if k == "" {
			t.Error("missing idempotency key")
		}
		if !effects[k] {
			effects[k] = true
			panic(http.ErrAbortHandler)
		}
		w.WriteHeader(200)
	}))
	defer server.Close()
	runner := Runner{db, &tms.Client{BaseURL: server.URL}}
	d := Decision{tenant, "ndr", "DLV001", "reattempt", 1, []byte(`{"date":"2026-12-24","slot":"morning"}`)}
	id, e := runner.Enqueue(ctx, d)
	if e != nil {
		t.Fatal(e)
	}
	if k, e := runner.Enqueue(ctx, d); e != nil || k != id {
		t.Fatal("duplicate confirmation", k, e)
	}
	changed := d
	changed.Payload = []byte(`{"slot":"evening"}`)
	if _, e = runner.Enqueue(ctx, changed); !errors.Is(e, ErrConflict) {
		t.Fatal("changed decision", e)
	}
	if _, e = runner.Deliver(ctx, "other", id, "token"); e == nil {
		t.Fatal("cross tenant access")
	}
	state, e := runner.Deliver(ctx, tenant, id, "token")
	if state != "uncertain" || !errors.Is(e, tms.ErrUncertain) {
		t.Fatal(state, e)
	}
	if _, e = runner.Deliver(ctx, tenant, id, "token"); !errors.Is(e, ErrBusy) {
		t.Fatal("backoff missing", e)
	}
	if _, e = db.Exec(ctx, "update relay_operations set due=now() where id=$1", id); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			restarted := Runner{db, &tms.Client{BaseURL: server.URL}}
			s, err := restarted.Deliver(ctx, tenant, id, "token")
			if !errors.Is(err, ErrBusy) && (err != nil || s != "accepted") {
				t.Error(s, err)
			}
		})
	}
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if len(effects) != 1 || calls != 2 || !effects[id] {
		t.Fatal("effects", len(effects), "calls", calls)
	}
	var history string
	if err := db.QueryRow(ctx, "select string_agg(state,',' order by seq) from relay_events where operation=$1", id).Scan(&history); err != nil || history != "pending,sending,uncertain,sending,accepted" {
		t.Fatal(history, err)
	}
	t.Log("12 concurrent retry callers, 2 HTTP requests, 1 effect,", history)
}
