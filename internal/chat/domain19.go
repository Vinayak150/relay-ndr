package chat

import (
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"unicode"
)

// Derived from MASSIVE 1.1 (FitzGerald et al., CC BY 4.0), training only,
// and synthetic delivery utterances. See evaluation/m19/README.md.
//
//go:embed domain19.json
var domainBytes []byte
var domain19 struct {
	Bias, Threshold float64
	Grams           map[string][2]float64
}

func init() {
	if err := json.Unmarshal(domainBytes, &domain19); err != nil {
		panic(err)
	}
	domainBytes = nil
}

// Signed margin, not a confidence estimate. Short replies are context
// dependent. A standalone domain model has no authority over those.
func outside19(t string) bool {
	if len(t) > 2400 {
		return false
	}
	words := strings.Fields(strings.Map(func(c rune) rune {
		if unicode.IsLetter(c) || unicode.IsNumber(c) || unicode.IsMark(c) {
			return unicode.ToLower(c)
		}
		return ' '
	}, t))
	if len(words) < 3 {
		return false
	}
	a := []rune(" " + strings.Join(words, " ") + " ")
	seen := map[string]bool{}
	dot, norm := 0., 0.
	for n := 2; n <= 4; n++ {
		for i := 0; i+n <= len(a); i++ {
			g := string(a[i : i+n])
			if seen[g] {
				continue
			}
			w, ok := domain19.Grams[g]
			if !ok {
				continue
			}
			seen[g] = true
			dot += w[0] * w[1]
			norm += w[0] * w[0]
		}
	}
	return len(seen) >= 10 && domain19.Bias+dot/math.Sqrt(norm) >= domain19.Threshold
}

// Explicit non-shipment objects outrank a bare time or cancellation verb.
// Avoid interpreting a calendar event, alarm or train as a delivery.
func differentObject19(t string) bool {
	t = strings.ToLower(t)
	return word(t, "alarm", "alarms", "calendar", "meeting", "meetings", "appointment", "appointments", "reminders", "weather", "forecast", "flight", "train", "playlist", "song", "timer", "अलार्म", "मीटिंग", "बैठक", "कैलेंडर", "कैलेंडर्", "मौसम", "ट्रेन", "गाना", "फ्लाइट", "கூட்டம்", "சந்திப்பு", "அலாரம்", "வானிலை") ||
		has(t, "calendar event", "अलार्म", "अपॉइंटमेंट", "अपॉइंटमेन्ट", "रिमाइंडर", "வானிலை", "அலார", "காலண்ட", "நாட்காட்டி", "சந்திப்பை", "கூட்டத்தை", "ரயில்", "பாடலை")
}
