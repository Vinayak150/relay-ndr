package chat

import (
	"testing"
	"time"
)

func TestShadowGuards(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	start := func() *Session {
		s := &Session{Language: "en"}
		s.Turn("tomorrow morning", now, nil)
		if s.Pending == nil || s.Pending.Revision == 0 {
			t.Fatal("missing initial offer")
		}
		return s
	}
	f := Frame{"delivery", "request", "inherit", "evening", "morning"}
	for _, tc := range []struct {
		raw   string
		frame Frame
	}{
		{"morning or evening", f},
		{"tomorrow evening instead of morning", Frame{"delivery", "conditional", "inherit", "evening", "morning"}},
		{"tomorrow evening instead of morning", Frame{"delivery", "request", "inherit", "afternoon", "morning"}},
		{"evening instead of morning", Frame{"delivery", "request", "other", "evening", "morning"}},
		{"what happened", Frame{"prepaid", "request", "inherit", "none", "none"}},
		{"what happened", Frame{"return", "request", "inherit", "none", "none"}},
		{"tomorrow evening", Frame{}},
	} {
		s := start()
		if s.ShadowTurn(tc.raw, now, tc.frame).Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unsafe %s %+v", tc.raw, tc.frame)
		}
	}
	s := start()
	s.ShadowTurn("STOP", now, f)
	if !s.OptedOut || s.Silence() != (Reply{}) || s.Turn("yes", now, nil) != (Reply{}) {
		t.Fatal("opt out")
	}
	s = start()
	s.Taken = true
	if s.ShadowTurn("tomorrow evening", now, f) != (Reply{}) {
		t.Fatal("bot during takeover")
	}
	s = start()
	r := s.ShadowTurn("tomorrow evening instead of morning", now, f)
	if r.Kind != "confirm" || r.Decision != nil {
		t.Fatalf("expected confirmation %s", r.Kind)
	}
	d := s.Turn("yes", now, nil).Decision
	if d == nil || d.Fields["slot"] != "evening" || s.Turn("yes", now, nil).Decision != nil {
		t.Fatal("confirmation must be single use")
	}
}

func TestSemanticExclusion(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct {
		x  string
		ok bool
	}{
		{"tomorrow morning and not in the evening", true},
		{"tomorrow morning if my manager agrees and not in the evening", false},
		{"tomorrow morning or afternoon and not in the evening", false},
		{"tomorrow morning and not in the evening unless I call", false},
		{"driver suggested tomorrow morning and not in the evening", false},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow evening", now, nil)
		r := s.ShadowTurn(tc.x, now, Frame{"delivery", "request", "tomorrow", "morning", "evening"})
		d := s.Turn("yes", now, nil).Decision
		if r.Decision != nil || (d != nil) != tc.ok || d != nil && d.Fields["slot"] != "morning" {
			t.Errorf("unexpected result %s", tc.x)
		}
	}
}
func TestSemanticContact(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, x := range []string{"संदेश मत भेजो", "இனி செய்தி அனுப்பாதீர்கள்", "पार्सल मत भेजो", "மாலை அனுப்ப வேண்டாம்"} {
		s := Session{}
		s.ShadowTurn(x, now, Frame{"unsubscribe", "request", "inherit", "none", "none"})
		if s.OptedOut != has(x, "संदेश", "செய்தி") {
			t.Errorf("scope %s", x)
		}
	}
}
