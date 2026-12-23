package recovery

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"relay/internal/tms"
	"sync/atomic"
	"testing"
)

func TestLateReceiptLease(t *testing.T) {
	r, c, key := setupCase(t)
	ctx := t.Context()
	id, err := r.Enqueue(ctx, Decision{c.Tenant, c.NDR, c.AWB, "payment-mode", 1, []byte(`{"mode":"prepaid"}`)})
	if err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method != "GET" || q.Header.Get("Authorization") != "Bearer "+key || q.URL.Path != "/v1/shipments/"+c.AWB {
			t.Error("unexpected request")
			w.WriteHeader(403)
			return
		}
		if reads.Add(1) == 1 {
			fmt.Fprintf(w, `{"awb":%q,"timeline":[]}`, c.AWB)
			return
		}
		fmt.Fprintf(w, `{"awb":%q,"timeline":[{"idempotency_key":%q,"ndr_id":%q,"action":"payment-mode","status":"applied","payload":{"mode":"prepaid"}}]}`, c.AWB, id, c.NDR)
	}))
	defer server.Close()
	r.TMS = &tms.Client{BaseURL: server.URL}
	due := func() {
		if _, e := r.DB.Exec(ctx, "UPDATE relay_operations SET state='accepted',due=now()-interval '1 minute' WHERE id=$1", id); e != nil {
			t.Fatal(e)
		}
	}
	due()
	if ok, e := r.checkLate(ctx, key+"other"); ok || e != nil || reads.Load() != 0 {
		t.Fatal("cross tenant")
	}
	done := make(chan error, 2)
	for range 2 {
		go func() { _, e := r.checkLate(ctx, key); done <- e }()
	}
	for range 2 {
		if e := <-done; e != nil {
			t.Fatal(e)
		}
	}
	if reads.Load() != 1 {
		t.Fatal("lease not exclusive")
	}
	due()
	if ok, e := r.checkLate(ctx, key); !ok || e != nil {
		t.Fatal("missing late receipt", e)
	}
	due()
	if ok, e := r.checkLate(ctx, key); ok || e != nil || reads.Load() != 2 {
		t.Fatal("continued after proof", e)
	}
}

func TestLateReceiptBudget(t *testing.T) {
	r, c, key := setupCase(t)
	ctx := t.Context()
	id, e := r.Enqueue(ctx, Decision{c.Tenant, c.NDR, c.AWB, "rto", 1, []byte("{}")})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = r.DB.Exec(ctx, "UPDATE relay_operations SET state='accepted',due=now()-interval '1 minute' WHERE id=$1", id); e != nil {
		t.Fatal(e)
	}
	if _, e = r.DB.Exec(ctx, "INSERT INTO relay_checks(operation,outcome) SELECT $1,'unknown' FROM generate_series(1,4)", id); e != nil {
		t.Fatal(e)
	}
	if ok, e := r.checkLate(ctx, key); ok || e != nil {
		t.Fatal("budget exceeded", e)
	}
}

func TestTenantForegroundGrace(t *testing.T) {
	r, c, key := setupCase(t)
	ctx := t.Context()
	id, e := r.Enqueue(ctx, Decision{c.Tenant, c.NDR, c.AWB, "rto", 1, []byte("{}")})
	if e != nil {
		t.Fatal(e)
	}
	writes := 0
	r.TMS = writerFunc(func(cred, op string) error {
		if cred != key || op != id {
			t.Fatal("wrong operation")
		}
		writes++
		return nil
	})
	if s, e := r.drainDue(ctx, key, 30); e != nil || s != "" || writes != 0 {
		t.Fatal("foreground lease stolen", s, e)
	}
	if _, e = r.DB.Exec(ctx, "UPDATE relay_operations SET due=now()-interval '1 minute' WHERE id=$1", id); e != nil {
		t.Fatal(e)
	}
	if s, e := r.drainDue(ctx, key, 30); e != nil || s != "accepted" || writes != 1 {
		t.Fatal("abandoned turn", s, e)
	}
}

func TestConcurrentSchemaStartup(t *testing.T) {
	r, _, _ := setupCase(t)
	ctx := t.Context()
	start := make(chan struct{})
	results := make(chan error, 6)
	for range cap(results) {
		go func() {
			<-start
			_, err := r.DB.Exec(ctx, Schema)
			results <- err
		}()
	}
	close(start)
	for range cap(results) {
		if e := <-results; e != nil {
			t.Error(e)
		}
	}
}

func TestFinalAttemptReadOnlyRecovery(t *testing.T) {
	for _, mode := range []string{"crash", "lost", "conflict", "rejected"} {
		t.Run(mode, func(t *testing.T) {
			r, c, key := setupCase(t)
			ctx := t.Context()
			id, e := r.Enqueue(ctx, Decision{c.Tenant, c.NDR, c.AWB, "reattempt", 1, []byte(`{"slot":"morning","date":"2026-12-25"}`)})
			if e != nil {
				t.Fatal(e)
			}
			var writes, reads atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				if q.Method != "GET" {
					writes.Add(1)
					if mode == "rejected" {
						w.WriteHeader(400)
						return
					}
					panic(http.ErrAbortHandler)
				}
				n := reads.Add(1)
				if n == 1 && (mode == "lost" || mode == "rejected") {
					fmt.Fprintf(w, `{"awb":%q,"timeline":[]}`, c.AWB)
					return
				}
				slot := "morning"
				if mode == "conflict" && n == 1 {
					slot = "evening"
				}
				fmt.Fprintf(w, `{"awb":%q,"timeline":[{"idempotency_key":%q,"ndr_id":%q,"action":"reattempt","status":"applied","payload":{"date":"2026-12-25","slot":%q}}]}`, c.AWB, id, c.NDR, slot)
			}))
			defer srv.Close()
			r.TMS = &tms.Client{BaseURL: srv.URL}
			state, attempts := "uncertain", 3
			if mode == "crash" {
				state, attempts = "sending", 4
			}
			if _, e = r.DB.Exec(ctx, "UPDATE relay_operations SET state=$2,attempts=$3,due=now()-interval '2 minutes' WHERE id=$1", id, state, attempts); e != nil {
				t.Fatal(e)
			}
			if s, e := r.DrainOne(ctx, key); s != "review" || e != nil {
				t.Fatal(s, e)
			}
			if mode == "conflict" {
				var recorded bool
				if e = r.DB.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM relay_checks WHERE operation=$1 AND outcome='conflict')", id).Scan(&recorded); e != nil || !recorded {
					t.Fatal("missing conflict history", e)
				}
			}
			before := writes.Load()
			for range 2 {
				if _, e = r.DB.Exec(ctx, "UPDATE relay_operations SET due=now()-interval '2 minutes' WHERE id=$1", id); e != nil {
					t.Fatal(e)
				}
				if _, e = r.checkLate(ctx, key); e != nil {
					t.Fatal(e)
				}
			}
			var proof int
			if e = r.DB.QueryRow(ctx, "SELECT state,attempts,(SELECT count(*) FROM relay_checks WHERE operation=$1 AND outcome='applied') FROM relay_operations WHERE id=$1", id).Scan(&state, &attempts, &proof); e != nil {
				t.Fatal(e)
			}
			wantState, wantProof, wantReads, wantWrites := "accepted", 1, 1, 0
			if mode == "lost" {
				wantReads, wantWrites = 2, 1
			}
			if mode == "conflict" || mode == "rejected" {
				wantState, wantProof = "review", 0
			}
			if mode == "rejected" {
				wantWrites = 1
			}
			if state != wantState || proof != wantProof || attempts != 4 || int(reads.Load()) != wantReads || int(before) != wantWrites || writes.Load() != before {
				t.Fatalf("state=%s proof=%d attempts=%d reads=%d writes=%d", state, proof, attempts, reads.Load(), writes.Load())
			}
		})
	}
}
