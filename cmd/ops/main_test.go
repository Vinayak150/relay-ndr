package main

import (
	"bytes"
	"crypto/rand"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"relay/internal/recovery"
	"strings"
	"testing"
)

func TestScopedQueue(t *testing.T) {
	if os.Getenv("RELAY_DB") == "" {
		t.Skip("local database required")
	}
	ctx := t.Context()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(ctx, recovery.Schema); e != nil {
		t.Fatal(e)
	}
	r := recovery.Runner{DB: db}
	c := recovery.Case{Tenant: rand.Text(), NDR: "private-ndr", AWB: "private-awb"}
	if _, e = r.Open(ctx, c, recovery.Opening{}); e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	call := func(tenant string, args ...string) error { b.Reset(); return execute(ctx, db, tenant, "ops", args, &b) }
	if e = call(c.Tenant); e != nil || strings.Contains(b.String(), "private") {
		t.Fatal("queue", e)
	}
	id := strings.Fields(strings.Split(b.String(), "\n")[1])[0]
	if call("other", "claim", id, "0") == nil {
		t.Fatal("cross-tenant")
	}
	if e = call(c.Tenant, "claim", id, "0"); e != nil {
		t.Fatal(e)
	}
	if e = call(c.Tenant); e != nil || !strings.Contains(b.String(), "human") {
		t.Fatal(e)
	}
	if call(c.Tenant, "release", id, "0") == nil {
		t.Fatal("stale")
	}
	if e = call(c.Tenant, "release", id, "1"); e != nil {
		t.Fatal(e)
	}
}
