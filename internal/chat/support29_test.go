package chat

import (
	"testing"
	"time"
)

func TestTaskScope29(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, raw := range []string{"How hot is it tomorrow morning?", "kal shaam barish hogi?", "set an alert tomorrow morning", "go to the museum tomorrow"} {
		for _, pending := range []bool{true, false} {
			s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
			if pending {
				s.Turn("tomorrow morning", now, nil)
			}
			for _, turn := range []string{raw, "yes", "yes"} {
				r := s.Turn(turn, now, nil)
				if r.Decision != nil || r.Kind == "confirm" {
					t.Fatalf("unrelated request offered or committed: %s", raw)
				}
			}
		}
	}
}
