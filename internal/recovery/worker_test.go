package recovery

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/tms"
)

type writerFunc func(string, string) error

func (f writerFunc) Write(_ context.Context, token, awb, action, key string, payload []byte) error {
	return f(token, key)
}

func TestWorkerRestart(t *testing.T) {
	if os.Getenv("RELAY_DB") == "" {
		t.Skip("requires local DB")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(ctx, Schema); err != nil {
		t.Fatal(err)
	}
	var token string
	if err = db.QueryRow(ctx, "select gen_random_uuid()::text").Scan(&token); err != nil {
		t.Fatal(err)
	}
	r := Runner{DB: db}
	d := Decision{TenantID(token), "ndr", "DLV003", "reattempt", 1, []byte(`{"slot":"morning"}`)}
	id, err := r.Enqueue(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if s, e := r.DrainOne(ctx, token+"other"); s != "" || e != nil {
		t.Fatal("tenant leak", s, e)
	}
	calls := 0
	r.TMS = writerFunc(func(cred, key string) error {
		calls++
		if cred != token || key != id {
			t.Fatal("wrong credential or changed operation key")
		}
		if calls == 1 {
			return &tms.RateLimitError{RetryAfter: 90 * time.Second}
		}
		return nil
	})
	if s, e := r.DrainOne(ctx, token); s != "uncertain" || e != nil {
		t.Fatal(s, e)
	}
	var delayed bool
	if err = db.QueryRow(ctx, "SELECT due>now()+interval '85 seconds' FROM relay_operations WHERE id=$1", id).Scan(&delayed); err != nil || !delayed {
		t.Fatal("retry-after ignored", err)
	}
	if s, e := r.DrainOne(ctx, token); s != "" || e != nil || calls != 1 {
		t.Fatal("early retry")
	}
	// Emulate a worker crashing after acquiring its next lease.
	if _, err = db.Exec(ctx, "UPDATE relay_operations SET state='sending',attempts=2,due=now()-interval '1 second' WHERE id=$1", id); err != nil {
		t.Fatal(err)
	}
	restarted := Runner{DB: db, TMS: r.TMS}
	run, stop := context.WithCancel(ctx)
	defer stop()
	var observed string
	err = restarted.Run(run, token, func(state string) { observed = state; stop() })
	if !errors.Is(err, context.Canceled) || observed != "accepted" || calls != 2 {
		t.Fatal(err, observed, calls)
	}
	if s, e := restarted.DrainOne(ctx, token); s != "" || e != nil || calls != 2 {
		t.Fatal("replayed terminal write")
	}
}
