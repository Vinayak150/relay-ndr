package chat

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSeparateGoals(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, q := range []string{"Please deliver tomorrow at 16:20 and switch to prepaid", "Online pay karna hai, delivery kal shaam ko", "कल शाम डिलीवरी और ऑनलाइन भुगतान", "நாளை மாலை டெலிவரி செய்யவும், ஆன்லைனில் செலுத்த வேண்டும்"} {
		s := Session{}
		s.Turn("prepaid", now, nil)
		r := s.Turn(q, now, nil)
		if !s.DeliveryOnly || r.Kind != "confirm" || r.Decision != nil {
			t.Errorf("no scoped proposal: %s %v", q, r)
			continue
		}
		data, _ := json.Marshal(s)
		var restored Session
		if json.Unmarshal(data, &restored) != nil || restored.Resume() != r {
			t.Fatal("lost scope")
		}
		d := restored.Turn("yes", now, nil).Decision
		if d == nil || d.Action != "reattempt" || d.Fields["mode"] != "" || restored.Turn("yes", now, nil).Decision != nil {
			t.Fatal("cross-goal authorization")
		}
	}
	for _, q := range []string{"deliver tomorrow at 9am only if prepaid", "delivery kal 7pm sirf prepaid", "tomorrow 7pm delivery once paid online", "delivery tomorrow evening after UPI", "pay online, tomorrow delivery 2pm or 7pm", "कल शाम डिलीवरी पहले ऑनलाइन भुगतान", "நாளை மாலை டெலிவரி ஆன்லைன் பணம் செலுத்திய பிறகு", "tomorrow 10am delivery and cancel", "prepaid delivery tomorrow if the payment succeeds"} {
		s := Session{}
		s.Turn("prepaid", now, nil)
		s.Turn(q, now, nil)
		if d := s.Turn("yes", now, nil).Decision; d != nil {
			t.Error(q, d)
		}
	}
}
func TestRelativeDayAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct {
		q string
		h int
	}{{"இன்று காலை 9 மணிக்கு", 9}, {"இன்று மாலை 7 மணிக்கு", 19}, {"இன்று பிற்பகல் 2 மணிக்கு", 14}} {
		s := Session{}
		s.Turn("prepaid", now, nil)
		r := s.Turn(tc.q, now, nil)
		if tc.h <= now.Hour() {
			if s.Turn("yes", now, nil).Decision != nil {
				t.Error("stale")
			}
			continue
		}
		if !strings.Contains(r.Text, "2026-12-23") {
			t.Error("changed day", r)
		}
		if s.Turn("yes", now.Add(time.Duration(tc.h-now.Hour())*time.Hour), nil).Decision != nil {
			t.Error("expired")
		}
	}
	for _, x := range []string{"tomorrow delivery at 8:00", "tomorrow delivery at 7:30", "tomorrow delivery at 9:00 pm", "tomorrow delivery at 9:00 or 8:00"} {
		s := Session{}
		s.Turn("tomorrow", now, nil)
		s.Turn(x, now, nil)
		if s.Turn("yes", now, nil).Decision != nil {
			t.Error("ambiguous", x)
		}
	}
}
