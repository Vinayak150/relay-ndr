package chat

import (
	"regexp"
	"strings"
	"time"
)

// The left operand of a postposition is the displaced window. An English
// "instead of" takes its displaced operand on the right. Only consume a
// closed time phrase, never the rest of a clause that could contain a veto.
var courtesy20 = regexp.MustCompile(`^(?:sure|okay|ok|ठीक है|சரி)[,! ]+\s*`)
var tamilContrast20 = regexp.MustCompile(`^((?:நாளை |இன்று )?(?:காலை|மதியம்|பிற்பகல்|மாலை)) அல்ல[, ]+((?:நாளை |இன்று )?(?:காலை|மதியம்|பிற்பகல்|மாலை))(?: டெலிவரி செய்யலாம்)?$`)
var politeLink20 = regexp.MustCompile(`^(?:(?:बिलकुल|ठीक है)[!,. ]+)?(?:इसे (?:प्रीपेड|प्रीपे्ड|प्रीपैड) बनाते हैं[।. ]+)?क्या आप (?:मुझे )?(?:पेमेंट|भुगतान) लिंक भेज सकते हैं$|^(?:சரி[!,. ]+)?(?:இதை முன்பணம் ஆக மாற்றுவோம்[. ]+)?கட்டண இணைப்பை அனுப்ப முடியுமா$`)
var replaceSuffix20 = regexp.MustCompile(`^let's (?:push|move|change|switch) (?:it|the delivery|the slot) to ((?:tomorrow |today )?(?:morning|afternoon|evening)) instead of (?:the )?(morning|afternoon|evening)$`)

// Strip only an acknowledgement and non-semantic trailing decoration.
// Keep every qualification, negation and condition for normal review.
func correction20(t string) string {
	v := courtesy20.ReplaceAllString(strings.TrimRight(t, " .👍"), "")
	if politeLink20.MatchString(v) {
		return "send payment link"
	}
	if m := tamilContrast20.FindStringSubmatch(v); m != nil {
		return m[1] + " பதிலாக " + m[2]
	}
	if m := replaceSuffix20.FindStringSubmatch(v); m != nil {
		return "replace " + m[2] + " with " + m[1]
	}
	if displaced.MatchString(v) {
		return v
	}
	return t
}

var displaced = regexp.MustCompile(`^(?:(?:scratch|drop|forget|skip|replace|switch|move|change) (?:the )?(morning|afternoon|evening|subah|shaam|dopahar)(?: slot)?(?:[.,;!]+ | (?:with|to|for) )|((?:(?:कल|आज|kal|aaj|நாளை|இன்று) )?[^ ]+) (?:की जगह|के बजाय|की बजाय|ki jagah|ke bajay|ke badle|பதிலாக|பதில்|பதிலா)[, ]+)`)
var tamilWindow = map[string]string{"காலைக்கு": "காலை", "மதியத்திற்கு": "மதியம்", "மதியத்துக்கு": "மதியம்", "மாலைக்கு": "மாலை", "காலைக்குப்": "காலை", "மாலைக்குப்": "மாலை", "மதியத்திற்குப்": "மதியம்"}

func scopedReplacement(t string, prior *Decision, now time.Time) string {
	m := displaced.FindStringSubmatch(t)
	if m == nil {
		return t
	}
	old := m[1] + m[2]
	parts := strings.Fields(old)
	if w, ok := tamilWindow[parts[len(parts)-1]]; ok {
		parts[len(parts)-1] = w
		old = strings.Join(parts, " ")
	}
	if !word(old, "morning", "afternoon", "evening", "सुबह", "शाम", "दोपहर", "subah", "shaam", "dopahar", "காலை", "மாலை", "மதியம்", "பிற்பகல்") {
		return ""
	}
	// Reject a mismatched reference even when an inflected old window
	// would be invisible to the generic schedule extractor.
	if prior == nil || prior.Action != "reattempt" || prior.Revision == 0 {
		return ""
	}
	rest := strings.TrimSpace(t[len(m[0]):])
	oldDays, removed := scheduleParts(old, now)
	if len(oldDays) > 0 && oldDays[0] != prior.Fields["date"] {
		return ""
	}
	days, next := scheduleParts(rest, now)
	if len(removed) != 1 || removed[0] != prior.Fields["slot"] || len(next) != 1 || next[0] == "" || next[0] == removed[0] ||
		len(days) > 1 || len(days) == 1 && days[0] != prior.Fields["date"] || dependency.MatchString(rest) || prerequisite.MatchString(rest) ||
		paymentIntent(rest) || returnIntent(rest) || has(rest, "address", "पता", "முகவரி") {
		return ""
	}
	return rest
}

// A change of mind by itself is a withdrawal. Only a first-person,
// unconditional commitment to keep the order AND pay can replace it.
var keepAndPay = regexp.MustCompile(`^(?:i(?:'ve| have)? changed my mind[.,;!]+ )?(?:i'll|i will|i want to) keep (?:it|the parcel|the order|my order) and (pay online|pay digitally|pay in advance)(?: please)?(?:, no delivery time (?:needed|required))?$`)

// Remove a closed negative complement only when its positive counterpart
// is complete and distinct. Keep every other qualifier for normal checks.
var vetoTail = regexp.MustCompile(`(?:[,;.] *| +)(?:(?:not|i don't want it|excluding) (?:in the |the )?(?:(today|tomorrow) )?(morning|afternoon|evening)|(?:(today|tomorrow) )?(morning|afternoon|evening)[, ]+no)$`)
var cashTail = regexp.MustCompile(`(?:[,;] *| +)(?:not|instead of|rather than) (?:cash(?: on delivery)?|cod)$`)
var cashSource = regexp.MustCompile(`^(?:cash|cod|கேஷ்|பணம்) (?:பதிலாக|க்கு பதிலாக) `)
var directedWindow = regexp.MustCompile(`^(?:okay,? )?(?:new slot:|change (?:it|delivery|my slot) (?:from|to)) (today|tomorrow) (morning|afternoon|evening) to (morning|afternoon|evening)$`)

func resolveContrast(t string, prior *Decision, now time.Time) string {
	if m := directedWindow.FindStringSubmatch(t); m != nil {
		days, _ := scheduleParts(m[1], now)
		if prior == nil || prior.Revision == 0 || prior.Action != "reattempt" || prior.Fields["slot"] != m[2] || len(days) != 1 || days[0] != prior.Fields["date"] || m[2] == m[3] {
			return ""
		}
		return m[1] + " " + m[3]
	}
	if m := vetoTail.FindStringSubmatch(t); prior == nil && m != nil {
		left := strings.TrimRight(strings.TrimSuffix(t, m[0]), ",; .")
		days, slots := scheduleParts(left, now)
		date, excluded := m[1]+m[3], m[2]+m[4]
		if len(days) != 1 || len(slots) != 1 || slots[0] == "" || slots[0] == excluded || date != "" && !word(left, date) || returnIntent(left) || paymentIntent(left) || word(left, "if", "unless", "or", "maybe", "possibly", "only-if") {
			return ""
		}
		return left
	}
	if paymentIntent(t) && word(t, "link", "லிங்க்", "இணைப்பு") && !returnIntent(t) {
		t = cashTail.ReplaceAllString(t, "")
		t = cashSource.ReplaceAllString(t, "")
		t = strings.ReplaceAll(t, "ஆன்லைன் கட்டண லிங்க்", "ஆன்லைன் லிங்க்")
	}
	return t
}
