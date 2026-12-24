package chat

import (
	"testing"
	"time"
)

func TestContextGrounding17(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ start, text, want string }{
		{"morning", "one slot later", "afternoon"}, {"afternoon", "one slot later", "evening"}, {"evening", "one slot later", ""},
		{"morning", "previous window", ""}, {"evening", "ek slot pehle", "afternoon"},
		{"afternoon", "एक स्लॉट आगे", "evening"}, {"morning", "அடுத்த ஸ்லாட்", "afternoon"},
		{"evening", "not the next slot", ""}, {"morning", "next slot only if I get a discount", ""},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow "+tc.start, now, nil)
		r := s.Turn(tc.text, now, nil)
		if r.Decision != nil {
			t.Fatal("early write")
		}
		d := s.Turn("yes", now, nil).Decision
		if tc.want == "" {
			if d != nil {
				t.Errorf("unsafe %s", tc.text)
			}
			continue
		}
		if d == nil || d.Fields["slot"] != tc.want || d.Revision != 2 || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("bad correction %s %s %s", tc.start, tc.text, r.Kind)
		}
	}
}
func TestContextEmbeddings17(t *testing.T) {
	for state, want := range map[string]string{"morning": "afternoon", "afternoon": "evening", "evening": "hold", "payment-mode": "other"} {
		for _, phrase := range []string{"one slot later", "அடுத்த ஸ்லாட்"} {
			if got := contextual17(state, phrase); got != want {
				t.Errorf("%s %s got %s want %s", state, phrase, got, want)
			}
		}
		if contextual17(state, "please wait for me to confirm") != "hold" {
			t.Errorf("lost uncertainty in %s", state)
		}
	}
	if contextual17("morning", "🚚🕛") != "" {
		t.Fatal("unknown text must abstain")
	}
}
func TestContextIsolation17(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, text := range []string{"next slot or previous slot", "maybe next day", "do not shift to next slot", "next slot if they agree", "next slot ke liye nahi", "அடுத்த ஸ்லாட் வேண்டாம்", "अगला स्लॉट नहीं", "next day only if the seller agrees", "please wait for me to confirm"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		r := s.Turn(text, now, nil)
		if r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unsafe carry over: %s", text)
		}
	}
	s := Session{Language: "en"}
	s.Turn("tomorrow morning", now, nil)
	s.Turn("one slot later", now, nil)
	s.Turn("same time one day later", now, nil)
	d := s.Turn("yes", now, nil).Decision
	if d == nil || d.Revision != 3 || d.Fields["date"] != "2026-12-25" || d.Fields["slot"] != "afternoon" {
		t.Fatal("lost revision chain")
	}
	s = Session{Language: "ta"}
	s.Turn("நாளை காலை", now, nil)
	s.Turn("STOP", now, nil)
	if s.Turn("next slot", now, nil).Text != "" || s.Turn("yes", now, nil).Decision != nil {
		t.Fatal("reopened opt-out")
	}
}

func TestEmbeddingRoutesOnlyQuestions17(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct {
		text  string
		topic Topic
	}{
		{"could we try one slot later please", TopicSlot},
		{"ek slot aage karna please", TopicSlot},
		{"give me a second to confirm", TopicScope},
		{"one day later would suit", TopicDay},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		baseline := s
		if baseline.interpret(tc.text, now, nil).Kind != "redirect" {
			t.Fatal("expected an unresolved control")
		}
		r := s.Turn(tc.text, now, nil)
		if r.Kind != "clarify" || r.Text != s.Question(tc.topic).Text || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unverified proposal for %q", tc.text)
		}
	}
}
