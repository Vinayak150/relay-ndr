package chat

import (
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed intent161.json
var intentBytes []byte
var verifier161 struct {
	Labels        []string
	Bias          []float64
	Slope, Offset float64
	Weights       map[string][]float64
}

func init() {
	if err := json.Unmarshal(intentBytes, &verifier161); err != nil {
		panic(err)
	}
	intentBytes = nil
}

// Infer locally. Binary character features preserve Indic vowel marks and
// avoid memorising or transmitting the current customer's text.
func semanticIntent(raw string) (string, float64) {
	if len(raw) > 2400 || utf8.RuneCountInString(raw) > 600 {
		return "", 0
	}
	t := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, raw)
	chars := []rune(" " + strings.Join(strings.Fields(t), " ") + " ")
	m := &verifier161
	scores := make([]float64, len(m.Labels))
	seen := map[string]bool{}
	norm := 0.0
	for n := 2; n <= 5; n++ {
		for i := 0; i+n <= len(chars); i++ {
			k := string(chars[i : i+n])
			w := m.Weights[k]
			if w == nil || seen[k] {
				continue
			}
			seen[k] = true
			norm += w[0] * w[0]
			for j, v := range w[1:] {
				scores[j] += w[0] * v
			}
		}
	}
	if norm == 0 {
		return "", 0
	}
	first, second := math.Inf(-1), math.Inf(-1)
	label := ""
	for j, v := range scores {
		x := m.Bias[j] + v/math.Sqrt(norm)
		if x > first {
			second, first, label = first, x, m.Labels[j]
		} else if x > second {
			second = x
		}
	}
	return label, 1 / (1 + math.Exp(-m.Offset-m.Slope*(first-second)))
}

// A model can only withhold a proposal or refine a clarification.
// The deterministic engine retains exclusive control over consent and STOP.
func (s *Session) Turn(raw string, now time.Time, check PinCheck) Reply {
	return s.turn(raw, now, check, true)
}

func (s *Session) turn(raw string, now time.Time, check PinCheck, useFocus bool) Reply {
	before := s.Revision
	prior := s.Pending
	options := s.Options
	until := s.WindowUntil
	if options == nil && prior != nil && prior.Revision == before {
		raw = tamilTransferContext(raw, prior, until, now)
		raw = meetingContext42(raw, prior, until, now)
	}
	r := s.interpret(raw, now, check)
	if r.Decision == nil && !s.OptedOut && !s.Taken && !s.Closed && deferred21(raw, now) && (r.Kind == "confirm" || r.Kind == "clarify" || r.Kind == "redirect") {
		s.Options = nil
		return s.withhold18()
	}
	if useFocus && (r.Kind == "clarify" || r.Kind == "redirect") && r.Decision == nil && !s.Closed && !s.OptedOut && !s.Taken && s.Options == nil && options == nil && s.Pending == nil && s.Revision == before && prior != nil && prior.Revision == before && now.Unix() < until && s.Policy.Allows("reattempt") {
		if slot := focus21(raw, prior, now); slot != "" {
			r = s.offerWindow("", prior.Fields["date"], slot, now)
		}
	}
	r = s.review18(raw, prior, before, r)
	if r.Kind == "confirm" && r.Decision == nil && s.Pending != nil && s.Pending.Revision > before && s.Pending.Action != "address" && competingTask(raw) {
		return s.withhold18()
	}
	if s.Taken || s.Closed || s.OptedOut || r.Decision != nil {
		return r
	}
	proposal := r.Kind == "confirm" && s.Pending != nil && s.Revision > before && (s.Pending.Action == "reattempt" || s.Pending.Action == "payment-mode")
	if r.Kind == "confirm" && s.Pending != nil && s.Pending.Revision > before && (unresolvedConsent20(raw) || s.Pending.Action != "address" && (differentObject19(raw) || outside19(raw))) {
		return s.withhold18()
	}
	if proposal && s.Pending.Action == "reattempt" && options == nil && unsupportedSchedule(raw, prior, now) {
		return s.withhold18()
	}
	if prior != nil && prior.Revision == before && before > 0 && (r.Kind == "redirect" || proposal) {
		state := prior.Action
		if state == "reattempt" {
			state = prior.Fields["slot"]
		}
		intent := contextual17(state, raw)
		if proposal && intent == "hold" && unresolved17(raw) {
			s.Pending = nil
			s.WindowUntil = 0
			s.InferredClock, s.DeliveryOnly = false, false
			return s.Question(TopicScope)
		}
		if r.Kind == "redirect" {
			switch intent {
			case "pay":
				return s.Question(TopicPayment)
			case "day":
				return s.Question(TopicDay)
			case "morning", "afternoon", "evening":
				return s.Question(TopicSlot)
			case "hold":
				return s.Question(TopicScope)
			}
		}
	}
	if !proposal && r.Kind != "redirect" {
		return r
	}
	t := strings.ToLower(raw)
	if !proposal && !has(t, "delivery", "parcel", "pay", "paid", "cash", "slot", "return", "link", "order", "bhej", "paisa", "paise", "पैस", "भेज", "डिलीवरी", "भुगतान", "लिंक", "பண", "லிங்க", "அனுப்ப", "சலுகை", "டெலிவரி") {
		return r
	}
	// A bare ordinal has no independent intent. Verify its resolved referent
	// only when the interpreter produced exactly that displayed option.
	evidence := raw
	if n := ordinal19(raw); proposal && options != nil && n > 0 && n <= len(options.Items) && s.Pending.Action == "reattempt" {
		v := options.Items[n-1]
		if s.Pending.Fields["date"] != v.Date || s.Pending.Fields["slot"] != v.Slot {
			return s.withhold18()
		}
		evidence = v.Date + " " + v.Slot
	}
	label, p := semanticIntent(evidence)
	if p < .95 {
		return r
	}
	if proposal {
		if label != "hold" && label != "stop" {
			return r
		}
		s.Pending = nil
		s.WindowUntil = 0
		s.InferredClock, s.DeliveryOnly = false, false
		return s.Question(TopicScope)
	}
	switch label {
	case "hold", "stop", "cancel":
		return s.Question(TopicScope)
	case "pay":
		return s.Question(TopicPayment)
	case "morning", "afternoon", "evening":
		return s.Question(TopicSlot)
	}
	return r
}
