package evalapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"os"
	"relay/internal/recovery"
	"strings"
	"testing"
	"time"
)

func TestLiveSynthetic(t *testing.T) {
	if os.Getenv("RELAY_LIVE_SYNTHETIC") != "1" {
		t.Skip("requires explicit synthetic sandbox authorization")
	}
	raw, e := os.ReadFile("../../.local/sandbox-tenant.json")
	if e != nil {
		t.Fatal("missing sandbox credential")
	}
	var key struct {
		APIKey string `json:"api_key"`
	}
	if json.Unmarshal(raw, &key) != nil || key.APIKey == "" {
		t.Fatal("credential invalid")
	}
	db, e := pgxpool.New(t.Context(), os.Getenv("RELAY_DB"))
	if e != nil {
		t.Fatal("db")
	}
	defer db.Close()
	if _, e = db.Exec(t.Context(), recovery.Schema); e != nil {
		t.Fatal("schema")
	}
	const host = "https://d2fx6o52qv8n2b.cloudfront.net"
	h := handler(db, true, host)
	httpClient := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, x := range []struct{ reason, action, first string }{{"COD_NOT_READY", "payment-mode", "pay online"}, {"CUSTOMER_NOT_REACHABLE", "reattempt", "tomorrow evening"}, {"CUSTOMER_REFUSED", "rto", "return it"}, {"CUSTOMER_NOT_REACHABLE", "opt-out", "STOP"}, {"ADDRESS_ISSUE", "address", ""}} {
		t.Run(x.action, func(t *testing.T) {
			b, _ := json.Marshal(map[string]string{"reason_code": x.reason, "language": "en", "customer_name": "Relay Synthetic E2E"})
			req, _ := http.NewRequestWithContext(t.Context(), "POST", host+"/v1/sandbox/ndr", bytes.NewReader(b))
			req.Header.Set("Authorization", "Bearer "+key.APIKey)
			req.Header.Set("Content-Type", "application/json")
			res, e := httpClient.Do(req)
			if e != nil {
				t.Fatal("create request failed")
			}
			defer res.Body.Close()
			var d struct {
				AWB string
				NDR string `json:"ndr_id"`
			}
			if res.StatusCode != 201 || json.NewDecoder(res.Body).Decode(&d) != nil || d.AWB == "" {
				t.Fatal("create status", res.StatusCode)
			}
			op := post(h, base, fmt.Sprintf(`{"awb":%q,"tms_api_key":%q}`, d.AWB, key.APIKey))
			var opened struct {
				ID string `json:"conversation_id"`
			}
			if op.Code != 200 || json.Unmarshal(op.Body.Bytes(), &opened) != nil || opened.ID == "" {
				t.Fatal("open", op.Code)
			}
			p := base + "/" + opened.ID + "/messages"
			if x.action == "address" {
				raw, e := os.ReadFile("../../.local/sandbox-address.json")
				if e != nil {
					t.Fatal("pin fixture unavailable")
				}
				var fixture struct{ Payload map[string]string }
				if json.Unmarshal(raw, &fixture) != nil || fixture.Payload["pincode"] == "" {
					t.Fatal("invalid pin fixture")
				}
				x.first = "Address: 42 Synthetic Test Lane, near Test Landmark, PIN " + fixture.Payload["pincode"]
			}
			first := post(h, p, fmt.Sprintf(`{"text":%q}`, x.first))
			if first.Code != 200 {
				t.Fatal("first", first.Code)
			}
			final := first
			if x.action != "opt-out" {
				final = post(h, p, `{"text":"yes"}`)
			}
			if final.Code != 200 {
				t.Fatal("final", final.Code)
			}
			var state, proof string
			if e = db.QueryRow(t.Context(), `SELECT o.state,c.outcome FROM relay_operations o JOIN relay_checks c ON c.operation=o.id WHERE tenant=$1 AND ndr=$2 ORDER BY c.seq DESC LIMIT 1`, recovery.TenantID(key.APIKey), d.NDR).Scan(&state, &proof); e != nil || state != "accepted" || proof != "applied" {
				t.Fatal("unverified", state, proof)
			}
			if x.action == "payment-mode" && !strings.Contains(final.Body.String(), "https://pay.dellivery.example/") {
				t.Fatal("missing carrier link")
			}
			t.Log("verified synthetic effect")
		})
	}
}
