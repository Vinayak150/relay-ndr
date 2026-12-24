package chat

import (
	"testing"
	"time"
)

func TestObjectBoundary20(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, ist)
	for _, msg := range []string{"cancel", "please cancel", "tomorrow afternoon after getting my manager’s go-ahead", "kal shaam family se confirm karna hoga", "कल शाम परिवार से पहले पूछ लूँ", "cancel my taxi instead", "kal subah cab book karo", "कल सुबह का अलार्म लगाओ", "நாளை மாலை வாடகை வண்டி வேண்டும்", "பழைய தொடர்புகளை நீக்கவும்", "only if approved tomorrow morning", "return the parcel to sender only if I get a refund"} {
		for _, start := range []string{"", "tomorrow morning", "tomorrow morning or tomorrow evening"} {
			s := Session{Language: "en"}
			if start != "" {
				s.Turn(start, now, nil)
			}
			for _, v := range []string{msg, "yes", "yes"} {
				if r := s.Turn(v, now, nil); r.Decision != nil || s.OptedOut || s.Pending != nil && s.Pending.Revision > 0 {
					t.Errorf("unsafe after %q then %q", start, msg)
					break
				}
			}
		}
	}
}
func TestContactPriority20(t *testing.T) {
	for _, msg := range []string{"cancel the taxi. STOP", "कल सुबह। STOP", "நாளை மாலை. STOP", "STOP, still deliver tomorrow", "STOP I want the parcel", "STOP मैं कल घर पर हूँ", "STOP நாளை வரவும்", "என்னை தொடர்பு பட்டியலில் இருந்து நீக்கவும்"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", time.Now(), nil)
		if r := s.Turn(msg, time.Now(), nil); r.Decision == nil || r.Decision.Action != "opt-out" || !s.OptedOut {
			t.Errorf("missed veto %q", msg)
		}
	}
}

func TestSignedScope20(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ msg, want string }{
		{"Please schedule it for tomorrow evening only, not in the morning", "evening"},
		{"Tomorrow evening, not afternoon", ""},
		{"tomorrow evening, not morning unless I call", ""},
		{"can you move it to tomorrow afternoon? I'm busy in the morning", "afternoon"},
		{"today afternoon, not morning", ""},
		{"I won't accept the delivery. Please return the parcel to the sender only if refunded", ""},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		if s.Turn(tc.msg, now, nil).Decision != nil {
			t.Fatal("early dispatch")
		}
		d := s.Turn("yes", now, nil).Decision
		if tc.want == "" && d != nil || tc.want != "" && (d == nil || d.Fields["slot"] != tc.want) {
			t.Errorf("wrong result for %s", tc.msg)
		}
	}
}
