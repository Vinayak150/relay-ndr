// Package chat interprets turns locally. Only a returned Decision authorizes a write.
package chat

import (
	"regexp"
	"relay/internal/tms"
	"strings"
	"time"
)

type Decision struct {
	Action   string
	Revision int
	Fields   map[string]string
}
type Reply struct {
	Kind, Text string
	Decision   *Decision
}
type Session struct {
	Options                                      *WindowOptions `json:",omitempty"`
	WindowUntil                                  int64
	DeliveryOnly, InferredClock                  bool
	Language, Reason, City                       string
	Pending                                      *Decision
	Policy                                       Policy
	Revision                                     int
	Closed, OptedOut, Taken, Reminded, Responded bool
}
type PinCheck func(city, pin string) bool

func (s *Session) Open() Reply {
	if s.Closed || s.Taken || s.OptedOut {
		return Reply{}
	}
	k := map[string]string{"CUSTOMER_REFUSED": "refused", "ADDRESS_ISSUE": "address", "COD_NOT_READY": "cash", "FUTURE_DELIVERY_REQUESTED": "slot", "CUSTOMER_NOT_REACHABLE": "missed"}[s.Reason]
	if k == "" {
		k = "missed"
	}
	r := s.say(k)
	if s.Policy.Tone == "courteous" {
		r.Text = s.choose("Sorry for the inconvenience. ", "Takleef ke liye maaf kijiye. ", "असुविधा के लिए क्षमा करें। ", "சிரமத்திற்கு மன்னிக்கவும். ") + r.Text
	}
	return r
}

// Silence is called by the scheduler when the next reply window expires.
func (s *Session) Silence() Reply {
	if s.Closed || s.Taken || s.OptedOut || s.Responded {
		return Reply{}
	}
	if !s.Reminded {
		s.Reminded = true
		return s.say("remind")
	}
	s.Taken = true
	return Reply{Kind: "handoff"}
}
func (s *Session) Takeover() { s.Taken = true; s.Pending = nil; s.Options = nil }
func (s *Session) propose(action string, fields map[string]string) Reply {
	if !s.Policy.Allows(action) {
		s.Takeover()
		return s.policyReply()
	}
	s.Revision++
	s.Pending = &Decision{action, s.Revision, fields}
	return s.confirmation()
}
func has(text string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(text, w) {
			return true
		}
	}
	return false
}
func word(text string, ws ...string) bool {
	for _, v := range strings.FieldsFunc(text, func(c rune) bool { return strings.ContainsRune(" .,?!।;:-\n", c) }) {
		for _, w := range ws {
			if v == w {
				return true
			}
		}
	}
	return false
}

var digits = regexp.MustCompile(`[0-9]{4,}`)
var addressStart = regexp.MustCompile(`(?i)^.*?(?:full address:|it is |गलत है।|தவறு\.|galat hai\.|missing tha\.|address:|wrong\.(?:\s*it is)?)\s*`)
var landmark = regexp.MustCompile(`(?i)^(.+),\s*(?:(?:near|landmark)\s+([^,]+)|([^,]+?)\s+(?:ke paas|के पास|அருகில்))\s*(?:,.*)?$`)
var ist = time.FixedZone("IST", 19800)

func (s *Session) interpret(raw string, now time.Time, check PinCheck) Reply {
	if s.OptedOut {
		return Reply{}
	}
	text := strings.Trim(strings.ToLower(strings.Join(strings.Fields(raw), " ")), " .,!?।")
	requested := requestedLanguage(text)
	if requested != "" {
		s.Language = requested
	} else {
		s.detect(text)
	}
	s.Language = s.Policy.Language(s.Language)
	text = strings.ReplaceAll(text, "’", "'")
	if withdrawsContact(text) || mute17.MatchString(text) || stopFuture18.MatchString(text) {
		return s.suppressContact()
	}
	if s.Closed || s.Taken || text == "" {
		return Reply{}
	}
	s.Responded = true
	if !s.liveOptions(now) {
		s.Options = nil
	}
	if requested != "" && s.Options != nil {
		return s.choiceQuestion()
	}
	oldOptions := s.Options
	s.Options = nil
	if requested != "" {
		if s.Pending != nil && s.Pending.Revision > 0 {
			return s.confirmation()
		}
		if s.Pending != nil && s.Pending.Action == "address" {
			return s.say("address")
		}
		if s.Pending != nil && s.Pending.Action == "reattempt" {
			if s.Pending.Fields["date"] == "" {
				return s.Question(TopicDay)
			}
			return s.Question(TopicSlot)
		}
		return s.Open()
	}
	prior := s.Pending
	deadline := s.WindowUntil
	s.WindowUntil = 0
	s.DeliveryOnly, s.InferredClock = false, false
	s.Pending = nil
	if has(text, "idiot", "go to hell", "worst company", "बेकार", "பயனற்ற", "bekaar", "pagal", "stop wasting") {
		s.Closed = true
		return s.say("close_politely")
	}
	if paymentRisk(text) {
		return Reply{Kind: "payment_safety", Text: s.choose(
			"I can’t verify that payment request. Don’t open an unfamiliar link or share an OTP or UPI PIN. Check the order in the seller’s official app or website.",
			"Main ye payment request verify nahi kar sakta. Anjaan link mat kholo aur OTP ya UPI PIN share mat karo. Seller ke official app ya website par order check karo.",
			"मैं इस भुगतान अनुरोध की पुष्टि नहीं कर सकता। अनजान लिंक न खोलें और ओटीपी या यूपीआई पिन किसी को न बताएं। विक्रेता के आधिकारिक ऐप या वेबसाइट पर अपना ऑर्डर जाँचें।",
			"இந்தப் பணக் கோரிக்கையை என்னால் சரிபார்க்க முடியாது. அறிமுகமற்ற இணைப்பைத் திறக்காதீர்கள். OTP அல்லது UPI PIN பகிராதீர்கள். விற்பனையாளரின் அதிகாரப்பூர்வ செயலி அல்லது இணையதளத்தில் ஆர்டரைச் சரிபார்க்கவும்.")}
	}
	if nonShipmentObject(text) || otherTask(text) {
		return s.Question(TopicScope)
	}
	if has(text, "धनवापसी", "धन वापसी", "பணத்தைத் திரும்ப", "பணத்தை திரும்ப", "discount", "refund", "free delivery", "छूट", "डिस्काउंट", "डिस्काउन्ट", "டிஸ்கவுண்ட்", "रिफंड", "தள்ளுபடி", "பணம் திரும்ப", "பணம் திருப்பி", "பணத்தை திருப்பி", "பணத்தைத் திருப்பி", "தொகையை திருப்பி", "ரீஃபண்ட்", "पैसा वापस", "पैसे लौट", "paise wapas", "paisa wapas", "money back", "पैसे वापस", "இலவச டெலிவரி", "waive shipping") {
		return s.say("no_promise")
	}
	// A report of payment is never authorisation to request another payment.
	if reportedPayment(text) || has(text, "paisa chukta", "paise chukta", "भुगतान चुकाया", "पैसा दिया जा चुका") {
		return Reply{Kind: "clarify", Text: s.choose("I can’t verify payment here. Please check the seller’s order status before paying again.", "Yahan payment verify nahi kar sakte. Dobara pay karne se pehle seller se status check karein.", "यहाँ भुगतान की पुष्टि नहीं हो सकती। दोबारा भुगतान से पहले विक्रेता से स्थिति जाँचें।", "இங்கு பணம் செலுத்தியதை உறுதிப்படுத்த முடியாது. மீண்டும் செலுத்தும் முன் விற்பனையாளரிடம் சரிபார்க்கவும்.")}
	}
	if repeatsWithoutContext(text, prior, now) {
		return s.Question(TopicScope)
	}
	// The bare Tamil "following day" has two possible anchors during
	// a revision. Ask for a date instead of silently moving the offer.
	if prior != nil && prior.Action == "reattempt" && prior.Revision > 0 && oldOptions == nil && word(text, "மறுநாள்") && !strings.Contains(text, "நாளை மறுநாள்") {
		return s.Question(TopicDay)
	}
	if r, ok := s.composeWindows(text, prior, oldOptions, now); ok {
		return r
	}
	switch text {
	case "yes", "yes, correct", "correct", "confirm", "yes please", "haan", "haan sahi hai", "हाँ", "हां", "हाँ, सही है", "ஆம்", "ஆம், சரி", "ok":
		if prior == nil || prior.Revision == 0 {
			s.Pending = prior
			return s.say("clarify")
		}
		if !s.Policy.Allows(prior.Action) {
			s.Takeover()
			return s.policyReply()
		}
		if prior.Action == "reattempt" && (!tms.ValidSlot(now, prior.Fields["date"], prior.Fields["slot"]) || deadline > 0 && now.Unix() >= deadline) {
			return s.say("slot")
		}
		if prior.Action == "address" && !validAddress(prior.Fields, check) {
			return s.say("pin")
		}
		s.Closed = true
		r := s.say("processing")
		r.Decision = prior
		return r
	}
	if word(text, "cricket", "match", "मैच", "மேட்ச்") {
		return s.say("redirect")
	}
	if len([]rune(text)) > 600 {
		return s.Question(TopicScope)
	}
	// Only canonicalise a complete request. Partial matches could hide a
	// payment denial or a competing action later in the sentence.
	if cashReplacement.MatchString(text) || linkInstead.MatchString(text) {
		text = "send payment link"
	}
	text = dropDelivery.ReplaceAllString(text, "${1}deliver ${2}")
	if prior != nil && !hasNamedWindow17(text, now) && has(text, "let me check", "need to check", "check with", "ask my family", "pooch ke", "pooch kar", "puch ke", "पूछ कर", "पूछकर", "கேட்டு சொல்", "கேட்டுவிட்டு") {
		return s.Question(TopicScope)
	}
	// Remove a closing courtesy only for whole-turn productions.
	core := thanks20.ReplaceAllString(text, "")
	if slot := resolveEdit28(core, prior, deadline, now); slot != "" {
		return s.offerWindow("", prior.Fields["date"], slot, now)
	}
	core = contrastWindow(core, prior, now)
	text = bindShift20(correction20(core), prior, now)
	if text == "" {
		return s.Question(TopicSlot)
	}
	if refusedShipment20(text) || rejectAndReturn(text) || explicitReturn18(text) {
		text = "return parcel to sender"
	}
	if ambiguousEdit18(text, prior, now) {
		return s.Question(TopicSlot)
	}
	if prior != nil && has(text, "ஸ்லாட்", "நேரம்") && has(text, "திரும்பப் பெற", "ரத்து") && has(text, "வைத்திரு") {
		return s.Question(TopicSlot)
	}
	if r, ok := s.relative17(text, prior, deadline, now); ok {
		return r
	}
	if match := keepAndPay.FindStringSubmatch(text); match != nil && (prior == nil || prior.Action != "address") {
		text = match[1]
	}
	text = directedChange(text, prior, now)
	if text == "" {
		return s.Question(TopicSlot)
	}
	text = resolveContrast(text, prior, now)
	text = signedWindows(text, prior, now)
	text = scopedReplacement(text, prior, now)
	if text == "" {
		return s.Question(TopicScope)
	}
	text = bindCorrection(replacementClause(localClock(text), prior, now), prior, now)
	if prior != nil && prior.Action == "payment-mode" {
		text = scopedTemporalText(text)
	}
	if requiresClarification(text) || uncertain(text) || prerequisite.MatchString(text) && (deliveryVerb.MatchString(text) || has(text, "भुगतान", "பணம்", "payment", "prepaid")) {
		return s.Question(s.Topics(text, now)[0])
	}
	if p, ok := planDelivery(text, prior, now); ok {
		if !tms.ValidSlot(now, p.day, p.window) {
			return s.say("slot")
		}
		s.DeliveryOnly, s.InferredClock = p.separatePayment, p.inferredClock
		return s.offerWindow(text, p.day, p.window, now)
	}
	// An irreversible return and a new delivery slot are incompatible.
	// Never privilege the first recognized action in a mixed request.
	if returnIntent(text) || paymentIntent(text) {
		days, slots := scheduleParts(text, now)
		if len(slots) > 0 || len(days) > 0 && returnIntent(text) {
			return s.Question(TopicScope)
		}
	}
	if returnIntent(text) {
		return s.propose("rto", map[string]string{"reason": "customer confirmed return"})
	}
	if paymentIntent(text) {
		return s.propose("payment-mode", map[string]string{"mode": "prepaid"})
	}
	if landmarkReply.MatchString(strings.TrimSpace(raw)) || word(text, "address", "pincode", "landmark", "पता", "முகவரி") || s.Reason == "ADDRESS_ISSUE" && len(digits.FindString(text)) > 0 || prior != nil && prior.Action == "address" && digits.MatchString(text) {
		f := addressParts(raw, s.City, prior)
		if !validAddress(f, check) {
			s.Revision++
			s.Pending = &Decision{"address", 0, f}
			if f["line1"] != "" && f["landmark"] == "" {
				return Reply{Kind: "address", Text: s.choose("Add a nearby landmark using “Landmark: …”.", "Paas ki jagah “Landmark: …” likh kar bhejiye.", "पास की जगह “लैंडमार्क: …” लिखकर भेजें।", "அருகிலுள்ள இடத்தை “அடையாளம்: …” என அனுப்பவும்.")}
			}
			if f["line1"] == "" {
				return s.say("address")
			}
			return s.say("pin")
		}
		return s.propose("address", f)
	}
	return s.schedule(text, now, prior)
}
func validAddress(f map[string]string, check PinCheck) bool {
	return f["city"] != "" && f["line1"] != "" && f["landmark"] != "" && len(f["pincode"]) == 6 && f["pincode"][0] != '0' && check != nil && check(f["city"], f["pincode"])
}
func (s *Session) schedule(text string, now time.Time, prior *Decision) Reply {
	date, slot := "", ""
	if prior != nil && prior.Action == "reattempt" {
		date = prior.Fields["date"]
		slot = prior.Fields["slot"]
	}
	days, slots := scheduleParts(text, now)
	// A directional correction can mention two slots. The old slot must
	// match the pending proposal and the date must stay the same.
	if len(slots) == 2 && prior != nil && prior.Action == "reattempt" && prior.Revision > 0 && len(days) <= 1 && (len(days) == 0 || days[0] == date) {
		for _, pivot := range []string{" change ", " बदलकर ", " बदल के ", " மாற்றி ", " switch to ", " move to "} {
			left, right, found := strings.Cut(" "+text+" ", pivot)
			if !found {
				continue
			}
			_, old := scheduleParts(left, now)
			_, next := scheduleParts(right, now)
			if len(old) == 1 && old[0] == slot && len(next) == 1 && next[0] != slot {
				slots = next
			}
			break
		}
	}
	// An explicit trailing exclusion can narrow a choice, but only
	// when the requested slot is complete and appears before the veto.
	if len(slots) == 2 && len(days) == 1 {
		for _, pivot := range []string{", na ", ", न ", ", excluding "} {
			left, right, found := strings.Cut(text, pivot)
			if !found {
				continue
			}
			day, chosen := scheduleParts(left, now)
			excludedDays, excluded := scheduleParts(right, now)
			if len(day) == 1 && len(chosen) == 1 && len(excludedDays) == 0 && len(excluded) == 1 && chosen[0] != excluded[0] {
				slots = chosen
			}
			break
		}
	}
	if len(slots) > 1 && slots[0] == "" {
		return s.Question(TopicSlot)
	}
	if len(days) > 1 || len(slots) > 1 || word(text, "or", "या", "instead-of") {
		return s.say("clarify")
	}
	if len(days)+len(slots) == 0 {
		return s.say("redirect")
	}
	if len(days) == 1 {
		date = days[0]
	}
	if len(slots) == 1 {
		slot = slots[0]
	}
	if date == "" || slot == "" {
		s.Pending = &Decision{"reattempt", 0, map[string]string{"date": date, "slot": slot}}
		q := s.say("slot")
		if date == "" && slot != "" {
			q.Text = s.Question(TopicDay).Text
		}
		if date != "" && slot == "" {
			q.Text = s.Question(TopicSlot).Text
		}
		return q
	}
	if !tms.ValidSlot(now, date, slot) {
		return s.say("slot")
	}
	r := s.offerWindow(text, date, slot, now)
	if r.Kind == "confirm" && clockSlot(text, slots) != "" {
		r.Text = s.choose("Only a delivery window is available. ", "Exact time fix nahi kar sakte. ", "केवल समय का स्लॉट उपलब्ध है। ", "குறிப்பிட்ட நேரத்திற்கு உத்தரவாதம் இல்லை. ") + r.Text
	}
	return r
}

func (s *Session) suppressContact() Reply {
	s.Options = nil
	s.OptedOut = true
	s.Closed = true
	s.Pending = nil
	s.Revision++
	r := s.say("opt_out")
	r.Decision = &Decision{"opt-out", s.Revision, map[string]string{}}
	return r
}
