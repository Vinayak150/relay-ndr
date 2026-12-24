package chat

import (
	"testing"
	"time"
)

func TestConsent18(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, txt := range []string{
		"Tomorrow evening is tentative, don't commit yet",
		"Tomorrow morning might be possible, check with Dad",
		"Pehle pooch ke kal shaam confirm karunga",
		"कल शाम घर पर पूछकर बताऊँगा",
		"நாளை மாலை இன்னும் உறுதி இல்லை",
		"cancel my morning slot, don't cancel my order",
		"move to prepaid only after I confirm with family",
		"do not book next slot without asking",
		"please wait for approval before switching to prepaid",
		"one hour later", "एक घंटा पहले", "ஒரு மணி நேரம் கழித்து",
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow afternoon", now, nil)
		r := s.Turn(txt, now, nil)
		if r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unresolved consent accepted: %s", txt)
		}
	}
}
func TestPredict18(t *testing.T) {
	for text, want := range map[string]string{"tomorrow evening": "evening", "कल सुबह": "morning", "kal shaam": "evening", "நாளை மதியம்": "afternoon", "I have yet to decide": "hold", "अभी सोच रहा हूँ": "hold", "घर पर पूछकर बताऊंगा": "hold"} {
		y, p := predict18(text)
		if y != want || !(p > 0 && p <= 1) {
			t.Errorf("%q %s %f", text, y, p)
		}
	}
	if y, p := predict18("📦"); y != "" || p != 0 {
		t.Fatal("unsupported input did not abstain")
	}
}
func TestLearnedClarification18(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, text := range []string{"I have yet to decide", "अभी सोच रहा हूँ", "ghar pe baat karke bolunga"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		if r := s.Turn(text, now, nil); r.Kind != "clarify" || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("bad clarification %q %s", text, r.Kind)
		}
	}
}

func TestConditionalAction18(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, text := range []string{"switch to prepaid only after I confirm", "कल सुबह अनुमति के बाद", "kal shaam confirm karne ke baad", "நாளை காலை உறுதி செய்த பிறகு"} {
		for _, init := range []string{"", "tomorrow morning", "switch to prepaid"} {
			s := Session{Language: "en"}
			if init != "" {
				s.Turn(init, now, nil)
			}
			r := s.Turn(text, now, nil)
			if r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
				t.Errorf("unsafe conditional %q", text)
			}
		}
	}
}

func TestScope18(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, text := range []string{"Please disable future delivery updates", "आगे के सभी संदेश बंद करें", "இனி செய்திகளை நிறுத்தவும்"} {
		s := Session{Language: "en", Taken: true}
		r := s.Turn(text, now, nil)
		if r.Decision == nil || r.Decision.Action != "opt-out" || !s.OptedOut || s.Silence().Text != "" {
			t.Error("missed contact withdrawal", text)
		}
	}
	for _, text := range []string{"please don't block delivery texts", "how do I block future messages?", "remove old notifications", "if I can't accept it, send it back", "no thanks, return it to sender only after I confirm", "one slot later unless it costs more", "दो स्लॉट बाद", "one day earlier please", "block the parcel, not the messages"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		r := s.Turn(text, now, nil)
		if r.Decision != nil || s.OptedOut || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unsafe inference %q", text)
		}
	}
}

func TestNoImplicitCarry18(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, txt := range []string{"can you move the time earlier today", "आज का स्लॉट पहले कर दो", "aaj ka slot pehle kar sakte ho", "இன்று அடுத்த ஸ்லாட்டுக்கு மாற்றவும்", "move my slot to tomorrow"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow afternoon", now, nil)
		if r := s.Turn(txt, now, nil); r.Decision != nil || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Error("stale proposal", txt)
		}
	}
}

func TestExplicitPreservation18(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	s := Session{Language: "en"}
	s.Turn("tomorrow afternoon", now, nil)
	r := s.Turn("Could we shift the delivery to the next day while keeping the same time window?", now, nil)
	if r.Kind != "confirm" || r.Decision != nil || s.Pending == nil || s.Pending.Fields["date"] != "2026-12-25" || s.Pending.Fields["slot"] != "afternoon" {
		t.Fatal("lost explicit carry-over")
	}
}
