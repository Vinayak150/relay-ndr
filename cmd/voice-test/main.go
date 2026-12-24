// One manual, explicitly consented synthetic outbound test. No customer contacts.
package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
	"relay/internal/recovery"
	"relay/internal/voice"
	"time"
)

type observedCall struct {
	*voice.Client
	sid string
}

func (o *observedCall) PlaceTest(ctx context.Context, language string) (string, error) {
	id, err := o.Client.PlaceTest(ctx, language)
	if err == nil {
		o.sid = id
	}
	return id, err
}
func main() {
	key := os.Getenv("TMS_API_KEY")
	if len(os.Args) != 2 || os.Getenv("RELAY_APPROVE_TEST_CALL") != "yes" || key == "" || os.Getenv("RELAY_DB") == "" {
		log.Fatal("Need one case ID, configured database, tenant and explicit call consent")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		log.Fatal("invalid database configuration")
	}
	defer db.Close()
	c := recovery.Case{Tenant: recovery.TenantID(key)}
	if db.QueryRow(ctx, "SELECT ndr,awb FROM relay_sessions WHERE tenant=$1 AND case_id=$2", c.Tenant, os.Args[1]).Scan(&c.NDR, &c.AWB) != nil {
		log.Fatal("case unavailable")
	}
	client := voice.New(os.Getenv("TWILIO_ACCOUNT_SID"), os.Getenv("TWILIO_AUTH_TOKEN"), os.Getenv("TWILIO_FROM"), os.Getenv("RELAY_VERIFIED_TEST_NUMBER"))
	if !client.Configured() {
		log.Fatal("voice configuration incomplete")
	}
	attempt := &observedCall{Client: client}
	if (recovery.Runner{DB: db}).CallTest(ctx, c, attempt) != nil {
		log.Fatal("ineligible or uncertain. Review before further action")
	}
	log.Print("Provider accepted the test request. Checking receipt without redialing.")
	poll, stop := context.WithTimeout(context.Background(), 75*time.Second)
	defer stop()
	for {
		select {
		case <-poll.Done():
			log.Print("Final status unavailable. Do not redial.")
			return
		case <-time.After(5 * time.Second):
			state, err := client.CallStatus(poll, attempt.sid)
			if err != nil {
				log.Print("Receipt unavailable. Do not redial.")
				return
			}
			switch state {
			case "queued", "ringing", "in-progress":
				continue
			default:
				log.Printf("Provider status %s. Human receipt unverified.", state)
				return
			}
		}
	}
}
