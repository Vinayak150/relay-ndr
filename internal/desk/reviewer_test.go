package desk

import (
	"net/http"
	"net/http/httptest"
	"relay/internal/recovery"
	"strings"
	"testing"
)

func TestPracticePageHasNoPrivateAccess(t *testing.T) {
	const token = "secret-operator-test-only-credential"
	h := New(recovery.Runner{}, Access{Tenant: "private-tenant", Actor: "owner", Token: token})
	for _, x := range []struct {
		route string
		code  int
	}{{"/review", 200}, {"/review/desk/cases", 401}, {"/desk/cases", 401}, {"/desk/metrics", 401}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, x.route, nil))
		if w.Code != x.code || strings.Contains(w.Body.String(), token) || strings.Contains(w.Body.String(), "private-tenant") {
			t.Fatal(x.route, w.Code)
		}
		if x.route == "/review" && (!strings.Contains(w.Header().Get("Content-Security-Policy"), "connect-src 'none'") || !strings.Contains(w.Body.String(), "Synthetic cases")) {
			t.Fatal("practice boundaries missing")
		}
	}
}
