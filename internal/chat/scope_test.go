package chat

import (
	"testing"
	"time"
)

func TestScopeContrasts(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, c := range []struct{ x, intent, want string }{
		{"நாளை காலை ௯ மணிக்கு அனுப்பவும்", "morning", "morning"},
		{"நாளை மதியம் இரண்டு மணிக்கு அனுப்பவும்", "afternoon", "afternoon"},
		{"நாளை மதியம் 10 மணிக்கு அனுப்பவும்", "morning", ""},
		{"நாளை காலை 6 மணிக்கு", "morning", ""},
		{"நாளை மாலை 9 AM", "evening", ""},
		{"kal shaam nahi, kal subah delivery chahiye", "morning", "morning"},
		{"kal subah nahi, kal shaam bhi nahi", "morning", ""},
		{"kal subah nahi chahiye", "morning", ""},
		{"kal shaam nahi, kal subah agar permission mile", "morning", ""},
		{"prepaid nahi, COD chahiye", "pay", ""},
		{"no COD, please switch to prepaid", "pay", "pay"},
		{"COD nahi, prepaid kar do", "pay", "pay"},
		{"don't switch from COD to prepaid", "pay", ""},
		{"was it already prepaid?", "pay", ""},
		{"don't convert prepaid to COD", "pay", ""},
		{"prepaid வேண்டாம்", "pay", ""},
		{"switch to prepaid if the seller agrees", "pay", ""},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow evening", now, nil)
		r := s.ScopedTurn("tomorrow evening", c.x, now, Assessment{c.intent, "request", .99}, nil, nil)
		if r.Decision != nil {
			t.Errorf("premature %s", c.x)
		}
		d := s.Turn("yes", now, nil).Decision
		got := ""
		if d != nil {
			got = d.Action
			if got == "reattempt" {
				got = d.Fields["slot"]
			} else if got == "payment-mode" {
				got = "pay"
			}
		}
		if got != c.want || s.Turn("yes", now, nil).Decision != nil {
			t.Errorf("%s got %q want %q", c.x, got, c.want)
		}
	}
}
