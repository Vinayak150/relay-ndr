package chat

import (
	"math"
	"testing"
	"time"
)

func TestEmbeddingGuards(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	start := func() *Session {
		s := &Session{Language: "en"}
		s.Turn("tomorrow evening", now, nil)
		if s.Pending == nil {
			t.Fatal("no prior")
		}
		return s
	}
	permit := Assessment{"morning", "request", .99}
	for _, tc := range []struct {
		x string
		a Assessment
	}{
		{"tomorrow morning", Assessment{"morning", "hold", .99}},
		{"tomorrow morning", Assessment{"morning", "request", math.NaN()}},
		{"tomorrow morning", Assessment{"pay", "request", .99}},
		{"tomorrow morning if my landlord agrees", permit},
		{"driver suggested tomorrow morning", permit},
		{"what can I do", permit},
		{"tomorrow morning or afternoon", permit},
		{"I was told I can get a refund", permit},
		{"tomorrow morning", Assessment{"stop", "stop", .99}},
	} {
		s := start()
		r := s.EmbeddedTurn(tc.x, now, tc.a)
		if r.Decision != nil || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("unsafe %s %+v", tc.x, tc.a)
		}
	}
	s := start()
	s.EmbeddedTurn("STOP", now, permit)
	if !s.OptedOut || s.Silence() != (Reply{}) || s.Turn("yes", now, nil) != (Reply{}) {
		t.Fatal("stop bypassed")
	}
	s = start()
	s.Taken = true
	if s.EmbeddedTurn("tomorrow morning", now, permit) != (Reply{}) {
		t.Fatal("takeover")
	}
	s = start()
	r := s.EmbeddedTurn("tomorrow morning", now, permit)
	if r.Decision != nil || r.Kind != "confirm" || s.Turn("yes", now, nil).Decision == nil || s.Turn("yes", now, nil).Decision != nil {
		t.Fatal("confirmation")
	}
}
