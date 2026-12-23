package evalapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWake(t *testing.T) {
	key := strings.Repeat("a", 32)
	ch := make(chan struct{}, 1)
	h := wake(key, ch)
	for _, x := range []struct {
		key    string
		status int
	}{{"", 404}, {"invalid", 404}, {key, 202}, {key, 202}} {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("POST", "/api/eval/events?key="+x.key, strings.NewReader("untrusted")))
		if w.Code != x.status {
			t.Fatal(w.Code)
		}
	}
	if len(ch) != 1 {
		t.Fatal("burst")
	}
}
