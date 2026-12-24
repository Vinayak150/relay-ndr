package evalapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/chat"
	"relay/internal/recovery"
)

type carrierFunc func(*http.Request) *http.Response

func (f carrierFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r), nil
}

func TestReattach(t *testing.T) {
	if os.Getenv("RELAY_DB") == "" {
		t.Skip("requires local PostgreSQL")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if err != nil {
		t.Fatal("database connection failed")
	}
	defer db.Close()
	if _, err = db.Exec(ctx, recovery.Schema); err != nil {
		t.Fatal("schema setup failed")
	}

	first, other := rand.Text(), rand.Text()
	status := "open"
	writes := 0
	start := func() http.Handler {
		s := newServer(db, "https://carrier.invalid")
		for _, token := range []string{first, other} {
			tenant := recovery.TenantID(token)
			key := s.acquire(tenant)
			t.Cleanup(func() { s.release(tenant, key) })
			key.client.HTTP.Transport = carrierFunc(func(r *http.Request) *http.Response {
				if r.Header.Get("Authorization") != "Bearer "+token {
					t.Fatal("client used another credential")
				}
				code, body := 200, ""
				switch r.Method + " " + r.URL.Path {
				case "GET /v1/ndr":
					body = fmt.Sprintf(`{"items":[{"awb":%q,"ndr_id":"N","status":%q,"language":"en"}],"next_page":null}`, r.URL.Query().Get("awb"), status)
				case "POST /v1/shipments/A/payment-mode":
					if token != first {
						t.Fatal("wrong tenant write")
					}
					writes++
					code = 400 // definitive rejection, no receipt read
				default:
					t.Fatal("unexpected carrier request")
				}
				return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}
			})
		}
		return s.routes(true)
	}
	open := func(h http.Handler, token, awb string, want int) (string, string) {
		t.Helper()
		w := post(h, base, fmt.Sprintf(`{"awb":%q,"tms_api_key":%q}`, awb, token))
		if w.Code != want || strings.Contains(w.Body.String(), token) {
			t.Fatal("unexpected open response", w.Code)
		}
		if want != 200 {
			return "", ""
		}
		var out struct {
			ID       string `json:"conversation_id"`
			Messages []struct{ Text string }
		}
		if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.ID == "" || len(out.Messages) != 1 || w.Header().Get(versionHeader) == "" {
			t.Fatal("invalid opening")
		}
		return base + "/" + out.ID + "/messages", out.Messages[0].Text
	}

	old := start()
	path, greeting := open(old, first, "A", 200)
	proposal := post(old, path, `{"text":"pay online"}`)
	if proposal.Code != 200 || proposal.Header().Get(versionHeader) != "1" || !strings.Contains(proposal.Body.String(), "prepaid") {
		t.Fatal("proposal missing")
	}
	if webTurn(old, path, "0", "late", `{"text":"yes"}`).Code != 409 || writes != 0 {
		t.Fatal("delayed confirmation used a newer proposal")
	}
	poll := post(old, strings.TrimSuffix(path, "/messages")+"/sync", `{"after":0}`)
	if poll.Code != 200 || poll.Header().Get(versionHeader) != "" {
		t.Fatal("poll advertised an unseen proposal")
	}
	fresh := start()
	status = "closed"
	open(fresh, first, "A", 404)
	status = "open"
	open(fresh, first, "B", 409)
	otherPath, text := open(fresh, other, "A", 200)
	if text != greeting {
		t.Fatal("proposal leaked to another tenant")
	}
	resumed, prompt := open(fresh, first, "A", 200)
	if resumed == path || prompt == greeting || !strings.Contains(proposal.Body.String(), prompt) || writes != 0 {
		t.Fatal("proposal was not restored intact")
	}
	rotated, again := open(fresh, first, "A", 200)
	if rotated == resumed || again != prompt || post(fresh, resumed, `{"text":"yes"}`).Code != 404 {
		t.Fatal("old handle still active")
	}
	if post(old, path, `{"text":"yes"}`).Code != 409 || writes != 0 {
		t.Fatal("old process confirmed a rotated proposal")
	}
	if webTurn(fresh, rotated, "3", "confirm", `{"text":"yes"}`).Code != 200 || writes != 1 {
		t.Fatal("confirmation failed")
	}
	retry := webTurn(fresh, rotated, "3", "confirm", `{"text":"yes"}`)
	if retry.Code != 200 || strings.TrimSpace(retry.Body.String()) != `{"messages":[]}` || retry.Header().Get(versionHeader) != "" || writes != 1 {
		t.Fatal("retry replayed a response or advanced the handle")
	}
	var revision int
	if db.QueryRow(ctx, "SELECT revision FROM relay_operations WHERE tenant=$1 AND ndr='N' AND awb='A'", recovery.TenantID(first)).Scan(&revision) != nil || revision != 1 {
		t.Fatal("reattachment changed the decision revision")
	}
	open(fresh, first, "A", 409)
	if post(fresh, otherPath, `{"text":"cancel"}`).Code != 200 {
		t.Fatal("other tenant handle displaced")
	}
}

func TestResumeGuards(t *testing.T) {
	for _, s := range []chat.Session{{Closed: true}, {Taken: true}, {OptedOut: true}, {Revision: 2, Pending: &chat.Decision{Action: "rto", Revision: 1}}} {
		if s.Resume().Text != "" {
			t.Fatal("unsafe prompt")
		}
	}
	s := chat.Session{Pending: &chat.Decision{Action: "reattempt"}}
	if got := s.Resume(); got.Kind != "slot" || got.Decision != nil {
		t.Fatal("incomplete proposal became confirmable")
	}
}

func TestCredentialLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newServer(nil, "https://carrier.invalid")
		token := rand.Text()
		c := recovery.Case{Tenant: recovery.TenantID(token), NDR: "N", AWB: "A"}
		key := s.acquire(c.Tenant)
		starts := 0
		var worker context.Context
		s.recoverTenant = func(r recovery.Runner, ctx context.Context, got string) error {
			if r.TMS != key.client || got != token {
				t.Error("worker credential or client mismatch")
			}
			starts++
			worker = ctx
			<-ctx.Done()
			return ctx.Err()
		}
		synctest.Wait()
		if starts != 0 {
			t.Fatal("worker started before verification")
		}
		conv, _ := s.reserve(c, key, token)
		id := s.attach(conv, 0, nil)
		time.Sleep(time.Minute)
		c.AWB, c.NDR = "B", "M"
		next, _ := s.reserve(c, key, token)
		nextID := s.attach(next, 0, nil)
		s.release(c.Tenant, key)
		synctest.Wait()
		if starts != 1 {
			t.Fatal("expected one worker per credential")
		}
		time.Sleep(idleTTL - time.Minute)
		synctest.Wait()
		s.mu.Lock()
		expiredFirst := s.sessions[id] == nil && s.sessions[nextID] != nil && worker.Err() == nil
		s.mu.Unlock()
		if !expiredFirst {
			t.Fatal("session expiry affected a newer session")
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		s.mu.Lock()
		defer s.mu.Unlock()
		if len(s.sessions)+len(s.cases)+len(s.clients) != 0 || worker.Err() == nil || s.timer != nil {
			t.Fatal("idle resources retained")
		}
	})
}

func TestCapacityAndFailedLookup(t *testing.T) {
	s := newServer(nil, "https://carrier.invalid")
	if post(s.routes(true), base, `{"awb":"A","tms_api_key":"invalid key"}`).Code != 502 || len(s.clients) != 0 {
		t.Fatal("failed lookup retained a client")
	}
	for i := range maxClients {
		s.acquire(fmt.Sprint(i))
	}
	if s.acquire("extra") != nil || s.acquire("0") != s.clients["0"] {
		t.Fatal("credential limit or reuse failed")
	}
	s = newServer(nil, "https://carrier.invalid")
	token := rand.Text()
	c := recovery.Case{Tenant: recovery.TenantID(token), AWB: "A"}
	key := s.acquire(c.Tenant)
	for i := range maxSessions {
		c.NDR = fmt.Sprint(i)
		conv, status := s.reserve(c, key, token)
		if status != 0 {
			t.Fatal("unexpected capacity failure")
		}
		s.attach(conv, 0, nil)
	}
	if _, status := s.reserve(c, key, token); status != 0 {
		t.Fatal("rotation failed at capacity")
	}
	c.NDR = "extra"
	if _, status := s.reserve(c, key, token); status != 503 || len(s.cases) != maxSessions {
		t.Fatal("session limit failed")
	}
}
