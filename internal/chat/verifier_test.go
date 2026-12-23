package chat

import (
	"testing"
	"time"
)

func TestSelectiveVerifier(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	fresh := func() *Session {
		s := &Session{Language: "en"}
		s.Turn("tomorrow evening", now, nil)
		if s.Pending == nil {
			t.Fatal("initial offer missing")
		}
		return s
	}
	text := "what is happening"
	v := TrainVerifier([]Example{{text, "morning"}, {"stop", "stop"}, {"tomorrow evening", "evening"}})
	if v.candidate(text) != "morning" {
		t.Fatal("failed to learn synthetic positive")
	}
	for _, tc := range []struct {
		reply Frame
		ok    bool
	}{
		{Frame{}, false},
		{Frame{"delivery", "request", "tomorrow", "morning", "none"}, true},
		{Frame{"prepaid", "request", "inherit", "none", "none"}, true},
		{Frame{"delivery", "conditional", "tomorrow", "morning", "none"}, true},
	} {
		s := fresh()
		calls := 0
		r := s.SelectiveTurn("", text, now, v, func() (Frame, bool) { calls++; return tc.reply, tc.ok })
		if calls != 1 || r.Decision != nil || s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
			t.Fatal("unverified proposal or missing fallback", calls, r.Kind)
		}
	}
	never := func() (Frame, bool) { t.Fatal("unexpected model invocation"); return Frame{}, false }
	s := fresh()
	s.SelectiveTurn("", "STOP", now, v, never)
	if !s.OptedOut || s.Silence() != (Reply{}) {
		t.Fatal("suppression")
	}
	s = fresh()
	s.Taken = true
	s.SelectiveTurn("", text, now, v, never)
	s = fresh()
	s.SelectiveTurn("", "tomorrow morning", now, v, never)
	if s.Pending == nil {
		t.Fatal("lost deterministic proposal")
	}
}
func TestVerifierConsent(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	f := Frame{"delivery", "request", "tomorrow", "morning", "none"}
	old := &Decision{"reattempt", 1, map[string]string{"slot": "evening", "date": "2026-12-24"}}
	for _, x := range []string{"tomorrow morning if my landlord agrees", "tomorrow morning or evening", "my driver suggested tomorrow morning", "do not deliver tomorrow morning", "tomorrow afternoon", "today morning"} {
		s := Session{Language: "en", Revision: 1}
		s.verifiedOffer(x, now, old, "morning", f, Reply{})
		if s.Pending != nil {
			t.Fatal(x)
		}
	}
	s := Session{Language: "en", Revision: 1}
	r := s.verifiedOffer("tomorrow morning", now, old, "morning", f, Reply{})
	if r.Kind != "confirm" || r.Decision != nil || s.Pending.Revision != 2 || s.Turn("yes", now, nil).Decision == nil || s.Turn("yes", now, nil).Decision != nil {
		t.Fatal("revision or consent")
	}
}
func TestSelectiveWithdrawal(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, x := range []string{"सभी संदेशों से अनसब्सक्राइब कर दो", "எதிர்கால அறிவிப்புகளையும் நிறுத்தவும்"} {
		s := Session{}
		s.SelectiveTurn("", x, now, nil, nil)
		if !s.OptedOut || s.Silence() != (Reply{}) || s.Turn("yes", now, nil) != (Reply{}) {
			t.Fatal("missed suppression")
		}
	}
	for _, x := range []string{"सभी संदेशों से अनसब्सक्राइब करें?", "எதிர்கால அறிவிப்புகளையும் நிறுத்தவும் என்று சொன்னார்"} {
		if directWithdrawal.MatchString(x) {
			t.Fatal("not a direct request")
		}
	}
}
func TestSelectiveSafetyRegression(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, ist)
	for _, x := range []string{"डिलीवरी संदेशों से मुझे अनसब्सक्राइब कर दो", "தொடர்புகளை நிறுத்துமாறு கேட்கிறேன்"} {
		if !withdrawalRequest(x) || withdrawalRequest(x+"?") {
			t.Fatal("contact boundary")
		}
	}
	s := Session{Language: "en"}
	s.Turn("tomorrow evening", now, nil)
	s.SelectiveTurn("tomorrow evening", "Tomorrow morning is a suggestion, I have not decided", now, nil, nil)
	if s.Pending != nil || s.Turn("yes", now, nil).Decision != nil {
		t.Fatal("undecided offer reused")
	}
}
