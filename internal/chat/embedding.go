package chat

import (
	"regexp"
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
	return s.CheckedTurn("", raw, now, a, nil, nil)
}

var ceaseContact = regexp.MustCompile(`(?:^|[,;.] |i need you to |please )cease (?:all |further )?(?:messages|notifications|contact|updates)(?: from (?:the )?courier)?(?:[,.!]|$)`)

// CheckedTurn keeps the existing selective policy for slot extraction.
// Only the semantic safety vote can veto, never authorize, a write.
func (s *Session) CheckedTurn(previous, raw string, now time.Time, a Assessment, v *Verifier, infer func() (Frame, bool)) Reply {
	old := s.Pending
	r := s.SelectiveTurn(previous, raw, now, v, infer)
	if s.OptedOut || r.Decision != nil {
		return r
	}
	text := strings.ReplaceAll(strings.ToLower(strings.Join(strings.Fields(raw), " ")), "’", "'")
	if hindiNoUpdates.MatchString(text) || hindiCease.MatchString(text) || ceaseContact.MatchString(text) && !has(text, "?", "do not", "don't", "never", "said", "told", "if ", "not to", "how to") {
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
	// A named period paired with an unqualified clock needs explicit
	// disambiguation before an inferred window can be confirmed.
	if tamilClock.MatchString(text) && has(text, "மதியம்", "காலை", "மாலை", "பிற்பகல்", "இரவு") {
		return ask()
	}
	if a.Guard == "stop" || a.Intent == "stop" {
		if a.Guard == "stop" && a.Intent == "stop" && a.Confidence >= .72 && !strings.Contains(text, "?") && !requiresClarification(text) && !has(text, "don't stop", "do not stop", "don't unsubscribe", "do not unsubscribe", "मत रोक", "बंद मत", "நிறுத்த வேண்டா") && has(text, "message", "notification", "contact", "updates", "unsubscribe", "text me", "texts", "messaging", "msg", "sampark", "suchna", "नोटिफिकेशन", "संदेश", "मैसेज", "अपडेट", "सूचन", "संपर्क", "अनसब्सक्राइब", "செய்தி", "அறிவிப்ப", "தொடர்பு", "புதுப்பிப்பு", "அப்டேட்") {
			return s.suppressContact()
		}
		return ask()
	}
	if a.Guard != "request" || a.Intent == "cancel" || (a.Intent == "hold" && a.Confidence > .85) || has(text, "haven't decided", "undecided", "not decided") {
		return ask()
	}
	// Revoke only the *previous time*, never the parcel. Parse the
	// remaining request independently through the original state machine.
	if window(a.Intent) && a.Confidence >= .70 && a.Intent != old.Fields["slot"] {
		if rest := oldTimePrefix.ReplaceAllString(text, ""); rest != text {
			candidate := *s
			candidate.Pending = nil
			candidate.WindowUntil = 0
			proposed := candidate.Turn(rest, now, nil)
			next := candidate.Pending
			if proposed.Kind == "confirm" && proposed.Decision == nil && next != nil && next.Action == "reattempt" && next.Fields["slot"] == a.Intent && next.Fields["date"] == old.Fields["date"] && next.Revision > old.Revision && !requiresClarification(rest) && !paymentIntent(rest) && !returnIntent(rest) {
				*s = candidate
				return proposed
			}
			return ask()
		}
	}
	if s.Pending != nil {
		if s.Pending.Action == "reattempt" && (s.Pending.Fields["slot"] == a.Intent || window(a.Intent) || a.Intent == "hold") || s.Pending.Action == "payment-mode" && a.Intent == "pay" {
			return r
		}
		return ask()
	}
	// Discharge a rejected alternative only when bound to the
	// previous time or the source mode of a prepaid switch.
	if a.Intent == "pay" && has(text, "convert", "switch", "change") && has(text, "prepaid") {
		text = rejectCash.ReplaceAllString(text, "")
		text = cashAlternative.ReplaceAllString(text, "")
	}
	if window(a.Intent) && a.Intent != old.Fields["slot"] {
		if loc := rejectPrevious.FindStringSubmatchIndex(text); loc != nil {
			_, neg := scheduleParts(text[loc[2]:loc[3]], now)
			if len(neg) == 1 && neg[0] == old.Fields["slot"] {
				text = strings.TrimSpace(text[:loc[0]] + " " + text[loc[1]:])
			}
		}
	}
	if a.Confidence < .68 || requiresClarification(text) || uncertain(text) || dependency.MatchString(text) || prerequisite.MatchString(text) || paymentRisk(text) || returnIntent(text) || has(text, "discount", "refund", "address", "पता", "முகவரி", "pincode", "already", "how to", "how do", "never", "don't", "cannot", "can't") || word(text, "if", "or", "unless", "not", "no", "agar", "या", "अगर", "नहीं", "मत", "அல்லது", "வேண்டாம்") {
		return r
	}
	days, slots := scheduleParts(text, now)
	if a.Intent == "pay" && len(days)+len(slots) == 0 && has(text, "prepaid", "pre-paid", "advance payment", "advance online", "प्रीपे", "अग्रिम भुगतान", "முன்பண", "முன் பண", "முன்கூட்டி") && has(text, "change", "convert", "switch", "बदल", "kar do", "karna", "badal", "மாற்ற") {
		return s.propose("payment-mode", map[string]string{"mode": "prepaid"})
	}
	if !window(a.Intent) || paymentIntent(text) || len(slots) != 1 || slots[0] != a.Intent || len(days) != 1 || days[0] != old.Fields["date"] || !tms.ValidSlot(now, days[0], a.Intent) {
		return r
	}
	return s.offerWindow(text, days[0], a.Intent, now)
}

var hindiCease = regexp.MustCompile(`^(?:कूरियर से )?(?:सभी )?(?:संदेशों|सूचनाओं|मैसेज) को (?:रोकने|बंद करने) का (?:सीधा )?अनुरोध[।.!]?$`)
var rejectCash = regexp.MustCompile(`[,.;] (?:so )?no (?:cod|cash on delivery)(?: option)?[.!]?$`)
var rejectPrevious = regexp.MustCompile(`(?:^|[.,;] )kal (subah|shaam|dopahar) (?:delivery )?(?:nahi(?: chahiye)?|ka timing fit nahi hai|na ho sakti)(?:[,.;] |[.!]?$)`)

var hindiNoUpdates = regexp.MustCompile(`^(?:(?:मुझे )?(?:आगे के |भविष्य के )?(?:डिलीवरी )?(?:संदेश|अपडेट्स|नोटिफिकेशन) नहीं चाहिए|(?:कूरियर को )?(?:संदेश|नोटिफिकेशन|अपडेट्स) भेजना बंद (?:कर दें|करें|कर दो))[।.!]?$`)
var tamilClock = regexp.MustCompile(`[0-9௦-௯]{1,2}(?::[0-9௦-௯]{2})? *மணி`)
var cashAlternative = regexp.MustCompile(` (?:instead of|rather than) (?:cash(?: on delivery)?|cod)(?: for convenience)?[.?!]?$`)
var oldTimePrefix = regexp.MustCompile(`^(?:(?:please |i'd like to |i want to )?cancel the (?:earlier|old|previous) (?:time slot|slot|time) and |पहले (?:का समय रद्द (?:करके|कर दें और)|के समय को वापस लेते हुए),? |pichla (?:time|slot) cancel karke,? |(?:முந்தைய|முன் (?:குறிப்பிட்ட|திட்டமிட்ட)) நேரத்தை ரத்து செய்து,? )`)
