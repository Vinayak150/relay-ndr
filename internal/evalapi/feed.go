package evalapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"relay/internal/recovery"
	"time"
)

// A webhook is a wake-up signal only. Ignore all supplied shipment fields,
// fetch authoritative open cases and coalesce bursts into one pending scan.
func wake(secret string, ch chan<- struct{}) http.HandlerFunc {
	expected := sha256.Sum256([]byte(secret))
	return func(w http.ResponseWriter, r *http.Request) {
		got := sha256.Sum256([]byte(r.URL.Query().Get("key")))
		if len(secret) < 32 || subtle.ConstantTimeCompare(expected[:], got[:]) != 1 {
			w.WriteHeader(404)
			return
		}
		select {
		case ch <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusAccepted)
	}
}

// Only the configured tenant may run a continuous scan. Temporary evaluator
// credentials remain eligible for idle expiry. Both paths share one gate.
func Configured(ctx context.Context, db *pgxpool.Pool, enabled bool, key, secret string) http.Handler {
	s := newServer(db, "https://d2fx6o52qv8n2b.cloudfront.net")
	s.recoverTenant = recovery.Runner.RecoverTenant
	mux := http.NewServeMux()
	mux.Handle("/", s.routes(enabled))
	if key == "" {
		return mux
	}
	cred := s.acquire(recovery.TenantID(key))
	cred.token = key
	s.timer = time.AfterFunc(time.Minute, s.sweep)
	context.AfterFunc(ctx, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.timer != nil {
			s.timer.Stop()
		}
	})
	runner := recovery.Runner{DB: db, TMS: cred.client}
	ch := make(chan struct{}, 1)
	mux.HandleFunc("POST /api/eval/events", wake(secret, ch))
	go runner.RecoverTenant(ctx, key)
	go func() {
		timer := time.NewTimer(0)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ch:
			case <-timer.C:
			}
			if _, err := runner.PollOpen(ctx, key, cred.client); err != nil && ctx.Err() == nil {
				log.Print("feed reconciliation incomplete")
			}
			timer.Reset(5 * time.Minute)
			select {
			case <-ctx.Done():
				return
			case <-time.After(15 * time.Second):
			}
		}
	}()
	return mux
}
