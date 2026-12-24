// Package evalapi exposes opt-in evaluation hooks. Credentials live in memory only.
package evalapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"relay/internal/advisor"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/chat"
	"relay/internal/recovery"
	"relay/internal/tms"
)

const (
	idleTTL       = 30 * time.Minute
	maxClients    = 128
	maxSessions   = 1024
	versionHeader = "X-Relay-Version"
	requestHeader = "X-Request-ID"
)

type credential struct {
	client *tms.Client
	token  string
	cancel context.CancelFunc
	active int
	until  time.Time
}

type conversation struct {
	c       recovery.Case
	key     *credential
	id      string
	version int64
	opening bool
	active  int
	until   time.Time
}

type server struct {
	turnTime      func() time.Time
	lifetime      context.Context
	db            *pgxpool.Pool
	origin        string
	recoverTenant func(recovery.Runner, context.Context, string) error

	mu       sync.Mutex
	clients  map[string]*credential
	cases    map[recovery.Case]*conversation
	sessions map[string]*conversation
	timer    *time.Timer
}

func New(db *pgxpool.Pool, enabled bool) http.Handler {
	s := newServer(db, "https://d2fx6o52qv8n2b.cloudfront.net")
	s.recoverTenant = recovery.Runner.RecoverTenant
	return s.routes(enabled)
}

func handler(db *pgxpool.Pool, enabled bool, origin string) http.Handler {
	return newServer(db, origin).routes(enabled)
}

func newServer(db *pgxpool.Pool, origin string) *server {
	return &server{turnTime: time.Now, lifetime: context.Background(), db: db, origin: origin, clients: make(map[string]*credential),
		cases: make(map[recovery.Case]*conversation), sessions: make(map[string]*conversation)}
}

func (s *server) routes(enabled bool) http.Handler {
	mux := http.NewServeMux()
	if enabled {
		mux.HandleFunc("POST /api/eval/conversations", s.open)
		mux.HandleFunc("POST /api/eval/conversations/{id}/messages", s.turn)
		mux.HandleFunc("POST /api/eval/conversations/{id}/sync", s.syncDesk)
	}
	return mux
}

// expire runs under mu. In-flight requests pin their client and case.
func (s *server) expire(now time.Time) {
	for c, conv := range s.cases {
		if !conv.opening && conv.active == 0 && !now.Before(conv.until) {
			delete(s.sessions, conv.id)
			delete(s.cases, c)
		}
	}
	for tenant, key := range s.clients {
		if key.active == 0 && !now.Before(key.until) {
			if key.cancel != nil {
				key.cancel()
			}
			delete(s.clients, tenant)
		}
	}
}

func (s *server) sweep() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire(time.Now())
	if len(s.clients) == 0 || s.lifetime.Err() != nil {
		s.timer = nil
	} else {
		s.timer.Reset(time.Minute)
	}
}

// Concurrent lookups share the gate even before the credential is verified.
func (s *server) acquire(tenant string) *credential {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expire(time.Now())
	key := s.clients[tenant]
	if key == nil {
		if len(s.clients) >= maxClients {
			return nil
		}
		key = &credential{client: tms.New(s.origin)}
		s.clients[tenant] = key
	}
	key.active++
	return key
}

func (s *server) release(tenant string, key *credential) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key.active--
	if key.active == 0 && key.token == "" {
		// Keep only the unverified gate, never the failed credential.
		now := time.Now()
		until := key.client.CooldownUntil()
		if !until.After(now) {
			delete(s.clients, tenant)
			return
		}
		// A request queued across expiry may itself receive another 429.
		if !key.until.After(now) {
			key.until = now.Add(idleTTL)
		}
		if until.Before(key.until) {
			key.until = until
		}
		s.startSweep()
	}
}

func (s *server) startSweep() {
	if s.timer == nil && s.lifetime.Err() == nil {
		s.timer = time.AfterFunc(time.Minute, s.sweep)
	}
}

// Reserve the case across database I/O without blocking unrelated requests.
func (s *server) reserve(c recovery.Case, key *credential, token string) (*conversation, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key.until = time.Now().Add(idleTTL)
	if key.token == "" {
		key.token = token
		if s.recoverTenant != nil {
			ctx, cancel := context.WithCancel(s.lifetime)
			key.cancel = cancel
			runner := recovery.Runner{DB: s.db, TMS: key.client}
			go s.recoverTenant(runner, ctx, token)
			s.startSweep()
		}
	}
	conv := s.cases[c]
	if conv == nil {
		if len(s.cases) >= maxSessions {
			return nil, http.StatusServiceUnavailable
		}
		conv = &conversation{c: c, key: key}
		s.cases[c] = conv
	}
	if conv.opening || conv.active != 0 {
		return nil, http.StatusConflict
	}
	conv.opening = true
	return conv, 0
}

func (s *server) attach(conv *conversation, version int64, err error) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	conv.opening = false
	if err != nil {
		if conv.id == "" {
			delete(s.cases, conv.c)
		}
		return ""
	}
	delete(s.sessions, conv.id)
	conv.id = rand.Text()
	conv.version = version
	conv.until = time.Now().Add(idleTTL)
	conv.key.until = conv.until
	s.sessions[conv.id] = conv
	return conv.id
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	return d.Decode(dst) == nil && d.Decode(new(any)) == io.EOF
}
func reply(w http.ResponseWriter, id, text string) {
	msgs := []map[string]string{}
	if text != "" {
		msgs = append(msgs, map[string]string{"text": text})
	}
	data := map[string]any{"messages": msgs}
	if id != "" {
		data["conversation_id"] = id
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(data)
}

func (s *server) open(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AWB   string
		Token string `json:"tms_api_key"`
	}
	if !decode(w, r, &in) || in.AWB == "" || in.Token == "" {
		w.WriteHeader(400)
		return
	}
	tenant := recovery.TenantID(in.Token)
	key := s.acquire(tenant)
	if key == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	defer s.release(tenant, key)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	c := recovery.Case{Tenant: tenant, AWB: in.AWB}
	var o recovery.Opening
	var found recovery.FeedItem
	err := key.client.Pages(ctx, in.Token, in.AWB, func(raw json.RawMessage) error {
		items, err := recovery.ReadFeed(raw)
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.AWB != in.AWB || item.Status != "" && !strings.EqualFold(item.Status, "open") {
				continue
			}
			if c.NDR != "" {
				return tms.ErrRead
			}
			c.NDR = item.ID
			found = item
			o = recovery.Opening{Language: item.Language, Reason: item.Reason, City: item.City}
		}
		return nil
	})

	if err != nil {
		w.WriteHeader(502)
		return
	}
	if c.NDR == "" {
		w.WriteHeader(404)
		return
	}
	conv, status := s.reserve(c, key, in.Token)
	if status != 0 {
		w.WriteHeader(status)
		return
	}
	runner := recovery.Runner{DB: s.db, TMS: key.client}
	out, err := runner.OpenBrand(ctx, c, o, found.Brand, found.AttemptedAt)
	if err == nil && out.Duplicate {
		out, err = runner.Resume(ctx, c)
	}
	id := s.attach(conv, out.Version, err)
	if err != nil {
		w.WriteHeader(409)
		return
	}
	w.Header().Set(versionHeader, strconv.FormatInt(out.Version, 10))
	reply(w, id, out.Reply.Text)
}

var requestID = regexp.MustCompile(`^[A-Za-z0-9._~-]{1,128}$`)

// Without a sender version we can only fence changes since request arrival.
// relay_turns scopes event IDs to the authenticated tenant and NDR. A retry
// must keep its identity even if the handle, text or version changes.
func turnHeaders(h http.Header, current int64) (int64, string, int) {
	seen := current
	if vals := h.Values(versionHeader); len(vals) != 0 {
		n, err := strconv.ParseUint(vals[0], 10, 63)
		if len(vals) != 1 || err != nil {
			return 0, "", http.StatusBadRequest
		}
		seen = int64(n)
		if seen > current {
			return 0, "", http.StatusConflict
		}
	}
	if ids := h.Values(requestHeader); len(ids) != 0 {
		if len(ids) != 1 || !requestID.MatchString(ids[0]) {
			return 0, "", http.StatusBadRequest
		}
		return seen, fmt.Sprintf("web:%x", sha256.Sum256([]byte(ids[0]))), 0
	}
	return seen, rand.Text(), 0
}

func (s *server) turn(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	s.expire(time.Now())
	conv := s.sessions[id]
	if conv == nil {
		s.mu.Unlock()
		w.WriteHeader(404)
		return
	}
	v := conv.version
	s.mu.Unlock()

	v, event, status := turnHeaders(r.Header, v)
	if status != 0 {
		w.WriteHeader(status)
		return
	}
	var in struct{ Text string }
	if !decode(w, r, &in) || strings.TrimSpace(in.Text) == "" {
		w.WriteHeader(400)
		return
	}
	// A slow body must not pin a credential or follow a rotated handle.
	s.mu.Lock()
	if s.sessions[id] != conv || conv.opening || !time.Now().Before(conv.until) {
		s.mu.Unlock()
		w.WriteHeader(409)
		return
	}
	key := conv.key
	conv.active++
	key.active++
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	runner := recovery.Runner{DB: s.db, TMS: key.client}
	check := func(city, pin string) bool {
		raw, err := key.client.Pincode(ctx, key.token, pin)
		var p struct {
			Pincode, City string
			Serviceable   bool
			Valid         *bool
		}
		return err == nil && json.Unmarshal(raw, &p) == nil && p.Serviceable && p.Pincode == pin && (p.Valid != nil && *p.Valid && p.City == "" || strings.EqualFold(city, p.City) && (p.Valid == nil || *p.Valid))
	}
	now := s.turnTime()
	var ranker recovery.QuestionAdvisor
	if os.Getenv("RELAY_LOCAL_ADVISOR") == "1" {
		ranker = advisor.New()
	}
	out, err := runner.ApplyAdvised(ctx, conv.c, event, v, in.Text, now, check, ranker)
	if err == recovery.ErrStale {
		out, err = runner.OperatorInboxTurn(ctx, conv.c, event, in.Text, now)
	}
	msg := out.Reply.Text
	var payment bool
	if err == nil && !out.Duplicate && out.Operation != "" {
		applied, link, _ := runner.DispatchLink(ctx, conv.c, out.Operation, key.token)
		if out.Reply.Kind != "opt_out" {
			msg = (chat.Session{Language: out.Language}).CarrierReply(applied)
			if applied && link != "" {
				payment = true
				msg += "\n" + link
			}
		}
	}
	if payment {
		guard, e := s.guardReply(ctx, conv.c, out.Version, false)
		if e != nil {
			msg = ""
		} else {
			defer guard.Rollback(ctx)
		}
	} else if err == nil && msg != "" && out.Reply.Kind != "opt_out" && !runner.CanReply(ctx, conv.c, out.Version) {
		msg = ""
	}
	s.mu.Lock()
	conv.active--
	key.active--
	if err == nil && !out.Duplicate {
		conv.version = max(conv.version, out.Version)
		conv.until = time.Now().Add(idleTTL)
		key.until = conv.until
		if conv.version > out.Version {
			msg = ""
		} else if msg != "" || out.Reply.Text == "" {
			w.Header().Set(versionHeader, strconv.FormatInt(out.Version, 10))
		}
	}
	s.mu.Unlock()
	if err != nil {
		w.WriteHeader(409)
		return
	}
	reply(w, "", msg)
}
