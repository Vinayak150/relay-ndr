// Command worker processes confirmed operations for one sandbox credential.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/recovery"
	"relay/internal/tms"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dsn, key := os.Getenv("RELAY_DB"), os.Getenv("TMS_API_KEY")
	if dsn == "" || key == "" {
		log.Fatal("RELAY_DB and TMS_API_KEY are required")
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	defer db.Close()
	if _, err = db.Exec(ctx, recovery.Schema); err != nil {
		log.Fatal("cannot initialize recovery schema")
	}
	runner := recovery.Runner{DB: db, TMS: tms.New("https://d2fx6o52qv8n2b.cloudfront.net")}
	err = runner.Run(ctx, key, func(state string) { log.Print("recovery: ", state) })
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal("worker stopped unexpectedly")
	}
}
