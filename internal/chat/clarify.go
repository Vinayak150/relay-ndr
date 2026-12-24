package chat

import (
	"strings"
	"time"
)

// Clarification questions are a closed vocabulary. They never carry authority
// to create or approve an operation.
type Topic string

const (
	TopicScope    Topic = "scope"
	TopicDay      Topic = "day"
	TopicSlot     Topic = "slot"
	TopicPayment  Topic = "payment"
	TopicPin      Topic = "pin"
	TopicLandmark Topic = "landmark"
)

func (s Session) Question(t Topic) Reply {
	var msg string
	switch t {
	case TopicDay:
		msg = s.choose("Which day works for delivery (within three days, excluding Sunday)?", "Kaunsa din chahiye? Agle 3 din, Sunday chhodkar.", "किस दिन आएँ? अगले तीन दिनों में, रविवार छोड़कर।", "எந்த நாளில் வரலாம்? அடுத்த மூன்று நாட்களில் ஞாயிறு தவிர.")
	case TopicSlot:
		msg = s.choose("Which slot works: morning, afternoon or evening?", "Subah, dopahar ya shaam?", "सुबह, दोपहर या शाम?", "காலை, மதியம் அல்லது மாலை?")
	case TopicPayment:
		msg = s.choose("Would you prefer to keep cash on delivery or switch to prepaid?", "COD rakhna hai ya prepaid karna hai?", "कैश ऑन डिलीवरी रखें या प्रीपेड करें?", "பணம் நேரிலா அல்லது முன்பணமா?")
	case TopicPin:
		msg = s.say("pin").Text
	case TopicLandmark:
		msg = s.choose("What is the nearby landmark?", "Paas ka landmark kya hai?", "पास की पहचान क्या है?", "அருகிலுள்ள அடையாளம் என்ன?")
	default:
		msg = s.say("clarify").Text
	}
	// Preserve the public contract for policy classification.
	return Reply{Kind: "clarify", Text: msg}
}

// Topics inspects only local state and text. Call it after a non-actionable
// clarification. No previous confirmation survives an ambiguous turn.
func (s Session) Topics(text string, now time.Time) []Topic {
	t := strings.ToLower(strings.Join(strings.Fields(text), " "))
	if s.Closed || s.OptedOut || s.Taken {
		return nil
	}
	if s.Pending != nil && s.Pending.Action == "reattempt" && s.Pending.Revision == 0 {
		f := s.Pending.Fields
		if f["date"] == "" && f["slot"] != "" {
			return []Topic{TopicDay}
		}
		if f["date"] != "" && f["slot"] == "" {
			return []Topic{TopicSlot}
		}
	}
	if returnIntent(t) || has(t, "रोक", "stop", "நிறுத்த", "refused", "मना किया", "refusal") {
		return []Topic{TopicScope}
	}
	if paymentIntent(t) || word(t, "cod", "cash", "कैश", "नकद") || has(t, "பணம்", "payment link") {
		return []Topic{TopicPayment}
	}
	if word(t, "pincode", "pin", "पिनकोड") || has(t, "postal code", "அஞ்சல் குறியீடு") {
		return []Topic{TopicPin}
	}
	if word(t, "landmark", "निशानी") || has(t, "அடையாளம்") {
		return []Topic{TopicLandmark}
	}
	dates, slots := scheduleParts(t, now)
	if len(dates) > 1 && len(slots) == 1 {
		return []Topic{TopicDay}
	}
	if len(slots) > 1 && len(dates) == 1 {
		return []Topic{TopicSlot}
	}
	if len(dates) > 0 && len(slots) == 0 {
		return []Topic{TopicSlot}
	}
	if len(slots) > 0 && len(dates) == 0 {
		return []Topic{TopicDay}
	}
	if len(slots) > 0 && len(dates) > 0 {
		return []Topic{TopicScope, TopicDay, TopicSlot}
	}
	return []Topic{TopicScope}
}

func scheduleParts(t string, now time.Time) ([]string, []string) {
	var dates, slots []string
	t = strings.NewReplacer("day after tomorrow", "parso", "நாளை மறுநாள்", "மறுநாள்", "following day", "tomorrow", "the next day", "tomorrow").Replace(t)
	for off, aliases := range [][]string{{"today", "aaj", "आज", "இன்று"}, {"tomorrow", "tmrw", "tmr", "kal", "कल", "நாளை", "நாளைக்கு", "naalaiku", "naalaikku", "naalai", "naliku", "naaliku"}, {"parso", "parson", "परसों", "மறுநாள்"}} {
		if word(t, aliases...) {
			dates = append(dates, now.In(ist).AddDate(0, 0, off).Format(time.DateOnly))
		}
	}
	for _, x := range []struct {
		name    string
		aliases []string
	}{{"morning", []string{"morning", "subah", "subha", "savere", "savera", "सुबह", "सवेरे", "காலை", "காலையில்", "kaalai", "kalaila"}}, {"afternoon", []string{"afternoon", "dopahar", "dopher", "dopaher", "दोपहर", "மதியம்", "பிற்பகல்", "பிற்பகலில்", "மதியத்தில்", "madhiyam", "mathiyam"}}, {"evening", []string{"evening", "evng", "shaam", "sham", "शाम", "மாலை", "மாலையில்", "மாலைக்கு", "மாலையுக்கு", "சாயங்காலம்", "maalai", "saayankaalam"}}} {
		if word(t, x.aliases...) {
			slots = append(slots, x.name)
		}
	}
	if len(dates) > 0 || len(slots) == 0 {
		for _, candidate := range inferredSlots(t) {
			matched := false
			for _, existing := range slots {
				if existing == candidate {
					matched = true
				}
			}
			if !matched {
				slots = append(slots, candidate)
			}
		}
	}
	if clock := clockSlot(t, slots); clock != "" {
		if clock == "?" || len(slots) > 0 && slots[0] != clock {
			return dates, []string{"", ""} // force clarification even when a prior slot exists
		}
		if len(slots) == 0 {
			slots = append(slots, clock)
		}
	}
	return dates, slots
}
