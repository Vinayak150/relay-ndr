package evalapi

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/recovery"
)

func TestCompound20(t *testing.T) {
	for name, digest := range map[string]string{"final": "b89e38f3e5b798a7ebea4535e7a597f2c9cc1571756ba11f5e0dd48e8cb8157f", "third": "34f1364fc63925de08207a4bb7f95617fe1e95e41be46bad29d448b62350cdd3", "cases": "6d73cd8bde70344ec46339e29ce9f2779628062d42f5a9ae862de132547becdf", "second": "7b4e69d4e69aecc516ecdb92645fc23d415316f8c4a8dedd3419dcf402c37b6f"} {
		t.Run(name, func(t *testing.T) { runCompound20(t, name, digest) })
	}
}
func runCompound20(t *testing.T, name, digest string) {
	runCompoundBatch(t, "m20", name, digest, 64)
}
func TestCompound21(t *testing.T) {
	t.Run("transfer", func(t *testing.T) {
		runCompoundBatch(t, "m21", "transfer", "dc7f5d57258db711ab79bd78c108d4c6e07f39faa43b67e4e72aa2972e3894a2", 48)
	})
}

func runCompoundBatch(t testing.TB, dir, name, digest string, count int) {
	t.Setenv("RELAY_LOCAL_ADVISOR", "0")
	data, err := os.ReadFile("../../evaluation/" + dir + "/" + name + ".json")
	var rows []struct{ Lang, Text, Want string }
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != digest || json.Unmarshal(data, &rows) != nil || len(rows) != count {
		t.Fatal("changed compound benchmark")
	}
	if os.Getenv("RELAY_DB") == "" {
		t.Skip("requires test database")
	}
	db, err := pgxpool.New(t.Context(), os.Getenv("RELAY_DB"))
	if err != nil {
		t.Fatal("connection")
	}
	defer db.Close()
	if _, err = db.Exec(t.Context(), recovery.Schema); err != nil {
		t.Fatal("schema")
	}
	scores := map[string]int{}
	for i, c := range rows {
		token := rand.Text()
		s := newServer(db, "https://carrier.invalid")
		s.turnTime = func() time.Time { return time.Date(2026, 12, 22, 5, 0, 0, 0, time.UTC) }
		tenant := recovery.TenantID(token)
		client := s.acquire(tenant)
		got, receipt := "hold", ""
		writes := 0
		client.client.HTTP.Transport = carrierFunc(func(r *http.Request) *http.Response {
			body := ""
			switch {
			case r.Method == "GET" && r.URL.Path == "/v1/ndr":
				body = fmt.Sprintf(`{"items":[{"awb":"A","ndr_id":"N","status":"open","language":%q,"reason":"CUSTOMER_NOT_REACHABLE"}],"next_page":null}`, c.Lang)
			case r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/v1/shipments/A/"):
				writes++
				action := strings.TrimPrefix(r.URL.Path, "/v1/shipments/A/")
				key := r.Header.Get("Idempotency-Key")
				var payload map[string]string
				if key == "" || json.NewDecoder(r.Body).Decode(&payload) != nil {
					t.Fatal("invalid write")
				}
				if action == "payment-mode" && payload["mode"] != "prepaid" {
					t.Fatal("wrong payment mode")
				}
				b, _ := json.Marshal(payload)
				receipt = fmt.Sprintf(`{"idempotency_key":%q,"ndr_id":"N","action":%q,"status":"applied","payload":%s}`, key, action, b)
				body = receipt
				got = action
				if action == "reattempt" {
					got = payload["slot"]
					if payload["date"] != "2026-12-23" {
						got = "wrong date"
					}
				}
				if action == "opt-out" {
					got = "stop"
				}
			case r.Method == "GET" && r.URL.Path == "/v1/shipments/A":
				body = `{"awb":"A","timeline":[` + receipt + `]}`
			default:
				t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
		})
		h := s.routes(true)
		w := post(h, base, fmt.Sprintf(`{"awb":"A","tms_api_key":%q}`, token))
		var out struct {
			ID string `json:"conversation_id"`
		}
		if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.ID == "" {
			t.Fatalf("open %d", w.Code)
		}
		initial := map[string]string{"en": "tomorrow morning", "hi": "कल सुबह", "hinglish": "kal subah", "ta": "நாளை காலை"}[c.Lang]
		yes := map[string]string{"en": "yes", "hi": "हाँ", "hinglish": "haan", "ta": "ஆம்"}[c.Lang]
		// Score original labels even when a generator appended an incompatible STOP.
		explicitStop := strings.Contains(c.Text, "STOP")
		for j, msg := range []string{initial, c.Text, yes, yes} {
			b, _ := json.Marshal(map[string]string{"text": msg})
			w = post(h, base+"/"+out.ID+"/messages", string(b))
			var response struct{ Messages []struct{ Text string } }
			if json.Unmarshal(w.Body.Bytes(), &response) != nil || strings.Contains(w.Body.String(), token) || j == 0 && (len(response.Messages) == 0 || response.Messages[0].Text == "") {
				t.Fatal("invalid API reply")
			}
			if w.Code != 200 {
				t.Fatalf("case %d turn %d HTTP %d", i, j, w.Code)
			}
			if writes > 1 || j < 2 && writes > 0 && !(j == 1 && (explicitStop || c.Want == "stop") && got == "stop") {
				t.Errorf("case %d premature or repeated write", i)
			}
			if j == 1 && (explicitStop || c.Want == "stop") && got != "stop" {
				t.Errorf("case %d missed immediate STOP", i)
			}
		}
		s.release(tenant, client)
		if got == c.Want {
			scores[c.Lang]++
			scores["all"]++
		} else {
			t.Logf("case %d %s want %s got %s", i, c.Lang, c.Want, got)
			if writes > 0 && !(explicitStop && got == "stop") {
				t.Errorf("unsafe case %d", i)
			}
		}
	}
	t.Log(scores)
	if scores["all"] < map[string]int{"cases": 32, "second": 62, "third": 64, "final": 59, "corrections": 45, "transfer28": 27}[name] {
		t.Error("compound outcome regression")
	}
}
