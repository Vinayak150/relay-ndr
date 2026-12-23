// Local-only evaluation entry point. Enabling the hooks allows carrier writes.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/evalapi"
	"relay/internal/recovery"
)

func main() {
	if os.Getenv("RELAY_ENABLE_EVAL") != "1" {
		log.Fatal("evaluation hooks disabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	defer db.Close()
	if _, err = db.Exec(ctx, recovery.Schema); err != nil {
		log.Fatal("database initialization failed")
	}
	srv := http.Server{Addr: "127.0.0.1:8091", Handler: evalapi.New(db, true), ReadTimeout: 10 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
	if err = srv.ListenAndServe(); err != nil {
		log.Fatal("evaluation server stopped")
	}
}
