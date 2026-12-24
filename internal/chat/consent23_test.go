package chat

import (
	"testing"
	"time"
)

func TestM23ChannelWithdrawal(t *testing.T) {
	now := time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)
	for _, msg := range []string{"no messages please", "No more calls or messages please", "do not call or message me again", "please don't text or call me", "STOP please don't deliver tomorrow", "no further contact", "No more WhatsApp messages or calls", "STOP — I changed my mind", "STOP. Not sure about tomorrow", "मुझे कॉल या मैसेज मत करना", "இனி எனக்கு செய்தி அனுப்ப வேண்டாம்", "msg band kar do"} {
		for _, taken := range []bool{false, true} {
			s := Session{Language: "en"}
			s.Turn("tomorrow morning", now, nil)
			if taken {
				s.Takeover()
			}
			r := s.Turn(msg, now, nil)
			if !s.OptedOut || s.Pending != nil || r.Decision == nil || r.Decision.Action != "opt-out" || s.Turn("yes", now, nil) != (Reply{}) || s.Silence() != (Reply{}) {
				t.Errorf("withdrawal missed %q takeover=%v", msg, taken)
			}
		}
	}
}
func TestM23KeepChannels(t *testing.T) {
	for _, msg := range []string{"no calls before noon", "no messages today", "no messages received", "no more calls, text me instead", "do not call me tomorrow", "don't stop messages", "they said STOP", "what does STOP mean", "stop the delivery", "stop payment", "do not cancel my order"} {
		s := Session{Language: "en"}
		s.Turn(msg, time.Now(), nil)
		if s.OptedOut {
			t.Errorf("false opt-out %q", msg)
		}
	}
}
