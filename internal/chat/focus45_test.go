package chat

import (
	"testing"
	"time"
)

func TestInheritedDate45(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ lang, from, to, msg string }{
		{"hi", "afternoon", "morning", "दोपहर में व्यस्त हूँ, सुबह बेहतर रहेगा"},
		{"ta", "afternoon", "evening", "மதியம் வெளியே இருப்பேன், மாலை அனுப்பவும்"},
		{"hi", "morning", "evening", "सुबह में व्यस्त हूँ, शाम बेहतर रहेगा"},
		{"ta", "evening", "morning", "மாலை வெளியே இருப்பேன், காலை அனுப்பவும்"},
	} {
		for _, suffix := range []string{"", " नहीं", " नहीं चाहिए", " अगर मैं कहूँ", " कल नहीं", " முடியாது", " வேண்டாம்", " not", " if approved", " or cancel", " after 7", " next week", " STOP"} {
			s := Session{Language: tc.lang, Reason: "CUSTOMER_NOT_REACHABLE"}
			s.Turn("tomorrow "+tc.from, now, nil)
			date, rev := s.Pending.Fields["date"], s.Revision
			if suffix != "" {
				if got := focus21(tc.msg+suffix, s.Pending, now); got != "" {
					t.Errorf("accepted suffix %q", suffix)
				}
				r := s.Turn(tc.msg+suffix, now, nil)
				if r.Decision != nil || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
					t.Errorf("unsafe %s %s %q", tc.lang, tc.from, suffix)
				}
				continue
			}
			r := s.Turn(tc.msg, now, nil)
			if r.Decision != nil || s.Pending == nil || s.Pending.Fields["date"] != date || s.Pending.Fields["slot"] != tc.to || s.Pending.Revision <= rev {
				t.Errorf("proposal %s %s", tc.lang, tc.from)
				continue
			}
			d := s.Turn(map[string]string{"hi": "हाँ", "ta": "ஆம்"}[tc.lang], now, nil).Decision
			if d == nil || d.Action != "reattempt" || d.Fields["slot"] != tc.to || d.Fields["date"] != date {
				t.Error("confirmation", tc.lang)
			}
		}
	}
}
