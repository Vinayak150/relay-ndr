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

func TestAmbiguousCallNeverResent(t *testing.T) {
	for _, lang := range []string{"en", "hi", "hinglish", "ta"} {
		if !strings.Contains(script(lang), Preview(lang)) || Preview(lang) == "" {
			t.Fatal(lang)
		}
	}
	for _, status := range []int{201, 307, 500} {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Location", "/other")
			w.WriteHeader(status)
			fmt.Fprint(w, "{}")
		}))
		c := New("AC"+strings.Repeat("a", 32), "synthetic", "+15555550124", "+15555550123")
		c.endpoint = srv.URL
		_, err := c.PlaceTest(t.Context(), "hi")
		srv.Close()
		if err == nil || calls != 1 {
			t.Fatal(status, err, calls)
		}
	}
}

func TestStatusIsReadOnlyAndBound(t *testing.T) {
	sid := "CA" + strings.Repeat("b", 32)
	c := New("AC"+strings.Repeat("a", 32), "synthetic", "+15555550124", "+15555550123")
	for _, tc := range []struct {
		status, number, id string
		valid              bool
	}{
		{"completed", c.VerifiedTestNumber, sid, true}, {"no-answer", c.VerifiedTestNumber, sid, true}, {"completed", c.From, sid, false}, {"completed", c.VerifiedTestNumber, "CA" + strings.Repeat("c", 32), false}, {"unknown", c.VerifiedTestNumber, sid, false},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/Calls/"+sid+".json") {
				t.Error("unexpected request")
			}
			fmt.Fprintf(w, `{"sid":%q,"account_sid":%q,"from":%q,"to":%q,"status":%q}`, tc.id, c.Account, c.From, tc.number, tc.status)
		}))
		c.endpoint = srv.URL
		status, err := c.CallStatus(t.Context(), sid)
		srv.Close()
		if (err == nil) != tc.valid || tc.valid && status != tc.status || !tc.valid && status != "" {
			t.Fatal("invalid receipt handling")
		}
	}
}
