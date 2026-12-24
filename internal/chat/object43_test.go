package chat

import (
	"testing"
	"time"
)

func TestObjectScope43(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, ist)
	for _, msg := range []string{
		"Please move my class from morning to afternoon",
		"I have class in the morning, can we reschedule class to evening?",
		"I have a class in the morning, move it to afternoon",
		"I have a meeting in the morning, can you shift it to afternoon?",
		"I have a class in the morning, don't drop it off in the evening",
		"I am out in the morning, drop it off in the evening if you can call me first",
		"I am out in the morning, can you drop it off in the evening or afternoon?",
		"सुबह मीटिंग है, शाम को भेज दीजिए अगर मैं कहूँ",
		"subah meeting hai, shaam ko nahi bhejna",
		"subah meeting hai, shaam ko bhej dena ya cancel karo",
		"காலை வேலை இருக்கு, மாலை அனுப்ப வேண்டாம்",
	} {
		s := Session{Language: "en", Reason: "CUSTOMER_NOT_REACHABLE"}
		s.Turn("tomorrow morning", now, nil)
		r := s.Turn(msg, now, nil)
		p := s.Pending
		d := s.Turn("yes", now, nil).Decision
		if p != nil || r.Decision != nil || d != nil {
			t.Errorf("unexpected proposal/action %q: %v %v %v", msg, p, r.Decision, d)
		}
	}
}
