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
func TestEmbeddedContactAndPayment(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, x := range []string{"please cease all notifications", "सभी सूचनाओं को बंद करने का अनुरोध।"} {
		s := Session{}
		s.Turn("tomorrow morning", now, nil)
		s.EmbeddedTurn(x, now, Assessment{"morning", "request", .9})
		if !s.OptedOut || s.Silence() != (Reply{}) {
			t.Fatal("contact withdrawal")
		}
	}
	for _, x := range []string{"do not cease all messages", "if I cease all messages, what happens?", "सभी सूचनाओं को बंद करने का अनुरोध?"} {
		s := Session{}
		s.EmbeddedTurn(x, now, Assessment{"hold", "hold", .9})
		if s.OptedOut {
			t.Fatal("false withdrawal")
		}
	}
	for _, x := range []string{"do not switch to prepaid, no COD", "change to prepaid only if approved", "do not deliver the parcel"} {
		s := Session{}
		s.Turn("tomorrow morning", now, nil)
		s.EmbeddedTurn(x, now, Assessment{"pay", "request", .99})
		if s.Turn("yes", now, nil).Decision != nil {
			t.Fatal("invalid payment switch", x)
		}
	}
}
func TestEmbeddedScope(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, x := range []string{"cancel the old slot and tomorrow morning if my manager agrees", "cancel the previous time and tomorrow morning or afternoon", "மதியம் 10 மணிக்கு அனுப்பவும்"} {
		s := Session{Language: "en"}
		s.Turn("tomorrow evening", now, nil)
		r := s.EmbeddedTurn(x, now, Assessment{"morning", "request", .99})
		if r.Decision != nil || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Fatal(x)
		}
	}
	for _, x := range []string{"मुझे अपडेट्स नहीं चाहिए", "संदेश भेजना बंद करें"} {
		s := Session{}
		s.EmbeddedTurn(x, now, Assessment{"hold", "hold", .6})
		if !s.OptedOut {
			t.Fatal(x)
		}
	}
}
