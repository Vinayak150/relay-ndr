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
	if prior == nil {
		return ""
	}
	explicitMarker := has(t, "बजे", "மணி", "baje") && deliveryVerb.MatchString(t)
	anchored := prior.Action == "reattempt" && prior.Revision == 0 && prior.Fields["date"] == day && prior.Fields["slot"] == ""
	if !anchored && !explicitMarker {
		return ""
	}
	clocks := clockToken.FindAllStringSubmatch(latinDigits(t), -1)
	if len(clocks) != 1 || rangeClock.MatchString(latinDigits(t)) {
		return ""
	}
	c := clocks[0]
	if len(c[1]) != 1 || c[2] == "" || c[3]+c[4] != "" || c[1] == "0" || c[1] < "8" && !explicitMarker {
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
			"Only a window is available, not an exact time. Confirming changes delivery only. Payment stays unchanged. ",
			"Exact time fix nahi hoga. Sirf delivery slot confirm hoga. Payment nahi badlega. ",
			"सटीक समय की गारंटी नहीं है। केवल डिलीवरी का स्लॉट तय होगा। भुगतान का तरीका नहीं बदलेगा। ",
			"சரியான நேரத்திற்கு உத்தரவாதம் இல்லை. டெலிவரி நேரப் பகுதி மட்டும் உறுதியாகும். பணம் செலுத்தும் முறை மாறாது. ")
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
var prerequisite = regexp.MustCompile(`(?i)\b(once|until|provided|pending|unless|subject to|depends on|tabhi|sirf|pehle)\b|तभी|पहले भुगतान|होने पर|के बाद ही|करने पर|सफल होने|शर्त|இருந்தால்|ப்பட்டால்|மட்டுமே|செலுத்திய பிறகு|வெற்றி பெற்றால்`)

// Corrections have a focus and an exclusion. Discharge the exclusion only
// if it names exactly the pending slot. Do not remove unparsed words.
func bindCorrection(t string, prior *Decision, now time.Time) string {
	if prior == nil || prior.Action != "reattempt" || prior.Revision == 0 {
		return t
	}
	for _, link := range []string{" instead of ", " rather than ", " ki jagah "} {
		left, old, ok := strings.Cut(t, link)
		if !ok || !word(old, "morning", "afternoon", "evening", "subah", "shaam", "dopahar") || len(strings.Fields(old)) != 1 {
			continue
		}
		_, removed := scheduleParts(old, now)
		days, want := scheduleParts(left, now)
		if len(removed) == 1 && removed[0] == prior.Fields["slot"] && len(want) == 1 && want[0] != removed[0] && len(days) <= 1 &&
			(len(days) == 0 || days[0] == prior.Fields["date"]) {
			return left
		}
	}
	return t
}

// A postposed meridiem modifies the numeric clock. A separate named
// window remains a second constraint and can still contradict that clock.
var tamilPM = regexp.MustCompile(`\b([0-9]{1,2}:[0-9]{2}) +மணி +பிற்பகல்([ ,.!?]|$)`)

func localClock(t string) string {
	if !strings.Contains(t, "பிற்பகல்") {
		return t
	}
	return tamilPM.ReplaceAllString(latinDigits(t), "${1} pm${2}")
}

// A change-of-mind clause revokes the older proposal. A following,
// independent scheduling clause still has to pass the full safety pipeline.
func replacementClause(t string, prior *Decision, now time.Time) string {
	if (prior != nil && prior.Action != "rto") || returnIntent(t) || paymentIntent(t) {
		return t
	}
	for _, prefix := range []string{"i've changed my mind and ", "i changed my mind, ", "i have changed my mind and ", "changed my mind, "} {
		if rest, ok := strings.CutPrefix(t, prefix); ok && deliveryVerb.MatchString(rest) {
			days, slots := scheduleParts(rest, now)
			if len(days) == 1 && len(slots) == 1 {
				return rest
			}
		}
	}
	return t
}
