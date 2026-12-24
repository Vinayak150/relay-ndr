package chat

import (
	"regexp"
	"strings"
	"time"
)

// Interpret a contrast as two signed time constraints. Only the named,
// pending window can be subtracted. Keep date, speaker and conditions in
// the residual text for the normal policy and confirmation pipeline.
var slotModifier = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("slot option delivery time को में की डिलीवरी स्पष्ट रूप से ko ka வர பெற நேரத்தை நேரம்") {
		m[w] = true
	}
	return m
}()

var simpleHour = regexp.MustCompile(`^(?:[1-9]|1[0-2])$`)

type windowMention struct {
	slot       string
	start, end int
	negative   bool
}

func signedWindows(t string, prior *Decision, now time.Time) string {
	if prior == nil || prior.Action != "reattempt" || prior.Revision == 0 {
		return t
	}
	tokens := strings.Fields(strings.NewReplacer(",", " , ", ".", " , ", ";", " , ", "।", " , ", "?", " , ", "!", " , ").Replace(t))
	if len(tokens) > 32 {
		return t
	}
	var mentions []windowMention
	at := func(i int) string {
		if i < 0 || i >= len(tokens) {
			return ""
		}
		return tokens[i]
	}
	for i, w := range tokens {
		slot := ""
		switch w {
		case "morning", "subah", "subha", "सुबह", "காலை", "காலையில்":
			slot = "morning"
		case "afternoon", "dopahar", "दोपहर", "மதியம்", "பிற்பகல்":
			slot = "afternoon"
		case "evening", "shaam", "sham", "शाम", "மாலை", "மாலையில்", "மாலையுக்கு", "மாலைக்கு":
			slot = "evening"
		default:
			continue
		}
		m := windowMention{slot: slot, start: i, end: i + 1}
		// Attach noun modifiers before assigning polarity. Hindi and Tamil
		// commonly put a negative predicate after its time argument.
		if at(m.start-1) == "the" || at(m.start-1) == "an" {
			m.start--
		}
		for m.end < len(tokens) && slotModifier[tokens[m.end]] {
			m.end++
		}
		// Inability applies to its local time complement only.
		if at(m.start-1) == "tomorrow" && at(m.start-2) == "do" && at(m.start-3) == "can't" && prior.Fields["date"] == now.In(ist).AddDate(0, 0, 1).Format(time.DateOnly) {
			m.negative = true
			m.start -= 3
		} else if at(m.start-1) == "in" && at(m.start-2) == "available" && at(m.start-3) == "not" {
			m.negative = true
			m.start -= 3
		} else if (at(m.start-1) == "accept" || at(m.start-1) == "do") && at(m.start-2) == "can't" {
			m.negative = true
			m.start -= 2
		} else if at(m.start-1) == "in" && at(m.start-2) == "it" && (at(m.start-3) == "have" || at(m.start-3) == "make") && at(m.start-4) == "can't" {
			m.negative = true
			m.start -= 4
		}
		switch at(m.start - 1) {
		case "not", "skip", "drop", "scratch", "forget", "withdraw", "reject", "exclude", "avoid":
			m.negative = true
			m.start--
		}
		if at(m.end) == "won't" && at(m.end+1) == "be" && at(m.end+2) == "possible" {
			if m.negative {
				return ""
			}
			m.negative = true
			m.end += 3
		}
		switch at(m.end) {
		case "இல்லை", "முடியாது", "नहीं", "नही", "nahi", "nahin", "nhi", "வேண்டாம்", "வேண்டா", "மறுக்கிறேன்", "நிராகரிக்கிறேன்", "अस्वीकार", "reject":
			if m.negative {
				return ""
			}
			m.negative = true
			m.end++
		}
		mentions = append(mentions, m)
	}
	if len(mentions) != 2 || !mentions[0].negative && !mentions[1].negative {
		return t
	}
	old, next := mentions[0], mentions[1]
	if next.negative {
		old, next = next, old
	}
	if next.negative || old.slot != prior.Fields["slot"] || old.slot == next.slot {
		return ""
	}
	// Closed vocabulary here is intentional. Do not drop an unparsed modifier,
	// condition, third party or conflicting action while resolving an exclusion.
	rest := append(tokens[:old.start:old.start], tokens[old.end:]...)
	if old.start < next.start && len(rest) > 1 && rest[0] == "nahi" && rest[1] == "," {
		rest = rest[2:]
	}
	for _, w := range rest {
		if simpleHour.MatchString(w) {
			continue
		}
		switch w {
		case "mujhe", "karna", "chahiye", "भेज", "प्लिज", "we", "can", "so", "i'd", "sorry", "i'm", "an", "i", "would", "like", "prefer", "request", "and", "also", "must", "could", "you", "me", "works", "with", "my", "is", "replace", "switch", "explicitly",
			"दे", "सकते", "देने", "का", "अनुरोध", "है", "चाहिये", "हो", "सकता", "karte", "करते", "हुए", "चाहते", "हैं", "और", "देते", "समय", "बजे", "चाहिए",
			"chalega", "karein", "karta", "hu", "hai", "மணிக்கு", "மணி",
			",", "please", "pls", "instead", "but", "for", "the", "in", "on", "at", "to", "deliver", "delivery", "send", "it", "schedule", "move", "change", "make", "book", "bring", "tomorrow", "today", "morning", "afternoon", "evening", "slot",
			"kal", "aaj", "subah", "subha", "dopahar", "shaam", "sham", "ko", "mein", "bhej", "bhejna", "laana", "lana", "karo", "kar", "do", "dena", "de", "hi",
			"कृपया", "कल", "आज", "सुबह", "दोपहर", "शाम", "को", "में", "ही", "भेजें", "दो", "भेजना", "लाना", "डिलीवरी", "करें", "कर", "दें",
			"நாளை", "இன்று", "காலை", "காலையில்", "மதியம்", "பிற்பகல்", "மாலை", "மாலையில்", "செய்ய", "நான்", "வரும்படி", "கேட்டுக்கொள்கிறேன்", "வர", "வேண்டும்", "ஆனால்", "கொண்டு", "வாருங்கள்", "வரவும்", "மாற்றவும்", "மாற்று", "மாலையுக்கு", "மாலைக்கு", "மாற்ற", "முடியுமா", "தயவுசெய்து", "டெலிவரி", "செய்யவும்":
		default:
			return ""
		}
	}
	candidate := strings.Trim(strings.Join(rest, " "), " ,")
	dates, slots := scheduleParts(candidate, now)
	if len(dates) > 1 || len(dates) == 1 && dates[0] != prior.Fields["date"] || len(slots) != 1 || slots[0] != next.slot {
		return ""
	}
	return candidate
}
