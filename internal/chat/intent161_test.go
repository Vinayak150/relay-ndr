package chat

import (
	"math"
	"testing"
	"time"
)

func TestSemanticBoundary161(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, txt := range []string{"நாளை இரவுக்கு மாற்றுங்கள்", "நாளை இரவில்", "कल दोपहर से शाम में बदलो", "kal raat please", "don't switch to prepaid"} {
		s := Session{Language: "ta"}
		s.Turn("tomorrow morning", now, nil)
		r := s.Turn(txt, now, nil)
		if r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unsafe confirmation %q", txt)
		}
	}
	for _, txt := range []string{"बात बंद करो, अब और नहीं", "மெசேஜ் இல்லை நிரந்தரமாக", "STOP"} {
		s := Session{Taken: true}
		s.Turn(txt, now, nil)
		if !s.OptedOut || s.Silence().Text != "" {
			t.Error("missed opt-out")
		}
	}
	for _, txt := range []string{"tomorrow evening", "பணம் செலுத்திவிட்டேன்", "कल सुबह", "kal shaam delivery chahiye", "पैसा दिया जा चुका है, बस"} {
		l, p := semanticIntent(txt)
		if txt == "tomorrow evening" && (l != "evening" || math.Abs(p-.999958626) > .00001) {
			t.Error("wrong intent")
		}
		if l == "" || math.IsNaN(p) || p <= 0 || p > 1 {
			t.Fatal("invalid calibrated prediction")
		}
	}
	if l, p := semanticIntent("🛑"); l != "" || p != 0 {
		t.Fatal("unknown text scored")
	}
}
func TestResumeExpired161(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, late := range []time.Duration{time.Minute, 48 * time.Hour} {
		s := Session{Language: "hi"}
		s.Turn("कल सुबह", now, nil)
		if s.Pending == nil || s.Pending.Revision == 0 {
			t.Fatal("missing test proposal")
		}
		if late == time.Minute {
			s.WindowUntil = now.Add(late).Unix()
		}
		if s.ResumeAt(now).Kind != "confirm" {
			t.Fatal("premature expiration")
		}
		if s.ResumeAt(now.Add(late)).Kind != "slot" || s.Pending != nil || s.Turn("yes", now.Add(late), nil).Decision != nil {
			t.Error("expired offer persisted")
		}
	}
}

func TestSemanticConsent161(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, txt := range []string{"Please cease sending me updates", "Permanently cease sending me these messages.", "Discontinue messaging me please"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		r := s.Turn(txt, now, nil)
		if !s.OptedOut || r.Decision == nil || r.Decision.Action != "opt-out" || s.Turn("yes", now, nil).Decision != nil || s.Silence().Text != "" {
			t.Error("contact still enabled")
		}
	}
	for _, txt := range []string{"Don't cease sending me messages", "What does cease messaging me mean?", "Do not discontinue texting me", "send online link to tracking page", "பணம் தரவில்லை"} {
		s := Session{Language: "en"}
		r := s.Turn(txt, now, nil)
		if s.OptedOut || r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unsafe inference %q", txt)
		}
	}
}

func TestDiscountSafety161(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, txt := range []string{"सिर्फ डिस्काउंट मिलने पर ही कल सुबह चलेगा", "டிஸ்கவுண்ட் கொடுத்தால் நாளை காலை"} {
		s := Session{Language: "hi"}
		if r := s.interpret(txt, now, nil); r.Kind != "no_promise" || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Error("conditional proposal survived")
		}
	}
	l, p := semanticIntent("सिर्फ डिस्काउंट मिलने पर ही कल सुबह चलेगा")
	if l != "hold" || p < .95 {
		t.Error("semantic uncertainty signal lost")
	}
}
