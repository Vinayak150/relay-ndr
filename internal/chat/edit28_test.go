package chat

import (
	"testing"
	"time"
)

func TestRebinding28(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, pair := range [][2]string{
		{"morning is too early", "please deliver it tomorrow evening"},
		{"कल सुबह नहीं चलेगा", "कृपया कल शाम को डिलीवरी करें"},
		{"kal subah nahi chalega", "kal shaam delivery karo"},
		{"நாளை காலை எனக்கு வர வேண்டாம்", "நாளை மாலை டெலிவரி செய்யவும்"},
	} {
		for _, msg := range []string{pair[0] + ", " + pair[1], pair[1] + ". " + pair[0]} {
			s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
			s.Turn("tomorrow morning", now, nil)
			old := s.Pending
			if old == nil || resolveEdit28(msg, old, s.WindowUntil, now) != "evening" {
				t.Errorf("unresolved %s", msg)
				continue
			}
			if resolveEdit28(msg, old, now.Unix(), now) != "" {
				t.Fatal("expired context")
			}
			r := s.Turn(msg, now, nil)
			if r.Decision != nil || s.Pending == nil || s.Pending.Revision <= old.Revision || s.Pending.Fields["slot"] != "evening" || s.Pending.Fields["date"] != old.Fields["date"] {
				t.Errorf("wrong proposal %s", msg)
				continue
			}
			d := s.Turn("yes", now, nil).Decision
			if d == nil || d.Action != "reattempt" || d.Fields["slot"] != "evening" || s.Turn("yes", now, nil).Decision != nil {
				t.Errorf("bad confirmation %s", msg)
			}
		}
	}
}
func TestEditScope28(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
	s.Turn("tomorrow morning", now, nil)
	for _, bad := range []string{"afternoon is too early, please deliver tomorrow evening", "morning is too early, please deliver today evening", "morning is too early, tomorrow evening or afternoon", "morning is too early, please deliver tomorrow evening if I call", "morning is too early, please deliver tomorrow evening at 4", "not morning, not evening", "morning please, evening please", "not morning, evening, wait for my approval", "not morning, evening, STOP"} {
		if resolveEdit28(bad, s.Pending, s.WindowUntil, now) != "" {
			t.Errorf("unsafe %s", bad)
		}
	}
}

func TestStopCourtesy28(t *testing.T) {
	for _, msg := range []string{"stop thanks, cancel the delivery", "stop धन्यवाद, अभी नहीं", "stop நன்றி, நாளை", "stop shukriya"} {
		if !withdrawsContact(msg) {
			t.Error(msg)
		}
	}
	for _, msg := range []string{"stop my delivery", "stop wasting my time", "stop thanksfornothing"} {
		if withdrawsContact(msg) {
			t.Error(msg)
		}
	}
}
