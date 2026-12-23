package chat

import (
	"regexp"
	"relay/internal/tms"
	"strconv"
	"strings"
	"time"
)

// A bare hour is resolved only against one named daypart. Validate both
// the 12-hour and 24-hour readings against the carrier's supported windows.
var localHour = regexp.MustCompile(`([0-9]{1,2})(?::([0-9]{2}))?\s*(?:மணி|बजे|baje|o'clock)`)
var tamilHours = strings.NewReplacer("ஒன்பது மணி", "9 மணி", "ஒன்பது மணிக்கு", "9 மணிக்கு", "பத்து மணி", "10 மணி", "எட்டு மணி", "8 மணி", "பதினொரு மணி", "11 மணி", "இரண்டு மணி", "2 மணி", "மூன்று மணி", "3 மணி", "நான்கு மணி", "4 மணி", "ஐந்து மணி", "5 மணி", "ஆறு மணி", "6 மணி", "ஏழு மணி", "7 மணி")

func resolveHour(text string, now time.Time) (string, bool) {
	text = tamilHours.Replace(latinDigits(text))
	m := localHour.FindAllStringSubmatchIndex(text, -1)
	if len(m) == 0 {
		return text, clockSlot(text, nil) != "?" || len(clockToken.FindAllString(text, -1)) == 1
	}
	if len(m) != 1 || rangeClock.MatchString(text) || has(text, "முன்", "பிறகு", "before ", "after ", "between ", "se pehle", "ke baad", "के बाद", "से पहले") {
		return "", false
	}
	pos := m[0]
	rest := text[:pos[0]] + " " + text[pos[1]:]
	if clockToken.MatchString(rest) || has(rest, "இரவு") {
		return "", false
	}
	_, named := scheduleParts(rest, now)
	if len(named) != 1 || !window(named[0]) {
		return "", false
	}
	h, _ := strconv.Atoi(text[pos[2]:pos[3]])
	minute := 0
	if pos[4] >= 0 {
		minute, _ = strconv.Atoi(text[pos[4]:pos[5]])
	}
	if h < 1 || h > 23 || minute > 59 {
		return "", false
	}
	if h < 12 && named[0] != "morning" {
		h += 12
	}
	if h < 8 || h >= 21 || h < 12 && named[0] != "morning" || h >= 12 && h < 17 && named[0] != "afternoon" || h >= 17 && named[0] != "evening" {
		return "", false
	}
	return rest, true
}

// Distinguish the rejected source mode from a rejected destination.
// Keep the rest of the turn intact for ambiguity and risk checks.
var cashRejected = regexp.MustCompile(`(?:\b(?:no|not|reject|without|don't want) (?:cod|cash on delivery|cash)\b|(?:cod|cash|कैश|नकद|பணம்)(?: को| nahi chahiye)? (?:nahi|nahin|nhi|mat|नहीं|नही|வேண்டாம்)|(?:cod|cash) (?:ki jagah|ke badle|के बजाय|की जगह|க்கு பதிலாக)|instead of (?:cod|cash on delivery|cash))`)
var prepaidTerm = regexp.MustCompile(`pre[- ]?paid|pay (?:in advance|online)|online pay|advance payment|प्रीपे|अग्रिम भुगतान|ऑनलाइन|முன்பண|முன் பண|முன்கூட்டி|ப்ரீபெய்ட்|ஆன்லை`)
var rejectIntent = regexp.MustCompile(`\b(?:not|no|never|don't|dont|won't|can't|cannot|nahi|nahin|nhi|mat|refuse|reject|decline|keep|retain|avoid|cancel)\b|नहीं|नही|मत |इंकार|मना|வேண்டா|மறுக்|முடியாது|இல்லை`)
var ambiguity = regexp.MustCompile(`\b(?:if|unless|whether|already|status|how|why|when|was|did|either|or|maybe|agar|ya|hua|gaya)\b|यदि|अगर|हो गया|(?:^| )या(?: |$)|स्थिति|ஏற்கனவே|ஆனால்|என்றால்|பிறகு|அல்லது|நிலையை|செலுத்தப்பட்ட`)
var changeMode = regexp.MustCompile(`\b(?:switch|change|move|convert|make|prefer|want|use|choose|badal|karo|karna|kar|chahiye|instead)\b|बदल|करें|चाह|मोड|மாற்ற|விரும்ப|வேண்டும்|செய்ய`)
var contrast = regexp.MustCompile(`(?:[,;.!।]+|\b(?:but|instead|lekin|magar|rather|par)\b|लेकिन|बल्कि|ஆனால்)`)

func subtractOld(text, old, want string, now time.Time) (string, bool) {
	pieces := contrast.Split(text, -1)
	removed := false
	var rest []string
	for _, piece := range pieces {
		piece = strings.TrimSpace(piece)
		if piece == "" {
			continue
		}
		if rejectIntent.MatchString(piece) {
			days, slots := scheduleParts(piece, now)
			if removed || len(days) > 1 || len(slots) != 1 || slots[0] != old || len(days) == 1 && days[0] != now.In(ist).AddDate(0, 0, 1).Format(time.DateOnly) {
				return "", false
			}
			removed = true
		} else {
			rest = append(rest, piece)
		}
	}
	out := strings.Join(rest, " ")
	_, slots := scheduleParts(out, now)
	return out, removed && len(slots) == 1 && slots[0] == want && want != old
}

// ScopedTurn is offline only. Preserve STOP, takeover, payment warnings
// and actual confirmation decisions. Ambiguity clears any stale proposal.
func (s *Session) ScopedTurn(previous, raw string, now time.Time, a Assessment, v *Verifier, infer func() (Frame, bool)) Reply {
	prior := s.Pending
	r := s.CheckedTurn(previous, raw, now, a, v, infer)
	if s.Closed || s.Taken || s.OptedOut || r.Decision != nil || prior == nil || prior.Action != "reattempt" || prior.Revision == 0 || r.Kind == "payment_safety" || r.Kind == "no_promise" {
		return r
	}
	ask := func(topic Topic) Reply {
		s.Pending = nil
		s.WindowUntil = 0
		s.DeliveryOnly = false
		s.InferredClock = false
		return s.Question(topic)
	}
	t := strings.ReplaceAll(strings.ToLower(strings.Join(strings.Fields(raw), " ")), "’", "'")
	if len([]rune(t)) > 500 || !(a.Confidence > 0 && a.Confidence <= 1) || a.Intent == "stop" || a.Guard == "stop" {
		return r
	}
	if previous != "" && strings.HasPrefix(raw, previous+", ") {
		t = strings.TrimPrefix(t, strings.ToLower(previous)+", ")
	}
	t = strings.TrimSuffix(strings.TrimRight(t, " .!"), ", if possible")
	if has(t, "otp", "upi pin", "refund", "discount", "address", "pincode", "पता", "முகவரி", "said", "suggested", "told me", "कहा", "சொன்ன", "approval", "permission", "अनुमति", "அனுமதி", "ஒப்புதல்") || paymentRisk(t) || needsApproval(t) || ambiguity.MatchString(t) {
		return ask(TopicScope)
	}
	if prepaidTerm.MatchString(t) {
		if has(t, "don't switch", "don't convert", "do not change", "do not switch", "prepaid nahi", "prepaid mat", "prepaid नहीं", "prepaid வேண்டாம்", "ப்ரீபெய்ட் வேண்டாம்", "प्रीपेड नहीं", "don't want prepaid", "no prepaid", "not prepaid", "paid already", "have paid", "have i paid", "what if") {
			return ask(TopicPayment)
		}
		clean := cashRejected.ReplaceAllString(t, " ")
		days, slots := scheduleParts(t, now)
		if rejectIntent.MatchString(clean) || returnIntent(clean) || has(clean, "from prepaid", "prepaid to cod", "instead of prepaid", "rather than prepaid", "prepaid se", "prepaid से", "prepaid ki jagah", "ப்ரீபெய்டில் இருந்து") || len(days)+len(slots) > 0 || requiresClarification(clean) || prerequisite.MatchString(clean) {
			return ask(TopicPayment)
		}
		if a.Guard != "request" || a.Intent != "pay" || a.Confidence < .65 {
			return r
		}
		if s.Pending != nil && s.Pending.Action == "payment-mode" {
			return r
		}
		if changeMode.MatchString(clean) || cashRejected.MatchString(t) {
			return s.propose("payment-mode", map[string]string{"mode": "prepaid"})
		}
		return r
	}
	if paymentIntent(t) || has(t, "cod", "cash", "नकद", "பணம்") {
		return r
	}
	text, valid := resolveHour(t, now)
	if !valid {
		return ask(TopicSlot)
	}
	days, slots := scheduleParts(text, now)
	if clockToken.MatchString(text) && (len(slots) != 1 || !window(slots[0])) {
		return ask(TopicSlot)
	}
	text = rejectOldByReference.ReplaceAllString(text, "")
	if rejectIntent.MatchString(text) && len(slots) == 1 && s.Pending != nil && s.Pending.Action == "reattempt" && has(text, "nahi", "nhi", "nahin", "வேண்டாம்", "नहीं", "not ", "don't", "reject") {
		return ask(TopicSlot)
	}
	if !window(a.Intent) || a.Guard != "request" || a.Confidence < .55 {
		return r
	}
	if prerequisite.MatchString(text) || dependency.MatchString(text) || returnIntent(text) || has(text, "never", "do not reject", "don't reject", "mat karna", "मत करना", "न करें") {
		return r
	}
	if rejectIntent.MatchString(text) {
		if reduced, ok := subtractOld(text, prior.Fields["slot"], a.Intent, now); ok {
			text = reduced
			days, slots = scheduleParts(text, now)
		} else {
			return r
		}
	}
	if requiresClarification(text) || uncertain(text) || len(slots) != 1 || slots[0] != a.Intent || len(days) > 1 {
		return r
	}
	date := prior.Fields["date"]
	if len(days) == 1 && days[0] != date || !tms.ValidSlot(now, date, a.Intent) {
		return r
	}
	if s.Pending != nil {
		return r
	}
	if len(days) == 0 && !deliveryVerb.MatchString(text) {
		return r
	}
	return s.offerWindow(text, date, a.Intent, now)
}

var rejectOldByReference = regexp.MustCompile(`[,;] (?:please )?reject (?:the )?(?:old|previous) slot[.!]?$`)
