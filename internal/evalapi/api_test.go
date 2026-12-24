package evalapi

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"relay/internal/recovery"
	"strings"
	"sync"
	"testing"
	"time"
)

const base = "/api/eval/conversations"

func post(h http.Handler, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
	return w
}
func TestDisabled(t *testing.T) {
	if post(New(nil, false), base, "{}").Code != 404 {
		t.Fatal("enabled")
	}
	if post(New(nil, true), base, `{"origin":"other"}`).Code != 400 {
		t.Fatal("origin override")
	}
}
func TestCarrierEvidence(t *testing.T) {
	if os.Getenv("RELAY_DB") == "" {
		t.Skip("requires PostgreSQL")
	}
	db, err := pgxpool.New(t.Context(), os.Getenv("RELAY_DB"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err = db.Exec(t.Context(), recovery.Schema); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"applied", "unknown", "conflict", "lost", "stopped"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			token := rand.Text()
			var mu sync.Mutex
			var id string
			writes := 0
			carrier := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if r.Header.Get("Authorization") != "Bearer "+token {
					t.Error("wrong tenant")
					w.WriteHeader(403)
					return
				}
				switch r.Method + " " + r.URL.Path {
				case "GET /v1/ndr":
					fmt.Fprint(w, `{"items":[{"awb":"TEST","ndr_id":"n1","status":"open","language":"en"}],"next_page":null}`)
				case "POST /v1/shipments/TEST/payment-mode":
					writes++
					id = r.Header.Get("Idempotency-Key")
					var fields map[string]string
					if id == "" || json.NewDecoder(r.Body).Decode(&fields) != nil || fields["mode"] != "prepaid" {
						t.Error("invalid write")
					}
					if mode == "lost" {
						panic(http.ErrAbortHandler)
					}
					w.WriteHeader(204)
				case "GET /v1/shipments/TEST":
					if mode == "stopped" || mode == "applied" {
						if mode == "stopped" {
							// Another process commits STOP while the receipt is in flight.
							c := recovery.Case{Tenant: recovery.TenantID(token), NDR: "n1", AWB: "TEST"}
							if _, e := (recovery.Runner{DB: db}).Apply(r.Context(), c, "stop", 0, "STOP", time.Now(), nil); e != nil {
								t.Error("STOP failed")
							}
						}
						fmt.Fprintf(w, `{"awb":"TEST","status":"NDR","opted_out":false,"payment_mode":"PREPAID_PENDING","timeline":[{"event":"PAYMENT_LINK_SENT","detail":"https://pay.dellivery.example/TEST","idempotency_key":%q,"ndr_id":"n1","action":"payment-mode","status":"applied","payload":{"mode":"prepaid"}}]}`, id)
						return
					}
					if mode == "unknown" {
						fmt.Fprint(w, `{"awb":"TEST","timeline":[]}`)
						return
					}
					ndr := "n1"
					if mode == "conflict" {
						ndr = "wrong"
					}
					fmt.Fprintf(w, `{"awb":"TEST","timeline":[{"idempotency_key":%q,"ndr_id":%q,"action":"payment-mode","status":"applied","payload":{"mode":"prepaid"}}]}`, id, ndr)
				default:
					t.Error("unexpected request")
					w.WriteHeader(404)
				}
			}))
			defer carrier.Close()
			h := handler(db, true, carrier.URL)
			open := post(h, base, fmt.Sprintf(`{"awb":"TEST","tms_api_key":%q}`, token))
			var out struct {
				ID string `json:"conversation_id"`
			}
			if open.Code != 200 || json.Unmarshal(open.Body.Bytes(), &out) != nil || out.ID == "" || strings.Contains(open.Body.String(), token) {
				t.Fatal("opening", open.Code)
			}
			path := base + "/" + out.ID + "/messages"
			if post(h, path, `{"text":"pay online"}`).Code != 200 {
				t.Fatal("proposal")
			}
			mu.Lock()
			before := writes
			mu.Unlock()
			if before != 0 {
				t.Fatal("premature write")
			}
			result := post(h, path, `{"text":"yes"}`)
			want := mode == "applied" || mode == "lost" || mode == "stopped"
			if result.Code != 200 || strings.Contains(result.Body.String(), "https://pay.") != (mode == "applied") {
				t.Fatal("incorrect payment link disclosure")
			}
			if mode == "stopped" {
				if strings.TrimSpace(result.Body.String()) != `{"messages":[]}` {
					t.Fatal("response after STOP")
				}
			} else if strings.Contains(result.Body.String(), "recorded") != want || strings.Contains(result.Body.String(), "support") == want {
				t.Fatal("incorrect outcome", result.Code)
			}
			repeat := post(h, path, `{"text":"yes"}`)
			if mode == "stopped" {
				// STOP was committed by another process. This handle is stale.
				if repeat.Code != http.StatusConflict || repeat.Body.Len() != 0 {
					t.Fatal("expected empty stale rejection after STOP", repeat.Code)
				}
			} else if repeat.Code != http.StatusOK || strings.TrimSpace(repeat.Body.String()) != `{"messages":[]}` {
				t.Fatal("repeat response", repeat.Code)
			}
			mu.Lock()
			defer mu.Unlock()
			if writes != 1 {
				t.Fatal(writes)
			}
			var state, outcome string
			err := db.QueryRow(t.Context(), "SELECT state,outcome FROM relay_operations JOIN relay_checks ON operation=id WHERE id=$1", id).Scan(&state, &outcome)
			if err != nil || want && outcome != "applied" || !want && outcome != mode || mode == "conflict" && state != "review" || mode != "conflict" && state != "accepted" {
				t.Fatal(state, outcome, err)
			}
		})
	}
}
