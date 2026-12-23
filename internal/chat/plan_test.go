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

func TestReportAndScope(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, text := range []string{"Instead of morning, cancel if possible", "tomorrow evening instead of morning unless I call", "afternoon instead of evening", "someone advised me to cancel", "रद्द करने की सलाह मिली", "திருப்பி அனுப்ப ஆலோசனை வேண்டும்"} {
		s := Session{}
		s.Turn("tomorrow morning", now, nil)
		s.Turn(text, now, nil)
		if s.Turn("yes", now, nil).Decision != nil {
			t.Error(text)
		}
	}
}

func TestLocalClockAndOptOut(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, text := range []string{"Stop all messages—now", "I’m opting out of contacts—permanently", "அறிவிப்புகளை நிறுத்துங்கள்"} {
		s := Session{}
		if s.Turn(text, now, nil).Kind != "opt_out" || !s.OptedOut {
			t.Error(text)
		}
	}
	for _, text := range []string{"நாளை 6:35 மணி பிற்பகல் டெலிவரி", "நாளை ௬:௧௦ மணி பிற்பகல் டெலிவரி"} {
		s := Session{}
		s.Turn(text, now, nil)
		if s.Pending == nil || s.Pending.Fields["slot"] != "evening" {
			t.Error(text)
		}
	}
	s := Session{}
	s.Turn("நாளை காலை 6:45 மணி பிற்பகல் டெலிவரி", now, nil)
	if s.Turn("ஆம்", now, nil).Decision != nil {
		t.Fatal("conflicting dayparts")
	}
}

func TestConditionsWithoutPaymentKeyword(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, text := range []string{"कल सुबह डिलीवरी भुगतान होने पर ही", "பணம் செலுத்தப்பட்டால் மட்டுமே நாளை காலை விநியோகிக்கவும்", "the seller wants to cancel", "i've changed my mind and want delivery tomorrow morning only if paid"} {
		s := Session{}
		s.Turn("return it", now, nil)
		s.Turn(text, now, nil)
		if s.Turn("yes", now, nil).Decision != nil {
			t.Error(text)
		}
	}
}
