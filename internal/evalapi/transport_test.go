package evalapi

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"relay/internal/recovery"
	"relay/internal/tms"
)

func TestTurnHeaders(t *testing.T) {
	h := http.Header{}
	v, a, code := turnHeaders(h, 5)
	_, b, _ := turnHeaders(h, 5)
	if v != 5 || code != 0 || a == "" || a == b {
		t.Fatal("unversioned turns must remain independent")
	}
	h.Set(versionHeader, "3")
	h.Set(requestHeader, "attempt-42")
	v, a, code = turnHeaders(h, 5)
	if v != 3 || code != 0 || a == "" || strings.Contains(a, "attempt-42") {
		t.Fatal("lost sender version or exposed request ID")
	}
	h.Set(versionHeader, "6")
	if _, b, code = turnHeaders(h, 6); code != 0 || a != b {
		t.Fatal("retry became a new event")
	}
	for _, tc := range []struct {
		key, value string
		want       int
	}{
		{versionHeader, "7", 409}, {versionHeader, "-1", 400},
		{versionHeader, "9223372036854775808", 400}, {versionHeader, "", 400},
		{requestHeader, "two ids", 400}, {requestHeader, strings.Repeat("a", 129), 400},
	} {
		bad := h.Clone()
		bad.Set(tc.key, tc.value)
		if _, _, got := turnHeaders(bad, 6); got != tc.want {
			t.Errorf("invalid %s got %d", tc.key, got)
		}
	}
	for _, k := range []string{versionHeader, requestHeader} {
		bad := h.Clone()
		bad.Add(k, bad.Get(k))
		if _, _, got := turnHeaders(bad, 6); got != 400 {
			t.Errorf("accepted repeated %s", k)
		}
	}
}

func TestFailedOpenCooldown(t *testing.T) {
	for _, seconds := range []int{90, 86400} {
		t.Run(fmt.Sprint(seconds), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := newServer(nil, "https://carrier.invalid")
				h := s.routes(true)
				token := rand.Text()
				tenant := recovery.TenantID(token)
				key := s.acquire(tenant)
				calls := 0
				key.client.HTTP.Transport.(*tms.Gate).Base = carrierFunc(func(*http.Request) *http.Response {
					calls++
					return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {fmt.Sprint(seconds)}}, Body: io.NopCloser(strings.NewReader(""))}
				})
				body := fmt.Sprintf(`{"awb":"A","tms_api_key":%q}`, token)
				start := time.Now()
				if post(h, base, body).Code != 502 {
					t.Fatal("expected failed lookup")
				}
				s.release(tenant, key)
				if s.clients[tenant] != key || key.token != "" || key.cancel != nil || key.active != 0 {
					t.Fatal("expected an idle gate without credentials")
				}
				if post(h, base, body).Code != 502 || calls != 1 || s.clients[tenant] != key {
					t.Fatal("failed opening cleared Retry-After")
				}
				other := s.acquire("other")
				if other == nil || other == key {
					t.Fatal("cooldown crossed tenants")
				}
				s.release("other", other)
				time.Sleep(min(time.Duration(seconds)*time.Second, idleTTL+30*time.Second) - time.Since(start))
				synctest.Wait()
				s.mu.Lock()
				defer s.mu.Unlock()
				s.expire(time.Now())
				if len(s.clients) != 0 {
					t.Fatal("unverified gate outlived retention bound")
				}
			})
		})
	}
}

func webTurn(h http.Handler, path, version, id, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.Header.Set(versionHeader, version)
	r.Header.Set(requestHeader, id)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
