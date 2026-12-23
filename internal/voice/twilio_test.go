package voice

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSingleCallRequest(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "POST" || r.ParseForm() != nil || r.Form.Get("To") != "+15555550123" || !strings.Contains(r.Form.Get("Twiml"), "ta-IN") {
			t.Error("bad request")
		}
		w.WriteHeader(201)
		fmt.Fprintf(w, `{"sid":"CA%s"}`, strings.Repeat("a", 32))
	}))
	defer srv.Close()
	c := New("AC"+strings.Repeat("a", 32), "synthetic", "+15555550124", "+15555550123")
	c.endpoint = srv.URL
	if _, e := c.PlaceTest(t.Context(), "ta"); e != nil || calls != 1 {
		t.Fatal(e, calls)
	}
	c.VerifiedTestNumber = "bad"
	if _, e := c.PlaceTest(t.Context(), "en"); e == nil || calls != 1 {
		t.Fatal("invalid number")
	}
}
