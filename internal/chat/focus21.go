package chat

import (
	_ "embed"
	"encoding/json"
	"math"
	"relay/internal/tms"
	"strings"
	"time"
	"unicode"
)

//go:embed focus21.json
var focusBytes []byte
var focusModel struct {
	Bias    [3]float64
	Weights map[string][3]float64
}

func init() {
	if err := json.Unmarshal(focusBytes, &focusModel); err != nil {
		panic(err)
	}
	focusBytes = nil
}

// The model estimates which mention is requested, irrespective of slot
// identity or order. Index zero means inconclusive. Scores are uncalibrated.
func focusScores(w []string) [3]float64 {
	score := focusModel.Bias
	seen := map[string]bool{}
	add := func(k string) {
		if seen[k] {
			return
		}
		seen[k] = true
		for j, v := range focusModel.Weights[k] {
			score[j] += v
		}
	}
	for i, v := range w {
		if v != "x" && v != "y" {
			continue
		}
		for j := max(0, i-5); j < min(len(w), i+6); j++ {
			if i == j {
				continue
			}
			side := v + "+"
			if j < i {
				side = v + "-"
			}
			add(side + w[j])
			if j >= i-2 && j <= i+2 {
				add(side + "!" + w[j])
			}
			if j+1 < len(w) && j+1 != i {
				add(side + w[j] + "_" + w[j+1])
			}
		}
	}
	return score
}

// Require a fourfold likelihood ratio over all alternatives combined,
// both normally and with the focus symbols swapped.
func focusWins(w []string) bool {
	a := focusScores(w)
	for i, t := range w {
		switch t {
		case "x":
			w[i] = "y"
		case "y":
			w[i] = "x"
		}
	}
	b := focusScores(w)
	return math.Exp(a[0]-a[1])+math.Exp(a[2]-a[1]) < .25 && math.Exp(b[0]-b[2])+math.Exp(b[1]-b[2]) < .25
}

// Only a time correction can be proposed. The learned layer cannot choose
// a date, unfreeze a vetoed revision or dispatch an operation.
func focus21(raw string, p *Decision, now time.Time) string {
	if p == nil || p.Action != "reattempt" || p.Revision <= 0 || len(raw) > 800 {
		return ""
	}
	t := strings.ToLower(strings.ReplaceAll(raw, "’", "'"))
	if dependency.MatchString(t) || prerequisite.MatchString(t) || unresolvedConsent20(t) || differentObject19(t) || outside19(t) || paymentIntent(t) || returnIntent(t) || nonShipmentObject(t) || reportedPayment(t) || paymentRisk(t) {
		return ""
	}
	if word(t, "or", "either", "neither", "nor", "maybe", "perhaps", "possibly", "might", "wait", "stop", "hold", "check", "decide", "both", "address", "call", "payment", "refund", "discount", "cod", "ya", "या", "शायद", "दोनों", "अगर", "मत", "abhi", "shayad", "dono", "அல்லது", "இரண்டும்", "வேண்டாம்", "முகவரி", "பணம்") || has(t, "not sure", "not yet", "don't book", "do not book", "not confirmed", "पक्का नहीं", "தெரியாது", "உறுதி இல்லை") {
		return ""
	}
	days, slots := scheduleParts(t, now)
	if len(slots) != 2 || len(days) != 1 || days[0] != p.Fields["date"] {
		return ""
	}
	w := strings.FieldsFunc(t, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) || r == 39)
	})
	if len(w) > 32 {
		return ""
	}
	// Date is already bound independently. Remove it before scoring the
	// directional context, matching the date-free training representation.
	kept := w[:0]
	for _, v := range w {
		switch v {
		case "tomorrow", "कल", "kal", "நாளை", "நாளைக்கு":
			continue
		}
		kept = append(kept, v)
	}
	w = kept
	old, next := 0, ""
	for i, v := range w {
		if v == "x" || v == "y" || strings.IndexFunc(v, unicode.IsNumber) >= 0 {
			return ""
		}
		_, ss := scheduleParts(v, now)
		if len(ss) == 0 {
			// A token outside both the model vocabulary and reviewed connectors
			// may be an unrecognized condition. Never drop it as stopword noise.
			if !focusKnown(v) {
				return ""
			}
			continue
		}
		if len(ss) != 1 {
			return ""
		}
		if ss[0] == p.Fields["slot"] {
			old++
			w[i] = "y"
		} else {
			if next != "" {
				return ""
			}
			next = ss[0]
			w[i] = "x"
		}
	}
	if old != 1 || next == "" || !tms.ValidSlot(now, days[0], next) || !focusWins(w) {
		return ""
	}
	return next
}

func focusKnown(v string) bool {
	switch v {
	case "sure", "sorry", "actually", "लेना", "चाहता", "लिए", "इसकी", "इसे", "करें", "बदल", "ke", "liye", "மட்டும்", "இதை", "please", "hi", "hey", "thanks", "can", "you", "we", "could", "would", "it", "delivery", "me", "my", "for", "to", "on", "in", "the", "at", "time", "as", "am", "i'm", "i’ll", "will", "be", "have", "work", "because", "so", "but", "instead", "of", "rather", "than", "toh", "hai", "hu", "ko", "aap", "kar", "do", "mein", "karo", "bhai", "sir", "mera", "mujhe", "par", "lekin", "मैं", "मुझे", "है", "हूँ", "तो", "कृपया", "कर", "दीजिए", "को", "में", "समय", "डिलीवरी", "लेकिन", "क्योंकि", "ही", "நான்", "எனக்கு", "நேரம்", "டெலிவரி", "தயவுசெய்து", "ஆகவே":
		return true
	}
	for _, s := range []string{"x-", "x+"} {
		if _, ok := focusModel.Weights[s+v]; ok {
			return true
		}
	}
	return false
}

// Distinguish time for a callback from authorization to deliver.
// A source boundary carrying an unresolved Tamil ablative case needs
// clarification, rather than inheriting a date from a previous proposal.
func deferred21(raw string, now time.Time) bool {
	t := strings.ToLower(raw)
	if has(t, "call me", "call back", "callback", "phone me", "कॉल करें", "कॉल करना", "फोन करें", "call karo", "call karna", "அழைக்க", "அழைப்பு") && has(t, "confirm", "first", "before", "until", "then", "later", "पहले", "तक", "तब", "pehle", "tak", "tab ", "உறுதி", "முன்", "பிறகு") {
		return true
	}
	if has(t, "காலையிலிருந்து", "மாலையிலிருந்து", "மதியத்திலிருந்து") {
		d, _ := scheduleParts(t, now)
		return len(d) == 0
	}
	return false
}
