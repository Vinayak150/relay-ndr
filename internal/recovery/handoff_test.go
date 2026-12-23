package recovery

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"relay/internal/tms"
	"sync/atomic"
	"testing"
	"time"
)

func confirmedCase(t *testing.T) (Runner, Case, string, string) {
	t.Helper()
	r, c, key := setupCase(t)
	ctx := t.Context()
	if _, e := r.Apply(ctx, c, "p", 0, "pay online", time.Now(), nil); e != nil {
		t.Fatal(e)
	}
	a, e := r.Apply(ctx, c, "a", 1, "yes", time.Now(), nil)
	if e != nil || a.Operation == "" {
		t.Fatal(e)
	}
	return r, c, key, a.Operation
}
func TestHandoffClaimRace(t *testing.T) {
	r, c, key, id := confirmedCase(t)
	ctx := t.Context()
	winners := make(chan string, 12)
	for i := range cap(winners) {
		go func() {
			actor := fmt.Sprint("operator", i)
			e := r.Handoff(ctx, c, 2, actor, true)
			if e != nil {
				if !errors.Is(e, ErrStale) {
					t.Error(e)
				}
				actor = ""
			}
			winners <- actor
		}()
	}
	owner := ""
	for range cap(winners) {
		if a := <-winners; a != "" {
			if owner != "" {
				t.Fatal("two owners")
			}
			owner = a
		}
	}
	if owner == "" || r.CanReply(ctx, c, 2) {
		t.Fatal("ownership")
	}
	if !errors.Is(r.Handoff(ctx, c, 3, "other", false), ErrConflict) {
		t.Fatal("release")
	}
	if state, e := r.Deliver(ctx, c.Tenant, id, key); e != nil || state != "review" {
		t.Fatal(state, e)
	}
	stop, e := r.Apply(ctx, c, "stop", 1, "STOP", time.Now(), nil)
	if e != nil || stop.Operation == "" {
		t.Fatal("blocked STOP", e)
	}
	if e = r.Handoff(ctx, c, 4, owner, false); e != nil {
		t.Fatal(e)
	}
	_, s, e := r.load(ctx, c)
	if e != nil || !s.OptedOut || s.Taken {
		t.Fatal("suppression", e)
	}
	var n int
	if e = r.DB.QueryRow(ctx, "SELECT count(*) FROM relay_handoffs WHERE tenant=$1", c.Tenant).Scan(&n); e != nil || n != 2 {
		t.Fatal(n, e)
	}
}
func TestHandoffLostResponseCrash(t *testing.T) {
	r, c, key, id := confirmedCase(t)
	ctx := t.Context()
	var writes, reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method == "POST" {
			writes.Add(1)
			panic(http.ErrAbortHandler)
		}
		reads.Add(1)
		fmt.Fprintf(w, `{"awb":"DLV15","timeline":[{"idempotency_key":%q,"ndr_id":"n1","action":"payment-mode","status":"applied","payload":{"mode":"prepaid"}}]}`, id)
	}))
	defer server.Close()
	// Cancel immediately after the carrier drops its response, before persisting the outcome.
	request, cancel := context.WithCancel(ctx)
	defer cancel()
	r.TMS = writerFunc(func(token, op string) error {
		_, e := http.Post(server.URL, "application/json", nil)
		if e == nil {
			t.Error("expected response loss")
		}
		if e = r.Handoff(ctx, c, 2, "ops", true); e != nil {
			t.Fatal(e)
		}
		cancel()
		return context.Canceled
	})
	if _, e := r.Deliver(request, c.Tenant, id, key); e == nil {
		t.Fatal("expected interrupted persistence")
	}
	if _, e := r.DB.Exec(ctx, "UPDATE relay_operations SET due=now()-interval '2 minutes' WHERE id=$1 AND state='sending'", id); e != nil {
		t.Fatal(e)
	}
	restarted := Runner{DB: r.DB, TMS: tms.New(server.URL)}
	if state, e := restarted.DrainOne(ctx, key); e != nil || state != "review" {
		t.Fatal(state, e)
	}
	if ok, e := restarted.checkLate(ctx, key); !ok || e != nil {
		t.Fatal("receipt", e)
	}
	if ok, e := restarted.checkLate(ctx, key); ok || e != nil {
		t.Fatal("repeat", e)
	}
	if writes.Load() != 1 || reads.Load() != 1 {
		t.Fatal(writes.Load(), reads.Load())
	}
}

func TestHandoffDuringRetryLookup(t *testing.T) {
	r, c, key, id := confirmedCase(t)
	ctx := t.Context()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method != "GET" {
			calls.Add(1)
			return
		}
		if err := r.Handoff(ctx, c, 2, "alice", true); err != nil {
			t.Error(err)
		}
		fmt.Fprint(w, `{"awb":"DLV15","timeline":[]}`)
	}))
	defer server.Close()
	r.TMS = tms.New(server.URL)
	if _, e := r.DB.Exec(ctx, "UPDATE relay_operations SET attempts=1,state='uncertain' WHERE id=$1", id); e != nil {
		t.Fatal(e)
	}
	state, _ := r.Deliver(ctx, c.Tenant, id, key)
	if state != "review" || calls.Load() != 0 {
		t.Fatal(state, calls.Load())
	}
	if err := r.Handoff(ctx, c, 3, "alice", false); err != nil {
		t.Fatal(err)
	}
	if state, e := r.Deliver(ctx, c.Tenant, id, key); state != "review" || e != nil || calls.Load() != 0 {
		t.Fatal("release restarted retry", state, e)
	}
}

func TestHandoffProposalInvalidation(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	if _, e := r.Apply(ctx, c, "p", 0, "pay online", time.Now(), nil); e != nil {
		t.Fatal(e)
	}
	other := c
	other.Tenant = TenantID("different")
	if r.Handoff(ctx, other, 1, "bob", true) == nil {
		t.Fatal("tenant")
	}
	if e := r.Handoff(ctx, c, 1, "bob", true); e != nil {
		t.Fatal(e)
	}
	if _, e := r.Apply(ctx, c, "old", 1, "yes", time.Now(), nil); !errors.Is(e, ErrStale) {
		t.Fatal(e)
	}
	if e := r.Handoff(ctx, c, 2, "bob", false); e != nil {
		t.Fatal(e)
	}
	if turn, e := r.Apply(ctx, c, "new", 3, "yes", time.Now(), nil); e != nil || turn.Operation != "" {
		t.Fatal("revived proposal", e)
	}
}

func TestHandoffSchemaBootstrap(t *testing.T) {
	r, _, _ := setupCase(t)
	ctx := t.Context()
	tx, e := r.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(ctx)
	// Simulate an operator holding a session lock while another process starts.
	if _, e = tx.Exec(ctx, "LOCK TABLE relay_sessions IN ROW EXCLUSIVE MODE"); e != nil {
		t.Fatal(e)
	}
	startup, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if _, e = r.DB.Exec(startup, Schema); e != nil {
		t.Fatal("startup blocked by live handoff", e)
	}
	// Build in a transactional, isolated namespace. Rollback removes only test data.
	if _, e = tx.Exec(ctx, "CREATE SCHEMA relay_handoff_bootstrap_test; SET LOCAL search_path TO relay_handoff_bootstrap_test"); e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if _, e = tx.Exec(ctx, Schema); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = tx.Exec(ctx, "SELECT case_id,operator_id,held FROM relay_sessions CROSS JOIN relay_operations LIMIT 0"); e != nil {
		t.Fatal(e)
	}
}

func TestOperatorReplyRacesSTOP(t *testing.T) {
	r, c, _ := setupCase(t)
	ctx := t.Context()
	if e := r.Handoff(ctx, c, 0, "one", true); e != nil {
		t.Fatal(e)
	}
	start := make(chan struct{})
	result := make(chan error, 12)
	for range cap(result) {
		go func() { <-start; result <- r.OperatorReply(ctx, c, 1, "one", "checking") }()
	}
	close(start)
	stop, e := r.Apply(ctx, c, "stop", 0, "STOP", time.Now(), nil)
	if e != nil || stop.Operation == "" {
		t.Fatal("STOP", e)
	}
	wins := 0
	for range cap(result) {
		e := <-result
		if e == nil {
			wins++
		} else if !errors.Is(e, ErrStale) && !errors.Is(e, ErrConflict) {
			t.Fatal(e)
		}
	}
	if wins > 1 {
		t.Fatal("duplicate operator replies")
	}
	v, s, e := r.load(ctx, c)
	if e != nil || !s.OptedOut || v != stop.Version {
		t.Fatal("reply after STOP", e)
	}
	if e = r.OperatorReply(ctx, c, v, "one", "wait"); e == nil {
		t.Fatal("operator overrode STOP")
	}
	if e = r.Handoff(ctx, c, v, "one", false); e != nil {
		t.Fatal(e)
	}
	if _, e = r.OperatorInboxTurn(ctx, c, "late", "yes", time.Now()); !errors.Is(e, ErrStale) {
		t.Fatal("late inbox turn", e)
	}
}
