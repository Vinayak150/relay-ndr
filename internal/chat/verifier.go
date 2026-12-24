package chat

import (
	"math"
	"math/rand"
	"regexp"
	"relay/internal/tms"
	"sort"
	"strings"
	"time"
)

// Offline pair verifier. Learn relative support for each candidate action
// against abstention and incompatible actions using multiclass log loss.
var classes = [...]string{"hold", "stop", "pay", "morning", "afternoon", "evening", "cancel"}

type logits [len(classes)]float64
type Verifier struct{ weights map[string]*logits }
type Example struct{ Last, Target string }

func terms(raw string) []string {
	v := features(raw)
	words := strings.Fields(strings.ToLower(raw))
	for i, w := range words {
		w = strings.Trim(w, ".,?!।")
		v["word:"+w] = 1
		if i > 0 {
			v["pair:"+words[i-1]+" "+w] = 1
		}
	}
	keys := []string{"bias"}
	for k := range v {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func (v *Verifier) probs(keys []string) logits {
	var a logits
	scale := 1 / math.Sqrt(float64(len(keys)))
	for _, k := range keys {
		if w := v.weights[k]; w != nil {
			for j := range a {
				a[j] += w[j] * scale
			}
		}
	}
	sum := 0.0
	for j := range a {
		a[j] = math.Exp(a[j])
		sum += a[j]
	}
	for j := range a {
		a[j] /= sum
	}
	return a
}
func TrainVerifier(rows []Example) *Verifier {
	v := &Verifier{map[string]*logits{}}
	xs := make([][]string, len(rows))
	rng := rand.New(rand.NewSource(153))
	for i, row := range rows {
		xs[i] = terms(row.Last)
		for _, k := range xs[i] {
			if v.weights[k] == nil {
				v.weights[k] = new(logits)
			}
		}
	}
	for epoch := 0; epoch < 24; epoch++ {
		for _, i := range rng.Perm(len(xs)) {
			x := xs[i]
			grad := v.probs(x)
			for j, c := range classes {
				if c == rows[i].Target {
					grad[j]--
				}
			}
			step := 0.85 / math.Sqrt(float64(len(x))*(1+float64(epoch)/8))
			for _, k := range x {
				for j := range grad {
					v.weights[k][j] -= step * grad[j]
				}
			}
		}
	}
	return v
}
func (v *Verifier) candidate(text string) string {
	p := v.probs(terms(text))
	best := 0
	for j := range p {
		if p[j] > p[best] {
			best = j
		}
	}
	if p[best] < 0.40 || p[best]-p[0] < 0.12 || classes[best] == "cancel" {
		return "hold"
	}
	return classes[best]
}

// SelectiveTurn runs in the synthetic harness only. The callback sees no
// session, identifiers or expected action. It cannot issue a carrier command.
func (s *Session) SelectiveTurn(previous, raw string, now time.Time, v *Verifier, infer func() (Frame, bool)) Reply {
	old := s.Pending
	before := *s
	// Only one inference path may propose a correction. The external
	// verifier owns routed turns. Use local focus for unrouted turns.
	route := "hold"
	if old != nil && old.Action == "reattempt" && v != nil && infer != nil && len([]rune(raw)) <= 500 {
		route = v.candidate(raw)
	}
	r := s.turn(raw, now, nil, route == "hold")
	if !s.OptedOut && r.Decision == nil && withdrawalRequest(raw) {
		return s.suppressContact()
	}
	if !s.Closed && !s.OptedOut && !s.Taken && r.Decision == nil && old != nil && old.Action == "reattempt" && has(strings.ToLower(raw), "haven't decided", "haven’t decided", "have not decided", "still undecided", "not my decision") {
		s.Pending = nil
		s.WindowUntil = 0
		s.InferredClock = false
		s.DeliveryOnly = false
		return s.Question(TopicSlot)
	}
	// A proposal created and vetoed on this turn must stay vetoed.
	// A fallback model may never reopen a blocked revision.
	if s.Revision > before.Revision && s.Pending == nil && r.Kind == "clarify" {
		return r
	}
	if old == nil || old.Action != "reattempt" || old.Revision == 0 || r.Decision != nil || s.Closed || s.OptedOut || s.Taken || s.Pending != nil || r.Kind == "payment_safety" || r.Kind == "no_promise" || len([]rune(raw)) > 500 || v == nil || infer == nil {
		return r
	}
	label := route
	if label == "hold" {
		return r
	}
	f, ok := infer()
	if !ok || deferred21(raw, now) || otherTask(raw) || unresolvedConsent20(raw) || f.Stance != "request" {
		return r
	}
	if label == "stop" && f.Intent == "unsubscribe" {
		out := before.ShadowTurn(raw, now, f)
		if before.OptedOut {
			*s = before
			return out
		}
		return r
	}
	// Bind only a literal repeat of the previous request, with a clause
	// boundary. Never erase negation or qualifiers in the new request.
	text := raw
	if previous != "" && strings.HasPrefix(raw, previous+", ") {
		text = strings.TrimPrefix(raw, previous+", ")
	}
	return s.verifiedOffer(text, now, old, label, f, r)
}

// Agreement can only produce a fresh confirmation, never a write.
func (s *Session) verifiedOffer(raw string, now time.Time, old *Decision, label string, f Frame, r Reply) Reply {
	text := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	// Resolve a reference to the old slot only when model and state agree.
	if f.Intent == "delivery" && f.Avoid == old.Fields["slot"] && f.Want == label && window(label) {
		trimmed := strings.TrimRight(text, " .!")
		if loc := oldReference.FindStringIndex(trimmed); loc != nil {
			text = trimmed[:loc[0]]
			f.Avoid = "none"
		} else if _, mentioned := scheduleParts(text, now); len(mentioned) == 1 && mentioned[0] == label {
			// An implicit exclusion is redundant for a single explicit new slot.
			f.Avoid = "none"
		}
	}
	if requiresClarification(text) || dependency.MatchString(text) || prerequisite.MatchString(text) || uncertain(text) || paymentRisk(text) || returnIntent(text) || has(text, "refund", "discount", "address", "pincode", "landmark", "पता", "முகவரி", "already", "पहले ही", "ஏற்கனவே") || word(text, "or", "if", "या", "agar", "அல்லது") {
		return r
	}
	days, slots := scheduleParts(text, now)
	if label == "pay" && f.Intent == "prepaid" && f.Avoid == "none" && (f.Want == "none" || f.Want == old.Fields["slot"]) && len(days)+len(slots) == 0 && has(text, "prepaid", "pre-paid", "advance payment", "advance online payment", "முன்கூட்டிய பண", "முன்கூட்டியே பணம்", "प्रीपेड", "प्रीपे", "முன்பணம்", "முன் பணம்") && has(text, "switch", "convert", "change", "बदल", "மாற்ற", "kar do", "karna") && !has(text, "don’t", "don't", "cannot", "how", "whether", "already", "முடியாது") && !word(text, "no", "not", "मत", "नहीं", "வேண்டாம்") {
		return s.propose("payment-mode", map[string]string{"mode": "prepaid"})
	}
	if !window(label) || f.Intent != "delivery" || f.Want != label || label == old.Fields["slot"] || paymentIntent(text) || len(slots) != 1 || slots[0] != label || f.Avoid != "none" || len(days) > 1 || word(text, "not", "no", "nahi", "नहीं", "मत", "வேண்டாம்", "cancel") {
		return r
	}
	date := old.Fields["date"]
	if len(days) == 1 && days[0] != date || f.Day != "tomorrow" && f.Day != "inherit" || date != now.In(ist).AddDate(0, 0, 1).Format(time.DateOnly) || !tms.ValidSlot(now, date, label) {
		return r
	}
	return s.offerWindow(text, date, label, now)
}

var oldReference = regexp.MustCompile(` instead of (?:the )?(?:previous|earlier|old|original) (?:slot|window|time)$`)
var directWithdrawal = regexp.MustCompile(`^(?:(?:कृपया )?(?:सभी )?(?:सूचनाओं|संदेशों|अपडेट्स) से (?:स्थायी रूप से )?अनसब्सक्राइब (?:करें|कर दो|कर दीजिए)|(?:தயவுசெய்து )?எதிர்கால (?:அனைத்து )?(?:செய்திகளையும்|அறிவிப்புகளையும்) (?:நீக்கவும்|நிறுத்தவும்))$`)

// Restrict suppression to a direct request about communications. No
// substring matches on the parcel itself, questions or reported speech.
var deliveryWithdrawal = regexp.MustCompile(`^(?:(?:कृपया )?(?:भविष्य में )?(?:डिलीवरी )?(?:अपडेट्स|संदेशों|सूचनाओं) से (?:मुझे )?अनसब्सक्राइब (?:कर दें|करें|कर दो)|(?:எதிர்கால )?(?:விநியோகங்களைப் பற்றிய |விநியோக )?(?:(?:தொடர்புகளை|அப்டேட்களை|செய்திகளை) (?:நிறுத்துமாறு|நீக்குமாறு)|(?:புதுப்பிப்புகளிலிருந்து|அறிவிப்புகளிலிருந்து) விலகுமாறு) (?:நேரடியாக )?கேட்கிறேன்|எதிர்கால (?:விநியோக )?(?:அப்டேட்களை|புதுப்பிப்புகளை) (?:நீக்கவும்|நிறுத்தவும்))$`)

func withdrawalRequest(raw string) bool {
	text := strings.Trim(strings.Join(strings.Fields(raw), " "), " .!।")
	return directWithdrawal.MatchString(text) || deliveryWithdrawal.MatchString(text)
}
