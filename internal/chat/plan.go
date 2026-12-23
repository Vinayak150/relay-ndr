package chat

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A proposal projects one executable operation from the customer's goals.
// The unselected goal must never be carried into an authorization or a retry.
type deliveryPlan struct {
	day, window                    string
	separatePayment, inferredClock bool
}

var deliveryVerb = regexp.MustCompile(`(?i)\b(deliver(y|ed)?|redeliver(y)?|reattempt|reschedule|bhej(o|na)?|pahucha(o|na)?)\b|डिलीवरी|डिलिवरी|भेज|पहुँचा|டெலிவரி|விநியோக|அனுப்ப`)
var dependency = regexp.MustCompile(`(?i)\b(if|unless|until|once|provided|conditional|pending|verified|first|before|after|subject|must|required|depends|pehle|baad|sirf|tabhi|successful|success|paid|deducted|charged|debited|completed|done|only (when|on|with|prepaid|online)|prepaid only|online only)\b|शर्त|पहले|बाद|होने पर|तभी|सिर्फ|सफल|ज़रूरी|जरूरी|मात्र|करके|केवल|हो चुका|लिया|கட்டிய|செலுத்திய|பிறகு|பின்னர்|மட்டும்|மட்டுமே|முன்பு|விட்ட|வெற்றி|ஆனால்|எனில்|இருந்தால்`)

// In Hinglish "aaj kal" can describe a payment habit. Disambiguate only
// across a clause boundary with an independently dated delivery request.
func scopedTemporalText(t string) string {
	left, right, ok := strings.Cut(t, ",")
	if ok && strings.HasPrefix(left, "aaj kal ") && paymentIntent(left) && !deliveryVerb.MatchString(left) &&
		!clockToken.MatchString(left) && deliveryVerb.MatchString(right) && word(right, "tomorrow", "kal", "कल") {
		return strings.TrimPrefix(t, "aaj kal ")
	}
	return t
}

// Enumerate both meridiems. An underspecified time can be proposed only
// when the day has already been established and one interpretation is feasible.
func uniqueWindow(t string, prior *Decision, day string) string {
	if prior == nil || prior.Action != "reattempt" || prior.Revision != 0 || prior.Fields["date"] != day || prior.Fields["slot"] != "" {
		return ""
	}
	clocks := clockToken.FindAllStringSubmatch(latinDigits(t), -1)
	if len(clocks) != 1 || rangeClock.MatchString(latinDigits(t)) {
		return ""
	}
	c := clocks[0]
	if len(c[1]) != 1 || c[2] == "" || c[3]+c[4] != "" || c[1] < "8" {
		return ""
	}
	minute, _ := strconv.Atoi(c[2])
	if minute > 59 {
		return ""
	}
	var feasible []string
	for _, suffix := range []string{"am", "pm"} {
		candidate := clockSlot(c[0]+suffix, nil)
		if candidate != "" && candidate != "?" {
			feasible = append(feasible, candidate)
		}
	}
	if len(feasible) == 1 {
		return feasible[0]
	}
	return ""
}

func planDelivery(t string, prior *Decision, now time.Time) (deliveryPlan, bool) {
	var p deliveryPlan
	if prior == nil || !deliveryVerb.MatchString(t) || returnIntent(t) || dependency.MatchString(t) ||
		has(t, "address", "pincode", "landmark", "पता", "முகவரி", "by ", "only if", "only after", "already", "exactly", "sharp", "strictly", "deadline", "at night", "रात", "இரவு") {
		return p, false
	}
	days, slots := scheduleParts(t, now)
	if len(days) != 1 {
		return p, false
	}
	p.day = days[0]
	if paymentIntent(t) {
		// Payment alone, a quoted amount or a payment time cannot supply
		// a delivery schedule. Require an independent delivery predicate.
		if prior.Action != "payment-mode" || prior.Revision == 0 || len(slots) != 1 || slots[0] == "" {
			return p, false
		}
		p.window = slots[0]
		p.separatePayment = true
	} else if len(slots) == 2 && slots[0] == "" {
		p.window = uniqueWindow(t, prior, p.day)
		p.inferredClock = p.window != ""
	}
	return p, p.window != ""
}

func (s Session) scopeNote() string {
	if s.DeliveryOnly {
		return s.choose(
			"This confirms only the delivery window. Payment will stay unchanged. ",
			"Sirf delivery slot confirm hoga. Payment nahi badlega. ",
			"केवल डिलीवरी का समय तय होगा। भुगतान का तरीका नहीं बदलेगा। ",
			"டெலிவரி நேரம் மட்டும் உறுதியாகும். பணம் செலுத்தும் முறை மாறாது. ")
	}
	if s.InferredClock {
		return s.choose(
			"Only this window fits our hours. An exact time is unavailable. ",
			"Sirf ye slot possible hai, exact time nahi. ",
			"केवल यह स्लॉट उपलब्ध है। सटीक समय तय नहीं होगा। ",
			"இந்த நேரப் பகுதி மட்டுமே கிடைக்கும். சரியான நேரத்திற்கு உத்தரவாதம் இல்லை. ")
	}
	return ""
}

// Record the earliest relevant deadline outside the carrier payload. A
// confirmation arriving after the requested time must not revive the quote.
var hourMarker = regexp.MustCompile(`\b([0-9]{1,2})\s*(?:बजे|மணி|baje|o'clock)`)

func expiry(text, date, slot string) time.Time {
	d, err := time.ParseInLocation(time.DateOnly, date, ist)
	if err != nil {
		return time.Time{}
	}
	end := map[string]int{"morning": 12, "afternoon": 17, "evening": 21}[slot]
	latest := d.Add(time.Duration(end) * time.Hour)
	text = latinDigits(text)
	var h, m int
	if x := clockToken.FindStringSubmatch(text); x != nil {
		h, _ = strconv.Atoi(x[1])
		m, _ = strconv.Atoi(x[2])
	} else if x := hourMarker.FindStringSubmatch(text); x != nil {
		h, _ = strconv.Atoi(x[1])
	} else {
		return latest
	}
	if h < 12 && slot != "morning" {
		h += 12
	}
	at := d.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
	if at.Before(latest) {
		return at
	}
	return latest
}

func (s *Session) offerWindow(text, date, slot string, now time.Time) Reply {
	deadline := expiry(text, date, slot)
	if !now.Before(deadline) {
		return s.say("slot")
	}
	s.WindowUntil = deadline.Unix()
	return s.propose("reattempt", map[string]string{"date": date, "slot": slot, "note": "Customer confirmed"})
}

// A payment prerequisite can be implicit ("once paid") even when the
// speaker never says "prepaid". It must veto the entire schedule path.
var prerequisite = regexp.MustCompile(`(?i)\b(once|until|provided|pending|unless|subject to|depends on|tabhi|sirf|pehle)\b|तभी|पहले भुगतान|सफल होने|शर्त|இருந்தால்|செலுத்திய பிறகு|வெற்றி பெற்றால்`)
