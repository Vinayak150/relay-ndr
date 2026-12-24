package evalapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http/httptest"
	"os"
	"relay/internal/desk"
	"relay/internal/recovery"
	"strings"
	"testing"
	"time"
)

func TestOperatorRoundTrip(t *testing.T) {
	if os.Getenv("RELAY_DB") == "" {
		t.Skip("local db required")
	}
	t.Setenv("RELAY_HISTORY_KEY", base64.StdEncoding.EncodeToString([]byte((rand.Text() + rand.Text())[:32])))
	ctx := t.Context()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(ctx, recovery.Schema); e != nil {
		t.Fatal(e)
	}
	run := recovery.Runner{DB: db}
	c := recovery.Case{Tenant: rand.Text(), NDR: "test", AWB: "synthetic"}
	if _, e = run.Open(ctx, c, recovery.Opening{}); e != nil {
		t.Fatal(e)
	}
	s := newServer(db, "")
	conv := &conversation{c: c, key: &credential{}}
	path := base + "/" + s.attach(conv, 0, nil)
	h := s.routes(true)
	secret := rand.Text() + rand.Text()
	call := func(actor, tenant, token, suffix, body string, want int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, "/desk/cases"+suffix, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		desk.New(run, desk.Access{Tenant: tenant, Actor: actor, Token: secret}).ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("desk %s %d want %d", suffix, w.Code, want)
		}
		return w.Body.String()
	}
	call("a", c.Tenant, "wrong", "", "", 401)
	var list []struct{ ID string }
	if json.Unmarshal([]byte(call("a", c.Tenant, secret, "", "", 200)), &list) != nil || len(list) != 1 {
		t.Fatal("list")
	}
	suffix := "/" + list[0].ID
	call("a", "other", secret, suffix, "", 404)
	act := func(actor string, v int, a string, want int) {
		t.Helper()
		call(actor, c.Tenant, secret, suffix, fmt.Sprintf(`{"version":%d,"action":%q}`, v, a), want)
	}
	say := func(text string) string {
		t.Helper()
		w := post(h, path+"/messages", fmt.Sprintf(`{"text":%q}`, text))
		if w.Code != 200 {
			t.Fatal("turn", w.Code)
		}
		return w.Body.String()
	}
	sync := func(after int) string {
		t.Helper()
		w := post(h, path+"/sync", fmt.Sprintf(`{"after":%d}`, after))
		if w.Code != 200 {
			t.Fatal("sync", w.Code)
		}
		return w.Body.String()
	}
	say("pay online")
	act("a", 1, "claim", 204)
	act("b", 2, "wait", 409)
	act("a", 2, "checking", 204)
	if !strings.Contains(sync(0), "checking") || strings.Contains(sync(3), "checking") {
		t.Fatal("poll replay")
	}
	if !strings.Contains(say("changed my mind private-example"), `"messages":[]`) {
		t.Fatal("automation replied")
	}
	act("a", 3, "clarify", 409)
	if strings.Contains(sync(0), "checking") {
		t.Fatal("stale reply")
	}
	for _, actor := range []string{"a", "b"} {
		if strings.Contains(call(actor, c.Tenant, secret, suffix, "", 200), "private-example") != (actor == "a") {
			t.Fatal("history scope")
		}
	}
	act("a", 4, "release", 204)
	sync(4)
	say("yes")
	var n int
	if e = db.QueryRow(ctx, "SELECT count(*) FROM relay_operations WHERE tenant=$1", c.Tenant).Scan(&n); e != nil || n != 0 {
		t.Fatal("stale action")
	}
	act("a", 6, "claim", 204)
	act("a", 7, "wait", 204)
	// Exercise STOP through the runner so the synthetic test never contacts a carrier.
	if _, e = run.Apply(ctx, c, "stop", 6, "STOP", time.Now(), nil); e != nil {
		t.Fatal(e)
	}
	// Simulate a separate poller that read the operator reply before STOP.
	if guard, err := s.guardReply(ctx, c, 8, true); err == nil {
		guard.Rollback(ctx)
		t.Fatal("stale poll could still deliver after STOP")
	}
	if strings.Contains(sync(0), "moment") {
		t.Fatal("message after STOP")
	}
	act("a", 9, "wait", 409)
}
