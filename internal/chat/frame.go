package chat

import (
	"relay/internal/tms"
	"strings"
	"time"
)

// Frame describes customer meaning. It cannot represent an authorization,
// payload, shipment identifier, price, address or a carrier command.
type Frame struct{ Intent, Stance, Day, Want, Avoid string }

func window(v string) bool { return v == "morning" || v == "evening" || v == "afternoon" }

// ShadowTurn is for offline differential evaluation only. The deterministic
// session always processes the original text first, including STOP, policy,
// existing confirmations and takeover. No model response executes an action.
func (s *Session) ShadowTurn(raw string, now time.Time, f Frame) Reply {
	prior := s.Pending
	reply := s.Turn(raw, now, nil)
	if reply.Decision != nil || s.OptedOut || s.Taken || s.Closed || prior == nil || prior.Action != "reattempt" || prior.Revision == 0 {
		return reply
	}
	if reply.Kind == "payment_safety" || reply.Kind == "no_promise" {
		return reply
	}
	ask := func(topic Topic) Reply {
		s.Pending = nil
		s.WindowUntil = 0
		s.InferredClock = false
		s.DeliveryOnly = false
		return s.Question(topic)
	}
	if f.Stance != "request" || f.Intent == "unsubscribe" || f.Intent == "none" {
		return ask(TopicScope)
	}
	// Veto disagreement. In particular, never create a financial action or
	// return that the unmodified policy did not itself propose.
	if s.Pending != nil && s.Pending.Revision > 0 {
		switch s.Pending.Action {
		case "payment-mode":
			if f.Intent == "prepaid" && f.Want == "none" && f.Avoid == "none" {
				return reply
			}
			return ask(TopicPayment)
		case "rto":
			if f.Intent == "return" && f.Want == "none" && f.Avoid == "none" {
				return reply
			}
			return ask(TopicScope)
		case "reattempt":
			if f.Intent != "delivery" || f.Want != s.Pending.Fields["slot"] || f.Avoid == f.Want {
				return ask(TopicSlot)
			}
			if f.Day == "inherit" && s.Pending.Fields["date"] == prior.Fields["date"] {
				return reply
			}
			off := 0
			if f.Day == "tomorrow" {
				off = 1
			} else if f.Day != "today" {
				return ask(TopicDay)
			}
			if now.In(ist).AddDate(0, 0, off).Format(time.DateOnly) != s.Pending.Fields["date"] {
				return ask(TopicDay)
			}
			return reply
		default:
			return reply
		}
	}
	if f.Intent != "delivery" || !window(f.Want) || f.Want == f.Avoid || f.Avoid != prior.Fields["slot"] {
		return reply
	}
	// Additional proposals are limited to a grounded, same-day two-window
	// contrast. A condition, a reported suggestion or a payment always vetoes.
	text := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	if len([]rune(text)) > 600 || requiresClarification(text) || uncertain(text) || dependency.MatchString(text) || prerequisite.MatchString(text) || paymentIntent(text) || returnIntent(text) || has(text, "address", "landmark", "pincode", "முகவரி", "पता") {
		return ask(TopicScope)
	}
	if !has(text, "instead", "rather than", "replace ", "switch ", "change ", "की जगह", "की बजाय", "के बजाय", "ki jagah", "ke badle", "பதிலாக", "மாற்றி") {
		return ask(TopicSlot)
	}
	days, slots := scheduleParts(text, now)
	date := prior.Fields["date"]
	if len(days) > 1 || len(days) == 1 && days[0] != date || f.Day != "inherit" && f.Day != "tomorrow" || f.Day == "tomorrow" && date != now.In(ist).AddDate(0, 0, 1).Format(time.DateOnly) {
		return ask(TopicDay)
	}
	if len(slots) != 2 || !(slots[0] == f.Want && slots[1] == f.Avoid || slots[1] == f.Want && slots[0] == f.Avoid) || !tms.ValidSlot(now, date, f.Want) {
		return ask(TopicSlot)
	}
	return s.offerWindow(text, date, f.Want, now)
}
