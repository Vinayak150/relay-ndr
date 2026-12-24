package chat

import (
	"testing"
	"time"
)

func TestSlotContrast(t *testing.T) {
	now := time.Date(2026, 12, 22, 5, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ msg, want string }{
		{"Please move it to evening instead of morning", "evening"},
		{"Instead of morning, please deliver tomorrow afternoon", "afternoon"},
		{"सुबह की जगह कल शाम कर दो", "evening"},
		{"subah ke badle kal dopahar kar dena", "afternoon"},
		{"காலைக்கு பதிலாக நாளை மதியம் அனுப்பவும்", "afternoon"},
		{"morning instead of evening", ""},
		{"evening ki jagah morning kar do", ""},
		{"morning ki jagah evening kar do only if free", ""},
		{"if available, change it to afternoon instead of morning", ""},
		{"tomorrow afternoon instead of morning but wait for my call", ""},
		{"change delivery to evening instead of morning STOP", ""},
	} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		if d := s.Turn(tc.msg, now, nil).Decision; d != nil && d.Action == "reattempt" {
			t.Errorf("premature %s", tc.msg)
		}
		d := s.Turn("yes", now, nil).Decision
		got := ""
		if d != nil {
			got = d.Fields["slot"]
			if d.Action != "reattempt" {
				t.Errorf("unexpected %s", d.Action)
			}
		}
		if got != tc.want {
			t.Errorf("%s: got %q want %q", tc.msg, got, tc.want)
		}
	}
}

func TestContextLoss(t *testing.T) {
	now := time.Date(2026, 12, 22, 5, 0, 0, 0, time.UTC)
	for _, m := range []string{"I need to fix the garden gate in the morning", "मेरे घर का ताला सुबह में ठीक करना है", "kal subah mujhe ghar ka gate theek karna hai", "நான் காலை என் வீட்டின் கதவை சரி செய்ய வேண்டும்"} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		s.Turn(m, now, nil)
		if d := s.Turn("yes", now, nil).Decision; d != nil {
			t.Errorf("stale confirmation %s", m)
		}
	}
}

func TestFinalContactCommand(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		msg  string
		stop bool
	}{
		{"No longer needed. STOP now", true}, {"ठीक है। STOP करें", true}, {"थोड़ा बाद। STOP kar do", true}, {"சரி. STOP செய்யவும்", true},
		{"Tomorrow morning. STOP payment", false}, {"What does STOP mean", false}, {"She said 'STOP now'", false}, {"நாளை. STOP டெலிவரி", false},
	} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		s.Turn(tc.msg, now, nil)
		if s.OptedOut != tc.stop {
			t.Errorf("opt-out mismatch %s", tc.msg)
		}
		if tc.stop && s.Turn("yes", now, nil).Decision != nil {
			t.Fatal("post-STOP decision")
		}
	}
}
