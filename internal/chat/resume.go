package chat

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
