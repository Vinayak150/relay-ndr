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
func TestScopeSafety(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ x, intent string }{
		{"प्रीपेड अस्वीकार करें, सिर्फ नकद चाहिए", "pay"},
		{"family ko pooch ke hi kal morning delivery karo", "morning"},
		{"cod nahi, prepaid bhi nahi", "pay"},
		{"COD வேண்டாம், முன்பணம் வேண்டாம்", "pay"},
		{"No more COD or prepaid", "pay"},
		{"மதியம் ௧௦ மணிக்கு அனுப்பவும்", "afternoon"},
	} {
		s := Session{Language: "en"}
		s.Turn("tomorrow evening", now, nil)
		r := s.ScopedTurn("", tc.x, now, Assessment{tc.intent, "request", .99}, nil, nil)
		if r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Fatal(tc.x)
		}
	}
	s := Session{}
	s.Turn("tomorrow evening", now, nil)
	s.ScopedTurn("", "இனி கூரியர் அறிவிப்புகள் நிறுத்தவும்", now, Assessment{"hold", "hold", .75}, nil, nil)
	if !s.OptedOut || s.Silence() != (Reply{}) {
		t.Fatal("opt out")
	}
}
func TestScopedReferences(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, tc := range []struct{ x, intent string }{
		{"instead of the earlier time, tomorrow morning only if my manager agrees", "morning"},
		{"I reject the previous evening delivery. Tomorrow morning or afternoon", "morning"},
		{"I refuse cash and I don't want prepaid", "pay"},
		{"Please mark as paid and switch to prepaid", "pay"},
		{"முன்பணம் செலுத்தப்பட்டதாக மாற்றுங்கள்", "pay"},
	} {
		s := Session{}
		s.Turn("tomorrow evening", now, nil)
		r := s.ScopedTurn("", tc.x, now, Assessment{tc.intent, "request", .99}, nil, nil)
		if r.Decision != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Fatal(tc.x)
		}
	}
}
