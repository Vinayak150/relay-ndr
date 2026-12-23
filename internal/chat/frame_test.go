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
