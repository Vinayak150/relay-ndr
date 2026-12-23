package tms

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const body = `{"revision":7}`

func write(c *Client) error {
	return c.Write(context.Background(), "test-token", "AWB-7", "reattempt", "test-key", []byte(body))
}

func TestLostReplyAfterCommit(t *testing.T) {
	var mu sync.Mutex
	committed := make(map[string]string)
	attempts, effects := 0, 0
	server := testServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		key := r.Header.Get("Idempotency-Key")
		if err != nil || string(data) != body || key != "test-key" ||
			r.Method != http.MethodPost || r.RequestURI != "/v1/shipments/AWB-7/reattempt" ||
			r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("unexpected request")
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		attempts++
		if prior, ok := committed[key]; ok {
			if prior != string(data) {
				w.WriteHeader(409)
				return
			}
			w.WriteHeader(204)
			return
		}
		committed[key] = string(data)
		effects++
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		conn.Close() // Commit persisted, but no response reached the client.
	}))

	c := &Client{BaseURL: server.URL + "/", HTTP: server.Client()}
	check := func(want int) {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		if attempts != want || effects != 1 {
			t.Fatalf("attempts=%d effects=%d, want %d and 1", attempts, effects, want)
		}
	}
	if err := write(c); err != ErrUncertain {
		t.Fatalf("lost reply returned %v", err)
	}
	check(1)
	if err := write(c); err != nil {
		t.Fatal(err)
	}
	check(2)
}

func TestOutcomes(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   error
	}{
		{200, nil}, {201, nil}, {204, nil}, {202, ErrUncertain}, {206, ErrUncertain}, {207, ErrUncertain},
		{301, ErrUncertain}, {302, ErrUncertain}, {307, ErrUncertain}, {308, ErrUncertain},
		{400, ErrRejected}, {401, ErrRejected}, {403, ErrRejected}, {404, ErrRejected}, {422, ErrRejected},
		{408, ErrUncertain}, {409, ErrUncertain}, {425, ErrUncertain}, {429, ErrUncertain},
		{500, ErrUncertain}, {503, ErrUncertain}, {504, ErrUncertain},
	} {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			var calls atomic.Int32
			server := testServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) > 1 {
					w.WriteHeader(204)
					return
				}
				w.Header().Set("Location", "/redirected")
				w.Header().Set("Retry-After", "60")
				w.WriteHeader(tc.status)
				if tc.status != 204 {
					io.WriteString(w, "private response")
				}
			}))

			err := write(&Client{BaseURL: server.URL, HTTP: server.Client()})
			if calls.Load() != 1 || !errors.Is(err, tc.want) {
				t.Fatalf("calls=%d err=%v, want one call and %v", calls.Load(), err, tc.want)
			}
			if tc.status == 429 {
				var limited *RateLimitError
				if !errors.As(err, &limited) || limited.RetryAfter != time.Minute {
					t.Fatal("missing retry delay")
				}
			} else if err != tc.want {
				t.Error("expected only the sentinel error")
			}
		})
	}
}

// Use real HTTP framing without opening any network sockets.
type pipeListener struct {
	incoming chan net.Conn
	done     chan struct{}
	once     sync.Once
}

func (l *pipeListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 80} }
func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}
func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.incoming:
		return conn, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}
func (l *pipeListener) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case l.incoming <- server:
		return client, nil
	case <-l.done:
	case <-ctx.Done():
	}
	client.Close()
	server.Close()
	return nil, net.ErrClosed
}

func testServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	l := &pipeListener{incoming: make(chan net.Conn), done: make(chan struct{})}
	s := &httptest.Server{Listener: l, Config: &http.Server{Handler: handler}}
	s.Start()
	t.Cleanup(s.Close)
	s.Client().Transport = &http.Transport{DialContext: l.dial}
	return s
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for value, want := range map[string]time.Duration{
		" 17 ": 17 * time.Second, "": 0, "-2": 0, "bad": 0,
		now.Add(time.Minute).Format(http.TimeFormat):  time.Minute,
		now.Add(-time.Minute).Format(http.TimeFormat): 0,
		"9223372036854775807":                         time.Duration(1<<63 - 1),
	} {
		if got := retryAfter(value, now); got != want {
			t.Errorf("retryAfter(%q)=%v, want %v", value, got, want)
		}
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRejectBeforeSending(t *testing.T) {
	c := &Client{BaseURL: "https://tms.invalid", HTTP: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid write reached transport")
		return nil, nil
	})}}
	check := func(token, awb, action, key, data string) {
		t.Helper()
		if err := c.Write(context.Background(), token, awb, action, key, []byte(data)); err != ErrRejected {
			t.Errorf("expected rejection, got %v", err)
		}
	}
	for _, awb := range []string{"", ".", "..", "x/y", "a%2Fb", "../x", "a?b", "a#b", "a b", `a\b`, "a\n"} {
		check("token", awb, "address", "key", body)
	}
	for _, action := range []string{"", "RTO", "refund", "address/..", "rto?x"} {
		check("token", "awb", action, "key", body)
	}
	for _, bad := range []string{"", " ", "a\r\nb"} {
		check(bad, "awb", "rto", "key", body)
		check("token", "awb", "rto", bad, body)
	}
	check("token", "awb", "rto", "key", "{")
	for _, base := range []string{"", "/relative", "ftp://tms.invalid", "https://a@tms.invalid", "https://tms.invalid/?q=1", "https://tms.invalid/#x", "https://%"} {
		c.BaseURL = base
		check("token", "awb", "rto", "key", body)
	}
}

func TestSingleAttemptAndDeadline(t *testing.T) {
	for _, timeout := range []time.Duration{0, time.Second, time.Hour} {
		for _, action := range []string{"reattempt", "address", "payment-mode", "rto", "opt-out"} {
			calls := 0
			h := &http.Client{Timeout: timeout, Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				defer r.Body.Close()
				deadline, ok := r.Context().Deadline()
				if !ok || time.Until(deadline) > 10*time.Second || (timeout > 0 && time.Until(deadline) > timeout) {
					t.Error("missing or excessive timeout")
				}
				if r.GetBody != nil || r.URL.Path != "/api/v1/shipments/A-1_2/"+action {
					t.Error("rewindable body or wrong path")
				}
				return nil, errors.New("private transport detail")
			})}
			c := &Client{BaseURL: "https://tms.invalid/api/", HTTP: h}
			err := c.Write(context.Background(), "token", "A-1_2", action, "key", []byte(body))
			if err != ErrUncertain || calls != 1 || h.Timeout != timeout || h.CheckRedirect != nil {
				t.Fatal("unexpected error, retry, or caller client mutation")
			}
		}
	}
}

func TestTruncatedReply(t *testing.T) {
	s := testServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		io.WriteString(w, "partial")
	}))
	if err := write(&Client{BaseURL: s.URL, HTTP: s.Client()}); err != ErrUncertain {
		t.Fatalf("truncated reply returned %v", err)
	}
}
