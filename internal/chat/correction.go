package chat

import (
	"regexp"
	"strings"
	"time"
)

// The left operand of a postposition is the displaced window. An English
// "instead of" takes its displaced operand on the right. Only consume a
// closed time phrase, never the rest of a clause that could contain a veto.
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
