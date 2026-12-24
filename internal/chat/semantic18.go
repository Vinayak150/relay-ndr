package chat

import (
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"unicode"
)

//go:embed semantic18.json
var semanticBytes []byte

var net18 struct {
	Labels             []string
	Scale, Temperature float64
	Features           map[string][]float64
	Bias, Offset       []float64
	Head               [][]float64
}

func init() {
	if err := json.Unmarshal(semanticBytes, &net18); err != nil {
		panic(err)
	}
	semanticBytes = nil
}

// Match the trainer's binary TF-IDF and temperature-scaled tanh network.
// Only the current turn is featurized. No inputs are stored or sent out.
func predict18(t string) (string, float64) {
	if len(t) > 2400 {
		return "", 0
	}
	t = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, t)
	a := []rune(" " + strings.Join(strings.Fields(t), " ") + " ")
	if len(a) > 602 {
		return "", 0
	}
	m := &net18
	seen := map[string]bool{}
	hidden := make([]float64, len(m.Bias))
	norm := 0.
	for n := 2; n <= 5; n++ {
		for i := 0; i+n <= len(a); i++ {
			k := string(a[i : i+n])
			w := m.Features[k]
			if w == nil || seen[k] {
				continue
			}
			seen[k] = true
			norm += w[0] * w[0]
			for j, v := range w[1:] {
				hidden[j] += w[0] * v
			}
		}
	}
	if len(seen) < 5 {
		return "", 0
	}
	score := append([]float64(nil), m.Offset...)
	for j, h := range hidden {
		v := math.Tanh(h*m.Scale/math.Sqrt(norm) + m.Bias[j])
		for i, w := range m.Head[j] {
			score[i] += v * w
		}
	}
	best := 0
	for i, v := range score {
		if v > score[best] {
			best = i
		}
	}
	sum := 0.
	for _, v := range score {
		sum += math.Exp((v - score[best]) / m.Temperature)
	}
	return m.Labels[best], 1 / sum
}

// Only inspect an active proposal or a redirect. Never reinterpret STOP,
// a completed decision, a takeover, or an address. Rejections of an
// appointment must not be converted into returns of the whole shipment.
func (s *Session) review18(raw string, prior *Decision, before int, r Reply) Reply {
	if s.Closed || s.Taken || s.OptedOut || r.Decision != nil {
		return r
	}
	offer := r.Kind == "confirm" && s.Pending != nil && s.Pending.Revision > before && s.Pending.Action != "address"
	if !offer && r.Kind != "redirect" {
		return r
	}
	t := strings.ToLower(raw)
	if word(t, "cricket", "match", "मैच", "மேட்ச்") {
		return r
	}
	// A conditional instruction cannot become an offer via a later bare yes,
	// even without a previous slot or if the learned model abstains.
	if offer && has(t, "only after", "not until", "once i confirm", "after i check", "after i confirm", "before i confirm", "permission first", "approval first", "confirm karne ke baad", "पूछने के बाद", "अनुमति के बाद", "உறுதி செய்த பிறகு", "அனுமதி கிடைத்த பிறகு") {
		return s.withhold18()
	}
	if prior == nil || prior.Revision != before || before <= 0 || prior.Action != "reattempt" {
		return r
	}
	y, p := predict18(t)
	deferChoice := has(t, "let me check", "need to check", "not final", "not definite", "tentative", "depends on", "check with", "ask first", "before i confirm", "might be", "abhi confirm mat", "pehle puch", "pehle pooch", "puch ke", "pooch ke", "soch ke", "pakka nahi", "पूछकर", "पूछ कर", "तय नहीं", "पक्का नहीं", "கேட்க வேண்டும்", "கேட்டுவிட்டு", "கேட்டுப்", "இன்னும் உறுதி", "முடிவு செய்ய")
	timeObject := word(t, "slot", "window", "timing", "appointment", "स्लॉट", "समय", "ஸ்லாட்", "நேரம்")
	if offer {
		if !(deferChoice || s.Pending.Action == "rto" && timeObject || y == "hold" && p >= .95 && unresolved17(t)) {
			return r
		}
		return s.withhold18()
	}
	if deferChoice {
		return s.Question(TopicScope)
	}
	if p < .85 {
		return r
	}
	switch y {
	case "hold", "stop", "cancel":
		return s.Question(TopicScope)
	case "day":
		return s.Question(TopicDay)
	case "morning", "afternoon", "evening", "next", "prev":
		return s.Question(TopicSlot)
	case "pay":
		return s.Question(TopicPayment)
	}
	return r
}

func (s *Session) withhold18() Reply {
	s.Pending = nil
	s.WindowUntil = 0
	s.InferredClock, s.DeliveryOnly = false, false
	return s.Question(TopicScope)
}

// Normalise inflections only for the complete, unit-aware relative parser.
// Do not rewrite raw text before STOP, risk or payment checks.
var relativeUnits18 = strings.NewReplacer(
	"time-slot", "time slot", "timeslot", "time slot", "delivery window", "window",
	"a day later", "one day later",

	"एक समय स्लॉट", "एक स्लॉट", "एक टाइम स्लॉट", "एक स्लॉट",
	"ek time slot", "ek slot", "ek delivery slot", "ek slot", "ek slot pahle", "ek slot pehle",
	"அடுத்த நேரத்திற்கு", "அடுத்த நேரம்", "முந்தைய நேரத்திற்கு", "முந்தைய நேரம்",
	"அடுத்த ஸ்லாட்டில்", "அடுத்த ஸ்லாட்", "முந்தைய ஸ்லாட்டில்", "முந்தைய ஸ்லாட்")
