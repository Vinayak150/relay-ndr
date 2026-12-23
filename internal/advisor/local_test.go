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
