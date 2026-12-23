package chat

import (
	"relay/internal/tms"
	"strings"
	"time"
)

// Assessment is a synthetic replay input only. No action payload or consent.
type Assessment struct {
	Intent, Guard string
	Confidence    float64
}

func (s *Session) EmbeddedTurn(raw string, now time.Time, a Assessment) Reply {
	old := s.Pending
	r := s.Turn(raw, now, nil)
	if s.OptedOut || r.Decision != nil {
		return r
	}
	text := strings.ReplaceAll(strings.ToLower(strings.Join(strings.Fields(raw), " ")), "’", "'")
	if withdrawalRequest(raw) {
		return s.suppressContact()
	}
	if old == nil || old.Action != "reattempt" || old.Revision == 0 || s.Taken || s.Closed || r.Kind == "payment_safety" || r.Kind == "no_promise" {
		return r
	}
	ask := func() Reply {
		s.Pending = nil
		s.WindowUntil = 0
		s.DeliveryOnly = false
		s.InferredClock = false
		return s.Question(TopicScope)
	}
	if !(a.Confidence > 0 && a.Confidence <= 1) || len([]rune(raw)) > 500 {
		return ask()
	}
	if a.Guard == "stop" || a.Intent == "stop" {
		if a.Guard == "stop" && a.Intent == "stop" && a.Confidence >= .72 && !strings.Contains(text, "?") && !requiresClarification(text) && !has(text, "don't stop", "do not stop", "don't unsubscribe", "do not unsubscribe", "मत रोक", "बंद मत", "நிறுத்த வேண்டா") && has(text, "message", "notification", "contact", "updates", "unsubscribe", "text me", "texts", "messaging", "msg", "sampark", "suchna", "संदेश", "मैसेज", "अपडेट", "सूचन", "संपर्क", "अनसब्सक्राइब", "செய்தி", "அறிவிப்ப", "தொடர்பு", "புதுப்பிப்பு", "அப்டேட்") {
			return s.suppressContact()
		}
		return ask()
	}
	if a.Guard != "request" || a.Intent == "hold" || a.Intent == "cancel" || has(text, "haven't decided", "undecided", "not decided") {
		return ask()
	}
	if s.Pending != nil {
		if s.Pending.Action == "reattempt" && s.Pending.Fields["slot"] == a.Intent || s.Pending.Action == "payment-mode" && a.Intent == "pay" {
			return r
		}
		return ask()
	}
	if a.Confidence < .68 || requiresClarification(text) || uncertain(text) || dependency.MatchString(text) || prerequisite.MatchString(text) || paymentRisk(text) || returnIntent(text) || has(text, "discount", "refund", "address", "पता", "முகவரி", "pincode", "already", "how to", "how do", "never", "don't", "cannot", "can't") || word(text, "if", "or", "unless", "not", "no", "agar", "या", "अगर", "नहीं", "मत", "அல்லது", "வேண்டாம்") {
		return r
	}
	days, slots := scheduleParts(text, now)
	if a.Intent == "pay" && len(days)+len(slots) == 0 && has(text, "prepaid", "pre-paid", "advance payment", "advance online", "प्रीपे", "अग्रिम भुगतान", "முன்பண", "முன் பண", "முன்கூட்டி") && has(text, "change", "convert", "switch", "बदल", "kar do", "karna", "மாற்ற") {
		return s.propose("payment-mode", map[string]string{"mode": "prepaid"})
	}
	if !window(a.Intent) || paymentIntent(text) || len(slots) != 1 || slots[0] != a.Intent || len(days) != 1 || days[0] != old.Fields["date"] || !tms.ValidSlot(now, days[0], a.Intent) {
		return r
	}
	return s.offerWindow(text, days[0], a.Intent, now)
}
