// Package evalapi exposes opt-in evaluation hooks. Credentials live in memory only.
package evalapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/chat"
	"relay/internal/recovery"
	"relay/internal/tms"
)

type conversation struct {
	c       recovery.Case
	token   string
	runner  recovery.Runner
	version atomic.Int64
}
type server struct {
	db       *pgxpool.Pool
	origin   string
	mu       sync.Mutex
	clients  map[string]*tms.Client
	sessions map[string]*conversation
}

func New(db *pgxpool.Pool, enabled bool) http.Handler {
	return handler(db, enabled, "https://d2fx6o52qv8n2b.cloudfront.net")
}
func handler(db *pgxpool.Pool, enabled bool, origin string) http.Handler {
	mux := http.NewServeMux()
	if enabled {
		s := &server{db: db, origin: origin, clients: map[string]*tms.Client{}, sessions: map[string]*conversation{}}
		mux.HandleFunc("POST /api/eval/conversations", s.open)
		mux.HandleFunc("POST /api/eval/conversations/{id}/messages", s.turn)
	}
	return mux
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
	s.mu.Lock()
	client := s.clients[tenant]
	if client == nil {
		client = tms.New(s.origin)
		s.clients[tenant] = client
	}
	s.mu.Unlock()
	c := recovery.Case{Tenant: tenant, AWB: in.AWB}
	var o recovery.Opening
	err := client.Pages(r.Context(), in.Token, in.AWB, func(raw json.RawMessage) error {
		var page struct {
			Items []struct {
				ID                                  string `json:"ndr_id"`
				AWB, Language, Reason, City, Status string
			}
		}
		if json.Unmarshal(raw, &page) != nil || page.Items == nil {
			return tms.ErrRead
		}
		for _, item := range page.Items {
			if item.AWB != in.AWB || item.Status != "open" {
				continue
			}
			if c.NDR != "" || item.ID == "" {
				return tms.ErrRead
			}
			c.NDR = item.ID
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
	conv := &conversation{c: c, token: in.Token, runner: recovery.Runner{DB: s.db, TMS: client}}
	out, err := conv.runner.Open(r.Context(), c, o)
	if err != nil {
		w.WriteHeader(409)
		return
	}
	if out.Duplicate {
		w.WriteHeader(409)
		return
	}
	id := rand.Text()
	s.mu.Lock()
	s.sessions[id] = conv
	s.mu.Unlock()
	reply(w, id, out.Reply.Text)
}

func (s *server) turn(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	conv := s.sessions[r.PathValue("id")]
	s.mu.Unlock()
	if conv == nil {
		w.WriteHeader(404)
		return
	}
	v := conv.version.Load()
	var in struct{ Text string }
	if !decode(w, r, &in) || strings.TrimSpace(in.Text) == "" {
		w.WriteHeader(400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	check := func(city, pin string) bool {
		raw, err := conv.runner.TMS.(*tms.Client).Pincode(ctx, conv.token, pin)
		var p struct {
			Pincode, City string
			Serviceable   bool
		}
		return err == nil && json.Unmarshal(raw, &p) == nil && p.Serviceable && p.Pincode == pin && strings.EqualFold(city, p.City)
	}
	out, err := conv.runner.Apply(ctx, conv.c, rand.Text(), v, in.Text, time.Now(), check)
	if err != nil {
		w.WriteHeader(409)
		return
	}
	for old := conv.version.Load(); old < out.Version; old = conv.version.Load() {
		if conv.version.CompareAndSwap(old, out.Version) {
			break
		}
	}
	msg := out.Reply.Text
	if out.Operation != "" {
		applied, _ := conv.runner.Dispatch(ctx, conv.c, out.Operation, conv.token)
		if out.Reply.Kind != "opt_out" {
			msg = (chat.Session{Language: out.Language}).CarrierReply(applied)
		}
	}
	if conv.version.Load() > out.Version {
		msg = ""
	}
	reply(w, "", msg)
}
