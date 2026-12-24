package chat

import (
	"testing"
	"time"
)

func TestTopicEvidence(t *testing.T) {
	for _, example := range []struct {
		text  string
		other bool
	}{
		{"show traffic for tomorrow afternoon", true},
		{"kal shaam ka traffic batao", true},
		{"kal dopahar 2 se 5 baje ke beech", false},
		{"tomorrow afternoon instead of morning", false},
		{"morning morning morning", false},
	} {
		if competingTask(example.text) != example.other {
			t.Errorf("wrong topic evidence %q", example.text)
		}
	}
}
func TestTopicVetoClearsProposal(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, ist)
	for _, msg := range []string{"kal shaam ka traffic batao", "show traffic for tomorrow afternoon"} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		if s.Pending == nil {
			t.Fatal("no offer")
		}
		if r := s.Turn(msg, now, nil); r.Decision != nil || s.Pending != nil {
			t.Fatal("cross-task offer")
		}
		for range 2 {
			if s.Turn("yes", now, nil).Decision != nil {
				t.Fatal("stale authority")
			}
		}
	}
}
