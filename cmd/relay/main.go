// One application process serves the evaluation interface and operator workspace.
package main

import (
	"context"
	_ "embed"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"os/signal"
	"relay/internal/desk"
	"relay/internal/evalapi"
	"relay/internal/recovery"
	"relay/internal/typeface"
	"syscall"
	"time"
)

//go:embed chat.html
var chatSource []byte

var customer = typeface.Apply(chatSource)

func main() {
	shutdown, unsubscribe := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer unsubscribe()
	ctx, cancel := context.WithTimeout(shutdown, 40*time.Second)
	defer cancel()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		log.Fatal("db configuration failed")
	}
	defer db.Close()
	if e = initialize(ctx, func(attempt context.Context) error {
		_, err := db.Exec(attempt, recovery.Schema)
		return err
	}); e != nil {
		log.Fatal("schema setup failed")
	}
	mux := http.NewServeMux()
	enabled := os.Getenv("RELAY_ENABLE_EVAL") == "1"
	key := os.Getenv("TMS_API_KEY")
	token := os.Getenv("RELAY_DESK_TOKEN")
	if key == "" || token == key || len(token) < 32 {
		log.Fatal("Configure independent operator credential and tenant key")
	}
	workerCtx, stop := context.WithCancel(context.Background())
	defer stop()
	pollKey := ""
	if os.Getenv("RELAY_ENABLE_POLL") == "1" {
		pollKey = key
	}
	mux.Handle("/api/eval/", evalapi.Configured(workerCtx, db, enabled, pollKey, os.Getenv("RELAY_WEBHOOK_SECRET")))
	mux.Handle("/", desk.New(recovery.Runner{DB: db}, desk.Access{Tenant: recovery.TenantID(key), Actor: os.Getenv("RELAY_OPERATOR"), Token: token}))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if db.Ping(ctx) != nil {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /chat", func(w http.ResponseWriter, r *http.Request) {
		if !enabled {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; font-src data:; img-src data:; connect-src 'self'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(customer)
	})
	addr := os.Getenv("RELAY_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8093"
	}
	srv := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: time.Minute}
	log.Printf("Relay listening at %s; evaluator enabled: %v", addr, enabled)
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("listener failed")
		}
	case <-shutdown.Done():
		stop()
		drain, cancelDrain := context.WithTimeout(context.Background(), 24*time.Second)
		defer cancelDrain()
		if err := srv.Shutdown(drain); err != nil {
			log.Print("drain timeout; pending operations remain durable")
			_ = srv.Close()
		}
	}
}

// Schema bootstrapping is serialized and versioned. Retry only startup,
// never repeat customer requests as part of a readiness check.
func initialize(ctx context.Context, fn func(context.Context) error) error {
	var last error
	for i := 0; i < 4; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		attempt, cancel := context.WithTimeout(ctx, 8*time.Second)
		last = fn(attempt)
		cancel()
		if last == nil || i == 3 {
			return last
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second << i):
		}
	}
	return last
}
