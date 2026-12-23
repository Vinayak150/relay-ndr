package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"relay/internal/desk"
	"relay/internal/recovery"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	demo := flag.Bool("demo", false, "create an isolated synthetic queue")
	flag.Parse()
	key := os.Getenv("TMS_API_KEY")
	if *demo {
		key = rand.Text()
		os.Setenv("RELAY_OPERATOR", "demo")
		raw := make([]byte, 32)
		rand.Read(raw)
		os.Setenv("RELAY_HISTORY_KEY", base64.StdEncoding.EncodeToString(raw))
	}
	a := desk.Access{Tenant: recovery.TenantID(key), Actor: os.Getenv("RELAY_OPERATOR"), Token: os.Getenv("RELAY_DESK_TOKEN")}
	if key == "" || a.Actor == "" || len(a.Token) < 32 || key == a.Token || os.Getenv("RELAY_DB") == "" {
		log.Fatal("Supply tenant key, operator alias, database and a separate random desk token")
	}
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		log.Fatal("database configuration failed")
	}
	defer db.Close()
	if _, e = db.Exec(ctx, recovery.Schema); e != nil {
		log.Fatal("schema setup failed")
	}
	if *demo {
		if e = seed(ctx, recovery.Runner{DB: db}, a.Tenant); e != nil {
			log.Fatal("demo setup failed")
		}
	}
	srv := http.Server{Addr: "127.0.0.1:8092", Handler: desk.New(recovery.Runner{DB: db}, a), ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: time.Minute}
	log.Print("Relay desk http://127.0.0.1:8092")
	if srv.ListenAndServe() != nil {
		log.Fatal("desk stopped")
	}
}
