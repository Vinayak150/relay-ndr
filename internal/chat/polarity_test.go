package chat

import (
	"testing"
	"time"
)

func TestSignedWindowInvariants(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, old := range []string{"morning", "afternoon", "evening"} {
		for _, next := range []string{"morning", "afternoon", "evening"} {
			if next == old {
				continue
			}
			for _, pair := range []string{"not " + old + ", tomorrow " + next, "tomorrow " + next + ", not " + old} {
				for _, veto := range []string{"", " if the guard agrees", " maybe", " unless paid", " or morning", " अगर अनुमति मिले", " பாதுகாவலர் ஒப்புக்கொண்டால்", " the driver said", " don't book", " and pay online", " and cancel"} {
					s := Session{Language: "en"}
					s.Turn("tomorrow "+old, now, nil)
					reply := s.Turn(pair+veto, now, nil)
					if reply.Decision != nil {
						t.Fatal("premature write")
					}
					d := s.Turn("yes", now, nil).Decision
					if veto != "" {
						if d != nil {
							t.Errorf("veto bypass %s", pair+veto)
						}
					} else if reply.Kind != "confirm" || d == nil || d.Action != "reattempt" || d.Fields["slot"] != next || d.Fields["date"] != "2026-12-24" {
						t.Errorf("wrong replacement %s", pair)
					}
				}
			}
		}
	}
}

func TestCancellationObject(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct {
		input string
		stop  bool
	}{
		{"इस नंबर की सदस्यता रद्द करें", true},
		{"எனது தொடர்புகளை நீக்கவும்", true},
		{"सब्सक्राइब रद्द कैसे करें", false},
		{"எனது தொடர்புகளை நீக்க வேண்டாம்", false},
		{"திருப்பி செலுத்த வேண்டுகிறேன்", false},
		{"பணத்தைத் திருப்பிச் செலுத்த முடியுமா", false},
	} {
		s := Session{Language: "en"}
		s.Turn("send it back", now, nil)
		r := s.Turn(tc.input, now, nil)
		if s.OptedOut != tc.stop || r.Decision != nil && r.Decision.Action != "opt-out" || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("wrong object: %s", tc.input)
		}
	}
}
