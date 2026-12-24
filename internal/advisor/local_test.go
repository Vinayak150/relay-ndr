package advisor

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"relay/internal/chat"
	"strings"
	"testing"
)

func TestBoundedAdvisor(t *testing.T) {
	for _, x := range []struct {
		body string
		ok   bool
	}{{`{"topic":"day"}`, true}, {`{"topic":"rto"}`, false}, {`{"topic":"day","action":"return"}`, false}, {`{"topic":"pin"}`, false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			if strings.Contains(string(b), "private-secret") {
				t.Error("PII leak")
			}
			fmt.Fprintf(w, `{"message":{"content":%q}}`, x.body)
		}))
		a := New()
		a.endpoint = srv.URL
		got, e := a.Choose(t.Context(), []chat.Topic{chat.TopicDay, chat.TopicScope}, "private-secret")
		srv.Close()
		if (e == nil) != x.ok || x.ok && got != chat.TopicDay {
			t.Fatal(got, e)
		}
	}
}

// Compare entire outbound payloads, including escaped strings and schema.
// Unknown reasons must be indistinguishable from each other on the wire.
func TestMultilingualCanaries161(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(raw))
		if r.URL.RawQuery != "" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request metadata")
		}
		fmt.Fprint(w, "private-response-canary")
	}))
	defer srv.Close()
	a := New()
	a.endpoint = srv.URL
	for _, secret := range []string{"unknown", "नाम परीक्षण 0000000000", "சோதனை வீடு 99, 000000", "test@example.invalid", "test-only@upi", "Bearer synthetic-token", "OTP 000000"} {
		if _, err := a.Choose(t.Context(), []chat.Topic{chat.TopicDay, chat.TopicScope}, secret); err == nil || err.Error() != "advisor invalid" {
			t.Fatal("untrusted response leaked")
		}
		if _, err := a.Choose(t.Context(), []chat.Topic{chat.TopicDay, chat.Topic(secret)}, secret); err == nil || err.Error() != "invalid topic" {
			t.Fatal("untrusted topic accepted")
		}
	}
	srv.Close()
	if len(bodies) != 7 {
		t.Fatal("invalid topic reached model")
	}
	for _, b := range bodies {
		if b != bodies[0] {
			t.Fatal("customer data altered model payload")
		}
	}
}
