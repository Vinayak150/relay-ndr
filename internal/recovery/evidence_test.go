package recovery

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"relay/internal/tms"
	"sync/atomic"
	"testing"
)

func TestReceipts(t *testing.T) {
	url := os.Getenv("RELAY_DB")
	if url == "" {
		t.Skip("requires local database")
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
	for _, tc := range []struct{ name, slot, want string }{
		{"matching", "morning", "accepted"}, {"contradiction", "evening", "review"}, {"access_denied", "", "review"}, {"outage", "down", "uncertain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var token string
			if err := db.QueryRow(ctx, "select gen_random_uuid()::text").Scan(&token); err != nil {
				t.Fatal(err)
			}
			var calls, reads atomic.Int32
			var saved atomic.Value
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "POST" {
					calls.Add(1)
					saved.Store(r.Header.Get("Idempotency-Key"))
					panic(http.ErrAbortHandler)
				}
				reads.Add(1)
				if tc.slot == "down" {
					w.WriteHeader(503)
					return
				}
				if tc.slot == "" {
					w.WriteHeader(403)
					return
				}
				fmt.Fprintf(w, `{"awb":"X","timeline":[{"ndr_id":"N","action":"reattempt","idempotency_key":%q,"status":"applied","payload":{"slot":%q,"date":"2026-12-24"}}]}`, saved.Load(), tc.slot)
			}))
			defer server.Close()
			r := Runner{db, &tms.Client{BaseURL: server.URL}}
			d := Decision{TenantID(token), "N", "X", "reattempt", 1, []byte(`{"date":"2026-12-24","slot":"morning"}`)}
			id, err := r.Enqueue(ctx, d)
			if err != nil {
				t.Fatal(err)
			}
			if s, e := r.Deliver(ctx, d.Tenant, id, token); s != "uncertain" || !errors.Is(e, tms.ErrUncertain) {
				t.Fatal(s, e)
			}
			if _, err = db.Exec(ctx, "update relay_operations set due=now() where id=$1", id); err != nil {
				t.Fatal(err)
			}
			state, err := r.DrainOne(ctx, token)
			if err != nil || state != tc.want || calls.Load() != 1 || reads.Load() != map[bool]int32{true: 4, false: 1}[tc.slot == "down"] {
				t.Fatal(state, err, calls.Load(), reads.Load())
			}
			var stored string
			if err = db.QueryRow(ctx, "select state from relay_operations where id=$1", id).Scan(&stored); err != nil || stored != tc.want {
				t.Fatal(stored, err)
			}
		})
	}
}
