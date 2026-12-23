package chat

import (
	"testing"
	"time"
)

func TestReplacementConsent(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ text, want string }{
		{"Replace morning with tomorrow afternoon", "afternoon"},
		{"Switch morning to evening", "evening"},
		{"सुबह की जगह कल शाम लाना", "evening"},
		{"காலைக்கு பதிலாக நாளை மாலை கொண்டு வாருங்கள்", "evening"},
		{"कल सुबह की जगह कल शाम अगर संभव हो", ""},
		{"Scratch morning. Tomorrow evening if the guard agrees", ""},
		{"Drop morning. The driver said tomorrow evening", ""},
		{"Drop afternoon. Tomorrow evening", ""},
		{"आज सुबह की जगह कल शाम", ""},
		{"Subah ki jagah kal shaam ya dopahar", ""},
		{"Scratch morning. Tomorrow evening and pay online", ""},
		{"I changed my mind. I'll keep it and pay online only if approved", ""},
		{"பாதுகாவலர் ஒப்புக்கொண்டால் மட்டுமே, நாளை மாலை கொண்டு வாருங்கள்", ""},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		if s.Pending == nil {
			t.Fatal("fixture")
		}
		v := s.Pending.Revision
		r := s.Turn(tc.text, now, nil)
		if r.Decision != nil {
			t.Fatal("premature")
		}
		if tc.want == "" {
			if s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
				t.Errorf("unresolved scope %s", tc.text)
			}
			continue
		}
		if r.Kind != "confirm" || s.Pending == nil || s.Pending.Revision <= v || s.Pending.Fields["slot"] != tc.want {
			t.Errorf("replacement %s", tc.text)
		}
	}
}
