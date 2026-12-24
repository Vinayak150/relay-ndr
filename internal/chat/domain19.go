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
	// Accusative and plural Tamil event nouns can be the object of a
	// scheduling verb even when their dictionary form is not a whole word.
	if has(t, "வகுப்பை", "வகுப்புகளை", "மீட்டிங்கை", "மீட்டிங்குகளை", "கூட்டங்களை", "சந்திப்புகளை") {
		return true
	}
	return otherTask(t) || word(t, "alarm", "alarms", "calendar", "meeting", "meetings", "appointment", "appointments", "reminders", "weather", "forecast", "flight", "train", "playlist", "song", "timer", "अलार्म", "मीटिंग", "बैठक", "कैलेंडर", "कैलेंडर्", "मौसम", "ट्रेन", "गाना", "फ्लाइट", "கூட்டம்", "சந்திப்பு", "அலாரம்", "வானிலை") ||
		has(t, "calendar event", "अलार्म", "अपॉइंटमेंट", "अपॉइंटमेन्ट", "रिमाइंडर", "வானிலை", "அலார", "காலண்ட", "நாட்காட்டி", "சந்திப்பை", "கூட்டத்தை", "ரயில்", "பாடலை")
}

// Resolve the object before inheriting a shipment or a pending date.
// A bare cancellation could withdraw the edit or refuse the whole parcel.
func otherTask(t string) bool {
	t = strings.Trim(strings.ToLower(strings.Join(strings.Fields(t), " ")), " .,!?।")
	switch t {
	case "cancel", "please cancel", "cancel please", "cancel it", "cancel karo", "रद्द करें", "ரத்து செய்":
		return true
	}
	// Booking a block of calendar time, asking about weather and reporting
	// a completed cancellation cannot authorize a new shipment mutation.
	if word(t, "block", "reserve", "ब्लॉक", "முடக்கவும்") && has(t, "hour", "minute", "घंट", "मिनट", "மணி நேர", "நிமிட") {
		return true
	}
	if has(t, "already cancelled", "already canceled", "रद्द कर दिया", "रद्द कर चुका", "ரத்து செய்துவிட்ட", "ரத்து செய்தேன்") {
		return true
	}
	if has(t, "बर्फ गिर", "बारिश हो", "பனி பெய்", "மழை பெய்", "वापस पढ़", "ऑनलाइन जानकारी", "नाश्ता रद्द", "भोजनालय") {
		return true
	}
	return word(t, "taxi", "cab", "uber", "ola", "trip", "journey", "agenda", "program", "programme", "groceries", "टैक्सी", "कैब", "यात्रा", "कार्यक्रम", "सूची", "டாக்ஸி", "டாக்சி", "பயணம்", "நிகழ்ச்சி") ||
		has(t, "wake me", "wake up", "shopping list", "remind me", "उठना", "जगाना", "जगाओ", "कैसी दिखती", "वेक अप", "பயணத்", "வாடகை வண்டி", "ஞாபகப்படுத்த", "நினைவூட்ட", "எழுப்ப", "பட்டியலில் இருந்து")
}

// Approval by a third party is unresolved even if the only named time
// is complete. A later "yes" cannot establish that the condition was met.
func unresolvedConsent20(t string) bool {
	t = strings.ToLower(t)
	t = strings.NewReplacer("‑", "-", "–", "-", "—", "-", "’", "'").Replace(t)
	if has(t, "only if", "if approved", "approval", "authorization", "authorisation", "go-ahead", "go ahead from", "मंजूरी", "मंज़ूरी", "अनुमति", "அனுமதி", "ஒப்புதல்", "manzoori") {
		return true
	}
	other := has(t, "family", "manager", "parents", "boss", "परिवार", "मैनेजर", "माता", "पिता", "घरवाल", "parivar", "parivaar", "gharwal", "குடும்ப", "மேலாளர்")
	depends := has(t, "ask", "check", "before", "need", "confirm", "पहले", "पूछ", "पुष्टि", "pehle", "pahle", "pooch", "puch", "முதலில்", "சரிபார்", "கேட்க", "உறுதி")
	return other && depends
}
