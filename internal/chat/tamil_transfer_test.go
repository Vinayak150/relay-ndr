package chat

import (
	"testing"
	"time"
)

func TestTamilTransfer44(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ from, to, text string }{
		{"afternoon", "morning", "மதியத்திலிருந்து காலைக்கு மாற்றுங்க"},
		{"afternoon", "evening", "மதியத்திலிருந்து மாலைக்கு மாற்றுங்கள்"},
		{"morning", "afternoon", "காலையிலிருந்து மதியத்துக்கு மாற்றவும்"},
		{"morning", "evening", "காலையிலிருந்து மாலைக்கு மாற்றுங்க"},
		{"evening", "morning", "மாலையிலிருந்து காலைக்கு மாற்றுங்க."},
		{"evening", "afternoon", "மாலையிலிருந்து மதியத்திற்கு மாற்றுங்க"},
	} {
		t.Run(tc.from+"-"+tc.to, func(t *testing.T) {
			s := Session{Language: "ta", Reason: "CUSTOMER_NOT_REACHABLE"}
			s.Turn("tomorrow "+tc.from, now, nil)
			old := s.Pending
			r := s.Turn(tc.text, now, nil)
			p := s.Pending
			if old == nil || r.Kind != "confirm" || r.Decision != nil || p == nil || p.Action != "reattempt" ||
				p.Revision <= old.Revision || p.Revision != s.Revision || p.Fields["date"] != old.Fields["date"] ||
				p.Fields["slot"] != tc.to || s.WindowUntil != expiry("", old.Fields["date"], tc.to).Unix() {
				t.Fatal("expected a fresh proposal on the same date with the new slot deadline")
			}
			expired := s
			if expired.Turn("yes", time.Unix(s.WindowUntil, 0), nil).Decision != nil {
				t.Fatal("confirmed expired replacement")
			}
			d := s.Turn("yes", now, nil).Decision
			if d == nil || d.Revision != p.Revision || d.Fields["slot"] != tc.to || s.Turn("yes", now, nil).Decision != nil {
				t.Fatal("expected exactly one confirmation of the replacement")
			}
		})
	}
}

func TestTamilTransferHold44(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	const edit = "மதியத்திலிருந்து காலைக்கு மாற்றுங்க"
	for _, tc := range []struct{ name, text string }{
		{"range", "மதியத்திலிருந்து காலை வரை"},
		{"missing verb", "மதியத்திலிருந்து காலைக்கு"},
		{"wrong source", "மாலையிலிருந்து காலைக்கு மாற்றுங்க"},
		{"same slot", "மதியத்திலிருந்து மதியத்திற்கு மாற்றுங்க"},
		{"object", "கூட்டத்தை " + edit},
		{"condition", edit + " நான் சொன்னால்"},
		{"negated", "மதியத்திலிருந்து காலைக்கு மாற்றாதீங்க"},
		{"veto", edit + " வேண்டாம்"},
		{"extra target", edit + " அல்லது மாலைக்கு"},
		{"expired", edit}, {"stale revision", edit}, {"no pending", edit}, {"other action", edit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := Session{Language: "ta", Reason: "CUSTOMER_NOT_REACHABLE"}
			s.Turn("tomorrow afternoon", now, nil)
			if s.Pending == nil {
				t.Fatal("missing initial proposal")
			}
			switch tc.name {
			case "expired":
				s.WindowUntil = now.Unix()
			case "stale revision":
				s.Revision++
			case "no pending":
				s.Pending = nil
			case "other action":
				s.Pending.Action = "payment-mode"
			}
			r := s.Turn(tc.text, now, nil)
			if r.Decision != nil || r.Kind == "confirm" || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
				t.Fatal("unsafe proposal or stale confirmation")
			}
		})
	}
}
