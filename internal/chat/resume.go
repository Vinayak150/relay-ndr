package chat

import (
	"relay/internal/tms"
	"time"
)

// ResumeAt invalidates expired offers before presenting a confirmation.
// The caller must persist the updated snapshot with the handle rotation.
func (s *Session) ResumeAt(now time.Time) Reply {
	if s.Options != nil {
		if s.liveOptions(now) {
			return s.choiceQuestion()
		}
		s.Options = nil
	}
	r := s.Resume()
	p := s.Pending
	if r.Text == "" || p == nil || p.Action != "reattempt" || p.Revision == 0 {
		return r
	}
	if tms.ValidSlot(now, p.Fields["date"], p.Fields["slot"]) && (s.WindowUntil == 0 || now.Unix() < s.WindowUntil) {
		return r
	}
	s.Pending = nil
	s.WindowUntil = 0
	s.InferredClock, s.DeliveryOnly = false, false
	return s.say("slot")
}

// Resume renders the saved prompt without consuming or revising the proposal.
func (s Session) Resume() Reply {
	if s.Closed || s.OptedOut || s.Taken {
		return Reply{}
	}
	p := s.Pending
	if p == nil {
		return s.Open()
	}
	if p.Revision == 0 {
		switch p.Action {
		case "reattempt":
			return s.say("slot")
		case "address":
			if p.Fields["line1"] == "" || p.Fields["landmark"] == "" {
				return s.say("address")
			}
			return s.say("pin")
		}
		return Reply{}
	}
	if p.Revision != s.Revision || p.Revision < 0 {
		return Reply{}
	}
	return s.confirmation()
}
