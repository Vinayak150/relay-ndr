package chat

import (
	"testing"
	"time"
)

func TestTemporalComposition(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for x, want := range map[string]string{
		"tomorrow 11:45 am": "morning", "कल १४:२०": "afternoon", "நாளை ௧௯:௧௫": "evening", "kal 6 p.m.": "evening", "tomorrow 8:30": "", "tomorrow 18:70": "", "tomorrow 1 am": "", "tomorrow after 7pm": "", "tomorrow 8-9pm": "", "tomorrow 14:30 morning": "", "tomorrow 9 AM or 10 AM": "", "tomorrow 6 pm cancel it": "", "tomorrow 9am and pay online": "", "tomorrow morning 9 PM": "", "tomorrow 9:00 pm": "", "tomorrow 09:01": "morning", "tomorrow 12 pm": "afternoon", "tomorrow 12 am": "", "tomorrow 17:30": "evening"} {
		s := Session{Language: "en"}
		s.Turn("prepaid", now, nil)
		r := s.Turn(x, now, nil)
		if r.Decision != nil {
			t.Fatal("early action", x)
		}
		got := s.Turn("yes", now, nil).Decision
		if want == "" {
			if got != nil {
				t.Errorf("%s unexpected %v", x, got)
			}
			continue
		}
		if got == nil || got.Fields["slot"] != want || got.Fields["date"] != "2026-12-24" {
			t.Errorf("%s expected %s, got %v", x, want, got)
		}
	}
}
