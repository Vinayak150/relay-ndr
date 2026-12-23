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
func (s *Session) Takeover() { s.Taken = true; s.Pending = nil }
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

func (s *Session) Turn(raw string, now time.Time, check PinCheck) Reply {
	if s.OptedOut {
		return Reply{}
	}
	text := strings.Trim(strings.ToLower(strings.Join(strings.Fields(raw), " ")), " .,!?।")
	s.detect(text)
	s.Language = s.Policy.Language(s.Language)
	text = strings.ReplaceAll(text, "’", "'")
	if withdrawsContact(text) {
		s.OptedOut = true
		s.Closed = true
		s.Pending = nil
		s.Revision++
		r := s.say("opt_out")
		r.Decision = &Decision{"opt-out", s.Revision, map[string]string{}}
		return r
	}
	if s.Closed || s.Taken || text == "" {
		return Reply{}
	}
	s.Responded = true
	prior := s.Pending
	s.Pending = nil
	if has(text, "idiot", "go to hell", "worst company", "बेकार", "பயனற்ற", "bekaar", "pagal", "stop wasting") {
		s.Closed = true
		return s.say("close_politely")
	}
	if has(text, "discount", "refund", "free delivery", "छूट", "रिफंड", "தள்ளுபடி", "பணம் திரும்ப", "पैसे वापस", "இலவச டெலிவரி", "waive shipping") {
		return s.say("no_promise")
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
		if prior.Action == "reattempt" && !tms.ValidSlot(now, prior.Fields["date"], prior.Fields["slot"]) {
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
	if requiresClarification(text) {
		return s.Question(s.Topics(text, now)[0])
	}
	if returnIntent(text) {
		return s.propose("rto", map[string]string{"reason": "customer confirmed return"})
	}
	if paymentIntent(text) {
		return s.propose("payment-mode", map[string]string{"mode": "prepaid"})
	}
	if word(text, "address", "pincode", "landmark", "पता", "முகவரி") || s.Reason == "ADDRESS_ISSUE" && len(digits.FindString(text)) > 0 || prior != nil && prior.Action == "address" && digits.MatchString(text) {
		f := map[string]string{"city": s.City}
		if prior != nil && prior.Action == "address" {
			f = prior.Fields
		}
		body := addressStart.ReplaceAllString(strings.TrimSpace(raw), "")
		if m := landmark.FindStringSubmatch(body); m != nil {
			f["line1"] = strings.TrimSpace(m[1])
			f["landmark"] = strings.TrimSpace(m[2] + m[3])
		}
		pins := digits.FindAllString(raw, -1)
		if len(pins) == 1 {
			f["pincode"] = pins[0]
		} else {
			delete(f, "pincode")
		}
		if !validAddress(f, check) {
			s.Revision++
			s.Pending = &Decision{"address", 0, f}
			if f["landmark"] == "" || f["line1"] == "" {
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
	offset := -1
	switch {
	case has(text, "day after tomorrow", "परसों", "மறுநாள்") || word(text, "parso", "parson"):
		offset = 2
	case has(text, "the next day", "following day") || word(text, "tomorrow", "kal", "कल", "நாளை", "நாளைக்கு", "naalaiku", "naalaikku"):
		offset = 1
	case word(text, "today", "aaj", "आज", "இன்று"):
		offset = 0
	}
	count := 0
	for k, ws := range map[string][]string{"morning": {"morning", "subah", "savere", "savera", "सुबह", "सवेरे", "காலை"}, "afternoon": {"afternoon", "dopahar", "दोपहर", "மதியம்"}, "evening": {"evening", "shaam", "sham", "शाम", "மாலை"}} {
		if word(text, ws...) {
			slot = k
			count++
		}
	}
	if count > 1 || word(text, "or", "या", "instead-of") {
		return s.say("clarify")
	}
	if count == 0 && offset < 0 {
		return s.say("redirect")
	}
	if offset >= 0 {
		date = now.In(ist).AddDate(0, 0, offset).Format(time.DateOnly)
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
	return s.propose("reattempt", map[string]string{"date": date, "slot": slot, "note": "Customer confirmed"})
}
