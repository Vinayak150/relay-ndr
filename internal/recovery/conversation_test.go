package recovery

import (
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
	"time"
)

func setupCase(t *testing.T) (Runner, Case, string) {
	t.Helper()
	if os.Getenv("RELAY_DB") == "" {
		t.Skip("local PostgreSQL required")
	}
	ctx := t.Context()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	if _, e = db.Exec(ctx, Schema); e != nil {
		t.Fatal(e)
	}
	var key string
	if e = db.QueryRow(ctx, "SELECT gen_random_uuid()::text").Scan(&key); e != nil {
		t.Fatal(e)
	}
	c := Case{TenantID(key), "n1", "DLV15"}
	r := Runner{DB: db}
	if _, e = r.Open(ctx, c, Opening{Language: "en"}); e != nil {
		t.Fatal(e)
	}
	return r, c, key
}

func TestConcurrentConfirmationAndRestart(t *testing.T) {
	r, c, key := setupCase(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 23, 5, 0, 0, 0, time.UTC)
	a, e := r.Apply(ctx, c, "a", 0, "tomorrow morning", now, nil)
	if e != nil || a.Reply.Kind != "confirm" {
		t.Fatal(a.Reply.Kind, e)
	}
	b, e := r.Apply(ctx, c, "b", 1, "evening", now, nil)
	if e != nil || b.Version != 2 {
		t.Fatal(e)
	}
	if _, e = r.Apply(ctx, c, "late", 1, "yes", now, nil); !errors.Is(e, ErrStale) {
		t.Fatal("stale approval", e)
	}
	type answer struct {
		TurnResult
		err error
	}
	ch := make(chan answer, 12)
	for range cap(ch) {
		go func() { o, e := r.Apply(ctx, c, "yes1", 2, "yes", now, nil); ch <- answer{o, e} }()
	}
	fresh := 0
	id := ""
	for range cap(ch) {
		x := <-ch
		if x.err != nil || x.Operation == "" || id != "" && x.Operation != id || x.Reply.Decision != nil {
			t.Fatal("inconsistent confirmation", x.err)
		}
		id = x.Operation
		if !x.Duplicate {
			fresh++
		} else if x.Reply.Text != "" {
			t.Fatal("repeated response")
		}
	}
	if fresh != 1 {
		t.Fatal(fresh)
	}
	var slot string
	if e = r.DB.QueryRow(ctx, "SELECT convert_from(payload,'UTF8')::jsonb->>'slot' FROM relay_operations WHERE id=$1", id).Scan(&slot); e != nil || slot != "evening" {
		t.Fatal(slot, e)
	}
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	calls := 0
	restarted := Runner{db, writerFunc(func(token, op string) error {
		calls++
		if token != key || op != id {
			t.Fatal("binding")
		}
		return nil
	})}
	if s, e := restarted.DrainOne(ctx, key); e != nil || s != "accepted" || calls != 1 {
		t.Fatal(s, e, calls)
	}
	x, e := restarted.Apply(ctx, c, "yes1", 2, "yes", now, nil)
	if e != nil || !x.Duplicate || x.Operation != id {
		t.Fatal(e)
	}
	if s, e := restarted.DrainOne(ctx, key); e != nil || s != "" || calls != 1 {
		t.Fatal("replayed write", e)
	}
}

func TestRollbackAndStop(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	now := time.Now()
	if _, e := r.Apply(ctx, c, "p", 0, "pay online", now, nil); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Enqueue(ctx, Decision{c.Tenant, "other", c.AWB, "rto", 1, []byte("{}")}); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Apply(ctx, c, "y", 1, "yes", now, nil); e == nil {
		t.Fatal("conflicting write queued")
	}
	v, s, e := r.load(ctx, c)
	if e != nil || v != 1 || s.Closed || s.Pending == nil {
		t.Fatal("partial commit", e)
	}
	x, e := r.Apply(ctx, c, "stop", 0, "STOP", now, nil)
	if e != nil || x.Operation == "" || x.Reply.Kind != "opt_out" {
		t.Fatal("blocked STOP", e)
	}
	if x, e = r.Apply(ctx, c, "again", 2, "yes", now, nil); e != nil || x.Reply.Text != "" || x.Operation != "" {
		t.Fatal("opt-out ignored", e)
	}
	c.AWB = "OTHER"
	if _, e = r.Apply(ctx, c, "stop", 0, "STOP", now, nil); e == nil {
		t.Fatal("wrong shipment")
	}
}

func TestDifferentEventsCannotConsumeSameProposal(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	now := time.Now()
	if _, e := r.Apply(ctx, c, "offer", 0, "cancel my order", now, nil); e != nil {
		t.Fatal(e)
	}
	results := make(chan error, 2)
	for _, id := range []string{"x", "y"} {
		go func() { _, e := r.Apply(ctx, c, id, 1, "yes", now, nil); results <- e }()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, ErrStale) {
		t.Fatal(first, second)
	}
	var count int
	if e := r.DB.QueryRow(ctx, "SELECT count(*) FROM relay_operations WHERE tenant=$1", c.Tenant).Scan(&count); e != nil || count != 1 {
		t.Fatal(count, e)
	}
}
