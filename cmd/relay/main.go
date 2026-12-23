// One application process serves the evaluation interface and operator workspace.
package main

import (
	"context"
	_ "embed"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"relay/internal/desk"
	"relay/internal/evalapi"
	"relay/internal/recovery"
	"time"
)

//go:embed chat.html
var customer []byte

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		log.Fatal("db configuration failed")
	}
	defer db.Close()
	if _, e = db.Exec(ctx, recovery.Schema); e != nil {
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
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(customer)
	})
	addr := os.Getenv("RELAY_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8093"
	}
	srv := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: time.Minute}
	log.Printf("Relay listening at %s; evaluator enabled: %v", addr, enabled)
	if srv.ListenAndServe() != nil {
		log.Fatal("server stopped")
	}
}
