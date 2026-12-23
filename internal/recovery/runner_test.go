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
	"time"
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
	var token string
	if e = db.QueryRow(ctx, "select gen_random_uuid()::text").Scan(&token); e != nil {
		t.Fatal(e)
	}
	tenant := TenantID(token)
	var mu sync.Mutex
	effects := map[string]bool{}
	calls := 0
	reads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodGet {
			reads++
			w.Write([]byte(`{"awb":"DLV001","timeline":[]}`))
			return
		}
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
	if _, e = runner.Deliver(ctx, "other", id, token); e == nil {
		t.Fatal("cross tenant access")
	}
	if _, e = runner.Deliver(ctx, tenant, id, "wrong"); e == nil {
		t.Fatal("mismatched token accepted")
	}
	state, e := runner.Deliver(ctx, tenant, id, token)
	if state != "uncertain" || !errors.Is(e, tms.ErrUncertain) {
		t.Fatal(state, e)
	}
	if _, e = runner.Deliver(ctx, tenant, id, token); !errors.Is(e, ErrBusy) {
		t.Fatal("backoff missing", e)
	}
	if _, e = db.Exec(ctx, "update relay_operations set due=now() where id=$1", id); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			restarted := Runner{db, &tms.Client{BaseURL: server.URL}}
			s, err := restarted.Deliver(ctx, tenant, id, token)
			if !errors.Is(err, ErrBusy) && (err != nil || s != "accepted") {
				t.Error(s, err)
			}
		})
	}
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if reads != 1 || len(effects) != 1 || calls != 2 || !effects[id] {
		t.Fatal("effects", len(effects), "calls", calls)
	}
	var history string
	if err := db.QueryRow(ctx, "select string_agg(state,',' order by seq) from relay_events where operation=$1", id).Scan(&history); err != nil || history != "pending,sending,uncertain,sending,accepted" {
		t.Fatal(history, err)
	}
	t.Log("12 concurrent retry callers, 2 HTTP requests, 1 effect,", history)
}

func TestExpiredFinalLease(t *testing.T) {
	url := os.Getenv("RELAY_DB")
	if url == "" {
		t.Skip("requires local DB")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(ctx, Schema); err != nil {
		t.Fatal(err)
	}
	token := t.Name() + time.Now().String()
	var tenant, id string
	err = db.QueryRow(ctx, `insert into relay_operations(tenant,ndr,awb,revision,action,payload,state,attempts,due)
 values($1,'ndr','DLV002',1,'rto','{}','sending',4,now()-interval '1 minute') returning tenant,id::text`, TenantID(token)).Scan(&tenant, &id)
	if err != nil {
		t.Fatal(err)
	}
	r := Runner{DB: db}
	state, err := r.Deliver(ctx, tenant, id, token)
	if state != "review" || err != nil {
		t.Fatal(state, err)
	}
	if _, err = r.Enqueue(ctx, Decision{tenant, "ndr", "DLV002", "reattempt", 2, []byte("{}")}); err == nil {
		t.Fatal("conflicting action was accepted")
	}
}
