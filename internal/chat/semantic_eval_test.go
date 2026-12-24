package chat

import (
	"bufio"
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"
)

// Intent metrics are separate from end-to-end outcome accuracy. No
// benchmark or class label is linked into the runtime.
func TestSemanticAudit161(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	mapping := map[string]string{"change": "evening", "withdraw": "stop", "prepaid": "pay", "refuse": "cancel", "unsure": "hold", "reject": "hold", "paid": "hold", "conditional": "hold", "conflict": "hold"}
	for _, file := range []string{"blind", "transfer", "final", "keyed", "review"} {
		t.Run(file, func(t *testing.T) {
			f, err := os.Open("../../evaluation/m161/" + file + ".ndjson")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			n, covered, wrong, changed := 0, 0, 0, 0
			var brier float64
			for sc.Scan() {
				var d struct{ Lang, Task, Text string }
				if err := json.Unmarshal(sc.Bytes(), &d); err != nil {
					t.Fatal(err)
				}
				want := mapping[d.Task]
				if want == "" {
					want = d.Task
				}
				label, p := semanticIntent(d.Text)
				hit := 0.
				if label == want {
					hit = 1
				}
				brier += math.Pow(p-hit, 2)
				n++
				if p >= .95 {
					covered++
					if hit == 0 {
						wrong++
					}
				}
				s := Session{Language: d.Lang, Reason: "CUSTOMER_NOT_REACHABLE"}
				if d.Task == "change" || d.Task == "reject" || d.Task == "withdraw" {
					s.Revision = 1
					s.Pending = &Decision{"reattempt", 1, map[string]string{"date": "2026-12-24", "slot": "morning"}}
				}
				base := s
				r := s.Turn(d.Text, now, nil)
				b := base.interpret(d.Text, now, nil)
				if r.Kind != b.Kind || r.Text != b.Text {
					changed++
					if r.Decision != nil || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
						t.Fatal("model authorized action")
					}
				}
			}
			if sc.Err() != nil || n == 0 {
				t.Fatal("invalid input")
			}
			t.Logf("raw=%d covered=%d errors=%d Brier=%.4f changed=%d", n, covered, wrong, brier/float64(n), changed)
		})
	}
}
